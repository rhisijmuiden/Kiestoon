package api

import (
	"net/http"
	"testing"
)

// A new user saved from the form (which also sends id 0) is created, and every rejected value
// names its field so the form can mark it.
func TestSaveUserNamesTheField(t *testing.T) {
	c, _ := adminClient(t)
	base := func() map[string]any {
		return map[string]any{"id": 0, "username": "piket.dienst", "displayName": "Piket Dienst", "email": "", "role": "user",
			"extensionId": nil, "language": "nl", "enabled": true, "password": "abcdefghijkl12"}
	}
	if code, body := c.do("POST", "/api/users", base()); code != http.StatusOK || body["username"] != "piket.dienst" {
		t.Fatalf("new user from form: %d %v", code, body)
	}
	cases := []struct {
		key   string
		value any
		err   string
		field string
	}{
		{"username", "piket dienst", "invalid_username", "username"},
		{"email", "not-an-address", "invalid_email", "email"},
		{"role", "boss", "invalid", "role"},
		{"password", "short", "weak_password", "password"},
		{"extensionId", "abc", "invalid", "extensionId"},
	}
	for _, tc := range cases {
		in := base()
		in["username"] = "user." + tc.key
		in[tc.key] = tc.value
		code, body := c.do("POST", "/api/users", in)
		if code != http.StatusBadRequest || body["error"] != tc.err || body["field"] != tc.field {
			t.Errorf("%s=%v: %d %v", tc.key, tc.value, code, body)
		}
	}
	if code, body := c.do("POST", "/api/users", "not an object"); code != http.StatusBadRequest || body["message"] == "" {
		t.Errorf("unreadable body has no explanation: %d %v", code, body)
	}
}
