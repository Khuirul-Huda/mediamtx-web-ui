// Package opaqueclient runs the client side of OPAQUE (RFC 9807). It keeps the
// in-progress state of each registration or login behind an opaque Handle, so
// that the browser (through the WebAssembly build) can drive several flows
// without ever holding protocol state in JavaScript.
package opaqueclient

import (
	"errors"
	"fmt"
	"sync"

	"github.com/bytemare/opaque"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueconf"
)

// Handle identifies one open registration or login flow.
type Handle uint32

// MaxOpenFlows is the number of flows that may be open at the same time.
const MaxOpenFlows = 8

// firstHandle is the handle given to the first flow; zero is never issued.
const firstHandle Handle = 1

// ErrInvalidCredentials reports that the password did not match the stored record.
var ErrInvalidCredentials = errors.New("opaque: invalid credentials")

// ErrUnknownHandle reports that no open flow has the given handle.
var ErrUnknownHandle = errors.New("opaque: unknown handle")

// ErrTooManyFlows reports that MaxOpenFlows flows are already open.
var ErrTooManyFlows = errors.New("opaque: too many open flows")

// beginFunc produces the first message of a flow from a fresh client.
type beginFunc func(client *opaque.Client, password []byte) ([]byte, error)

// Flows holds the open OPAQUE client flows. Create it with NewFlows.
type Flows struct {
	conf    *opaque.Configuration
	mu      sync.Mutex
	clients map[Handle]*opaque.Client
	next    Handle
}

// NewFlows returns an empty Flows that uses the shared OPAQUE configuration.
func NewFlows() *Flows {
	return &Flows{
		conf:    opaqueconf.Configuration(),
		clients: make(map[Handle]*opaque.Client),
		next:    firstHandle,
	}
}

// RegistrationStart begins a registration and returns the handle and the
// serialized RegistrationRequest. The caller's password slice is zeroed.
func (f *Flows) RegistrationStart(password []byte) (Handle, []byte, error) {
	defer clear(password)
	return f.start(password, registrationBegin)
}

// RegistrationFinish completes a registration with the serialized
// RegistrationResponse and returns the serialized RegistrationRecord. The
// handle is released whether or not the call succeeds.
func (f *Flows) RegistrationFinish(h Handle, response []byte, username string) ([]byte, error) {
	client, err := f.take(h)
	if err != nil {
		return nil, err
	}
	defer client.ClearState()
	return finishRegistration(client, response, username)
}

// LoginStart begins a login and returns the handle and the serialized KE1.
// The caller's password slice is zeroed.
func (f *Flows) LoginStart(password []byte) (Handle, []byte, error) {
	defer clear(password)
	return f.start(password, loginBegin)
}

// LoginFinish completes a login with the serialized KE2 and returns the
// serialized KE3. It returns ErrInvalidCredentials when the password is wrong.
// The handle is released whether or not the call succeeds.
func (f *Flows) LoginFinish(h Handle, ke2 []byte, username string) ([]byte, error) {
	client, err := f.take(h)
	if err != nil {
		return nil, err
	}
	defer client.ClearState()
	return finishLogin(client, ke2, username)
}

// Dispose releases the flow with the given handle. Unknown handles are ignored.
func (f *Flows) Dispose(h Handle) {
	client, err := f.take(h)
	if err != nil {
		return
	}
	client.ClearState()
}

func (f *Flows) start(password []byte, begin beginFunc) (Handle, []byte, error) {
	client, err := f.conf.Client()
	if err != nil {
		return 0, nil, fmt.Errorf("creating opaque client: %w", err)
	}
	first, err := begin(client, password)
	if err != nil {
		client.ClearState()
		return 0, nil, err
	}
	handle, err := f.open(client)
	if err != nil {
		client.ClearState()
		return 0, nil, err
	}
	return handle, first, nil
}

// open stores client under a new handle, or fails when the flow table is full.
func (f *Flows) open(client *opaque.Client) (Handle, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.clients) >= MaxOpenFlows {
		return 0, ErrTooManyFlows
	}
	handle := f.next
	f.next++
	f.clients[handle] = client
	return handle, nil
}

// take removes and returns the client stored under h.
func (f *Flows) take(h Handle) (*opaque.Client, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	client, ok := f.clients[h]
	if !ok {
		return nil, ErrUnknownHandle
	}
	delete(f.clients, h)
	return client, nil
}

func registrationBegin(client *opaque.Client, password []byte) ([]byte, error) {
	request, err := client.RegistrationInit(password)
	if err != nil {
		return nil, fmt.Errorf("starting registration: %w", err)
	}
	return request.Serialize(), nil
}

func loginBegin(client *opaque.Client, password []byte) ([]byte, error) {
	ke1, err := client.GenerateKE1(password)
	if err != nil {
		return nil, fmt.Errorf("starting login: %w", err)
	}
	return ke1.Serialize(), nil
}

func finishRegistration(client *opaque.Client, response []byte, username string) ([]byte, error) {
	resp, err := client.Deserialize.RegistrationResponse(response)
	if err != nil {
		return nil, fmt.Errorf("decoding registration response: %w", err)
	}
	record, exportKey, err := client.RegistrationFinalize(resp, []byte(username), nil)
	if err != nil {
		return nil, fmt.Errorf("finishing registration: %w", err)
	}
	clear(exportKey)
	return record.Serialize(), nil
}

func finishLogin(client *opaque.Client, ke2 []byte, username string) ([]byte, error) {
	message, err := client.Deserialize.KE2(ke2)
	if err != nil {
		return nil, fmt.Errorf("decoding KE2: %w", err)
	}
	ke3, sessionKey, exportKey, err := client.GenerateKE3(message, []byte(username), nil)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	clear(sessionKey)
	clear(exportKey)
	return ke3.Serialize(), nil
}
