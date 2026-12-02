package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
)

func TestRingtones(t *testing.T) {
	c, s := adminClient(t)
	mustDo(t, c, "PUT", "/api/ringtones", map[string]any{"internal": 9, "external": 0, "numbers": map[string]int{}}, 400)
	mustDo(t, c, "PUT", "/api/ringtones", map[string]any{"internal": 1, "external": 0, "numbers": map[string]int{"020 555 1234": 101}}, 400)

	// Upload a ringtone, then use it for a number.
	mustDo(t, c, "POST", "/api/ringtones/custom", map[string]any{"name": "", "audio": testWAV()}, 400)
	mustDo(t, c, "POST", "/api/ringtones/custom", map[string]any{"name": "Service", "audio": "bm90IGF1ZGlv"}, 400)
	got := mustDo(t, c, "POST", "/api/ringtones/custom", map[string]any{"name": "Service lijn!", "audio": testWAV()}, 200)
	custom := got["settings"].(map[string]any)["custom"].([]any)
	if len(custom) != 1 || custom[0].(map[string]any)["file"] != "kt101-Service-lijn.wav" {
		t.Fatalf("custom: %v", custom)
	}
	mustDo(t, c, "PUT", "/api/ringtones", map[string]any{"internal": 4, "external": 2,
		"numbers": map[string]int{"020 555 1234": 101, "0205551250": 6}, "custom": []any{}}, 200)
	st, _ := pbx.LoadRingtones(context.Background(), s.DB)
	if len(st.Custom) != 1 || st.Numbers["0205551234"] != 101 {
		t.Fatalf("saved: %+v", st)
	}

	// Provisioning: the tags in use and the uploaded file to download.
	ph := &pbx.Phone{ID: 7, MAC: "001565abcdef", Vendor: "yealink", Model: "T54W"}
	in, _ := s.provInput(context.Background(), ph, "10.0.0.1:8080", "http")
	want := []provision.Ringtone{{Tag: "kt-ring2", Builtin: 2}, {Tag: "kt-ring4", Builtin: 4}, {Tag: "kt-ring6", Builtin: 6}, {Tag: "kt-ring101", File: "kt101-Service-lijn.wav"}}
	if len(in.Ringtones) != len(want) {
		t.Fatalf("ringtones: %+v", in.Ringtones)
	}
	for i := range want {
		if in.Ringtones[i] != want[i] {
			t.Errorf("ringtone %d: %+v", i, in.Ringtones[i])
		}
	}
	tok := st.Custom[0].Token
	if in.RingtoneURL != "http://10.0.0.1:8080/prov/rt/"+tok+"/kt101-Service-lijn.wav" {
		t.Fatalf("url: %s", in.RingtoneURL)
	}
	rec := httptest.NewRecorder()
	s.ProvisioningHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/prov/rt/"+tok+"/kt101-Service-lijn.wav", nil))
	if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "RIFF") {
		t.Fatalf("download: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.ProvisioningHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/prov/rt/"+tok+"/../../kiestoon.db", nil))
	if rec.Code != 404 {
		t.Fatalf("traversal: %d", rec.Code)
	}
	// Other brands get nothing yet.
	in, _ = s.provInput(context.Background(), &pbx.Phone{MAC: "000413aabbcc", Vendor: "snom", Model: "D735"}, "10.0.0.1:8080", "http")
	if len(in.Ringtones) != 0 {
		t.Error("snom got ringtones")
	}

	// Deleting the upload: the number follows external again.
	mustDo(t, c, "DELETE", "/api/ringtones/custom/101", map[string]any{}, 200)
	st, _ = pbx.LoadRingtones(context.Background(), s.DB)
	if len(st.Custom) != 0 || st.Numbers["0205551234"] != 0 || st.Numbers["0205551250"] != 6 {
		t.Fatalf("after delete: %+v", st)
	}
	if _, ok := st.Numbers["0205551234"]; ok {
		t.Error("deleted ringtone still on the number")
	}
}
