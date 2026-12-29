package fpm

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http/fcgi"
	"os"
	"time"

	"github.com/syumai/go-php/internal"
)

type Config struct {
	PoolImage                                                  bool
	Mode                                                       string
	MaxChildren, MaxRequests, StartServers, MinSpare, MaxSpare int
	IdleTimeout, TerminateTimeout                              time.Duration
}

func (c *Config) Flags(f *flag.FlagSet) {
	if c.Mode == "" {
		*c = Config{Mode: "ondemand", MaxChildren: 4, IdleTimeout: 10 * time.Second, StartServers: 1, MinSpare: 1, MaxSpare: 2}
	}
	f.BoolVar(&c.PoolImage, "pool-image", c.PoolImage, "share one static image file across workers")
	f.StringVar(&c.Mode, "pm", c.Mode, "FastCGI process manager: static, dynamic or ondemand")
	f.IntVar(&c.MaxChildren, "max-children", c.MaxChildren, "maximum worker processes")
	f.IntVar(&c.MaxRequests, "max-requests", c.MaxRequests, "recycle each worker after N requests (0 disables)")
	f.IntVar(&c.StartServers, "start-servers", c.StartServers, "initial dynamic workers")
	f.IntVar(&c.MinSpare, "min-spare-servers", c.MinSpare, "minimum idle dynamic workers")
	f.IntVar(&c.MaxSpare, "max-spare-servers", c.MaxSpare, "maximum idle dynamic workers")
	f.DurationVar(&c.TerminateTimeout, "request-terminate-timeout", c.TerminateTimeout, "kill a worker after this request duration (0 disables)")
	f.DurationVar(&c.IdleTimeout, "process-idle-timeout", c.IdleTimeout, "ondemand idle lifetime")
}

func (c Config) Validate() error {
	if c.TerminateTimeout < 0 {
		return fmt.Errorf("negative request timeout")
	}
	if c.MaxChildren < 1 || c.MaxRequests < 0 {
		return fmt.Errorf("max-children must be positive and max-requests nonnegative")
	}
	switch c.Mode {
	case "static":
	case "ondemand":
		if c.IdleTimeout <= 0 {
			return fmt.Errorf("process-idle-timeout must be positive")
		}
	case "dynamic":
		if c.MinSpare < 1 || c.StartServers < c.MinSpare || c.MaxSpare < c.StartServers || c.MaxSpare > c.MaxChildren {
			return fmt.Errorf("expected 1 <= min-spare-servers <= start-servers <= max-spare-servers <= max-children")
		}
	default:
		return fmt.Errorf("invalid process manager %q", c.Mode)
	}
	return nil
}

type state struct {
	idle, started          time.Time
	busy, stopping, exited bool
}
type event struct {
	worker *child
	exited bool
	err    error
}

func (c Config) Serve(ctx context.Context, l net.Listener, reload <-chan os.Signal) error {
	var image *os.File
	if c.PoolImage {
		var err error
		image, err = internal.NewPoolImage()
		if err != nil {
			return err
		}
		defer image.Close()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobs := make(chan job)
	events := make(chan event)
	stopped := make(chan error, 1)
	go func() { stopped <- fcgi.Serve(l, responder(ctx, jobs, c.MaxChildren)) }()
	workers := map[*child]*state{}
	var failure error
	var deadline <-chan time.Time
	stop := func(w *child, s *state) {
		s.stopping = true
		if !s.busy {
			w.input.Close()
		}
	}
	shutdown := func() {
		cancel()
		l.Close()
		deadline = time.After(30 * time.Second)
		for w, s := range workers {
			stop(w, s)
		}
	}
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	var retry time.Time
	initial := c.Mode == "dynamic"
	for {
		if deadline != nil && len(workers) == 0 {
			return failure
		}
		var available *child
		idle := 0
		for w, s := range workers {
			if s.busy && !s.started.IsZero() && c.TerminateTimeout > 0 && time.Since(s.started) >= c.TerminateTimeout {
				log.Printf("FastCGI worker %d exceeded request timeout", w.cmd.Process.Pid)
				w.cmd.Process.Kill()
				s.started = time.Time{}
			}
			if s.stopping || s.busy {
				continue
			}
			if deadline == nil && ((c.Mode == "ondemand" && time.Since(s.idle) >= c.IdleTimeout) || (c.Mode == "dynamic" && idle >= c.MaxSpare)) {
				stop(w, s)
				continue
			}
			idle++
			available = w
		}
		target := 0
		switch c.Mode {
		case "static":
			target = c.MaxChildren
		case "dynamic":
			target = c.MinSpare
			if initial {
				target = c.StartServers
			}
		}
		if idle >= target {
			initial = false
		}
		spawn := func() (*child, error) {
			w, err := start(image)
			if err != nil {
				return nil, err
			}
			workers[w] = &state{idle: time.Now()}
			log.Printf("FastCGI worker %d started", w.cmd.Process.Pid)
			go func() { events <- event{w, true, w.cmd.Wait()} }()
			return w, nil
		}
		if deadline == nil && time.Now().After(retry) && idle < target && len(workers) < c.MaxChildren {
			if _, err := spawn(); err != nil {
				failure = err
				shutdown()
			}
			continue
		}
		var accept <-chan job
		if deadline == nil && (available != nil || len(workers) < c.MaxChildren) {
			accept = jobs
		}
		var done <-chan struct{}
		if deadline == nil {
			done = ctx.Done()
		}
		select {
		case <-tick.C:
		case <-done:
			shutdown()
		case err := <-stopped:
			if deadline == nil {
				if ctx.Err() == nil {
					failure = err
				}
				shutdown()
			}
		case <-deadline:
			for w := range workers {
				w.cmd.Process.Kill()
			}
		case <-reload:
			for w, s := range workers {
				stop(w, s)
			}
			initial = true
		case j := <-accept:
			w := available
			if w == nil {
				var err error
				w, err = spawn()
				if err != nil {
					log.Printf("FastCGI worker: %v", err)
					j.reply <- response{}
					continue
				}
			}
			workers[w].busy = true
			workers[w].started = time.Now()
			go func() { events <- event{w, false, w.run(j)} }()
		case e := <-events:
			w := e.worker
			s := workers[w]
			if e.exited {
				s.exited = true
				if e.err != nil {
					log.Printf("FastCGI worker %d exited: %v", w.cmd.Process.Pid, e.err)
					retry = time.Now().Add(time.Second)
				}
			} else {
				s.busy = false
				s.idle = time.Now()
				w.count++
				if e.err != nil {
					log.Printf("FastCGI worker %d request failed: %v", w.cmd.Process.Pid, e.err)
				}
				if e.err != nil || s.stopping || (c.MaxRequests > 0 && w.count >= c.MaxRequests) {
					stop(w, s)
				}
			}
			if s.exited && !s.busy {
				w.input.Close()
				w.output.Close()
				delete(workers, w)
			}
		}
	}
}
