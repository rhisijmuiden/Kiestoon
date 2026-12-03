package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/sso"
)

// An e-mail address from an identity provider never links an administrator account by itself.
func TestSSOLinkAdmin(t *testing.T) {
	_, s := adminClient(t)
	ctx := context.Background()
	p := &sso.Provider{ID: 7, Name: "Keycloak", DefaultRole: "user", RoleMap: []sso.RoleMapping{{Group: "pbx-admins", Role: "admin"}}}
	linked := func() bool {
		u, err := s.Auth.UserBySSO(ctx, p.ID, "sub-1")
		return err == nil && u.Username == "admin"
	}
	try := func(id *sso.Identity) string {
		rec := httptest.NewRecorder()
		s.ssoComplete(rec, httptest.NewRequest("GET", "/api/auth/sso/callback", nil), p, id)
		return rec.Header().Get("Location")
	}

	// Unverified address: not linked.
	if loc := try(&sso.Identity{Subject: "sub-1", Email: "admin", EmailUnverified: true}); linked() || strings.Contains(loc, "sso_link_admin") {
		t.Fatalf("unverified address linked (%s)", loc)
	}
	// Verified address but no administrator group: refused.
	if loc := try(&sso.Identity{Subject: "sub-1", Email: "admin"}); linked() || !strings.Contains(loc, "sso_link_admin") {
		t.Fatalf("admin linked without admin group (%s)", loc)
	}
	// The provider makes this person an administrator: linked.
	try(&sso.Identity{Subject: "sub-1", Email: "admin", Groups: []string{"pbx-admins"}})
	if !linked() {
		t.Fatal("admin with admin group not linked")
	}
}
