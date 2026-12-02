package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// Ringtones: the settings pick a tone for internal calls, external calls and each trunk number;
// the dialplan tags calls (see asterisk/ringtones.go) and provisioning tells the phones which sound
// belongs to each tag. Uploaded ringtones live in <data>/ringtones/<token>/<file> and are served
// without credentials at /prov/rt/<token>/<file>, like firmware.

// ringtoneVendors are the phone brands that play the Kiestoon ringtone tags.
var ringtoneVendors = map[string]bool{"yealink": true}

// maxCustomRingtoneMS caps an uploaded ringtone (it loops while the phone rings).
const maxCustomRingtoneMS = 30_000

// ringtoneMu serializes changes to the settings, so an upload and a save do not lose each other.
var ringtoneMu sync.Mutex

// ringtoneTurn counts configuration fetches per phone: each fetch hands out the next uploaded
// ringtone, because a Yealink downloads one ringtone file per configuration.
var ringtoneTurn sync.Map // phone ID -> int

func (s *Server) ringtoneRoutes(mux *http.ServeMux, admin func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /api/ringtones", admin(s.ringtonesGet))
	mux.Handle("PUT /api/ringtones", admin(s.ringtonesSave))
	mux.Handle("POST /api/ringtones/resync", admin(s.ringtonesResync))
	mux.Handle("POST /api/ringtones/custom", admin(s.ringtoneUpload))
	mux.Handle("DELETE /api/ringtones/custom/{id}", admin(s.ringtoneDelete))
	mux.Handle("GET /api/ringtones/custom/{id}/audio", admin(s.ringtoneAudio))
}

func (s *Server) ringtoneDir() string { return filepath.Join(s.Cfg.DataDir, "ringtones") }

func (s *Server) ringtonesGet(w http.ResponseWriter, r *http.Request) {
	st, err := pbx.LoadRingtones(r.Context(), s.DB)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if st.Custom == nil {
		st.Custom = []pbx.CustomRingtone{}
	}
	vendors := []string{}
	for v := range ringtoneVendors {
		vendors = append(vendors, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": st, "max": pbx.MaxRingtone, "maxInUse": pbx.MaxRingtonesInUse,
		"maxCustom": pbx.MaxCustomRingtones, "maxCustomSeconds": maxCustomRingtoneMS / 1000, "vendors": vendors})
}

func (s *Server) ringtonesSave(w http.ResponseWriter, r *http.Request) {
	var st pbx.RingtoneSettings
	if err := decode(r, &st); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	ringtoneMu.Lock()
	defer ringtoneMu.Unlock()
	old, err := pbx.LoadRingtones(r.Context(), s.DB)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	st.Custom = old.Custom // uploads change only through their own calls
	if err := st.Validate(); err != nil {
		s.saveErr(w, err)
		return
	}
	if err := store.SetJSON(r.Context(), s.DB, pbx.RingtonesKey, st); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "ringtones.settings", "")
	s.Ast.Changed()
	s.ringtonesGet(w, r)
}

var reToneName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// ringtoneFile is the file name of an uploaded ringtone: the phone shows it in its ringtone list.
func ringtoneFile(id int, name string) string {
	n := strings.Trim(reToneName.ReplaceAllString(name, "-"), "-")
	if len(n) > 24 {
		n = n[:24]
	}
	if n == "" {
		n = "Ringtone"
	}
	return fmt.Sprintf("kt%d-%s.wav", id, n)
}

func (s *Server) ringtoneUpload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Audio string `json:"audio"` // base64 WAV, 8 kHz mono 16 bit
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 40 || strings.ContainsAny(req.Name, "\r\n<>\"") {
		fieldErr(w, "name")
		return
	}
	audio, ms, err := decodeWAV(req.Audio)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_audio")
		return
	}
	if ms > maxCustomRingtoneMS {
		writeErr(w, http.StatusBadRequest, "audio_too_long")
		return
	}
	ringtoneMu.Lock()
	defer ringtoneMu.Unlock()
	st, err := pbx.LoadRingtones(r.Context(), s.DB)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if len(st.Custom) >= pbx.MaxCustomRingtones {
		writeErr(w, http.StatusBadRequest, "too_many")
		return
	}
	id := pbx.FirstCustomRingtone
	for _, c := range st.Custom {
		id = max(id, c.ID+1)
	}
	tok := make([]byte, 16)
	_, _ = rand.Read(tok)
	c := pbx.CustomRingtone{ID: id, Name: req.Name, File: ringtoneFile(id, req.Name), Token: hex.EncodeToString(tok), DurationMS: ms}
	dir := filepath.Join(s.ringtoneDir(), c.Token)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if err := os.WriteFile(filepath.Join(dir, c.File), audio, 0o640); err != nil {
		_ = os.RemoveAll(dir)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	st.Custom = append(st.Custom, c)
	if err := store.SetJSON(r.Context(), s.DB, pbx.RingtonesKey, st); err != nil {
		_ = os.RemoveAll(dir)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "ringtones.upload", c.Name)
	s.ringtonesGet(w, r)
}

