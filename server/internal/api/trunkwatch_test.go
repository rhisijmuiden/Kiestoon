package api

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/asterisk"
	"github.com/rhisijmuiden/kiestoon/server/internal/mail"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
	"github.com/rhisijmuiden/kiestoon/server/internal/trunkwatch"
)

func liveTrunk(reg, contact string) *asterisk.Live {
	l := &asterisk.Live{Connected: true, Complete: true}
	if reg != "" {
		l.Registrations = []asterisk.Registration{{Endpoint: "trunk-1", Status: reg}}
	}
	if contact != "" {
		l.Contacts = []asterisk.Contact{{Endpoint: "trunk-1", Status: contact}}
	}
	return l
}

func pjsipConf(t *testing.T, s *Server) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.Cfg.PBXDir(), "pjsip.conf"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func auditCount(t *testing.T, s *Server, action string) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func addWatchedTrunk(t *testing.T, c *client) map[string]any {
	t.Helper()
	return mustDo(t, c, "POST", "/api/pbx/trunks", map[string]any{"name": "Provider", "authMode": "register", "host": "sip.example.net", "port": 5060,
		"transport": "udp", "username": "31201234567", "secret": "trunkSecret", "enabled": true}, 200)
}

func TestTrunkWatchPauseAndRestart(t *testing.T) {
	c, s := adminClient(t)
	ctx := context.Background()
	trunk := addWatchedTrunk(t, c)
	const registration, contact = "type=registration", "contact=sip:sip.example.net"

	now := time.Now()
	run := func(l *asterisk.Live, d time.Duration) {
		for end := now.Add(d); now.Before(end); {
			now = now.Add(trunkWatchEvery)
			s.trunkWatchStep(ctx, l, now)
		}
	}
	status := func() string {
		out := mustDo(t, c, "GET", "/api/live", nil, 200)
		return out["trunks"].([]any)[0].(map[string]any)["status"].(string)
	}
	run(liveTrunk("Registered", "Reachable"), time.Minute)
	run(liveTrunk("Rejected", "Unreachable"), 6*time.Minute)
	if auditCount(t, s, "trunk.down") != 1 || auditCount(t, s, "trunk.paused") != 1 {
		t.Fatal("down and pause are not in the audit log")
	}
	if conf := pjsipConf(t, s); strings.Contains(conf, registration) || strings.Contains(conf, contact) || !strings.Contains(conf, "endpoint=trunk-1") {
		t.Fatalf("paused trunk in pjsip.conf:\n%s", conf)
	}
	if st := status(); st != "recovering" {
		t.Fatalf("status %q", st)
	}
	if m := s.metricsText(ctx); !strings.Contains(m, `kiestoon_trunk_up{trunk="Provider"} 0`) {
		t.Fatal("metrics show a paused trunk as up")
	}

	// A restarted portal pauses nothing, and knows Asterisk has to load the trunk again.
	s2 := New(s.Cfg, s.DB, s.Log)
	if !s2.Ast.Loaded("pjsip.conf") {
		t.Fatal("nothing to load yet")
	}
	s2.loadTrunkWatch(ctx)
	if s2.Ast.Loaded("pjsip.conf") || len(s2.pausedTrunks()) != 0 {
		t.Fatal("the restart does not repair the pause")
	}
	if err := s2.Ast.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	if conf := pjsipConf(t, s2); !strings.Contains(conf, registration) || !strings.Contains(conf, contact) {
		t.Fatal("trunk still paused after a restart")
	}

	// Without a restart the pause ends by itself, also while Asterisk is away.
	if err := s.Ast.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	s.expireTrunkPauses(ctx, now.Add(trunkwatch.HoldFor))
	if conf := pjsipConf(t, s); !strings.Contains(conf, registration) || len(s.pausedTrunks()) != 0 {
		t.Fatal("pause does not end")
	}

	// Saving the trunk ends a pause.
	run(liveTrunk("Rejected", "Unreachable"), 40*time.Minute)
	if len(s.pausedTrunks()) != 1 {
		t.Fatal("no second pause")
	}
	trunk["name"] = "Provider 2"
	mustDo(t, c, "PUT", "/api/pbx/trunks/1", trunk, 200)
	if conf := pjsipConf(t, s); !strings.Contains(conf, registration) || len(s.pausedTrunks()) != 0 {
		t.Fatal("saving the trunk does not end the pause")
	}
	run(liveTrunk("Registered", "Reachable"), time.Minute)
	if auditCount(t, s, "trunk.down") != 1 || auditCount(t, s, "trunk.recovered") != 1 {
		t.Fatal("recovery is not in the audit log")
	}
}

