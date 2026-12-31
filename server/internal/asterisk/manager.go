package asterisk

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
)

// Manager regenerates the Asterisk configuration after every change and reloads Asterisk.
type Manager struct {
	Dir     string
	Repo    *pbx.Repo
	AMI     *AMI
	Log     *slog.Logger
	Options func(ctx context.Context) Options
	// Applied runs after every successful reload (for example to set custom device states).
	Applied func(ctx context.Context)

	// applyMu keeps an older configuration from being written over a newer one.
	applyMu sync.Mutex

	mu            sync.Mutex
	kick          chan struct{}
	lastApply     time.Time
	lastErr       string
	restartNeeded bool
	restartSince  time.Time
	// unloaded are the files Asterisk has not loaded yet, because it could not be reached.
	unloaded map[string]bool
	lastLoad time.Time
	// paused are the paused trunks in the configuration Asterisk runs with, nil when not known (yet).
	paused map[int64]bool
}

// Status is shown in the UI.
type Status struct {
	Connected     bool      `json:"connected"`
	Version       string    `json:"version"`
	LastApply     time.Time `json:"lastApply"`
	LastError     string    `json:"lastError"`
	RestartNeeded bool      `json:"restartNeeded"`
}

// Status returns the current state of the Asterisk connection and configuration.
func (m *Manager) Status(ctx context.Context) Status {
	m.mu.Lock()
	st := Status{LastApply: m.lastApply, LastError: m.lastErr, RestartNeeded: m.restartNeeded}
	m.mu.Unlock()
	st.Connected = m.AMI.Connected()
	if st.Connected {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if r, err := m.AMI.Action(cctx, Message{{"Action", "CoreSettings"}}); err == nil {
			st.Version = r.Get("AsteriskVersion")
		}
	}
	return st
}

// Changed asks for a regeneration soon. Many quick changes cause one reload.
func (m *Manager) Changed() {
	m.mu.Lock()
	if m.kick == nil {
		m.kick = make(chan struct{}, 1)
	}
	k := m.kick
	m.mu.Unlock()
	select {
	case k <- struct{}{}:
	default:
	}
}

// Run applies the configuration at start and after every change until ctx ends.
func (m *Manager) Run(ctx context.Context) {
	m.mu.Lock()
	if m.kick == nil {
		m.kick = make(chan struct{}, 1)
	}
	k := m.kick
	m.mu.Unlock()
	if err := m.Apply(ctx); err != nil {
		m.Log.Warn("asterisk configuration", "err", err)
	}
	wasConnected := false
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-k:
			// Debounce: wait for a burst of changes to settle.
			select {
			case <-time.After(400 * time.Millisecond):
			case <-ctx.Done():
				return
			}
			if err := m.Apply(ctx); err != nil {
				m.Log.Warn("asterisk configuration", "err", err)
			} else if m.Applied != nil {
				m.Applied(ctx)
			}
		case <-tick.C:
			// After Asterisk (re)starts it reads the files itself; clear "restart needed" then.
			c := m.AMI.Connected()
			if c && !wasConnected {
				m.checkRestarted(ctx)
			}
			if c && m.retryLoad(!wasConnected) {
				if err := m.Apply(ctx); err != nil {
					m.Log.Warn("asterisk configuration", "err", err)
				}
			}
			wasConnected = c
		}
	}
}

// NeedsLoad notes that Asterisk may run with an older version of these files than the ones on disk,
// so the next Apply reloads them even when they do not change.
func (m *Manager) NeedsLoad(files ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.unloaded == nil {
		m.unloaded = map[string]bool{}
	}
	for _, f := range files {
		m.unloaded[f] = true
	}
}

// Loaded reports whether Asterisk has loaded the last version of a file.
func (m *Manager) Loaded(file string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return !m.unloaded[file]
}

// retryLoad reports whether files wait to be loaded and it is time to try (again).
func (m *Manager) retryLoad(justConnected bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.unloaded) > 0 && (justConnected || time.Since(m.lastLoad) >= 30*time.Second)
}

