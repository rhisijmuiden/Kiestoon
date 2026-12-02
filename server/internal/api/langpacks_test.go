package api

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// A Dutch language pack for the Yealink T4xS: uploaded as the zip that is shared online, assigned to
// the models without Dutch on board, written into their configuration and served to the phone.
func TestYealinkDutchLanguagePack(t *testing.T) {
	c, s := adminClient(t)
	ctx := context.Background()
	if _, err := provision.Load(ctx, s.DB); err != nil {
		t.Fatal(err)
	}
	var set provision.Settings
	_ = store.GetJSON(ctx, s.DB, provision.SettingsKey, &set)
	set.Language = "nl"
	_ = store.SetJSON(ctx, s.DB, provision.SettingsKey, set)

	upload := func(name string, body []byte) (*http.Response, map[string]any) {
		req, _ := http.NewRequest("POST", c.url+"/api/language-packs/upload?vendor=yealink&language=nl&name="+name, bytes.NewReader(body))
		req.Header.Set("X-Kiestoon-Upload", "1")
		resp, err := c.hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		_ = jsonDecode(resp, &out)
		resp.Body.Close()
		return resp, out
	}
	// Not a language file.
	if resp, _ := upload("logo.png", []byte("\x89PNG....")); resp.StatusCode != 400 {
		t.Fatalf("png accepted: %d", resp.StatusCode)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for name, body := range map[string]string{
		"t46s/014.GUI.Dutch.lang":       "[ lang ]\n\"English\"=\"Nederlands\"\n\"Menu\"=\"Menu\"\n",
		"t46s/boot.png":                 "\x89PNG",
		"t46s/common.cfg":               "gui_lang.url=tftp://192.168.1.10/014.GUI.Dutch.lang\n",
		"__MACOSX/._014.GUI.Dutch.lang": "junk",
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	zw.Close()
	resp, p := upload("yealink-t46s-naar-nederlands.zip", zb.Bytes())
	if resp.StatusCode != 200 || p["gui"] != "014.GUI.Dutch.lang" || p["guiName"] != "Dutch" || p["web"] != "" || p["token"] != nil {
		t.Fatalf("upload: %d %v", resp.StatusCode, p)
	}
	if models := p["models"].([]any); len(models) != 6 || models[3] != "T42S" {
		t.Fatalf("models: %v", models)
	}

	t46 := &pbx.Phone{MAC: "805ec0a46001", Vendor: "yealink", Model: "T46S"}
	in, _ := s.provInput(ctx, t46, "10.0.0.1:8080", "http")
	cfg := provision.Yealink(in)
	pk := s.LangPacks.ForModel(ctx, "yealink", "T46S", "nl")
	url := "http://10.0.0.1:8080/prov/lang/" + pk.Token + "/014.GUI.Dutch.lang"
	for _, want := range []string{"gui_lang.url = " + url, "lang.gui = Dutch", "lang.wui = Dutch"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("T46S config: missing %q", want)
		}
	}
	// The phone fetches it without credentials; other names in the directory are not served.
	rec := httptest.NewRecorder()
	s.ProvisioningHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/prov/lang/"+pk.Token+"/014.GUI.Dutch.lang", nil))
	if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "[ lang ]") {
		t.Fatalf("download: %d %q", rec.Code, rec.Body.String())
	}
	for _, bad := range []string{"boot.png", "../../kiestoon.db", "common.cfg"} {
		rec = httptest.NewRecorder()
		s.ProvisioningHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/prov/lang/"+pk.Token+"/"+bad, nil))
		if rec.Code != 404 {
			t.Errorf("%s: %d", bad, rec.Code)
		}
	}

	// A model with Dutch on board gets no pack.
	in, _ = s.provInput(ctx, &pbx.Phone{MAC: "805ec0a54001", Vendor: "yealink", Model: "T54W"}, "10.0.0.1:8080", "http")
	if cfg := provision.Yealink(in); strings.Contains(cfg, "gui_lang.url") || !strings.Contains(cfg, "lang.gui = Dutch") {
		t.Errorf("T54W config:\n%s", cfg)
	}

	// A pack shared as a .txt (XXLNet) and a web pack: renamed to Yealink's custom slots. The newest
	// pack for a model wins.
	resp, p2 := upload("SIP-T46_lang-Dutch.txt", []byte("\xef\xbb\xbf[ lang ]\n\"English\"=\"Dutch(Dutch)\"\n"))
	if resp.StatusCode != 200 || p2["gui"] != "017.GUI.Dutch.lang" {
		t.Fatalf("txt upload: %d %v", resp.StatusCode, p2)
	}
	resp, p3 := upload("Dutch.js", []byte("var lang = {};"))
	if resp.StatusCode != 200 || p3["web"] != "14.Dutch.js" || p3["webName"] != "Dutch" || p3["gui"] != "" {
		t.Fatalf("js upload: %d %v", resp.StatusCode, p3)
	}
	mustDo(t, c, "PUT", "/api/language-packs/"+jsonID(p3["id"]), map[string]any{"models": []string{"NOPE"}}, 400)
	mustDo(t, c, "PUT", "/api/language-packs/"+jsonID(p3["id"]), map[string]any{"models": []string{"T46S"}}, 200)
	mustDo(t, c, "PUT", "/api/language-packs/"+jsonID(p2["id"]), map[string]any{"models": []string{"T41S"}}, 200)
	in, _ = s.provInput(ctx, t46, "10.0.0.1:8080", "http")
	if cfg := provision.Yealink(in); !strings.Contains(cfg, "wui_lang.url = ") || strings.Contains(cfg, "gui_lang.url") {
		t.Errorf("T46S with web pack:\n%s", cfg)
	}
	in, _ = s.provInput(ctx, &pbx.Phone{MAC: "805ec0a41001", Vendor: "yealink", Model: "T41S"}, "10.0.0.1:8080", "http")
	if cfg := provision.Yealink(in); !strings.Contains(cfg, "/017.GUI.Dutch.lang") {
		t.Errorf("T41S config:\n%s", cfg)
	}

	// English phones load no pack.
	set.Language = "en"
	_ = store.SetJSON(ctx, s.DB, provision.SettingsKey, set)
	in, _ = s.provInput(ctx, &pbx.Phone{MAC: "805ec0a41001", Vendor: "yealink", Model: "T41S"}, "10.0.0.1:8080", "http")
	if cfg := provision.Yealink(in); strings.Contains(cfg, "gui_lang.url") || !strings.Contains(cfg, "lang.gui = English") {
		t.Errorf("English T41S:\n%s", cfg)
	}

	list := mustDo(t, c, "GET", "/api/language-packs", nil, 200)
	if len(list["packs"].([]any)) != 3 {
		t.Fatalf("list: %v", list)
	}
	mustDo(t, c, "DELETE", "/api/language-packs/"+jsonID(p["id"]), map[string]any{}, 200)
	rec = httptest.NewRecorder()
	s.ProvisioningHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/prov/lang/"+pk.Token+"/014.GUI.Dutch.lang", nil))
	if rec.Code != 404 {
		t.Fatalf("deleted pack still served: %d", rec.Code)
	}
}
