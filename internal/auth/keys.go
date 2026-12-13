package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/bytemare/opaque"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

// serverKeyMaterialSetting is the store settings key holding the OPAQUE server keys.
const serverKeyMaterialSetting = "opaque.server_key_material"

// fakeCredentialLabel separates the fake-credential HMAC input from any other use of the seed.
const fakeCredentialLabel = "fake:"

// loadOrCreateKeys installs the stored server key material, creating it on first use.
func (s *Service) loadOrCreateKeys(ctx context.Context) error {
	raw, err := s.store.Setting(ctx, serverKeyMaterialSetting)
	if errors.Is(err, store.ErrNotFound) {
		return s.createKeys(ctx)
	}
	if err != nil {
		return fmt.Errorf("reading server key material: %w", err)
	}
	return s.installKeys(raw)
}

func (s *Service) createKeys(ctx context.Context) error {
	privateKey, publicKey := s.conf.KeyGen()
	// The store cannot hold an empty field, and an empty server identity means the
	// public key inside opaque, so this stores the identity without changing the protocol.
	material := &opaque.ServerKeyMaterial{
		PrivateKey:     privateKey,
		PublicKeyBytes: publicKey.Encode(),
		OPRFGlobalSeed: s.conf.GenerateOPRFSeed(),
		Identity:       publicKey.Encode(),
	}
	if err := s.store.PutSetting(ctx, serverKeyMaterialSetting, material.Encode()); err != nil {
		return fmt.Errorf("storing server key material: %w", err)
	}
	return s.server.SetKeyMaterial(material)
}

func (s *Service) installKeys(raw []byte) error {
	material, err := s.conf.DecodeServerKeyMaterial(raw)
	if err != nil {
		return fmt.Errorf("decoding server key material: %w", err)
	}
	return s.server.SetKeyMaterial(material)
}

// fakeCredentialID derives a stable credential identifier for a name that has no
// account, so repeated logins for it see the same fake record.
func (s *Service) fakeCredentialID(username string) []byte {
	mac := hmac.New(sha256.New, s.server.ServerKeyMaterial.OPRFGlobalSeed)
	mac.Write([]byte(fakeCredentialLabel + username))
	return mac.Sum(nil)
}
