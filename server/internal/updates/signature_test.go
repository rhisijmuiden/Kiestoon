package updates

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"
)

func TestVerifyRelease(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	data := []byte("abc  kiestoon_0.7.0_amd64.deb\n")
	sig := ed25519.Sign(priv, data)
	keys := []string{base64.StdEncoding.EncodeToString(other), base64.StdEncoding.EncodeToString(pub)}
	if err := VerifyRelease(data, sig, keys); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRelease(append(data, 'x'), sig, keys); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("changed file: %v", err)
	}
	if err := VerifyRelease(data, sig, keys[:1]); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("other key: %v", err)
	}
	if err := VerifyRelease(data, nil, keys); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("no signature: %v", err)
	}
	if err := VerifyRelease(data, sig, nil); !errors.Is(err, ErrSigningOff) {
		t.Fatalf("no keys: %v", err)
	}
}
