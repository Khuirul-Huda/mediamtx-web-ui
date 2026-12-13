//go:build js && wasm

// Command opaque-wasm exposes the OPAQUE client to JavaScript as the global
// object mtxOpaque. Byte values cross the boundary as base64url without
// padding; passwords and usernames are plain strings.
package main

import (
	"encoding/base64"
	"errors"
	"math"
	"syscall/js"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
)

const (
	globalName                = "mtxOpaque"
	invalidCredentialsMessage = "invalid credentials"
	registrationStartArity    = 1
	registrationFinishArity   = 3
	loginStartArity           = 1
	loginFinishArity          = 3
	disposeArity              = 1
	errorKey                  = "error"
)

var errBadArguments = errors.New("bad arguments")

// bridge adapts the open OPAQUE flows to JavaScript calls.
type bridge struct {
	flows *opaqueclient.Flows
}

// main installs mtxOpaque and blocks so that the JavaScript callbacks stay
// reachable for the lifetime of the page.
func main() {
	b := bridge{flows: opaqueclient.NewFlows()}
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"registrationStart":  export(registrationStartArity, b.registrationStart),
		"registrationFinish": export(registrationFinishArity, b.registrationFinish),
		"loginStart":         export(loginStartArity, b.loginStart),
		"loginFinish":        export(loginFinishArity, b.loginFinish),
		"dispose":            export(disposeArity, b.dispose),
	}))
	select {}
}

// export wraps a bridge method as a JavaScript function that checks the
// argument count and never throws: failures come back as {error: message}.
func export(arity int, run func(args []js.Value) (map[string]any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != arity {
			return failure(errBadArguments)
		}
		result, err := run(args)
		if err != nil {
			return failure(err)
		}
		return result
	})
}

func failure(err error) map[string]any {
	return map[string]any{errorKey: errorMessage(err)}
}

func errorMessage(err error) string {
	if errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		return invalidCredentialsMessage
	}
	return err.Error()
}

func (b bridge) registrationStart(args []js.Value) (map[string]any, error) {
	password, err := stringArg(args[0])
	if err != nil {
		return nil, err
	}
	handle, request, err := b.flows.RegistrationStart([]byte(password))
	if err != nil {
		return nil, err
	}
	return map[string]any{"handle": uint32(handle), "request": encode(request)}, nil
}

func (b bridge) registrationFinish(args []js.Value) (map[string]any, error) {
	handle, response, username, err := finishArgs(args)
	if err != nil {
		return nil, err
	}
	record, err := b.flows.RegistrationFinish(handle, response, username)
	if err != nil {
		return nil, err
	}
	return map[string]any{"record": encode(record)}, nil
}

func (b bridge) loginStart(args []js.Value) (map[string]any, error) {
	password, err := stringArg(args[0])
	if err != nil {
		return nil, err
	}
	handle, ke1, err := b.flows.LoginStart([]byte(password))
	if err != nil {
		return nil, err
	}
	return map[string]any{"handle": uint32(handle), "ke1": encode(ke1)}, nil
}

func (b bridge) loginFinish(args []js.Value) (map[string]any, error) {
	handle, ke2, username, err := finishArgs(args)
	if err != nil {
		return nil, err
	}
	ke3, err := b.flows.LoginFinish(handle, ke2, username)
	if err != nil {
		return nil, err
	}
	return map[string]any{"ke3": encode(ke3)}, nil
}

func (b bridge) dispose(args []js.Value) (map[string]any, error) {
	handle, err := handleArg(args[0])
	if err != nil {
		return nil, err
	}
	b.flows.Dispose(handle)
	return map[string]any{}, nil
}

// finishArgs decodes the (handle, message, username) arguments shared by the
// two finish calls.
func finishArgs(args []js.Value) (opaqueclient.Handle, []byte, string, error) {
	handle, err := handleArg(args[0])
	if err != nil {
		return 0, nil, "", err
	}
	message, err := bytesArg(args[1])
	if err != nil {
		return 0, nil, "", err
	}
	username, err := stringArg(args[2])
	if err != nil {
		return 0, nil, "", err
	}
	return handle, message, username, nil
}

func handleArg(v js.Value) (opaqueclient.Handle, error) {
	if v.Type() != js.TypeNumber {
		return 0, errBadArguments
	}
	n := v.Float()
	if n < 0 || n > math.MaxUint32 || n != math.Trunc(n) {
		return 0, errBadArguments
	}
	return opaqueclient.Handle(n), nil
}

func bytesArg(v js.Value) ([]byte, error) {
	s, err := stringArg(v)
	if err != nil {
		return nil, err
	}
	decoded, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, errBadArguments
	}
	return decoded, nil
}

func stringArg(v js.Value) (string, error) {
	if v.Type() != js.TypeString {
		return "", errBadArguments
	}
	return v.String(), nil
}

func encode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}
