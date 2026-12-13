package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// tokenBytes is the entropy of every bearer token and flow id.
const tokenBytes = 32

// credentialIDBytes is the length of an OPAQUE credential identifier.
const credentialIDBytes = 32

// randomBytes returns n bytes from the system CSPRNG.
func randomBytes(n int) ([]byte, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("reading random bytes: %w", err)
	}
	return buf, nil
}

// newToken returns a fresh bearer token: 32 random bytes in unpadded base64url.
func newToken() (string, error) {
	buf, err := randomBytes(tokenBytes)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// newFlowID returns a fresh flow identifier with the same format as a token.
func newFlowID() (string, error) {
	return newToken()
}

// hashToken returns the SHA-256 of a bearer token. Only this hash is stored.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
