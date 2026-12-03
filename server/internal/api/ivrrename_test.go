package api

import (
	"fmt"
	"testing"
)

// A voice menu can be renamed on its own, names stay unique, and the flow is kept.
func TestIVRRename(t *testing.T) {
	c, _ := adminClient(t)
	body := func(name string) map[string]any {
		return map[string]any{"name": name, "options": []map[string]any{{"digit": "1", "destination": map[string]string{"type": "hangup"}}},
			"timeoutDestination": map[string]string{"type": "hangup"}}
	}
	a := mustDo(t, c, "POST", "/api/pbx/ivrs", body("IJRB V2"), 200)
	mustDo(t, c, "POST", "/api/pbx/ivrs", body("Sales"), 200)
	id := fmt.Sprint(a["id"])

	// Same name (any case) as another menu is refused, both on create and on rename.
	if out := mustDo(t, c, "POST", "/api/pbx/ivrs", body("sales"), 400); out["field"] != "name" || out["error"] != "duplicate" {
		t.Fatalf("duplicate create: %v", out)
	}
	if out := mustDo(t, c, "PATCH", "/api/pbx/ivrs/"+id+"/name", map[string]string{"name": " SALES "}, 400); out["field"] != "name" {
		t.Fatalf("duplicate rename: %v", out)
	}
	if out := mustDo(t, c, "PATCH", "/api/pbx/ivrs/"+id+"/name", map[string]string{"name": "   "}, 400); out["error"] != "required" {
		t.Fatalf("empty rename: %v", out)
	}
	mustDo(t, c, "PATCH", "/api/pbx/ivrs/999/name", map[string]string{"name": "Nope"}, 404)

	// A real rename keeps the menu's steps.
	out := mustDo(t, c, "PATCH", "/api/pbx/ivrs/"+id+"/name", map[string]string{"name": "  Main menu  "}, 200)
	if out["name"] != "Main menu" || len(out["options"].([]any)) != 1 {
		t.Fatalf("rename: %v", out)
	}
	// Saving the menu with its own name again (even only a case change) is fine.
	mustDo(t, c, "PUT", "/api/pbx/ivrs/"+id, body("Main menu"), 200)
	mustDo(t, c, "PUT", "/api/pbx/ivrs/"+id, body("MAIN MENU"), 200)
}
