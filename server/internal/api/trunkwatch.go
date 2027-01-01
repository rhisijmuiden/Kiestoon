package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/asterisk"
	"github.com/rhisijmuiden/kiestoon/server/internal/cluster"
	"github.com/rhisijmuiden/kiestoon/server/internal/mail"
	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
	"github.com/rhisijmuiden/kiestoon/server/internal/trunkwatch"
)

// Trunk watchdog: mails when a trunk is down and when it works again, and pauses a UDP trunk whose
// provider is silent, so that a router forgets a dead connection. What to do is decided in package
// trunkwatch; this file looks at Asterisk, applies the configuration and sends the mails.

type trunkWatch struct {
	mu    sync.Mutex
	state trunkwatch.State
	// saved is the state as last stored, to store only changes.
	saved string
	// mails keeps the mails in order: down before recovered.
	mails sync.Mutex
	// closed stops new pauses while the portal shuts down.
	closed bool
}

const trunkWatchEvery = 30 * time.Second

func (s *Server) trunkWatchRoutes(mux *http.ServeMux, admin func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /api/pbx/trunks/watch", admin(s.trunkWatchGet))
	mux.Handle("PUT /api/pbx/trunks/watch", admin(s.trunkWatchSave))
}

// pausedTrunks are the trunks the Asterisk configuration leaves out.
func (s *Server) pausedTrunks() map[int64]bool {
	s.trunks.mu.Lock()
	defer s.trunks.mu.Unlock()
	return s.trunks.state.PausedIDs()
}

// trunkPaused returns the end of the pause a trunk is in.
func (s *Server) trunkPaused(id int64) (time.Time, bool) {
	s.trunks.mu.Lock()
	defer s.trunks.mu.Unlock()
	return s.trunks.state.Paused(id)
}

// runTrunkWatch looks at the trunks until ctx ends. The standby node of a pair never gets here: it
// runs no phone system (see standby.go).
func (s *Server) runTrunkWatch(ctx context.Context) {
	s.loadTrunkWatch(ctx)
	tick := time.NewTicker(trunkWatchEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if s.AMI.Connected() && !cluster.IsStandby(s.Cfg.DataDir) {
				if l := s.Live.Get(ctx); l.Connected && l.Complete {
					s.trunkWatchStep(ctx, l, time.Now())
					continue
				}
			}
			s.expireTrunkPauses(ctx, time.Now())
		}
	}
}

// loadTrunkWatch reads the state of before a restart. When the portal stopped during a pause,
// Asterisk still runs without that trunk while the files on disk are written with it again, so
// Asterisk has to load them even though nothing else changes.
func (s *Server) loadTrunkWatch(ctx context.Context) {
	s.trunks.mu.Lock()
	defer s.trunks.mu.Unlock()
	st := trunkwatch.State{}
	if err := store.GetJSON(ctx, s.DB, trunkwatch.StateKey, &st); err != nil {
		s.Log.Warn("trunk watch state", "err", err)
		st = trunkwatch.State{}
	}
	s.trunks.state = st
	if len(st.Held) > 0 {
		s.Ast.NeedsLoad("pjsip.conf", "extensions.conf")
	}
}

// saveTrunkWatch stores the state when it changed. The caller holds the lock.
func (s *Server) saveTrunkWatch(ctx context.Context) {
	b, err := json.Marshal(s.trunks.state)
	if err != nil || string(b) == s.trunks.saved {
		return
	}
	if err := store.SetSetting(ctx, s.DB, trunkwatch.StateKey, string(b)); err != nil {
		s.Log.Warn("trunk watch state", "err", err)
		return
	}
	s.trunks.saved = string(b)
}

// trunkWatchStep takes one look at the trunks and carries out what the watchdog decides.
func (s *Server) trunkWatchStep(ctx context.Context, l *asterisk.Live, now time.Time) {
	all, err := s.PBX.Trunks(ctx)
	if err != nil {
		s.Log.Warn("trunk watch", "err", err)
		return
	}
	set := trunkwatch.Load(ctx, s.DB)
	to := s.trunkAlertAddress(ctx, set)

	s.trunks.mu.Lock()
	if s.trunks.closed {
		s.trunks.mu.Unlock()
		return
	}
	events := s.trunks.state.Step(now, watchedTrunks(all, l), set, set.Alert && to != "")
	changed := false
	for _, e := range events {
		changed = changed || e.Kind == trunkwatch.EventHold || e.Kind == trunkwatch.EventRelease
	}
	if changed {
		s.Ast.NeedsLoad("pjsip.conf")
	}
	// Stored before Asterisk gets the new configuration, so a crash in between is repaired at the next start.
	s.saveTrunkWatch(ctx)
	s.trunks.mu.Unlock()

	if changed {
		s.applyTrunkPauses(ctx)
	}
	s.clearHeldTrunks(ctx)
	s.reportTrunks(ctx, events, set, to)
}

