package opaqueconf_test

import (
	"bytes"
	"testing"

	"github.com/bytemare/opaque"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/opaqueconf"
)

type party struct {
	server *opaque.Server
	client *opaque.Client
}

func newParty(t *testing.T) party {
	t.Helper()
	conf := opaqueconf.Configuration()
	privateKey, publicKey := conf.KeyGen()
	server, err := conf.Server()
	if err != nil {
		t.Fatal(err)
	}
	material := &opaque.ServerKeyMaterial{PrivateKey: privateKey, PublicKeyBytes: publicKey.Encode(), OPRFGlobalSeed: conf.GenerateOPRFSeed()}
	if err := server.SetKeyMaterial(material); err != nil {
		t.Fatal(err)
	}
	client, err := conf.Client()
	if err != nil {
		t.Fatal(err)
	}
	return party{server: server, client: client}
}

func register(t *testing.T, p party, username, password []byte) *opaque.ClientRecord {
	t.Helper()
	request, err := p.client.RegistrationInit(password)
	if err != nil {
		t.Fatal(err)
	}
	credentialID := opaque.RandomBytes(32)
	response, err := p.server.RegistrationResponse(request, credentialID, nil)
	if err != nil {
		t.Fatal(err)
	}
	record, _, err := p.client.RegistrationFinalize(response, username, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &opaque.ClientRecord{CredentialIdentifier: credentialID, ClientIdentity: username, RegistrationRecord: record}
}

func login(t *testing.T, p party, record *opaque.ClientRecord, password []byte) (clientKey, serverKey []byte, finishErr error) {
	t.Helper()
	conf := opaqueconf.Configuration()
	client, err := conf.Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := client.GenerateKE1(password)
	if err != nil {
		t.Fatal(err)
	}
	ke2, output, err := p.server.GenerateKE2(ke1, record)
	if err != nil {
		t.Fatal(err)
	}
	ke3, clientKey, _, err := client.GenerateKE3(ke2, record.ClientIdentity, nil)
	if err != nil {
		return nil, nil, err
	}
	return clientKey, output.SessionSecret, p.server.LoginFinish(ke3, output.ClientMAC)
}

func TestLoginWithRegisteredPasswordAgreesOnSessionKey(t *testing.T) {
	p := newParty(t)
	record := register(t, p, []byte("alice"), []byte("correct horse"))

	clientKey, serverKey, err := login(t, p, record, []byte("correct horse"))

	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if !bytes.Equal(clientKey, serverKey) {
		t.Fatal("client and server session keys differ")
	}
}

func TestLoginWithWrongPasswordIsRejected(t *testing.T) {
	p := newParty(t)
	record := register(t, p, []byte("alice"), []byte("correct horse"))

	_, _, err := login(t, p, record, []byte("wrong horse"))

	if err == nil {
		t.Fatal("login with a wrong password succeeded")
	}
}

func TestConfigurationCarriesApplicationContext(t *testing.T) {
	conf := opaqueconf.Configuration()

	if string(conf.Context) != opaqueconf.Context {
		t.Fatalf("context = %q, want %q", conf.Context, opaqueconf.Context)
	}
}
