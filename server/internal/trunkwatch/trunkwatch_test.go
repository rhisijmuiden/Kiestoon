package trunkwatch

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// sim runs the watchdog with a fake clock, one look every 30 seconds.
type sim struct {
	t    *testing.T
	s    State
	now  time.Time
	set  Settings
	mail bool
	log  []string
}

func newSim(t *testing.T) *sim { return &sim{t: t, now: t0, set: Defaults(), mail: true} }

func (x *sim) step(trunks ...Trunk) []Event {
	x.now = x.now.Add(30 * time.Second)
	// A paused trunk is not in Asterisk, so nothing is known about it.
	for i := range trunks {
		if _, ok := x.s.Paused(trunks[i].ID); ok && trunks[i].Health != Up {
			trunks[i].Health = Unknown
		}
	}
	evs := x.s.Step(x.now, trunks, x.set, x.mail)
	for _, e := range evs {
		k := e.Kind
		if e.Mail {
			k += "+mail"
		}
		x.log = append(x.log, k)
	}
	return evs
}

func (x *sim) run(d time.Duration, trunks ...Trunk) {
	for end := x.now.Add(d); x.now.Before(end); {
		x.step(append([]Trunk{}, trunks...)...)
	}
}

func (x *sim) want(log string) {
	x.t.Helper()
	if got := strings.Join(x.log, " "); got != log {
		x.t.Fatalf("events:\n got  %s\n want %s", got, log)
	}
	x.log = nil
}

func tr(id int64, h Health) Trunk {
	return Trunk{ID: id, Name: "T", Host: "sip.example.net", UDP: true, Health: h}
}

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		mode, reg string
		contacts  []string
		want      Health
	}{
		{"register", "Registered", []string{"Unreachable"}, Up},
		{"register", "Rejected", []string{"Unreachable"}, Silent},
		{"register", "Unregistered", []string{"Unreachable"}, Silent},
		{"register", "Rejected", []string{"Reachable"}, Refused},
		{"register", "Rejected", []string{"Unknown"}, Refused},
		{"register", "Rejected", nil, Refused},
		{"register", "", nil, Unknown},
		{"ip", "", []string{"Reachable"}, Up},
		{"ip", "", []string{"NonQualified"}, Unknown},
		{"ip", "", []string{"Unreachable"}, Silent},
		{"ip", "", []string{"Unknown"}, Unknown},
		{"ip", "", nil, Unknown},
	} {
		if got := Classify(c.mode, c.reg, c.contacts); got != c.want {
			t.Errorf("%s %q %v: got %d, want %d", c.mode, c.reg, c.contacts, got, c.want)
		}
	}
}

func TestShortFlapGivesNoMail(t *testing.T) {
	x := newSim(t)
	x.run(4*time.Minute, tr(1, Silent))
	x.step(tr(1, Up))
	x.run(4*time.Minute, tr(1, Silent))
	x.step(tr(1, Up))
	x.want("")
}

func TestDownMailOnceAndRecovery(t *testing.T) {
	x := newSim(t)
	x.set.Recover = false
	x.run(3*time.Hour, tr(1, Silent))
	x.want("down+mail")
	evs := x.step(tr(1, Up))
	x.want("recovered+mail")
	if d := evs[0].Until.Sub(evs[0].Since); d != 3*time.Hour {
		t.Fatalf("down for %s", d)
	}
	x.run(time.Hour, tr(1, Up))
	x.want("")
}

func TestMinutesSettingAndLateMail(t *testing.T) {
	x := newSim(t)
	x.set.Recover, x.set.Minutes, x.mail = false, 20, false
	x.run(20*time.Minute, tr(1, Refused))
	x.want("")
	x.run(time.Minute, tr(1, Refused))
	x.want("down")
	// Alerts switched on during the outage: mailed, but not logged twice.
	x.mail = true
	if evs := x.step(tr(1, Refused)); len(evs) != 1 || evs[0].Audit || !evs[0].Mail {
		t.Fatalf("late mail: %+v", evs)
	}
}

func TestRefusedIsNeverPaused(t *testing.T) {
	x := newSim(t)
	x.run(6*time.Hour, tr(1, Refused))
	x.want("down+mail")
}