// clearHeldTrunks removes the note that Asterisk may run without some trunks, once it has loaded a
// configuration with all of them.
func (s *Server) clearHeldTrunks(ctx context.Context) {
	s.trunks.mu.Lock()
	defer s.trunks.mu.Unlock()
	if len(s.trunks.state.Held) > 0 && len(s.trunks.state.PausedIDs()) == 0 && s.Ast.Loaded("pjsip.conf") {
		s.trunks.state.Held = nil
		s.saveTrunkWatch(ctx)
	}
}

// EndTrunkPauses switches paused trunks on again when the portal stops: Asterisk keeps running, and
// nobody else would end the pause. It needs a working AMI connection, and a ctx that outlives the
// one the portal ran with. What fails is repaired at the next start (see loadTrunkWatch).
func (s *Server) EndTrunkPauses(ctx context.Context) {
	s.trunks.mu.Lock()
	s.trunks.closed = true
	held := len(s.trunks.state.Held) > 0
	if held {
		s.trunks.state.Clear()
		s.Ast.NeedsLoad("pjsip.conf", "extensions.conf")
	}
	s.trunks.mu.Unlock()
	if !held {
		return
	}
	s.applyTrunkPauses(ctx)
	s.clearHeldTrunks(ctx)
	store.Audit(ctx, s.DB, 0, "trunk.resumed", "the portal stops", "")
}

// expireTrunkPauses ends pauses whose time is up while Asterisk cannot be asked anything.
func (s *Server) expireTrunkPauses(ctx context.Context, now time.Time) {
	s.trunks.mu.Lock()
	ended := s.trunks.state.Expire(now)
	if ended {
		s.Ast.NeedsLoad("pjsip.conf")
	}
	s.trunks.mu.Unlock()
	if ended {
		s.applyTrunkPauses(ctx)
	}
}

// resetTrunkWatch ends the pause of a trunk the administrator changed or refreshed.
func (s *Server) resetTrunkWatch(ctx context.Context, id int64) {
	s.trunks.mu.Lock()
	ended := s.trunks.state.Reset(id, time.Now())
	if ended {
		s.Ast.NeedsLoad("pjsip.conf")
	}
	s.saveTrunkWatch(ctx)
	s.trunks.mu.Unlock()
	if ended {
		store.Audit(ctx, s.DB, 0, "trunk.resumed", fmt.Sprintf("trunk %d: ended by an administrator", id), "")
		s.applyTrunkPauses(ctx)
	}
}

// applyTrunkPauses writes and loads the Asterisk configuration right away. What fails is tried again
// by the manager.
func (s *Server) applyTrunkPauses(ctx context.Context) {
	if err := s.Ast.Apply(ctx); err != nil {
		s.Log.Warn("trunk watch: asterisk configuration", "err", err)
	}
	s.Live.Invalidate()
}

// fixedEndpoints are the endpoints with an address from the configuration: the enabled trunks and Teams.
func (s *Server) fixedEndpoints(ctx context.Context) ([]string, error) {
	all, err := s.PBX.Trunks(ctx)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, t := range all {
		if t.Enabled {
			out = append(out, t.Endpoint())
		}
	}
	if t, err := pbx.LoadTeams(ctx, s.DB); err == nil && t.Enabled {
		out = append(out, asterisk.TeamsEndpoint)
	}
	return out, nil
}

// watchedTrunks combines the enabled trunks with what Asterisk says about them.
func watchedTrunks(all []pbx.Trunk, l *asterisk.Live) []trunkwatch.Trunk {
	regs, contacts, busy := map[string]string{}, map[string][]string{}, map[string]bool{}
	for _, r := range l.Registrations {
		regs[r.Endpoint] = r.Status
	}
	for _, c := range l.Fixed {
		contacts[c.Endpoint] = append(contacts[c.Endpoint], c.Status)
	}
	for _, c := range l.Calls {
		for _, leg := range c.Legs {
			// A leg that is still being dialled got no answer yet: people trying to call out over a
			// dead trunk must not keep it from being repaired.
			if leg.State != "" && leg.State != "Down" && leg.State != "Dialing" {
				busy[leg.Endpoint] = true
			}
		}
	}
	out := []trunkwatch.Trunk{}
	for _, t := range all {
		if !t.Enabled {
			continue
		}
		ep := t.Endpoint()
		out = append(out, trunkwatch.Trunk{ID: t.ID, Name: t.Name, Host: t.Host, UDP: t.Transport == "udp", IP: t.AuthMode == "ip",
			Health: trunkwatch.Classify(t.AuthMode, regs[ep], contacts[ep]), Busy: busy[ep]})
	}
	return out
}

