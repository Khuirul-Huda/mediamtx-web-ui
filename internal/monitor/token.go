package monitor

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// HeaderName is the request header that carries a hook's token.
const HeaderName = "X-MTXUI-Hook"

// TokenLength is the number of characters of a token.
const TokenLength = 22

// tokenPrefix separates the purpose of the MAC from the path it covers.
const tokenPrefix = "hook|"

// Token returns the token for path: the first TokenLength characters of base64url(HMAC-SHA256(key, "hook|"+path)).
// A token made for one path does not verify for another.
func Token(key []byte, path string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(tokenPrefix + path))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))[:TokenLength]
}

// VerifyToken reports whether token is the token of path. It compares in constant time.
func VerifyToken(key []byte, path, token string) bool {
	return subtle.ConstantTimeCompare([]byte(Token(key, path)), []byte(token)) == 1
}
