package secretbox_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/secretbox"
)

const (
	testKeyLen    = 32
	testAAD       = "mtx-ui|channels|source|7"
	testPlaintext = "rtsp://cam:hunter2@192.0.2.5/live"
)

// testKey returns a 32-byte master key filled with fill.
func testKey(fill byte) []byte {
	key := make([]byte, testKeyLen)
	for i := range key {
		key[i] = fill
	}
	return key
}

// newTestBox returns a box for the key filled with fill, failing the test on error.
func newTestBox(t *testing.T, fill byte) *secretbox.Box {
	t.Helper()
	box, err := secretbox.New(testKey(fill))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return box
}

// seal seals plaintext with box, failing the test on error.
func seal(t *testing.T, box *secretbox.Box, plaintext []byte, aad string) string {
	t.Helper()
	sealed, err := box.Seal(plaintext, aad)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	return sealed
}

func TestNewRejectsKeyThatIsNot32Bytes(t *testing.T) {
	for _, size := range []int{0, 16, 31, 33, 64} {
		_, err := secretbox.New(make([]byte, size))

		if err == nil {
			t.Errorf("New with %d-byte key returned nil error", size)
		}
	}
}

func TestSealThenOpenReturnsOriginalPlaintext(t *testing.T) {
	box := newTestBox(t, 1)
	sealed := seal(t, box, []byte(testPlaintext), testAAD)

	got, err := box.Open(sealed, testAAD)

	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if string(got) != testPlaintext {
		t.Fatalf("Open = %q, want %q", got, testPlaintext)
	}
}

func TestSealedValueHasVersionPrefixAndNoPlaintext(t *testing.T) {
	box := newTestBox(t, 1)

	sealed := seal(t, box, []byte(testPlaintext), testAAD)

	if !strings.HasPrefix(sealed, "enc:v1:") {
		t.Fatalf("sealed = %q, want prefix enc:v1:", sealed)
	}
	if strings.Contains(sealed, "hunter2") {
		t.Fatalf("sealed value contains the plaintext: %q", sealed)
	}
}

func TestSealedBodyIsUnpaddedBase64URLOfNonceAndCiphertext(t *testing.T) {
	const nonceLen = 12
	const tagLen = 16
	box := newTestBox(t, 1)
	plaintext := []byte("abc")

	sealed := seal(t, box, plaintext, testAAD)
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(sealed, "enc:v1:"))

	if err != nil {
		t.Fatalf("body is not unpadded base64url: %v", err)
	}
	if want := nonceLen + len(plaintext) + tagLen; len(raw) != want {
		t.Fatalf("decoded length = %d, want %d (nonce + ciphertext + tag)", len(raw), want)
	}
}

func TestOpenWithWrongKeyFailsWithErrDecrypt(t *testing.T) {
	sealed := seal(t, newTestBox(t, 1), []byte(testPlaintext), testAAD)

	got, err := newTestBox(t, 2).Open(sealed, testAAD)

	if !errors.Is(err, secretbox.ErrDecrypt) {
		t.Fatalf("Open error = %v, want ErrDecrypt", err)
	}
	if got != nil {
		t.Fatalf("Open returned partial plaintext %q", got)
	}
}

func TestOpenWithWrongAADFailsWithErrDecrypt(t *testing.T) {
	box := newTestBox(t, 1)
	sealed := seal(t, box, []byte(testPlaintext), testAAD)

	_, err := box.Open(sealed, "mtx-ui|channels|source|8")

	if !errors.Is(err, secretbox.ErrDecrypt) {
		t.Fatalf("Open error = %v, want ErrDecrypt", err)
	}
}

func TestOpenAfterFlippingOneBitFailsWithErrDecrypt(t *testing.T) {
	box := newTestBox(t, 1)
	sealed := seal(t, box, []byte(testPlaintext), testAAD)
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(sealed, "enc:v1:"))
	if err != nil {
		t.Fatalf("decoding sealed body: %v", err)
	}
	raw[len(raw)/2] ^= 0x01
	tampered := "enc:v1:" + base64.RawURLEncoding.EncodeToString(raw)

	got, err := box.Open(tampered, testAAD)

	if !errors.Is(err, secretbox.ErrDecrypt) {
		t.Fatalf("Open error = %v, want ErrDecrypt", err)
	}
	if got != nil {
		t.Fatalf("Open returned partial plaintext %q", got)
	}
}

func TestOpenValueWithoutPrefixFailsWithErrNotSealed(t *testing.T) {
	_, err := newTestBox(t, 1).Open(testPlaintext, testAAD)

	if !errors.Is(err, secretbox.ErrNotSealed) {
		t.Fatalf("Open error = %v, want ErrNotSealed", err)
	}
}

func TestOpenTruncatedBodyFailsWithErrDecrypt(t *testing.T) {
	_, err := newTestBox(t, 1).Open("enc:v1:AAAA", testAAD)

	if !errors.Is(err, secretbox.ErrDecrypt) {
		t.Fatalf("Open error = %v, want ErrDecrypt", err)
	}
}

func TestSealingSamePlaintextTwiceGivesDifferentValues(t *testing.T) {
	box := newTestBox(t, 1)

	first := seal(t, box, []byte(testPlaintext), testAAD)
	second := seal(t, box, []byte(testPlaintext), testAAD)

	if first == second {
		t.Fatal("two seals of the same plaintext are equal; nonce is not random")
	}
}

func TestEmptyPlaintextRoundTrips(t *testing.T) {
	box := newTestBox(t, 1)
	sealed := seal(t, box, nil, testAAD)

	got, err := box.Open(sealed, testAAD)

	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Open = %q, want empty", got)
	}
}

func TestIsSealedReportsOnlyValuesWithPrefix(t *testing.T) {
	box := newTestBox(t, 1)

	if !secretbox.IsSealed(seal(t, box, []byte("x"), testAAD)) {
		t.Error("IsSealed of a sealed value = false")
	}
	if secretbox.IsSealed("rtsp://cam/live") {
		t.Error("IsSealed of a plain URL = true")
	}
}

func TestAADJoinsFieldsWithPipes(t *testing.T) {
	got := secretbox.AAD("channels", "source", "7")

	if want := "mtx-ui|channels|source|7"; got != want {
		t.Fatalf("AAD = %q, want %q", got, want)
	}
}

func TestOpenWithEmptyAADFailsWithErrDecrypt(t *testing.T) {
	box := newTestBox(t, 1)
	sealed := seal(t, box, []byte(testPlaintext), testAAD)

	got, err := box.Open(sealed, "")

	if !errors.Is(err, secretbox.ErrDecrypt) || got != nil {
		t.Fatalf("Open with empty AAD = (%q, %v), want ErrDecrypt and no plaintext", got, err)
	}
}
