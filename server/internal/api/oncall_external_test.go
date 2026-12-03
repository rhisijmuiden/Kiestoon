package api

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnCallExternalAndForwarding(t *testing.T) {
	c, s := adminClient(t)
	ext := mustDo(t, c, "POST", "/api/pbx/extensions", map[string]any{"number": "201", "name": "Receptie", "enabled": true}, 200)
	extID := int64(ext["id"].(float64))
	u := mustDo(t, c, "POST", "/api/users", map[string]any{"username": "rec", "displayName": "Receptie", "role": "user", "extensionId": extID,
		"enabled": true, "password": "reception has a long password"}, 200)
	uid := int64(u["id"].(float64))
	jar, _ := cookiejar.New(nil)
	rc := &client{t: t, url: c.url, hc: &http.Client{Jar: jar}}
	mustDo(t, rc, "POST", "/api/auth/login", map[string]string{"username": "rec", "password": "reception has a long password"}, 200)

	// An external number with two numbers, rung one after another.
	mustDo(t, c, "POST", "/api/oncall/contacts", map[string]any{"name": "Jansen", "numbers": []map[string]string{{"number": "nope"}}}, 400)
	ct := mustDo(t, c, "POST", "/api/oncall/contacts", map[string]any{"name": "Jansen", "ringMode": "sequential",
		"numbers": []map[string]string{{"label": "Mobiel", "number": "06 1234 5678"}, {"label": "Kantoor", "number": "0205551234"}}}, 200)
	cid := int64(ct["id"].(float64))
	eng := mustDoList(t, c, "/api/oncall/engineers")
	found := false
	for _, e := range eng {
		if int64(e["id"].(float64)) == -cid && e["external"] == true {
			found = true
		}
	}
	if !found {
		t.Fatalf("external number not among engineers: %v", eng)
	}

	// A team that is not time-bound, rung only when forwarded to.
	team := mustDo(t, c, "POST", "/api/oncall/teams", map[string]any{"number": "650", "name": "Storingsdienst ICT", "enabled": true, "mode": "free",
		"members": []int64{-cid}, "backup": "none", "steps": []map[string]any{{"kind": "primary", "seconds": 40}}, "final": map[string]any{"type": "hangup"}}, 200)
	tid := int64(team["id"].(float64))
	mustDo(t, c, "DELETE", fmt.Sprintf("/api/oncall/contacts/%d", cid), map[string]any{}, 400)

	dp := func() string {
		if err := s.Ast.Apply(t.Context()); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(s.Cfg.PBXDir(), "extensions.conf"))
		return string(b)
	}
	d := dp()
	for _, want := range []string{"Dial(Local/0612345678@kiestoon-followme/n,20,", "Dial(Local/0205551234@kiestoon-followme/n,20,",
		`GotoIf($["${KT_TO}" = "650"]?fwdno,1)`, "[kiestoon-octest]"} {
		if !strings.Contains(d, want) {
			t.Errorf("dialplan misses %q", want)
		}
	}

	// Only admins may forward here by default: the portal refuses, the admin page allows.
	code := fmt.Sprintf("**08%d", tid)
	me := mustDo(t, rc, "GET", "/api/portal/me", nil, 200)
	if l, _ := me["onCallTargets"].([]any); len(l) != 0 {
		t.Fatalf("targets: %v", me["onCallTargets"])
	}
	features := me["features"].(map[string]any)
	features["forwardAlways"] = code
	mustDo(t, rc, "PUT", "/api/portal/features", features, 400)

	// Allow this user: the portal offers the team and forwarding works; *74 is no longer refused.
	team["forwardWho"], team["forwardUsers"] = "users", []int64{uid}
	mustDo(t, c, "PUT", fmt.Sprintf("/api/oncall/teams/%d", tid), team, 200)
	me = mustDo(t, rc, "GET", "/api/portal/me", nil, 200)
	if l, _ := me["onCallTargets"].([]any); len(l) != 1 {
		t.Fatalf("targets: %v", me["onCallTargets"])
	}
	mustDo(t, rc, "PUT", "/api/portal/features", features, 200)
	if strings.Contains(dp(), `GotoIf($["${KT_TO}" = "650"]?fwdno,1)`) {
		t.Error("allowed user still refused")
	}
	fw := mustDoList(t, c, fmt.Sprintf("/api/oncall/teams/%d/forwards", tid))
	if len(fw) != 1 || fw[0]["number"] != "201" {
		t.Fatalf("forwards: %v", fw)
	}

	// Switching forwarding off stops the forward and refuses new ones.
	mustDo(t, c, "PUT", fmt.Sprintf("/api/oncall/teams/%d/forwarding", tid), map[string]bool{"allowed": false}, 200)
	if fw := mustDoList(t, c, fmt.Sprintf("/api/oncall/teams/%d/forwards", tid)); len(fw) != 0 {
		t.Fatalf("forwards after off: %v", fw)
	}
	mustDo(t, rc, "PUT", "/api/portal/features", features, 400)
	e := mustDo(t, c, "GET", fmt.Sprintf("/api/pbx/extensions/%d", extID), nil, 200)
	e["features"].(map[string]any)["forwardAlways"] = "650"
	mustDo(t, c, "PUT", fmt.Sprintf("/api/pbx/extensions/%d", extID), e, 400)
}
