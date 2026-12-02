// Package langpack keeps custom phone language packs: translations a phone loads when its firmware
// has no built-in language for the phone system's caller language. The Yealink T4xS series (T41S,
// T42S, T46S, T48S) has no Dutch on board, so a Dutch pack is loaded through gui_lang.url.
//
// The list lives in the setting "language_packs"; the files in <data>/langpacks/<token>/. Phones
// download them from /prov/lang/<token>/<file> without credentials, like firmware: a language pack
// holds no secrets and the long random token keeps the list private.
package langpack

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// MaxSize is the largest upload. A Yealink pack is a few hundred kB; a zip with boot files a few MB.
const MaxSize = 32 << 20

// maxFile is the largest single language file Kiestoon keeps.
const maxFile = 4 << 20

const settingKey = "language_packs"

// Vendors are the vendors whose phones load custom language packs through their configuration.
var Vendors = []string{"yealink"}

// Pack is a stored language pack: the phone screen file, the web interface file, or both.
type Pack struct {
	ID       int64    `json:"id"`
	Vendor   string   `json:"vendor"`
	Language string   `json:"language"` // the caller language it is used for: nl
	Models   []string `json:"models"`
	// GUI is the phone screen file ("017.GUI.Dutch.lang"); Web the web interface file ("14.Dutch.js")
	// and Note its help texts ("14.Dutch_note.xml"). "" when the upload had none.
	GUI     string `json:"gui"`
	Web     string `json:"web"`
	Note    string `json:"note"`
	Size    int64  `json:"size"`
	Source  string `json:"source"` // name of the uploaded file
	Token   string `json:"token,omitempty"`
	Created string `json:"createdAt"`
}

// GUIName is the language name the phone lists for the screen file ("Dutch" for 017.GUI.Dutch.lang):
// the value of lang.gui.
func (p Pack) GUIName() string {
	if m := reGUI.FindStringSubmatch(p.GUI); m != nil {
		return m[1]
	}
	return ""
}

// WebName is the language name of the web interface file (lang.wui).
func (p Pack) WebName() string {
	if m := reWeb.FindStringSubmatch(p.Web); m != nil {
		return m[1]
	}
	return ""
}

// Store manages the packs.
type Store struct {
	DB  *sql.DB
	Dir string
	mu  sync.Mutex
}

// ErrNotFound is returned for an unknown pack.
var ErrNotFound = errors.New("not found")

// Yealink names: X.GUI.<name>.lang for the screen (custom packs from 017 up), X.<name>.js for the web
// interface and X.<name>_note.xml for its help texts (custom from 14 up). The group is the name.
var (
	reGUI   = regexp.MustCompile(`^[0-9]{3}\.GUI\.([A-Za-z][A-Za-z0-9_]{0,30})\.lang$`)
	reWeb   = regexp.MustCompile(`^[0-9]{1,3}\.([A-Za-z][A-Za-z0-9_]{0,30})\.js$`)
	reNote  = regexp.MustCompile(`^[0-9]{1,3}\.([A-Za-z][A-Za-z0-9_]{0,30})_note\.xml$`)
	reToken = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

// languageName is the name a pack gets when its file does not follow the vendor's naming.
var languageName = map[string]string{"nl": "Dutch", "en": "English"}

// List returns all packs, newest first.
func (s *Store) List(ctx context.Context) ([]Pack, error) {
	var list []Pack
	if err := store.GetJSON(ctx, s.DB, settingKey, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []Pack{}
	}
	for i := range list {
		if list[i].Models == nil {
			list[i].Models = []string{}
		}
	}
	slices.SortFunc(list, func(a, b Pack) int { return int(b.ID - a.ID) })
	return list, nil
}

func (s *Store) save(ctx context.Context, list []Pack) error {
	return store.SetJSON(ctx, s.DB, settingKey, list)
}

// Get returns one pack.
func (s *Store) Get(ctx context.Context, id int64) (*Pack, error) {
	list, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, ErrNotFound
}

// ForModel returns the newest pack for a phone model and caller language, or nil.
func (s *Store) ForModel(ctx context.Context, vendor, model, lang string) *Pack {
	list, err := s.List(ctx)
	if err != nil {
		return nil
	}
	for i := range list {
		p := list[i]
		if p.Vendor == vendor && p.Language == lang && slices.Contains(p.Models, model) {
			return &p
		}
	}
	return nil
}

// Update sets the models of a pack. valid reports whether a model exists.
func (s *Store) Update(ctx context.Context, id int64, models []string, valid func(vendor, model string) bool) (*Pack, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID != id {
			continue
		}
		clean := []string{}
		for _, m := range models {
			if !valid(list[i].Vendor, m) {
				return nil, errors.New("models")
			}
			if !slices.Contains(clean, m) {
				clean = append(clean, m)
			}
		}
		list[i].Models = clean
		if err := s.save(ctx, list); err != nil {
			return nil, err
		}
		return &list[i], nil
	}
	return nil, ErrNotFound
}