// A provider that never answers OPTIONS can work fine, so its IP trunk is left alone.
func TestIPTrunk(t *testing.T) {
	ip := func(h Health, host string) Trunk {
		x := tr(1, h)
		x.IP, x.Host = true, host
		return x
	}
	x := newSim(t)
	x.run(2*time.Hour, ip(Silent, "a.example.net"))
	x.want("")
	x.step(ip(Up, "a.example.net"))
	x.run(6*time.Minute, ip(Silent, "a.example.net"))
	x.want("down+mail hold")
	x.run(HoldFor, ip(Silent, "a.example.net"))
	x.step(ip(Up, "a.example.net"))
	x.want("release recovered+mail")
	// The address was changed: nothing is known about the new one.
	x.run(2*time.Hour, ip(Silent, "b.example.net"))
	x.want("")
}

func TestTCPIsNeverPaused(t *testing.T) {
	x := newSim(t)
	a := tr(1, Silent)
	a.UDP = false
	x.run(6*time.Hour, a)
	x.want("down+mail")
}

func TestRecoverSwitchedOff(t *testing.T) {
	x := newSim(t)
	x.run(7*time.Minute, tr(1, Silent))
	x.want("down+mail hold")
	x.set.Recover = false
	x.step(tr(1, Silent))
	x.run(2*time.Hour, tr(1, Silent))
	x.want("release")
}

func TestBackoff(t *testing.T) {
	x := newSim(t)
	var holds, releases []time.Duration
	for x.now.Before(t0.Add(4 * time.Hour)) {
		for _, e := range x.step(tr(1, Silent)) {
			switch e.Kind {
			case EventHold:
				holds = append(holds, x.now.Sub(t0))
			case EventRelease:
				releases = append(releases, x.now.Sub(t0))
			}
		}
	}
	if len(holds) != 5 || len(releases) < 4 {
		t.Fatalf("holds %v releases %v", holds, releases)
	}
	// The silence is longer than 5 minutes after the last retransmission of the unregister (32 s).
	for i, r := range releases {
		if d := r - holds[i]; d < 5*time.Minute+32*time.Second || d > 7*time.Minute {
			t.Errorf("pause %d took %s", i+1, d)
		}
	}
	for i, want := range []time.Duration{30 * time.Minute, time.Hour, time.Hour} {
		if d := holds[i+1] - releases[i]; d < want-time.Minute || d > want+time.Minute {
			t.Errorf("wait %d is %s, want about %s", i+1, d, want)
		}
	}
	if holds[0] < SilentFor || holds[0] > SilentFor+time.Minute {
		t.Errorf("first pause after %s", holds[0])
	}
}

func TestSharedHost(t *testing.T) {
	// A trunk to the same host that works, or that the provider refuses, proves the connection is fine.
	for _, other := range []Health{Up, Refused, Unknown} {
		x := newSim(t)
		b := tr(2, other)
		b.Host = "SIP.example.net"
		x.run(time.Hour, tr(1, Silent), b)
		if len(x.s.PausedIDs()) != 0 || x.s.Down[1].Pauses != 0 {
			t.Fatalf("paused while the other trunk is %d", other)
		}
	}
	// Both silent: paused together, also when the second one went down later.
	x := newSim(t)
	x.run(3*time.Minute, tr(1, Silent), tr(2, Up))
	x.run(3*time.Minute, tr(1, Silent), tr(2, Silent))
	if ids := x.s.PausedIDs(); !ids[1] || !ids[2] {
		t.Fatalf("paused: %v", ids)
	}
	// Another provider and a TCP trunk to the same host do not matter.
	x = newSim(t)
	other, tcp := tr(2, Up), tr(3, Up)
	other.Host, tcp.UDP = "192.0.2.7", false
	x.run(6*time.Minute, tr(1, Silent), other, tcp)
	if ids := x.s.PausedIDs(); !ids[1] || len(ids) != 1 {
		t.Fatalf("paused: %v", ids)
	}
	// A new trunk to the same provider would keep the connection alive: the pause ends.
	x.step(tr(1, Silent), tr(4, Unknown))
	if len(x.s.PausedIDs()) != 0 {
		t.Fatal("still paused")
	}
}