func TestTrunkWatchBusy(t *testing.T) {
	c, s := adminClient(t)
	addWatchedTrunk(t, c)
	all, err := s.PBX.Trunks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for state, want := range map[string]bool{"Up": true, "Ringing": true, "Ring": true, "Down": false, "Dialing": false} {
		l := liveTrunk("Rejected", "Unreachable")
		l.Calls = []asterisk.Call{{Legs: []asterisk.Channel{{Endpoint: "201", State: "Up"}, {Endpoint: "trunk-1", State: state}}}}
		got := watchedTrunks(all, l)
		if len(got) != 1 || got[0].Busy != want || got[0].Health != trunkwatch.Silent || !got[0].UDP {
			t.Errorf("%s: %+v", state, got)
		}
	}
}

func TestTrunkWatchSettings(t *testing.T) {
	c, s := adminClient(t)
	const path = "/api/pbx/trunks/watch"
	if got := mustDo(t, c, "GET", path, nil, 200); got["alert"] != true || got["recover"] != true || got["minutes"] != 5.0 || got["recipient"] != "" {
		t.Fatalf("defaults: %v", got)
	}
	for field, body := range map[string]map[string]any{
		"email":   {"alert": true, "email": "nobody", "minutes": 5, "recover": true},
		"minutes": {"alert": true, "email": "", "minutes": 0, "recover": true},
	} {
		if got := mustDo(t, c, "PUT", path, body, 400); got["field"] != field {
			t.Errorf("%s: %v", field, got)
		}
	}
	mustDo(t, c, "PUT", path, map[string]any{"alert": false, "email": "it@example.com", "minutes": 10, "recover": false}, 200)
	if set := trunkwatch.Load(context.Background(), s.DB); set != (trunkwatch.Settings{Email: "it@example.com", Minutes: 10}) {
		t.Fatalf("stored: %+v", set)
	}

	// Without an address of its own the alert goes to the notification address of the mail server.
	ctx := context.Background()
	if err := mail.Save(ctx, s.DB, mail.Settings{Enabled: true, Host: "mail.example.com", Port: 25, FromAddress: "pbx@example.com", NotifyAddress: "admin@example.com"}); err != nil {
		t.Fatal(err)
	}
	if to := s.trunkAlertAddress(ctx, trunkwatch.Settings{Email: "it@example.com"}); to != "it@example.com" {
		t.Errorf("own address: %q", to)
	}
	if to := s.trunkAlertAddress(ctx, trunkwatch.Settings{}); to != "admin@example.com" {
		t.Errorf("fallback: %q", to)
	}

	// Administrators only.
	c.do("POST", "/api/auth/logout", map[string]any{})
	if code, _ := c.do("GET", path, nil); code != 401 {
		t.Errorf("signed out: %d", code)
	}
}

func TestTrunkWatchMailText(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 15, 0, 0, time.UTC)
	set := trunkwatch.Defaults()
	tr := trunkwatch.Trunk{ID: 1, Name: "Provider", UDP: true, Health: trunkwatch.Silent}
	down := trunkwatch.Event{Kind: trunkwatch.EventDown, Trunks: []trunkwatch.Trunk{tr}, Since: at}
	up := trunkwatch.Event{Kind: trunkwatch.EventRecovered, Trunks: []trunkwatch.Trunk{tr}, Since: at, Until: at.Add(31*time.Hour + 5*time.Minute), Pauses: 1}
	amsterdam := time.FixedZone("CET", 3600)
	check := func(lang string, e trunkwatch.Event, wantSubject string, want ...string) {
		t.Helper()
		subject, body := trunkMail(lang, e, set, "https://pbx.example.com/trunks", amsterdam)
		if subject != wantSubject {
			t.Errorf("subject %q, want %q", subject, wantSubject)
		}
		for _, w := range append(want, "https://pbx.example.com/trunks") {
			if !strings.Contains(body, w) {
				t.Errorf("%s misses %q:\n%s", subject, w, body)
			}
		}
	}
	check("en", down, "Trunk down: Provider", "2026-12-01 10:15", "does not answer", "pauses the trunk")
	check("nl", down, "Trunk offline: Provider", "2026-12-01 10:15", "geen antwoord", "pauzeert de trunk")
	check("en", up, "Trunk works again: Provider", "31 hours and 5 minutes", "attempts: 1")
	check("nl", up, "Trunk werkt weer: Provider", "31 uur en 5 minuten", "1 keer automatisch")

	tr.Health = trunkwatch.Refused
	down.Trunks = []trunkwatch.Trunk{tr}
	check("en", down, "Trunk down: Provider", "does not accept the registration")
	check("nl", down, "Trunk offline: Provider", "accepteert de aanmelding niet")
	if _, body := trunkMail("en", down, set, "", amsterdam); strings.Contains(body, "pauses") || strings.Contains(body, "Open:") {
		t.Errorf("refused mail:\n%s", body)
	}
	for d, want := range map[time.Duration]string{20 * time.Second: "1 minute", time.Hour: "1 hour", 61 * time.Minute: "1 hour and 1 minute", 2 * time.Hour: "2 hours"} {
		if got := durationText("en", d); got != want {
			t.Errorf("%s: %q, want %q", d, got, want)
		}
	}
}

