package php

import (
	"bytes"
	"context"
	"crypto/rand"
	"time"

	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental/table"
)

// Import names are specific to the pinned Emscripten loader.
func (r *request) call(ctx context.Context, m api.Module, name string, d api.FunctionDefinition, s []uint64) {
	mem := m.Memory()
	arg := func(i int) uint32 { return uint32(s[i]) }
	var ret uint32
	switch name {
	// Emscripten invoke_* callbacks save the stack for setjmp/longjmp.
	case "Na", "j", "d", "b", "C", "h", "k", "f", "s", "N", "L", "c", "a", "Ma", "e", "g", "i", "q", "O", "B", "A", "Oa", "ba":
		fn := table.LookupFunction(m, 0, arg(0), d.ParamTypes()[1:], d.ResultTypes())
		invoke := func(name string, params ...uint64) []uint64 {
			values, err := m.ExportedFunction(name).Call(ctx, params...)
			if err != nil {
				panic(err)
			}
			return values
		}
		sp := invoke("Ob")
		v, err := fn.Call(ctx, s[1:]...)
		if err != nil {
			if !r.jumped {
				panic(err)
			}
			r.jumped = false
			invoke("Mb", sp...)
			invoke("Lb", 1, 0)
		} else {
			copy(s, v)
			return
		}
	case "S":
		r.jumped = true
		panic("longjmp")
	case "X":
		ret = 256 << 20
	case "T":
		n := arg(0)
		if n > 256<<20 {
			break
		}
		if n <= mem.Size() {
			ret = 1
		} else if _, ok := mem.Grow((n - mem.Size() + 65535) / 65536); ok {
			ret = 1
		}
	case "H":
		s[0] = api.EncodeF64(float64(time.Now().UnixMicro()) / 1000)
		return
	case "t":
		s[0] = api.EncodeF64(float64(time.Since(r.start).Microseconds()) / 1000)
		return
	case "Ca":
		mem.WriteUint64Le(arg(2), uint64(time.Now().UnixNano()))
	case "La":
		mem.WriteUint32Le(arg(0), 0)
		mem.WriteUint32Le(arg(1), 0)
	case "pa":
		mem.WriteString(arg(0), "/\x00")
		ret = 2
	// Only the SAPI's own output files and the entropy device exist.
	case "v":
		path, _ := mem.Read(arg(1), 32)
		switch string(bytes.SplitN(path, []byte{0}, 2)[0]) {
		case "/tmp", "/tmp/headers.json", "/tmp/stdout", "/tmp/stderr":
			ret = 3
		case "/dev/urandom", "/dev/random":
			ret = 4
		default:
			ret = ^uint32(43) // -ENOENT
		}
	case "wa":
		if arg(0) == 4 {
			mem.WriteUint32Le(arg(1)+4, 0o20444)
		} else {
			ret = ^uint32(7)
		}
	case "Ba":
		ret = 5
	case "Aa":
		ret = arg(1)
	case "w":
		var total uint32
		for i := uint32(0); i < arg(2); i++ {
			p, _ := mem.ReadUint32Le(arg(1) + 8*i)
			n, _ := mem.ReadUint32Le(arg(1) + 8*i + 4)
			data, ok := mem.Read(p, n)
			if !ok {
				panic("invalid write")
			}
			if uint64(r.out.Len()+r.err.Len())+uint64(n) > 8<<20 {
				r.overflow = true
				panic(ErrOutputLimit)
			}
			if arg(0) == 1 {
				r.out.Write(data)
			} else if arg(0) == 2 {
				r.err.Write(data)
			}
			total += n
		}
		mem.WriteUint32Le(arg(3), total)
	case "K":
		var total uint32
		if arg(0) == 4 {
			for i := uint32(0); i < arg(2); i++ {
				p, _ := mem.ReadUint32Le(arg(1) + 8*i)
				n, _ := mem.ReadUint32Le(arg(1) + 8*i + 4)
				data, ok := mem.Read(p, n)
				if !ok {
					panic("invalid read")
				}
				rand.Read(data)
				total += n
			}
		}
		mem.WriteUint32Le(arg(3), total)
	case "ma":
		ret = 70 // ESPIPE
	case "G":
		mem.WriteByte(arg(1), 2)
	case "M":
		ret = uint32(8)
	case "bb", "Ta":
		ret = 0
	case "r", "Ha", "Ga":
		panic("PHP runtime aborted")
	case "va", "sa", "ta", "Fa", "$":
		ret = ^uint32(43)
	case "Ia", "p", "Ka", "m", "u", "o", "oa", "D", "ra":
	default:
		ret = ^uint32(51) // -ENOSYS
	}
	if len(d.ResultTypes()) > 0 {
		s[0] = uint64(ret)
	}
}
