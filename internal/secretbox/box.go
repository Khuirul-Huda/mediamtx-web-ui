// Package secretbox seals small secrets (camera URLs, server keys) with AES-256-GCM
// so that they are not readable as plaintext in the SQLite database. A sealed value
// is bound to where it is stored through additional authenticated data, so moving
// it to another row or column makes it fail to open.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (
	masterKeyLen = 32
	dataKeyLen   = 32
	nonceLen     = 12
	sealPrefix   = "enc:v1:"
	hkdfInfo     = "mtx-ui/secretbox/v1"
	aadSeparator = "|"
	aadPrefix    = "mtx-ui"
)

// ErrKeySize means the master key is not 32 bytes.
var ErrKeySize = errors.New("secret key must decode to exactly 32 bytes")

// ErrNotSealed means the value does not carry the sealed prefix.
var ErrNotSealed = errors.New("value is not sealed")

// ErrDecrypt means the value failed authentication: wrong key, wrong place or damage.
var ErrDecrypt = errors.New("sealed value does not open with this key and location")

// Box seals and opens values with one data key derived from the master key.
type Box struct {
	aead cipher.AEAD
}

// New returns a Box whose data key is derived from masterKey with HKDF-SHA-256.
func New(masterKey []byte) (*Box, error) {
	if len(masterKey) != masterKeyLen {
		return nil, ErrKeySize
	}
	dataKey, err := hkdf.Key(sha256.New, masterKey, nil, hkdfInfo, dataKeyLen)
	if err != nil {
		return nil, fmt.Errorf("deriving data key: %w", err)
	}
	block, err := aes.NewCipher(dataKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}
	return &Box{aead: aead}, nil
}

// Seal encrypts plaintext with a random nonce and returns the text form "enc:v1:" plus
// base64url (unpadded) of nonce and ciphertext. aad names where the value is stored.
func (b *Box) Seal(plaintext []byte, aad string) (string, error) {
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("reading nonce: %w", err)
	}
	sealed := b.aead.Seal(nonce, nonce, plaintext, []byte(aad))
	return sealPrefix + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// Open authenticates and decrypts a value made by Seal with the same aad. It returns
// no plaintext unless authentication succeeds.
func (b *Box) Open(sealed, aad string) ([]byte, error) {
	body, ok := strings.CutPrefix(sealed, sealPrefix)
	if !ok {
		return nil, ErrNotSealed
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || len(raw) < nonceLen {
		return nil, ErrDecrypt
	}
	plaintext, err := b.aead.Open(nil, raw[:nonceLen], raw[nonceLen:], []byte(aad))
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

// IsSealed reports whether s has the sealed-value prefix. It does not check the authentication tag.
func IsSealed(s string) bool {
	return strings.HasPrefix(s, sealPrefix)
}

// AAD returns the additional authenticated data for a value stored in table, column and rowKey.
func AAD(table, column, rowKey string) string {
	return strings.Join([]string{aadPrefix, table, column, rowKey}, aadSeparator)
}
