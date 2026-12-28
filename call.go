package php

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// Call invokes a named PHP function or a static method (Class::method).
// Arguments and results cross by JSON value. As with RunFile, output goes to
// Config.Stdout and Config.Stderr. A thrown exception becomes a PHPError.
func (p *PHP) Call(ctx context.Context, name string, args ...Value) (Value, error) {
	if name == "" {
		return Value{}, errors.New("php: empty callable name")
	}
	values := make([]any, len(args))
	for i, v := range args {
		values[i] = v.data
	}
	payload, err := json.Marshal([]any{name, values})
	if err != nil {
		return Value{}, err
	}
	// Never interpolate PHP names or values as source. Keep all temporaries
	// local so repeated calls don't overwrite application globals.
	code := fmt.Sprintf(`(static function () {
    try {
        [$fn,$args] = json_decode(base64_decode('%s'),false,512,JSON_THROW_ON_ERROR);
        $reply = json_encode(['value'=>$fn(...$args)],JSON_THROW_ON_ERROR);
    } catch (Throwable $e) {
        $reply = json_encode(['error'=>get_class($e).': '.$e->getMessage()],JSON_INVALID_UTF8_SUBSTITUTE);
    }
    if (file_put_contents('/go-request',chr(0).$reply) !== strlen($reply)+1
        || file_get_contents('/go-response') !== 'ok') throw new RuntimeException('PHP result transfer failed');
})();`, base64.StdEncoding.EncodeToString(payload))
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calling = true
	defer func() { p.calling = false; p.callReply = nil }()
	result, err := p.eval(ctx, code)
	if writeErr := p.write(result); writeErr != nil {
		return Value{}, writeErr
	}
	if err != nil {
		return Value{}, err
	}
	if result.Error != nil {
		return Value{}, result.Error
	}
	var reply struct {
		Value json.RawMessage
		Error string
	}
	if err := json.Unmarshal(p.callReply, &reply); err != nil {
		return Value{}, fmt.Errorf("php: invalid call response: %w", err)
	}
	if reply.Error != "" {
		return Value{}, &PHPError{Message: reply.Error}
	}
	if len(reply.Value) == 0 {
		return Value{}, errors.New("php: missing return value")
	}
	return ValueOf(reply.Value), nil
}
