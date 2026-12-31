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
	m := &Manager{Dir: t.TempDir(), Repo: &pbx.Repo{DB: db}, AMI: ami, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Options: func(context.Context) Options { return Options{} }}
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
}
