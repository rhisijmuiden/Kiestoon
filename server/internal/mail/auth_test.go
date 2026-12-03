package mail

import (
	"context"
	"errors"
	"testing"
)

func TestNoPasswordOverPlaintext(t *testing.T) {
	s := Settings{Enabled: true, Host: "192.0.2.10", Port: 25, Security: "none", Auth: "password", Username: "u", Password: "p"}
	if err := Send(context.Background(), s, "a@example.com", []string{"b@example.com"}, []byte("x")); !errors.Is(err, ErrAuthNeedsTLS) {
		t.Fatalf("plaintext auth not refused: %v", err)
	}
	v := Settings{Enabled: true, Host: "relay.example.com", Port: 25, Security: "none", Auth: "password", Username: "u", Password: "p", FromAddress: "pbx@example.com"}
	if err := v.Validate(); err == nil || err.Error() != "auth_needs_tls" {
		t.Fatalf("validate: %v", err)
	}
	v.Host = "127.0.0.1"
	if err := v.Validate(); err != nil {
		t.Fatalf("local relay: %v", err)
	}
	for h, want := range map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "10.0.0.1": false, "mail.example.com": false} {
		if loopbackHost(h) != want {
			t.Fatalf("loopbackHost(%q) != %v", h, want)
		}
	}
}
