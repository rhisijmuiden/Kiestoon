package api

import (
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/rhisijmuiden/kiestoon/server/internal/mail"
	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
	"github.com/rhisijmuiden/kiestoon/server/internal/secrets"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

func TestStoredSecretsSealed(t *testing.T) {
	_, s := newTestServer(t)
	ctx := t.Context()
	raw := func(q string, args ...any) string {
		var v string
		if err := s.DB.QueryRowContext(ctx, q, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Stored by an older version: plain text.
	tr := &pbx.Trunk{Name: "Cheap", AuthMode: "register", Host: "sip.cheap.example", Port: 5060, Transport: "udp", Username: "0501234",
		Secret: "secret-long-enough-1", DIDSource: "to", Codecs: "alaw", Enabled: true}
	if err := s.PBX.SaveTrunk(ctx, tr); err != nil {
		t.Fatal(err)
	}
	if err := store.SetJSON(ctx, s.DB, mail.SettingsKey, mail.Settings{Host: "smtp.example.com", Password: "mail-pass-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := provision.Load(ctx, s.DB); err != nil {
		t.Fatal(err)
	}
	if v := raw(`SELECT secret FROM trunks WHERE id = ?`, tr.ID); v != "secret-long-enough-1" {
		t.Fatalf("without a box the value stays plain: %q", v)
	}

	secrets.SetDefault(&secrets.Box{Path: SecretsKeyPath(s.Cfg.DataDir)})
	t.Cleanup(func() { secrets.SetDefault(nil) })
	if err := s.SealStoredSecrets(ctx); err != nil {
		t.Fatal(err)
	}
	if v := raw(`SELECT secret FROM trunks WHERE id = ?`, tr.ID); !secrets.IsSealed(v) {
		t.Fatalf("trunk secret not sealed: %q", v)
	}
	if got, _ := s.PBX.Trunk(ctx, tr.ID); got.Secret != "secret-long-enough-1" {
		t.Fatalf("trunk secret: %q", got.Secret)
	}
	if v := raw(`SELECT value FROM settings WHERE key = ?`, mail.SettingsKey); strings.Contains(v, "mail-pass-1") {
		t.Fatalf("mail password plain: %s", v)
	}
	if m, _ := mail.Load(ctx, s.DB); m.Password != "mail-pass-1" {
		t.Fatalf("mail password: %q", m.Password)
	}
	p, _ := provision.Load(ctx, s.DB)
	if v := raw(`SELECT value FROM settings WHERE key = ?`, provision.SettingsKey); strings.Contains(v, p.Password) || strings.Contains(v, p.AdminPassword) {
		t.Fatalf("provisioning passwords plain: %s", v)
	}

	// New values are sealed when they are written, and a second pass changes nothing.
	before := raw(`SELECT secret FROM trunks WHERE id = ?`, tr.ID)
	if err := s.SealStoredSecrets(ctx); err != nil || raw(`SELECT secret FROM trunks WHERE id = ?`, tr.ID) != before {
		t.Fatalf("second pass: %v", err)
	}
	u, err := s.Auth.CreateUser(ctx, "anna", "Anna", "correct horse battery", "admin", "en")
	if err != nil {
		t.Fatal(err)
	}
	secret, _, err := s.Auth.BeginTOTPEnrollment(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if v := raw(`SELECT totp_secret FROM users WHERE id = ?`, u.ID); !secrets.IsSealed(v) {
		t.Fatalf("totp secret plain: %q", v)
	}
	code, _ := totp.GenerateCode(secret, time.Now())
	if _, err := s.Auth.ConfirmTOTPEnrollment(ctx, u, code); err != nil {
		t.Fatalf("totp with sealed secret: %v", err)
	}
	// A sealed value cannot be moved to another account.
	other, _ := s.Auth.CreateUser(ctx, "bram", "Bram", "correct horse battery", "admin", "en")
	if _, err := s.DB.ExecContext(ctx, `UPDATE users SET totp_secret = (SELECT totp_secret FROM users WHERE id = ?) WHERE id = ?`, u.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Auth.ConfirmTOTPEnrollment(ctx, other, code); err == nil {
		t.Fatal("moved TOTP secret accepted")
	}
}
