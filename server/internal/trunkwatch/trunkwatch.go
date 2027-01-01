// Package trunkwatch decides when a trunk counts as down, when to mail about it and when to pause a
// trunk so that a router forgets a dead connection. It does no I/O: the caller passes in the time and
// the state of the trunks and carries out the events it gets back.
//
// Why pausing helps: a router keeps a UDP connection in its NAT table as long as packets pass. After
// a short internet drop that entry can be useless while the REGISTER and OPTIONS retries of Asterisk,
// always from the same source port, keep it alive for ever. Only silence longer than the UDP timeout
// of the router clears it.
package trunkwatch

import (
	"context"
	"database/sql"
	"net/mail"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

const (
	// SettingsKey is the settings row with Settings as JSON.
	SettingsKey = "trunk_watch"
	// StateKey is the settings row with State as JSON.
	StateKey = "trunk_watch_state"

	// SilentFor is how long a provider must be silent before the first pause.
	SilentFor = 5 * time.Minute
	// quiet is longer than the UDP timeouts routers commonly use (30 s to 5 min).
	quiet = 5 * time.Minute
	// tail is how long Asterisk may still send after the pause starts: an unregister and an INVITE
	// are repeated for 32 seconds.
	tail = 40 * time.Second
	// HoldFor is the length of a pause.
	HoldFor = quiet + tail
	// maxGap is the longest time without a look at the trunks (portal stopped, Asterisk away) after
	// which a trunk that is down counts as down from now, not from before the gap.
	maxGap = 5 * time.Minute
)

// wait is the time between the end of pause n (from 1) and the next one, so a provider that is
// really away is not made much worse.
func wait(n int) time.Duration {
	if n <= 1 {
		return 30 * time.Minute
	}
	return time.Hour
}

// ---- settings ---------------------------------------------------------------

// Settings are the alerts and the automatic recovery of trunks.
type Settings struct {
	// Alert mails when a trunk is down for Minutes, and once more when it works again.
	Alert bool `json:"alert"`
	// Email receives the alerts; empty is the notification address of the mail server.
	Email   string `json:"email"`
	Minutes int    `json:"minutes"`
	// Recover pauses a UDP trunk whose provider is silent.
	Recover bool `json:"recover"`
}

// Defaults are the settings of a new system.
func Defaults() Settings { return Settings{Alert: true, Minutes: 5, Recover: true} }

// Load returns the stored settings.
func Load(ctx context.Context, db *sql.DB) Settings {
	s := Defaults()
	_ = store.GetJSON(ctx, db, SettingsKey, &s)
	if s.Validate() != "" {
		return Defaults()
	}
	return s
}

// Validate cleans the settings and returns the name of the field that is not valid, or "".
func (s *Settings) Validate() string {
	s.Email = strings.TrimSpace(s.Email)
	if s.Email != "" {
		if a, err := mail.ParseAddress(s.Email); err != nil || a.Address != s.Email {
			return "email"
		}
	}
	if s.Minutes < 1 || s.Minutes > 1440 {
		return "minutes"
	}
	return ""
}

// ---- trunk state ------------------------------------------------------------

// Health is what the state in Asterisk says about a trunk.
type Health int

const (
	// Unknown: Asterisk says nothing useful (just reloaded, or the trunk is paused).
	Unknown Health = iota
	Up
	// Silent: no answer from the provider to anything.
	Silent
	// Refused: the provider answers, but does not accept the registration.
	Refused
)

// Classify reads the state of a trunk from its registration status and the statuses of its contact.
// Asterisk reports a registration as Rejected both when the provider refuses it and when nobody
// answers; the contact, checked with OPTIONS, tells the two apart.
func Classify(authMode, registration string, contacts []string) Health {
	has := func(status string) bool {
		return slices.ContainsFunc(contacts, func(c string) bool { return strings.EqualFold(c, status) })
	}
	if authMode == "ip" {
		switch {
		case has("Reachable"):
			return Up
		case has("Unreachable"):
			return Silent
		}
		return Unknown
	}
	switch {
	case registration == "":
		return Unknown
	case strings.EqualFold(registration, "Registered"):
		return Up
	case has("Unreachable") && !has("Reachable"):
		return Silent
	}
	return Refused
}

// Trunk is an enabled trunk as seen in one look at Asterisk.
type Trunk struct {
	ID   int64
	Name string
	Host string
	// UDP trunks are the only ones that are paused: the system ends a dead TCP connection itself.
	UDP bool
	// IP trunks do not register: whether they work shows only from the answers to OPTIONS.
	IP     bool
	Health Health
	// Busy is a call that the provider takes part in.
	Busy bool
}

// Outage is a trunk that is down.
type Outage struct {
	Since time.Time `json:"since"`
	// Seen is the last look that found it down.
	Seen time.Time `json:"seen"`
	// SilentSince is the start of the unbroken silence, zero when the provider answers.
	SilentSince time.Time `json:"silentSince"`
	Reported    bool      `json:"reported"`
	Mailed      bool      `json:"mailed"`
	// Pauses counts the pauses of this outage; no new one starts before Next.
	Pauses int       `json:"pauses"`
	Next   time.Time `json:"next"`
}

type hold struct {
	host   string
	trunks []int64
	until  time.Time
}

// State is what the watchdog remembers. The pauses themselves are not stored, so after a restart no
// trunk is paused.
type State struct {
	Down map[int64]*Outage `json:"down"`
	// Held are the trunks Asterisk may be running without. It is stored before a pause starts and
	// cleared by the caller when Asterisk has loaded a configuration with all trunks again.
	Held []int64 `json:"held"`
	// Answers has the IP trunks that ever answered OPTIONS, with their host. Some providers never do
	// while calls work, so silence of any other IP trunk says nothing.
	Answers map[int64]string `json:"answers,omitempty"`
	holds   []hold
}

// Kinds of Event.
const (
	EventDown      = "down"
	EventRecovered = "recovered"
	EventHold      = "hold"
	EventRelease   = "release"
)

// Event is something to log and maybe mail.
type Event struct {
	Kind   string
	Trunks []Trunk
	Since  time.Time
	Until  time.Time
	Pauses int
	// Audit is false for a mail about an outage that was logged before.
	Audit bool
	Mail  bool
}

// Paused returns the end of the pause a trunk is in.
func (s *State) Paused(id int64) (time.Time, bool) {
	for _, h := range s.holds {
		if slices.Contains(h.trunks, id) {
			return h.until, true
		}
	}
	return time.Time{}, false
}

// PausedIDs returns the trunks that are paused now.
func (s *State) PausedIDs() map[int64]bool {
	out := map[int64]bool{}
	for _, h := range s.holds {
		for _, id := range h.trunks {
			out[id] = true
		}
	}
	return out
}

// Expire ends the pauses whose time is up. It needs no information from Asterisk.
func (s *State) Expire(now time.Time) bool {
	n := len(s.holds)
	s.holds = slices.DeleteFunc(s.holds, func(h hold) bool { return !now.Before(h.until) })
	return len(s.holds) != n
}

// Clear ends all pauses.
func (s *State) Clear() { s.holds = nil }

// Reset ends the pause a trunk is in (together with the trunks paused with it) and starts the wait
// for a next one over, because the administrator changed or refreshed the trunk.
func (s *State) Reset(id int64, now time.Time) bool {
	ids, ended := []int64{id}, false
	s.holds = slices.DeleteFunc(s.holds, func(h hold) bool {
		if !slices.Contains(h.trunks, id) {
			return false
		}
		ids, ended = h.trunks, true
		return true
	})
	for _, i := range ids {
		if o := s.Down[i]; o != nil {
			o.Pauses, o.Next = 0, now.Add(SilentFor)
		}
	}
	return ended
}

// Step takes one look at all enabled trunks and returns what happened. canMail says whether alerts
// are on and have somewhere to go.
func (s *State) Step(now time.Time, trunks []Trunk, set Settings, canMail bool) []Event {
	if s.Down == nil {
		s.Down = map[int64]*Outage{}
	}
	events := []Event{}
	byID := map[int64]Trunk{}
	for _, t := range trunks {
		byID[t.ID] = t
	}
	for id := range s.Down {
		if _, ok := byID[id]; !ok {
			delete(s.Down, id) // deleted or switched off
		}
	}
	trunks = slices.Clone(trunks)
	for i, t := range trunks {
		if !t.IP {
			continue
		}
		if t.Health == Up {
			if s.Answers == nil {
				s.Answers = map[int64]string{}
			}
			s.Answers[t.ID] = hostKey(t)
		} else if s.Answers[t.ID] != hostKey(t) {
			trunks[i].Health = Unknown
			byID[t.ID] = trunks[i]
			delete(s.Down, t.ID) // another host since the outage began
		}
	}
	for _, t := range trunks {
		o := s.Down[t.ID]
		if t.Health == Up {
			if o != nil {
				delete(s.Down, t.ID)
				if o.Reported || o.Pauses > 0 {
					events = append(events, Event{Kind: EventRecovered, Trunks: []Trunk{t}, Since: o.Since, Until: now, Pauses: o.Pauses,
						Audit: true, Mail: o.Mailed && canMail})
				}
			}
			continue
		}
		if o == nil {
			if t.Health == Unknown {
				continue
			}
			o = &Outage{Since: now, Seen: now}
			s.Down[t.ID] = o
		}
		if now.Sub(o.Seen) > maxGap {
			o.SilentSince = time.Time{}
			if !o.Reported {
				*o = Outage{Since: now}
			}
		}
		o.Seen = now
		switch {
		case t.Health == Refused:
			o.SilentSince = time.Time{}
		case t.Health == Silent && o.SilentSince.IsZero():
			o.SilentSince = now
		}
		if now.Sub(o.Since) < time.Duration(set.Minutes)*time.Minute {
			continue
		}
		if !o.Reported || (canMail && !o.Mailed) {
			events = append(events, Event{Kind: EventDown, Trunks: []Trunk{t}, Since: o.Since, Audit: !o.Reported, Mail: canMail && !o.Mailed})
			o.Reported, o.Mailed = true, o.Mailed || canMail
		}
	}

	s.holds = slices.DeleteFunc(s.holds, func(h hold) bool {
		if set.Recover && now.Before(h.until) && !s.broken(h, trunks, byID) {
			return false
		}
		events = append(events, Event{Kind: EventRelease, Trunks: pick(h.trunks, byID), Audit: true})
		return true
	})
	if set.Recover {
		events = append(events, s.startHolds(now, trunks)...)
	}
	return events
}

// broken reports whether a pause no longer makes sense: a trunk in it works, has a call or was
// changed, or another trunk now sends to the same provider.
func (s *State) broken(h hold, trunks []Trunk, byID map[int64]Trunk) bool {
	for _, id := range h.trunks {
		t, ok := byID[id]
		if !ok || !t.UDP || hostKey(t) != h.host || t.Busy || t.Health == Up {
			return true
		}
	}
	for _, t := range trunks {
		if t.UDP && hostKey(t) == h.host && !slices.Contains(h.trunks, t.ID) {
			return true
		}
	}
	return false
}

// startHolds pauses the UDP trunks of a provider that has been silent long enough. Trunks to the
// same host share one connection in the router, so they pause together or not at all.
func (s *State) startHolds(now time.Time, trunks []Trunk) []Event {
	groups := map[string][]Trunk{}
	for _, t := range trunks {
		if t.UDP {
			groups[hostKey(t)] = append(groups[hostKey(t)], t)
		}
	}
	hosts := []string{}
	for h, ts := range groups {
		if !slices.ContainsFunc(s.holds, func(x hold) bool { return x.host == h }) && s.due(now, ts) {
			hosts = append(hosts, h)
		}
	}
	sort.Strings(hosts)
	events := []Event{}
	for _, host := range hosts {
		h := hold{host: host, until: now.Add(HoldFor)}
		e := Event{Kind: EventHold, Trunks: groups[host], Until: h.until, Audit: true}
		for _, t := range groups[host] {
			o := s.Down[t.ID]
			o.Pauses++
			o.Next = h.until.Add(wait(o.Pauses))
			h.trunks = append(h.trunks, t.ID)
			if !slices.Contains(s.Held, t.ID) {
				s.Held = append(s.Held, t.ID)
			}
			e.Pauses = max(e.Pauses, o.Pauses)
		}
		s.holds = append(s.holds, h)
		events = append(events, e)
	}
	return events
}

func (s *State) due(now time.Time, group []Trunk) bool {
	long := false
	for _, t := range group {
		o := s.Down[t.ID]
		if t.Health != Silent || t.Busy || o == nil || now.Before(o.Next) {
			return false
		}
		long = long || now.Sub(o.SilentSince) >= SilentFor
	}
	return long
}

func hostKey(t Trunk) string { return strings.TrimSuffix(strings.ToLower(t.Host), ".") }

func pick(ids []int64, byID map[int64]Trunk) []Trunk {
	out := []Trunk{}
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			out = append(out, t)
		}
	}
	return out
}