// Delete removes a pack and its files.
func (s *Store) Delete(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.List(ctx)
	if err != nil {
		return err
	}
	for i := range list {
		if list[i].ID == id {
			if reToken.MatchString(list[i].Token) {
				_ = os.RemoveAll(filepath.Join(s.Dir, list[i].Token))
			}
			return s.save(ctx, slices.Delete(list, i, i+1))
		}
	}
	return ErrNotFound
}

// Path is the file on disk of a download request (token and file name from the URL), or "".
func (s *Store) Path(token, name string) string {
	if !reToken.MatchString(token) || !(reGUI.MatchString(name) || reWeb.MatchString(name) || reNote.MatchString(name)) {
		return ""
	}
	p := filepath.Join(s.Dir, token, name)
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	return p
}

// file is one language file found in an upload.
type file struct {
	kind string // gui, web, note
	name string
	data []byte
}

// classify tells what a file in an upload is, by its name and content. Yealink screen packs start
// with "[ lang ]" (also when they are shared as .txt), web packs are JavaScript, note packs XML.
func classify(name string, data []byte) string {
	base := strings.ToLower(filepath.Base(name))
	head := bytes.TrimPrefix(data[:min(len(data), 512)], []byte("\xef\xbb\xbf"))
	head = bytes.TrimLeft(head, " \t\r\n")
	switch {
	case strings.HasSuffix(base, "_note.xml"):
		return "note"
	case strings.HasSuffix(base, ".js"):
		return "web"
	case strings.HasSuffix(base, ".lang"):
		return "gui"
	case strings.HasSuffix(base, ".txt") && bytes.HasPrefix(head, []byte("[")) && bytes.Contains(head, []byte("lang")):
		return "gui"
	}
	return ""
}

// filesIn reads the language files from an upload: one file, or a zip holding them (the zips that
// are shared online often hold boot logos and a sample configuration too; those are skipped).
func filesIn(name string, data []byte) ([]file, error) {
	if !strings.HasSuffix(strings.ToLower(name), ".zip") {
		if k := classify(name, data); k != "" {
			return []file{{k, filepath.Base(name), data}}, nil
		}
		return nil, errors.New("not_a_language_pack")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errors.New("not_a_language_pack")
	}
	var out []file
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || f.UncompressedSize64 > maxFile || strings.HasPrefix(filepath.Base(f.Name), ".") || strings.Contains(f.Name, "__MACOSX") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxFile+1))
		rc.Close()
		if err != nil || len(b) > maxFile {
			continue
		}
		if k := classify(f.Name, b); k != "" {
			out = append(out, file{k, filepath.Base(f.Name), b})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("not_a_language_pack")
	}
	return out, nil
}

// storedName is the name a file is kept and served under: the vendor's naming when it follows it,
// otherwise a custom slot (017 for the screen, 14 for the web interface) with the language's name.
func storedName(kind, name, lang string) string {
	ln := languageName[lang]
	switch kind {
	case "gui":
		if reGUI.MatchString(name) {
			return name
		}
		return "017.GUI." + ln + ".lang"
	case "web":
		if reWeb.MatchString(name) {
			return name
		}
		return "14." + ln + ".js"
	case "note":
		if reNote.MatchString(name) {
			return name
		}
		return "14." + ln + "_note.xml"
	}
	return ""
}

func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Add stores an upload: a .lang (or a .txt starting with "[ lang ]"), a .js, a _note.xml, or a zip
// holding them. models are the phone models it is for at once (may be empty).
func (s *Store) Add(ctx context.Context, vendor, lang, name string, r io.Reader, models []string) (*Pack, error) {
	if !slices.Contains(Vendors, vendor) {
		return nil, errors.New("vendor")
	}
	if _, ok := languageName[lang]; !ok {
		return nil, errors.New("language")
	}
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSize {
		return nil, errors.New("too_large")
	}
	if len(data) == 0 {
		return nil, errors.New("empty")
	}
	files, err := filesIn(name, data)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tok := newToken()
	dir := filepath.Join(s.Dir, tok)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	src := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if len(src) > 120 {
		src = src[:120]
	}
	p := Pack{Vendor: vendor, Language: lang, Models: []string{}, Token: tok, Source: src, Created: time.Now().UTC().Format(time.RFC3339)}
	for _, f := range files {
		n := storedName(f.kind, f.name, lang)
		var slot *string
		switch f.kind {
		case "gui":
			slot = &p.GUI
		case "web":
			slot = &p.Web
		case "note":
			slot = &p.Note
		}
		if *slot != "" {
			continue // the first file of each kind counts
		}
		if err := os.WriteFile(filepath.Join(dir, n), f.data, 0o640); err != nil {
			return nil, err
		}
		*slot = n
		p.Size += int64(len(f.data))
	}
	if p.GUI == "" && p.Web == "" {
		return nil, errors.New("not_a_language_pack")
	}
	list, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		p.ID = max(p.ID, o.ID)
	}
	p.ID++
	for _, m := range models {
		if !slices.Contains(p.Models, m) {
			p.Models = append(p.Models, m)
		}
	}
	if err := s.save(ctx, append(list, p)); err != nil {
		return nil, err
	}
	ok = true
	return &p, nil
}
