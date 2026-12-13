package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// redactedPassword replaces every secret value that a config answer carries.
const redactedPassword = "********"

// secretKeySuffixes are the lowercase key endings that mark a secret value.
var secretKeySuffixes = []string{"pass", "passphrase", "password", "secret", "token"}

// redactSecrets decodes a MediaMTX JSON value and masks every secret string inside it.
func redactSecrets(raw json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("decoding config: %w", err)
	}
	return maskSecrets(value), nil
}

// maskSecrets walks objects and arrays, masking non-empty string values of secret keys.
func maskSecrets(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if masked, ok := maskSecretValue(key, child); ok {
				typed[key] = masked
				continue
			}
			typed[key] = maskSecrets(child)
		}
		return typed
	case []any:
		for i, child := range typed {
			typed[i] = maskSecrets(child)
		}
		return typed
	case string:
		return maskURLPassword(typed)
	default:
		return value
	}
}

// maskSecretValue returns the masked value and true when key is secret and value is a non-empty string.
func maskSecretValue(key string, value any) (any, bool) {
	text, isString := value.(string)
	if !isString || text == "" || !isSecretKey(key) {
		return nil, false
	}
	return redactedPassword, true
}

// isSecretKey reports whether a config key holds a password, passphrase, secret or token, in any letter case.
func isSecretKey(key string) bool {
	lower := strings.ToLower(key)
	for _, suffix := range secretKeySuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

// maskURLPassword returns value with the password of an absolute URL replaced; other strings are returned as they are.
func maskURLPassword(value string) string {
	u, err := url.Parse(value)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User == nil {
		return value
	}
	if _, hasPassword := u.User.Password(); !hasPassword {
		return value
	}
	u.User = url.User(u.User.Username())
	rendered := u.String()
	at := strings.Index(rendered, "@")
	return rendered[:at] + ":" + redactedPassword + rendered[at:]
}
