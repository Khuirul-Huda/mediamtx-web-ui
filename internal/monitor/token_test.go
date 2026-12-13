package monitor

import "testing"

// testKey is 32 bytes 0x00..0x1f, the key the known token vectors were computed with.
var testKey = []byte{
	0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f,
}

func TestTokenForPathMatchesKnownVector(t *testing.T) {
	got := Token(testKey, "cam")

	if want := "F9tVUV-Vtdd3q99124zCTk"; got != want {
		t.Errorf("Token(cam) = %q, want %q", got, want)
	}
}

func TestTokenForEmptyPathMatchesKnownVector(t *testing.T) {
	got := Token(testKey, "")

	if want := "otcbsTpZX45q7ftv_8ohp1"; got != want {
		t.Errorf("Token(\"\") = %q, want %q", got, want)
	}
}

func TestTokenIsTwentyTwoBase64URLCharacters(t *testing.T) {
	got := Token(testKey, "front/left")

	if len(got) != TokenLength {
		t.Fatalf("token length = %d, want %d", len(got), TokenLength)
	}
	for _, c := range got {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			t.Errorf("token %q has character %q outside base64url", got, c)
		}
	}
}

func TestVerifyTokenAcceptsTheTokenOfTheSamePath(t *testing.T) {
	token := Token(testKey, "cam")

	if !VerifyToken(testKey, "cam", token) {
		t.Error("VerifyToken rejected the token of the same path")
	}
}

func TestVerifyTokenRejectsTheTokenOfAnotherPath(t *testing.T) {
	token := Token(testKey, "cam")

	if VerifyToken(testKey, "other", token) {
		t.Error("VerifyToken accepted a token copied from another path")
	}
}

func TestVerifyTokenRejectsAWrongKeyAndAShortToken(t *testing.T) {
	token := Token(testKey, "cam")
	otherKey := append([]byte(nil), testKey...)
	otherKey[0] ^= 0xff

	if VerifyToken(otherKey, "cam", token) {
		t.Error("VerifyToken accepted a token made with another key")
	}
	if VerifyToken(testKey, "cam", token[:TokenLength-1]) {
		t.Error("VerifyToken accepted a truncated token")
	}
}