func (s *Server) ringtoneDelete(w http.ResponseWriter, r *http.Request) {
	ringtoneMu.Lock()
	defer ringtoneMu.Unlock()
	st, err := pbx.LoadRingtones(r.Context(), s.DB)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	id := int(pathID(r))
	c := st.CustomByID(id)
	if c == nil {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	tok, name := c.Token, c.Name
	st.Forget(id)
	out := st.Custom[:0]
	for _, x := range st.Custom {
		if x.ID != id {
			out = append(out, x)
		}
	}
	st.Custom = out
	if err := store.SetJSON(r.Context(), s.DB, pbx.RingtonesKey, st); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	_ = os.RemoveAll(filepath.Join(s.ringtoneDir(), tok))
	s.audit(r, "ringtones.delete", name)
	s.Ast.Changed()
	s.ringtonesGet(w, r)
}

func (s *Server) ringtoneAudio(w http.ResponseWriter, r *http.Request) {
	st, _ := pbx.LoadRingtones(r.Context(), s.DB)
	c := st.CustomByID(int(pathID(r)))
	if c == nil {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeFile(w, r, filepath.Join(s.ringtoneDir(), c.Token, c.File))
}

// serveRingtone answers /prov/rt/<token>/<file> for phones (no credentials, like firmware).
func (s *Server) serveRingtone(w http.ResponseWriter, r *http.Request, ip string) {
	tok, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/prov/rt/"), "/")
	st, _ := pbx.LoadRingtones(r.Context(), s.DB)
	for _, c := range st.Custom {
		if c.Token == tok && c.File == name {
			f, err := os.Open(filepath.Join(s.ringtoneDir(), c.Token, c.File))
			if err != nil {
				break
			}
			defer f.Close()
			w.Header().Set("Content-Type", "audio/wav")
			w.Header().Del("Cache-Control")
			http.ServeContent(w, r, c.File, time.Time{}, f)
			return
		}
	}
	s.provLimit.Fail(ip)
	http.NotFound(w, r)
}

// provRingtones adds the ringtone tags and the next uploaded ringtone to download to a phone's
// configuration.
func (s *Server) provRingtones(ctx context.Context, in *provision.Input, scheme, host string) {
	if !ringtoneVendors[in.Phone.Vendor] {
		return
	}
	st, err := pbx.LoadRingtones(ctx, s.DB)
	if err != nil || !st.Enabled() {
		return
	}
	for _, t := range st.InUse() {
		rt := provision.Ringtone{Tag: pbx.RingtoneTag(t), Builtin: t}
		if c := st.CustomByID(t); c != nil {
			rt = provision.Ringtone{Tag: pbx.RingtoneTag(t), File: c.File}
		}
		in.Ringtones = append(in.Ringtones, rt)
	}
	// Uploaded ringtones in use, one per configuration fetch in turn.
	var files []*pbx.CustomRingtone
	for _, t := range st.InUse() {
		if c := st.CustomByID(t); c != nil {
			files = append(files, c)
		}
	}
	if len(files) > 0 {
		n := 0
		if v, ok := ringtoneTurn.Load(in.Phone.ID); ok {
			n = v.(int)
		}
		c := files[n%len(files)]
		in.RingtoneURL = fmt.Sprintf("%s://%s/prov/rt/%s/%s", scheme, host, c.Token, c.File)
	}
}

// ringtoneFetched moves a phone on to the next uploaded ringtone after it fetched its configuration.
func ringtoneFetched(phoneID int64) {
	n := 0
	if v, ok := ringtoneTurn.Load(phoneID); ok {
		n = v.(int)
	}
	ringtoneTurn.Store(phoneID, n+1)
}

// ringtonesResync tells every registered phone that plays ringtone tags to fetch its configuration.
// With uploaded ringtones in use it asks again for each further file (a phone takes one per fetch).
func (s *Server) ringtonesResync(w http.ResponseWriter, r *http.Request) {
	phones, err := s.PBX.Phones(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	st, _ := pbx.LoadRingtones(r.Context(), s.DB)
	files := 0
	for _, t := range st.InUse() {
		if st.CustomByID(t) != nil {
			files++
		}
	}
	sent, notSent := 0, 0
	var targets []pbx.Phone
	for i := range phones {
		p := &phones[i]
		if !ringtoneVendors[p.Vendor] {
			continue
		}
		if res, _ := s.notifyPhone(r.Context(), p, s.registeredAs(r.Context(), p)); res == resyncSent {
			sent++
			targets = append(targets, *p)
		} else {
			notSent++
		}
	}
	if files > 1 && len(targets) > 0 {
		go func() {
			ctx := context.Background()
			for range files - 1 {
				time.Sleep(45 * time.Second)
				for i := range targets {
					p := &targets[i]
					_, _ = s.notifyPhone(ctx, p, s.registeredAs(ctx, p))
				}
			}
		}()
	}
	s.audit(r, "ringtones.resync", "")
	writeJSON(w, http.StatusOK, map[string]int{"sent": sent, "notSent": notSent, "rounds": max(files, 1)})
}
