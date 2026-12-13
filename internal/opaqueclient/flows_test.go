package opaqueclient_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/bytemare/opaque"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueclient"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueconf"
)

const (
	testUser     = "alice"
	testPassword = "correct horse"
)

var testCredentialID = []byte("alice-credential-id")

func newTestServer(t *testing.T) *opaque.Server {
	t.Helper()
	conf := opaqueconf.Configuration()
	privateKey, publicKey := conf.KeyGen()
	server, err := conf.Server()
	if err != nil {
		t.Fatal(err)
	}
	material := &opaque.ServerKeyMaterial{
		PrivateKey:     privateKey,
		PublicKeyBytes: publicKey.Encode(),
		OPRFGlobalSeed: conf.GenerateOPRFSeed(),
	}
	if err := server.SetKeyMaterial(material); err != nil {
		t.Fatal(err)
	}
	return server
}

// registerViaFlows runs the browser side of registration and returns the
// serialized RegistrationRecord the server would store.
func registerViaFlows(t *testing.T, flows *opaqueclient.Flows, server *opaque.Server) []byte {
	t.Helper()
	handle, request, err := flows.RegistrationStart([]byte(testPassword))
	if err != nil {
		t.Fatal(err)
	}
	serverRequest, err := server.Deserialize.RegistrationRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.RegistrationResponse(serverRequest, testCredentialID, nil)
	if err != nil {
		t.Fatal(err)
	}
	record, err := flows.RegistrationFinish(handle, response.Serialize(), testUser)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

// loginViaFlows runs the browser side of login against a stored record. It
// returns the KE3 bytes, the MAC the server expects from them, and the error
// from the browser's finish step.
func loginViaFlows(t *testing.T, flows *opaqueclient.Flows, server *opaque.Server, record []byte, password string) ([]byte, []byte, error) {
	t.Helper()
	handle, ke1, err := flows.LoginStart([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	serverKE1, err := server.Deserialize.KE1(ke1)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := server.Deserialize.RegistrationRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	clientRecord := &opaque.ClientRecord{
		RegistrationRecord:   stored,
		CredentialIdentifier: testCredentialID,
		ClientIdentity:       []byte(testUser),
	}
	ke2, output, err := server.GenerateKE2(serverKE1, clientRecord)
	if err != nil {
		t.Fatal(err)
	}
	ke3, err := flows.LoginFinish(handle, ke2.Serialize(), testUser)
	return ke3, output.ClientMAC, err
}

func TestRegisterThenLoginProducesKE3ServerAccepts(t *testing.T) {
	server := newTestServer(t)
	flows := opaqueclient.NewFlows()
	record := registerViaFlows(t, flows, server)

	ke3Bytes, expectedMAC, err := loginViaFlows(t, flows, server, record, testPassword)

	if err != nil {
		t.Fatalf("login finish failed: %v", err)
	}
	ke3, err := server.Deserialize.KE3(ke3Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.LoginFinish(ke3, expectedMAC); err != nil {
		t.Fatalf("server rejected KE3: %v", err)
	}
}

func TestLoginWithWrongPasswordReturnsInvalidCredentials(t *testing.T) {
	server := newTestServer(t)
	flows := opaqueclient.NewFlows()
	record := registerViaFlows(t, flows, server)

	_, _, err := loginViaFlows(t, flows, server, record, "wrong horse")

	if !errors.Is(err, opaqueclient.ErrInvalidCredentials) {
		t.Fatalf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestFinishTwiceReturnsUnknownHandle(t *testing.T) {
	server := newTestServer(t)
	flows := opaqueclient.NewFlows()
	handle, request, err := flows.RegistrationStart([]byte(testPassword))
	if err != nil {
		t.Fatal(err)
	}
	serverRequest, err := server.Deserialize.RegistrationRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.RegistrationResponse(serverRequest, testCredentialID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flows.RegistrationFinish(handle, response.Serialize(), testUser); err != nil {
		t.Fatal(err)
	}

	_, err = flows.RegistrationFinish(handle, response.Serialize(), testUser)

	if !errors.Is(err, opaqueclient.ErrUnknownHandle) {
		t.Fatalf("second finish error = %v, want ErrUnknownHandle", err)
	}
}

func TestFailedFinishStillRemovesHandle(t *testing.T) {
	flows := opaqueclient.NewFlows()
	handle, _, err := flows.LoginStart([]byte(testPassword))
	if err != nil {
		t.Fatal(err)
	}

	_, firstErr := flows.LoginFinish(handle, []byte("not a KE2"), testUser)
	_, secondErr := flows.LoginFinish(handle, []byte("not a KE2"), testUser)

	if firstErr == nil {
		t.Fatal("finish with a malformed KE2 succeeded")
	}
	if !errors.Is(secondErr, opaqueclient.ErrUnknownHandle) {
		t.Fatalf("second finish error = %v, want ErrUnknownHandle", secondErr)
	}
}

func TestNinthOpenFlowReturnsTooManyFlows(t *testing.T) {
	flows := opaqueclient.NewFlows()
	for range opaqueclient.MaxOpenFlows {
		if _, _, err := flows.LoginStart([]byte(testPassword)); err != nil {
			t.Fatal(err)
		}
	}

	_, _, err := flows.LoginStart([]byte(testPassword))

	if !errors.Is(err, opaqueclient.ErrTooManyFlows) {
		t.Fatalf("error = %v, want ErrTooManyFlows", err)
	}
}

func TestDisposeFreesSlotForNewFlow(t *testing.T) {
	flows := opaqueclient.NewFlows()
	var first opaqueclient.Handle
	for i := range opaqueclient.MaxOpenFlows {
		handle, _, err := flows.LoginStart([]byte(testPassword))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = handle
		}
	}

	flows.Dispose(first)
	_, _, err := flows.LoginStart([]byte(testPassword))

	if err != nil {
		t.Fatalf("start after dispose failed: %v", err)
	}
}

func TestDisposeUnknownHandleIsNoOp(t *testing.T) {
	flows := opaqueclient.NewFlows()

	flows.Dispose(opaqueclient.Handle(12345))

	if _, _, err := flows.LoginStart([]byte(testPassword)); err != nil {
		t.Fatalf("start after disposing unknown handle failed: %v", err)
	}
}

func TestStartZeroesCallerPasswordSlice(t *testing.T) {
	flows := opaqueclient.NewFlows()
	password := []byte(testPassword)

	_, _, err := flows.LoginStart(password)

	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Fatalf("caller's password slice = %x, want all zeros", password)
	}
}

func TestRegistrationStartZeroesCallerPasswordSlice(t *testing.T) {
	flows := opaqueclient.NewFlows()
	password := []byte(testPassword)

	_, _, err := flows.RegistrationStart(password)

	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Fatalf("caller's password slice = %x, want all zeros", password)
	}
}