func TestActiveCall(t *testing.T) {
	x := newSim(t)
	busy := tr(1, Silent)
	busy.Busy = true
	x.run(time.Hour, busy)
	x.want("down+mail")
	x.step(tr(1, Silent))
	x.want("hold")
	x.step(busy) // an incoming call during the pause
	x.want("release")
}

func TestUserEndsPause(t *testing.T) {
	x := newSim(t)
	x.run(6*time.Minute, tr(1, Silent), tr(2, Silent))
	if len(x.s.PausedIDs()) != 2 {
		t.Fatal("not paused")
	}
	if !x.s.Reset(2, x.now) || len(x.s.PausedIDs()) != 0 || x.s.Reset(2, x.now) {
		t.Fatal("reset does not end the pause")
	}
	x.log = nil
	x.run(4*time.Minute, tr(1, Silent), tr(2, Silent))
	x.want("")
	x.run(2*time.Minute, tr(1, Silent), tr(2, Silent))
	x.want("hold")
	// Switched off or deleted.
	x.step()
	if len(x.s.PausedIDs()) != 0 || len(x.s.Down) != 0 {
		t.Fatal("a trunk that is switched off is still watched")
	}
}

func TestExpireWithoutAsterisk(t *testing.T) {
	x := newSim(t)
	x.run(6*time.Minute, tr(1, Silent))
	if x.s.Expire(x.now.Add(HoldFor - 2*time.Minute)) {
		t.Fatal("ended too early")
	}
	if !x.s.Expire(x.now.Add(HoldFor)) || len(x.s.PausedIDs()) != 0 {
		t.Fatal("still paused")
	}
}

func restart(t *testing.T, x *sim) {
	b, err := json.Marshal(x.s)
	if err != nil {
		t.Fatal(err)
	}
	x.s = State{}
	if err := json.Unmarshal(b, &x.s); err != nil {
		t.Fatal(err)
	}
}

func TestRestart(t *testing.T) {
	// During a pause: nothing is paused any more, the marker to reload Asterisk is kept, and the
	// down mail is not sent again.
	x := newSim(t)
	x.run(6*time.Minute, tr(1, Silent))
	x.want("down+mail hold")
	restart(t, x)
	if len(x.s.PausedIDs()) != 0 || len(x.s.Held) != 1 {
		t.Fatalf("after restart: %+v", x.s)
	}
	x.run(20*time.Minute, tr(1, Silent))
	x.want("") // the wait before the next pause also survives
	x.step(tr(1, Up))
	x.want("recovered+mail")

	// Down and mailed, then up while the portal was stopped.
	x = newSim(t)
	x.set.Recover = false
	x.run(6*time.Minute, tr(1, Silent))
	x.want("down+mail")
	restart(t, x)
	x.now = x.now.Add(2 * time.Hour)
	x.step(tr(1, Up))
	x.want("recovered+mail")

	// Not mailed yet, and the system was off for hours: count from now, and do not pause at once.
	x = newSim(t)
	x.run(2*time.Minute, tr(1, Silent))
	restart(t, x)
	x.now = x.now.Add(5 * time.Hour)
	x.run(2*time.Minute, tr(1, Silent))
	x.step(tr(1, Up))
	x.want("")

	// Mailed before the system was off: no pause in the first minutes while everything starts.
	x = newSim(t)
	x.run(90*time.Minute, tr(1, Refused))
	x.want("down+mail")
	restart(t, x)
	x.now = x.now.Add(5 * time.Hour)
	x.run(4*time.Minute, tr(1, Silent))
	x.want("")
}

func TestSettingsValidate(t *testing.T) {
	for _, c := range []struct {
		s    Settings
		want string
	}{
		{Defaults(), ""},
		{Settings{Email: " it@example.com ", Minutes: 1}, ""},
		{Settings{Email: "it", Minutes: 5}, "email"},
		{Settings{Email: "IT <it@example.com>", Minutes: 5}, "email"},
		{Settings{Email: "it@example.com\r\nBcc: x@example.com", Minutes: 5}, "email"},
		{Settings{Minutes: 0}, "minutes"},
		{Settings{Minutes: 1441}, "minutes"},
	} {
		if got := c.s.Validate(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.s, got, c.want)
		}
	}
}
