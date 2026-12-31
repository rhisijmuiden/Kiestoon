package asterisk

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// A paused trunk sends nothing, but the dialplan and incoming calls keep working.
func TestGeneratePausedTrunk(t *testing.T) {
	normal := Generate(sample(), Options{})
	files := Generate(sample(), Options{PausedTrunks: map[int64]bool{1: true}})
	pj := files["pjsip.conf"]
	for _, bad := range []string{"type=registration", "contact=sip:sip.example.net", "client_uri"} {
		if !strings.Contains(normal["pjsip.conf"], bad) {
			t.Errorf("normal pjsip.conf misses %q", bad)
		}
		if strings.Contains(pj, bad) {
			t.Errorf("paused trunk still has %q", bad)
		}
	}
	for _, want := range []string{"[trunk-1-auth]\ntype=auth", "[trunk-1]\ntype=aor\n\n", "[trunk-1]\ntype=endpoint", "aors=trunk-1",
		"[trunk-1]\ntype=identify\nendpoint=trunk-1\nmatch=sip.example.net", "contact=sip:192.0.2.20:5060\nqualify_frequency=60"} {
		if !strings.Contains(pj, want) {
			t.Errorf("pjsip.conf misses %q", want)
		}
	}
	dp := files["extensions.conf"]
	// Normal calls fail at once and go to the next trunk; 112 is tried anyway.
	for _, want := range []string{"Dial(PJSIP/${KT_NUM}@trunk-1,,T", "Dial(PJSIP/trunk-1/sip:112@sip.example.net:5060,,T)", "Dial(PJSIP/112@trunk-2,,T)"} {
		if !strings.Contains(dp, want) {
			t.Errorf("extensions.conf misses %q", want)
		}
	}
}

// 112 tries a healthy trunk before a paused one, whose provider may let the call hang.
func TestEmergencyOrderPausedTrunk(t *testing.T) {
	const direct, normal1, normal2 = "Dial(PJSIP/trunk-1/sip:112@sip.example.net:5060,,T)", "Dial(PJSIP/112@trunk-1,,T)", "Dial(PJSIP/112@trunk-2,,T)"
	emergency := func(s *pbx.Snapshot, paused map[int64]bool) string {
		_, dp, _ := strings.Cut(Generate(s, Options{PausedTrunks: paused})["extensions.conf"], "exten => 112,1,")
		dp, _, _ = strings.Cut(dp, "(done)")
		return dp
	}
	inOrder := func(dp, a, b string) bool {
		i, j := strings.Index(dp, a), strings.Index(dp, b)
		return i >= 0 && j > i
	}
	chosen := sample()
	chosen.Settings.EmergencyTrunkIDs = []int64{1, 2}
	for name, s := range map[string]*pbx.Snapshot{"default order": sample(), "chosen order": chosen} {
		if dp := emergency(s, map[int64]bool{1: true}); !inOrder(dp, normal2, direct) || strings.Contains(dp, normal1) {
			t.Errorf("%s, trunk 1 paused:\n%s", name, dp)
		}
		if dp := emergency(s, nil); !inOrder(dp, normal1, normal2) {
			t.Errorf("%s, nothing paused:\n%s", name, dp)
		}
	}
	single := sample()
	single.Trunks = single.Trunks[:1]
	if dp := emergency(single, map[int64]bool{1: true}); strings.Count(dp, "Dial(") != 1 || !strings.Contains(dp, direct) {
		t.Errorf("only a paused trunk:\n%s", dp)
	}
}

// fakeAsterisk accepts a manager login and records the CLI commands.
type fakeAsterisk struct {
	mu   sync.Mutex
	cmds []string
}

func (f *fakeAsterisk) serve(l net.Listener) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			fmt.Fprint(c, "Asterisk Call Manager/11.0.0\r\n")
			rd := bufio.NewReader(c)
			id := ""
			for {
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				k, v, _ := strings.Cut(strings.TrimSpace(line), ": ")
				switch k {
				case "Command":
					f.mu.Lock()
					f.cmds = append(f.cmds, v)
					f.mu.Unlock()
				case "ActionID":
					id = v
				case "":
					fmt.Fprintf(c, "Response: Success\r\nActionID: %s\r\n\r\n", id)
				}
			}
		}()
	}
}

func (f *fakeAsterisk) count(cmd string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.cmds {
		if c == cmd {
			n++
		}
	}
	return n
}

// Files written while Asterisk was away are loaded as soon as it can be reached, and only once.
func TestApplyLoadsAfterReconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "k.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	fake := &fakeAsterisk{}
	go fake.serve(l)
	ami := &AMI{Addr: l.Addr().String(), User: "kiestoon", Secret: "x"}
	paused := map[int64]bool{}
	m := &Manager{Dir: t.TempDir(), Repo: &pbx.Repo{DB: db}, AMI: ami, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options: func(context.Context) Options { return Options{PausedTrunks: paused} }}
	if err := m.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	if m.Loaded("pjsip.conf") || !m.retryLoad(true) {
		t.Fatal("not marked as waiting for Asterisk")
	}
	go ami.Run(ctx)
	for deadline := time.Now().Add(5 * time.Second); !ami.Connected(); {
		if time.Now().After(deadline) {
			t.Fatal("not connected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	const reload = "module reload res_pjsip.so"
	for range 2 {
		if err := m.Apply(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if !m.Loaded("pjsip.conf") || m.retryLoad(true) || fake.count(reload) != 1 {
		t.Fatalf("loaded %v, %d reloads", m.Loaded("pjsip.conf"), fake.count(reload))
	}
	// Asked for explicitly: loaded again although the file is the same.
	m.NeedsLoad("pjsip.conf")
	if err := m.Apply(ctx); err != nil || fake.count(reload) != 2 {
		t.Fatalf("%v, %d reloads", err, fake.count(reload))
	}

	// The dialplan never refers to a contact that is not there: dialplan first when a pause starts,
	// trunks first when it ends, also after a restart.
	if err := (m.Repo).SaveTrunk(ctx, &pbx.Trunk{Name: "A", AuthMode: "ip", Host: "192.0.2.9", Port: 5060, Transport: "udp", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	const dialplan = "dialplan reload"
	last := func() [2]string {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return [2]string(fake.cmds[len(fake.cmds)-2:])
	}
	paused = map[int64]bool{1: true}
	if err := m.Apply(ctx); err != nil || last() != [2]string{dialplan, reload} {
		t.Fatalf("pause starts: %v %v", err, last())
	}
	paused = map[int64]bool{}
	if err := m.Apply(ctx); err != nil || last() != [2]string{reload, dialplan} {
		t.Fatalf("pause ends: %v %v", err, last())
	}
	m.paused = nil
	m.NeedsLoad("pjsip.conf", "extensions.conf")
	if err := m.Apply(ctx); err != nil || last() != [2]string{reload, dialplan} {
		t.Fatalf("after a restart: %v %v", err, last())
	}
}
