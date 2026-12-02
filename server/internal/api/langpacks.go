package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/rhisijmuiden/kiestoon/server/internal/langpack"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
)

// Custom phone language packs: Dutch for phones whose firmware has no Dutch on board (Yealink T4xS).

func (s *Server) langPackRoutes(mux *http.ServeMux, admin func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /api/language-packs", admin(s.langPackList))
	mux.Handle("POST /api/language-packs/upload", admin(s.langPackUpload))
	mux.Handle("PUT /api/language-packs/{id}", admin(s.langPackSave))
	mux.Handle("DELETE /api/language-packs/{id}", admin(s.langPackDelete))
}

// langPackBase is the download address of language packs, on the host the phone used.
func (s *Server) langPackBase(scheme, host string) string {
	return fmt.Sprintf("%s://%s/prov/lang/", scheme, host)
}

// provLangPack is the language pack a phone loads for its language, if one is assigned to its model.
func (s *Server) provLangPack(ctx context.Context, in *provision.Input, scheme, host string) {
	p := s.LangPacks.ForModel(ctx, in.Phone.Vendor, in.Phone.Model, in.Settings.Lang())
	if p == nil {
		return
	}
	base := s.langPackBase(scheme, host) + p.Token + "/"
	if p.GUI != "" {
		in.LangPack.GUIURL, in.LangPack.GUIName = base+p.GUI, p.GUIName()
	}
	if p.Web != "" {
		in.LangPack.WebURL, in.LangPack.WebName = base+p.Web, p.WebName()
		if p.Note != "" {
			in.LangPack.NoteURL = base + p.Note
		}
	}
}

// serveLangPack answers /prov/lang/<token>/<file> without credentials, like firmware.
func (s *Server) serveLangPack(w http.ResponseWriter, r *http.Request, ip string) {
	tok, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/prov/lang/"), "/")
	p := s.LangPacks.Path(tok, name)
	if p == "" {
		s.provLimit.Fail(ip)
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	s.Log.Info("language pack download", "file", name, "ip", ip)
	http.ServeContent(w, r, name, st.ModTime(), f)
}

type langPackView struct {
	langpack.Pack
	GUIName string `json:"guiName"`
	WebName string `json:"webName"`
}

func view(p langpack.Pack) langPackView {
	p.Token = ""
	return langPackView{Pack: p, GUIName: p.GUIName(), WebName: p.WebName()}
}

func (s *Server) langPackList(w http.ResponseWriter, r *http.Request) {
	list, err := s.LangPacks.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	out := make([]langPackView, len(list))
	for i, p := range list {
		out[i] = view(p)
	}
	writeJSON(w, http.StatusOK, map[string]any{"packs": out, "vendors": langpack.Vendors, "needsPack": provision.LangPackModels})
}

// langPackUpload takes the file as the request body: POST /api/language-packs/upload?vendor=…&language=…&name=…
// The new pack is assigned at once to the models of that vendor that have no such language on board.
func (s *Server) langPackUpload(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	vendor, lang, name := q.Get("vendor"), q.Get("language"), q.Get("name")
	if lang == "" {
		lang = "nl"
	}
	r.Body = http.MaxBytesReader(w, r.Body, langpack.MaxSize)
	p, err := s.LangPacks.Add(r.Context(), vendor, lang, name, r.Body, provision.LangPackModels[vendor])
	if err != nil {
		switch err.Error() {
		case "vendor":
			fieldErr(w, "vendor")
		case "language":
			fieldErr(w, "language")
		case "not_a_language_pack", "empty", "too_large":
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid", "field": "file", "message": err.Error()})
		default:
			s.Log.Warn("language pack upload", "err", err)
			code, status := uploadErrCode(err)
			writeJSON(w, status, map[string]string{"error": code, "message": err.Error()})
		}
		return
	}
	s.audit(r, "langpack.added", fmt.Sprintf("%s %s %s %s", p.Vendor, p.Language, p.GUI, p.Web))
	writeJSON(w, http.StatusOK, view(*p))
}

func (s *Server) langPackSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Models []string `json:"models"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid")
		return
	}
	p, err := s.LangPacks.Update(r.Context(), pathID(r), req.Models, func(vendor, model string) bool { return provision.FindModel(vendor, model) != nil })
	switch {
	case errors.Is(err, langpack.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not_found")
		return
	case err != nil && err.Error() == "models":
		fieldErr(w, "models")
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "langpack.saved", fmt.Sprintf("%d %v", p.ID, p.Models))
	writeJSON(w, http.StatusOK, view(*p))
}

func (s *Server) langPackDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.LangPacks.Delete(r.Context(), pathID(r)); err != nil {
		if errors.Is(err, langpack.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "not_found")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "langpack.deleted", r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