// trunkAlertAddress is where trunk alerts go: the address in the settings, or else the notification
// address of the mail server. "" when mail is off or there is no address.
func (s *Server) trunkAlertAddress(ctx context.Context, set trunkwatch.Settings) string {
	m, err := mail.Load(ctx, s.DB)
	if err != nil || !m.Enabled {
		return ""
	}
	if set.Email != "" {
		return set.Email
	}
	return m.NotifyAddress
}

// reportTrunks logs the events and mails the ones that are for the administrator.
func (s *Server) reportTrunks(ctx context.Context, events []trunkwatch.Event, set trunkwatch.Settings, to string) {
	type message struct{ subject, body string }
	mails := []message{}
	loc := s.loc(ctx)
	for _, e := range events {
		names := make([]string, len(e.Trunks))
		for i, t := range e.Trunks {
			names[i] = t.Name
		}
		list := strings.Join(names, ", ")
		detail := list
		switch e.Kind {
		case trunkwatch.EventDown:
			why := "provider refuses or does not register the trunk"
			if e.Trunks[0].Health != trunkwatch.Refused {
				why = "no answer from the provider"
			}
			detail = fmt.Sprintf("%s: down since %s, %s", list, e.Since.UTC().Format(time.RFC3339), why)
		case trunkwatch.EventRecovered:
			detail = fmt.Sprintf("%s: down for %s, %d automatic reset(s)", list, durationText("en", e.Until.Sub(e.Since)), e.Pauses)
		case trunkwatch.EventHold:
			detail = fmt.Sprintf("%s: automatic reset %d, no traffic until %s", list, e.Pauses, e.Until.UTC().Format(time.RFC3339))
		}
		if e.Audit {
			action := map[string]string{trunkwatch.EventDown: "trunk.down", trunkwatch.EventRecovered: "trunk.recovered",
				trunkwatch.EventHold: "trunk.paused", trunkwatch.EventRelease: "trunk.resumed"}[e.Kind]
			store.Audit(ctx, s.DB, 0, action, detail, "")
			s.Log.Info("trunk watch", "event", action, "detail", detail)
		}
		if e.Mail {
			subject, body := trunkMail(s.defaultLanguage(ctx), e, set, s.trunksURL(ctx), loc)
			mails = append(mails, message{subject, body})
		}
	}
	if len(mails) == 0 {
		return
	}
	go func() {
		s.trunks.mails.Lock()
		defer s.trunks.mails.Unlock()
		for _, m := range mails {
			mctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			if err := s.Mail.SendTextOrQueue(mctx, "trunk", to, m.subject, m.body); err != nil {
				s.Log.Warn("trunk alert mail", "to", to, "err", err)
			}
			cancel()
		}
	}()
}

// trunksURL is the link to the trunks page in mails, "" when the address is not known.
func (s *Server) trunksURL(ctx context.Context) string {
	if base, _ := store.GetSetting(ctx, s.DB, "public_url", ""); base != "" {
		return strings.TrimRight(base, "/") + "/trunks"
	}
	return ""
}

// durationText writes a duration in words, in whole minutes.
func durationText(lang string, d time.Duration) string {
	m := max(1, int(d.Round(time.Minute)/time.Minute))
	h := m / 60
	m %= 60
	minutes := fmt.Sprintf("%d minutes", m)
	hours, and := fmt.Sprintf("%d hours", h), " and "
	if lang == "nl" {
		minutes, hours, and = fmt.Sprintf("%d minuten", m), fmt.Sprintf("%d uur", h), " en "
		if m == 1 {
			minutes = "1 minuut"
		}
	} else {
		if m == 1 {
			minutes = "1 minute"
		}
		if h == 1 {
			hours = "1 hour"
		}
	}
	switch {
	case h == 0:
		return minutes
	case m == 0:
		return hours
	}
	return hours + and + minutes
}