// The mail about a trunk waits in the queue when the internet is down as well.
func TestTrunkWatchMailIsQueued(t *testing.T) {
	c, s := adminClient(t)
	ctx := context.Background()
	addWatchedTrunk(t, c)
	if err := mail.Save(ctx, s.DB, mail.Settings{Enabled: true, Host: "127.0.0.1", Port: 1, Security: "none", Auth: "none",
		FromAddress: "pbx@example.com", NotifyAddress: "admin@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetJSON(ctx, s.DB, trunkwatch.SettingsKey, trunkwatch.Settings{Alert: true, Minutes: 1}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for range 10 {
		now = now.Add(trunkWatchEvery)
		s.trunkWatchStep(ctx, liveTrunk("Rejected", "Reachable"), now)
	}
	for deadline := time.Now().Add(10 * time.Second); s.Mail.Pending() == 0 && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	s.trunks.mails.Lock()
	defer s.trunks.mails.Unlock()
	if n := s.Mail.Pending(); n != 1 {
		t.Fatalf("%d mails in the queue, want 1", n)
	}
}

// When the portal stops during a pause, Asterisk gets the trunk back before the portal is gone.
func TestTrunkPauseEndsAtShutdown(t *testing.T) {
	c, s := adminClient(t)
	addWatchedTrunk(t, c)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var reloads atomic.Int32
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		fmt.Fprint(conn, "Asterisk Call Manager/11.0.0\r\n")
		id := ""
		for sc := bufio.NewScanner(conn); sc.Scan(); {
			switch k, v, _ := strings.Cut(sc.Text(), ": "); k {
			case "Command":
				if v == "module reload res_pjsip.so" {
					reloads.Add(1)
				}
			case "ActionID":
				id = v
			case "":
				fmt.Fprintf(conn, "Response: Success\r\nActionID: %s\r\n\r\n", id)
			}
		}
	}()
	amiCtx, stopAMI := context.WithCancel(context.Background())
	defer stopAMI()
	s.AMI.Addr = l.Addr().String()
	go s.AMI.Run(amiCtx)
	for deadline := time.Now().Add(5 * time.Second); !s.AMI.Connected(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("not connected")
		}
	}

	ctx, stop := context.WithCancel(context.Background())
	now := time.Now()
	for range 12 {
		now = now.Add(trunkWatchEvery)
		s.trunkWatchStep(ctx, liveTrunk("Rejected", "Unreachable"), now)
	}
	if len(s.pausedTrunks()) != 1 || strings.Contains(pjsipConf(t, s), "type=registration") {
		t.Fatal("not paused")
	}
	before := reloads.Load()
	stop()
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.EndTrunkPauses(end)
	if !strings.Contains(pjsipConf(t, s), "type=registration") || reloads.Load() != before+1 {
		t.Fatalf("trunk still paused, %d reloads", reloads.Load()-before)
	}
	st := trunkwatch.State{}
	if err := store.GetJSON(end, s.DB, trunkwatch.StateKey, &st); err != nil || len(st.Held) != 0 || len(st.Down) != 1 {
		t.Fatalf("stored state: %v %+v", err, st)
	}
	// A look at the trunks that was still going on does not start a pause again.
	s.trunkWatchStep(end, liveTrunk("Rejected", "Unreachable"), now.Add(2*time.Hour))
	if len(s.pausedTrunks()) != 0 {
		t.Fatal("paused again while stopping")
	}
}
