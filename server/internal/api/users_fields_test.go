package api

import (
	"strconv"
	"testing"
)

// Every refusal of the user form names the field to fix, so the UI can mark it red.
func TestUserErrorsNameTheField(t *testing.T) {
	c, _ := adminClient(t)
	me := mustDo(t, c, "GET", "/api/me", nil, 200)
	user := me["user"].(map[string]any)
	id := int64(user["id"].(float64))

	cases := []struct {
		name, method, path string
		body               map[string]any
		code, field        string
	}{
		{"short password", "POST", "/api/users", map[string]any{"username": "beheer", "role": "admin", "enabled": true, "password": "kort"}, "weak_password", "password"},
		{"bad username", "POST", "/api/users", map[string]any{"username": "met spatie", "role": "user", "enabled": true}, "invalid_username", "username"},
		{"unknown role", "POST", "/api/users", map[string]any{"username": "rol", "role": "god", "enabled": true}, "invalid", "role"},
		{"own role", "PUT", "/api/users/" + strconv.FormatInt(id, 10), map[string]any{"username": user["username"], "role": "user", "enabled": true}, "cannot_change_self", "role"},
		{"disable self", "PUT", "/api/users/" + strconv.FormatInt(id, 10), map[string]any{"username": user["username"], "role": user["role"], "enabled": false}, "cannot_change_self", "enabled"},
	}
	for _, tc := range cases {
		code, body := c.do(tc.method, tc.path, tc.body)
		if code != 400 || body["error"] != tc.code || body["field"] != tc.field {
			t.Errorf("%s: %d %v, want %s on %s", tc.name, code, body, tc.code, tc.field)
		}
	}

	// An administrator with a password set by the admin can be created in one go.
	u := mustDo(t, c, "POST", "/api/users", map[string]any{"username": "beheer", "displayName": "Beheer", "role": "admin", "enabled": true,
		"password": "Gegenereerd-W8woord!"}, 200)
	if u["role"] != "admin" {
		t.Fatalf("admin not created: %v", u)
	}
}