// trunkMail is the mail about a trunk that is down or works again.
func trunkMail(lang string, e trunkwatch.Event, set trunkwatch.Settings, url string, loc *time.Location) (string, string) {
	t := e.Trunks[0]
	const layout = "2006-01-02 15:04"
	since := e.Since.In(loc).Format(layout)
	open := ""
	if url != "" {
		open = map[bool]string{true: "\nOpenen: ", false: "\nOpen: "}[lang == "nl"] + url + "\n"
	}
	if lang == "nl" {
		if e.Kind == trunkwatch.EventRecovered {
			reset := ""
			if e.Pauses > 0 {
				reset = fmt.Sprintf("Kiestoon heeft de verbinding in die tijd %d keer automatisch opnieuw opgebouwd.\n", e.Pauses)
			}
			return fmt.Sprintf("Trunk werkt weer: %s", t.Name),
				fmt.Sprintf("Trunk %s werkt weer sinds %s. De storing begon om %s en duurde %s.\n%s%s\n-- \nKiestoon\n",
					t.Name, e.Until.In(loc).Format(layout), since, durationText(lang, e.Until.Sub(e.Since)), reset, open)
		}
		why := "De provider geeft geen antwoord. Controleer de internetverbinding en de router."
		if t.Health == trunkwatch.Refused {
			why = "De provider accepteert de aanmelding niet. Controleer de gebruikersnaam en het wachtwoord, en of het account bij de provider nog actief is."
		} else if t.UDP && set.Recover {
			why += "\nKiestoon probeert het ook zelf te herstellen: het pauzeert de trunk een paar minuten, zodat de router een vastgelopen verbinding vergeet."
		}
		return fmt.Sprintf("Trunk offline: %s", t.Name),
			fmt.Sprintf("Trunk %s werkt niet sinds %s. Bellen en gebeld worden via deze trunk lukt nu niet.\n\n%s\n\nJe krijgt nog één mail als de trunk weer werkt.\n%s\n-- \nKiestoon\n",
				t.Name, since, why, open)
	}
	if e.Kind == trunkwatch.EventRecovered {
		reset := ""
		if e.Pauses > 0 {
			reset = fmt.Sprintf("Kiestoon rebuilt the connection automatically during that time (attempts: %d).\n", e.Pauses)
		}
		return fmt.Sprintf("Trunk works again: %s", t.Name),
			fmt.Sprintf("Trunk %s works again since %s. The outage started at %s and lasted %s.\n%s%s\n-- \nKiestoon\n",
				t.Name, e.Until.In(loc).Format(layout), since, durationText("en", e.Until.Sub(e.Since)), reset, open)
	}
	why := "The provider does not answer. Check the internet connection and the router."
	if t.Health == trunkwatch.Refused {
		why = "The provider does not accept the registration. Check the user name and password, and whether the account at the provider is still active."
	} else if t.UDP && set.Recover {
		why += "\nKiestoon also tries to repair it by itself: it pauses the trunk for a few minutes, so the router forgets a connection that got stuck."
	}
	return fmt.Sprintf("Trunk down: %s", t.Name),
		fmt.Sprintf("Trunk %s has not worked since %s. Calls over this trunk do not work now, in or out.\n\n%s\n\nYou will get one more mail when the trunk works again.\n%s\n-- \nKiestoon\n",
			t.Name, since, why, open)
}

// ---- API ----------------------------------------------------------------------

type trunkWatchOut struct {
	trunkwatch.Settings
	// Recipient is where alerts go now, "" when mail is off or no address is set.
	Recipient string `json:"recipient"`
}

func (s *Server) trunkWatchGet(w http.ResponseWriter, r *http.Request) {
	set := trunkwatch.Load(r.Context(), s.DB)
	writeJSON(w, http.StatusOK, trunkWatchOut{set, s.trunkAlertAddress(r.Context(), set)})
}

func (s *Server) trunkWatchSave(w http.ResponseWriter, r *http.Request) {
	set := trunkwatch.Load(r.Context(), s.DB)
	if err := decode(r, &set); err != nil {
		writeBadBody(w, err)
		return
	}
	if field := set.Validate(); field != "" {
		fieldErr(w, field)
		return
	}
	if err := store.SetJSON(r.Context(), s.DB, trunkwatch.SettingsKey, set); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "trunk.watch.saved", fmt.Sprintf("alert=%t after %d min, recover=%t", set.Alert, set.Minutes, set.Recover))
	writeJSON(w, http.StatusOK, trunkWatchOut{set, s.trunkAlertAddress(r.Context(), set)})
}
