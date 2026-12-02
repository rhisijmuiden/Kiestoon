package api

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/phoneweb"
)

func TestPhoneWebSession(t *testing.T) {
	c, s := adminClient(t)
	ctx := context.Background()
	p := mustDo(t, c, "POST", "/api/phones", map[string]any{"mac": "001565cc0001", "vendor": "yealink", "model": "T54W", "label": "Front desk"}, 200)
	id := jsonID(p["id"])

	// Switched off in the configuration.
	mustDo(t, c, "POST", "/api/phones/"+id+"/web-session", map[string]any{}, 409)

	s.PhoneWeb = phoneweb.New(nil)
	s.Cfg.PhoneWebListen = ":8444"
	// Kiestoon has not seen the phone yet, so it does not know its address.
	if _, out := c.do("POST", "/api/phones/"+id+"/web-session", map[string]any{}); out["error"] != "phone_never_seen" {
		t.Fatalf("never seen: %v", out)
	}
	pid, _ := strconv.ParseInt(id, 10, 64)
	s.PBX.TouchPhone(ctx, pid, "10.0.0.5", "Yealink SIP-T54W")
	answers := map[string]bool{}
	s.PhoneWeb.Dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if answers[addr] {
			a, b := net.Pipe()
			b.Close()
			return a, nil
		}
		return nil, &net.OpError{Op: "dial"}
	}
	if _, out := c.do("POST", "/api/phones/"+id+"/web-session", map[string]any{}); out["error"] != "phone_unreachable" {
		t.Fatalf("unreachable: %v", out)
	}
	answers["10.0.0.5:443"] = true
	out := mustDo(t, c, "POST", "/api/phones/"+id+"/web-session", map[string]any{}, 200)
	path, _ := out["path"].(string)
	if out["port"] != float64(8444) || !strings.HasPrefix(path, "/__kiestoon/start?t=") || out["applied"] != false {
		t.Fatalf("link: %v", out)
	}
	var n int
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE action = 'phone.web_opened'`).Scan(&n)
	if n != 1 {
		t.Fatalf("audit entries: %d", n)
	}
}