func (m *Manager) checkRestarted(ctx context.Context) {
	m.mu.Lock()
	need, since := m.restartNeeded, m.restartSince
	m.mu.Unlock()
	if !need {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	r, err := m.AMI.Action(cctx, Message{{"Action", "CoreStatus"}})
	if err != nil {
		return
	}
	started, err := time.ParseInLocation("2006-01-02 15:04:05", r.Get("CoreStartupDate")+" "+r.Get("CoreStartupTime"), time.Local)
	if err == nil && started.After(since.Add(-2*time.Second)) {
		m.mu.Lock()
		m.restartNeeded = false
		m.mu.Unlock()
	}
}

var reTransport = regexp.MustCompile(`(?ms)^\[transport-[a-z]+\].*?\n\n`)

// Apply generates the files, writes the ones that changed and reloads the matching modules.
func (m *Manager) Apply(ctx context.Context) error {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	snap, err := m.Repo.Snapshot(ctx)
	if err != nil {
		return m.fail(err)
	}
	opts := m.Options(ctx)
	files := Generate(snap, opts)
	if err := os.MkdirAll(m.Dir, 0o750); err != nil {
		return m.fail(err)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var changed []string
	transportsChanged := false
	for _, name := range names {
		path := filepath.Join(m.Dir, name)
		old, _ := os.ReadFile(path)
		if bytes.Equal(old, []byte(files[name])) {
			continue
		}
		if name == "pjsip.conf" && len(old) > 0 {
			a := reTransport.FindAllString(string(old), -1)
			b := reTransport.FindAllString(files[name], -1)
			transportsChanged = len(a) != len(b) || strconv.Quote(joinAll(a)) != strconv.Quote(joinAll(b))
		}
		if err := writeAtomic(path, []byte(files[name]), 0o640); err != nil {
			return m.fail(err)
		}
		changed = append(changed, name)
		m.NeedsLoad(name)
	}
	m.mu.Lock()
	m.lastApply = time.Now().UTC()
	m.lastErr = ""
	if transportsChanged {
		m.restartNeeded = true
		m.restartSince = time.Now()
	}
	connected := m.AMI.Connected()
	pjsipFirst := pauseEnds(m.paused, opts.PausedTrunks)
	load := make([]string, 0, len(m.unloaded))
	for f := range m.unloaded {
		load = append(load, f)
	}
	if connected {
		m.lastLoad = time.Now()
	}
	m.mu.Unlock()
	if len(load) == 0 || !connected {
		return nil
	}
	sort.Strings(load) // extensions.conf before pjsip.conf
	if i := slices.Index(load, "pjsip.conf"); i > 0 && pjsipFirst {
		load = slices.Insert(slices.Delete(load, i, i+1), 0, "pjsip.conf")
	}
	for _, f := range load {
		for _, cmd := range ChangedModules([]string{f}) {
			cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			_, err := m.AMI.Command(cctx, cmd)
			cancel()
			if err != nil && notDelivered(err) {
				return m.fail(err) // stays in unloaded: tried again
			}
			m.mu.Lock()
			delete(m.unloaded, f)
			m.mu.Unlock()
			if err != nil {
				return m.fail(err)
			}
		}
	}
	m.mu.Lock()
	m.paused = map[int64]bool{}
	for id := range opts.PausedTrunks {
		m.paused[id] = true
	}
	m.mu.Unlock()
	m.Log.Info("asterisk configuration applied", "files", load)
	return nil
}

// pauseEnds reports whether pjsip.conf has to be loaded before extensions.conf. The dialplan calls
// 112 over a paused trunk by its address and over any other trunk by its contact, so the contact
// must be there before the dialplan uses it, and may go only after the dialplan stopped using it.
// Without a known previous state (the portal just started) a pause may have been left behind.
func pauseEnds(before, now map[int64]bool) bool {
	for id := range now {
		if !before[id] {
			return false
		}
	}
	return before == nil || len(before) > len(now)
}

// notDelivered reports whether a command may not have reached Asterisk, as opposed to one that
// Asterisk refused.
func notDelivered(err error) bool {
	var ne net.Error
	return errors.Is(err, ErrNotConnected) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.As(err, &ne)
}

// Restart restarts Asterisk when no calls are active, or right away when now is true.
func (m *Manager) Restart(ctx context.Context, now bool) error {
	cmd := "core restart when convenient"
	if now {
		cmd = "core restart now"
	}
	m.mu.Lock()
	m.restartSince = time.Now()
	m.mu.Unlock()
	_, err := m.AMI.Command(ctx, cmd)
	return err
}

func (m *Manager) fail(err error) error {
	m.mu.Lock()
	m.lastErr = err.Error()
	m.mu.Unlock()
	return err
}

func joinAll(s []string) string {
	var b bytes.Buffer
	for _, x := range s {
		b.WriteString(x)
	}
	return b.String()
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
