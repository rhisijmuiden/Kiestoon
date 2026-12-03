package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	"github.com/rhisijmuiden/kiestoon/server/internal/asterisk"
	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/phoneweb"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
)

// Phone admin passwords: provisioning replaces the factory password of a phone's own web interface
// (admin / admin). By default every phone gets its own generated password; the provisioning
// settings can switch to one shared password for all phones. Admins look a password up in the
// phone list; every look is written to the audit log.

const adminPasswordLen = 14

func (s *Server) adminPasswordRoutes(mux *http.ServeMux, admin func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /api/phones/{id}/admin-password", admin(s.phoneAdminPasswordGet))
	mux.Handle("POST /api/phones/{id}/admin-password", admin(s.phoneAdminPasswordNew))
}

// phoneAdminPassword returns the phone's own password, making one the first time.
func (s *Server) phoneAdminPassword(ctx context.Context, id int64) (string, string, error) {
	pw, at, err := s.PBX.AdminPassword(ctx, id)
	if err != nil || pw != "" {
		return pw, at, err
	}
	pw = pbx.GenerateSecret(adminPasswordLen)
	at, err = s.PBX.SetAdminPassword(ctx, id, pw)
	return pw, at, err
}

// adminPasswordFor is the password a phone gets in its configuration.
func (s *Server) adminPasswordFor(ctx context.Context, set provision.Settings, id int64) (string, error) {
	if set.AdminPasswordMode == provision.AdminShared {
		return set.AdminPassword, nil
	}
	pw, _, err := s.phoneAdminPassword(ctx, id)
	return pw, err
}

type adminPasswordView struct {
	User     string `json:"user"`
	Password string `json:"password"`
	Mode     string `json:"mode"`
	// Applied: the configuration the phone fetched last held this password.
	Applied   bool   `json:"applied"`
	AppliedAt string `json:"appliedAt"`
	LastIP    string `json:"lastIp"`
}

func (s *Server) adminPasswordView(ctx context.Context, p *pbx.Phone) (adminPasswordView, error) {
	set, err := provision.Load(ctx, s.DB)
	if err != nil {
		return adminPasswordView{}, err
	}
	pw, err := s.adminPasswordFor(ctx, set, p.ID)
	if err != nil {
		return adminPasswordView{}, err
	}
	v := adminPasswordView{User: provision.WebUser(p.Vendor), Password: pw, Mode: set.AdminPasswordMode, LastIP: p.LastIP}
	if s.PBX.AdminPasswordReceived(ctx, p.ID, pw) {
		v.Applied, v.AppliedAt = true, p.LastSeenAt
	}
	return v, nil
}

func (s *Server) phoneAdminPasswordGet(w http.ResponseWriter, r *http.Request) {
	p, err := s.PBX.Phone(r.Context(), pathID(r))
	if err != nil {
		s.saveErr(w, err)
		return
	}
	v, err := s.adminPasswordView(r.Context(), p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "phone.admin_password_viewed", fmt.Sprintf("%s %s", p.MAC, p.Label))
	writeJSON(w, http.StatusOK, v)
}

// phoneAdminPasswordNew gives a phone a new password (only when every phone has its own).
func (s *Server) phoneAdminPasswordNew(w http.ResponseWriter, r *http.Request) {
	p, err := s.PBX.Phone(r.Context(), pathID(r))
	if err != nil {
		s.saveErr(w, err)
		return
	}
	set, err := provision.Load(r.Context(), s.DB)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if set.AdminPasswordMode == provision.AdminShared {
		writeErr(w, http.StatusBadRequest, "admin_password_shared")
		return
	}
	if _, err := s.PBX.SetAdminPassword(r.Context(), p.ID, pbx.GenerateSecret(adminPasswordLen)); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.audit(r, "phone.admin_password_changed", fmt.Sprintf("%s %s", p.MAC, p.Label))
	v, err := s.adminPasswordView(r.Context(), p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// ---- one-click sign-in --------------------------------------------------------

type phoneWebLink struct {
	// Port is the gateway's port; the portal opens it on its own host name and scheme.
	Port int    `json:"port"`
	Path string `json:"path"`
	// Applied is false when the phone may not have the provisioned password yet.
	Applied bool `json:"applied"`
}

// phoneWebSession opens the phone's own web interface through the gateway, signed in with its admin
// password. It answers with a one-time link (valid for a minute) and writes the opening to the audit log.
func (s *Server) phoneWebSession(w http.ResponseWriter, r *http.Request) {
	if s.PhoneWeb == nil {
		writeErr(w, http.StatusConflict, "phoneweb_off")
		return
	}
	p, err := s.PBX.Phone(r.Context(), pathID(r))
	if err != nil {
		s.saveErr(w, err)
		return
	}
	host := strings.TrimSpace(p.LastIP)
	if host == "" {
		writeErr(w, http.StatusConflict, "phone_never_seen")
		return
	}
	// The address comes from the phone's last provisioning request, which anyone with the shared
	// provisioning password can make. Only open it when the phone is registered from that address
	// too: a registration needs the extension's SIP password and its source address cannot be faked.
	regs := s.phoneRegisteredAddrs(r.Context(), p)
	if len(regs) == 0 {
		writeErr(w, http.StatusConflict, "phone_not_registered")
		return
	}
	if !sameAddr(host, regs) {
		s.audit(r, "phone.web_refused", fmt.Sprintf("%s %s: provisioned from %s, registered from %s", p.MAC, p.Label, host, strings.Join(regs, ", ")))
		writeErr(w, http.StatusConflict, "phone_address_mismatch")
		return
	}
	v, err := s.adminPasswordView(r.Context(), p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	scheme, err := s.PhoneWeb.Probe(r.Context(), host)
	if errors.Is(err, phoneweb.ErrUnreachable) {
		writeErr(w, http.StatusBadGateway, "phone_unreachable")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	tok := s.PhoneWeb.Issue(phoneweb.Target{PhoneID: p.ID, Label: p.Label, Vendor: p.Vendor, Host: host, Scheme: scheme,
		User: v.User, Password: v.Password})
	s.audit(r, "phone.web_opened", fmt.Sprintf("%s %s (%s)", p.MAC, p.Label, host))
	writeJSON(w, http.StatusOK, phoneWebLink{Port: listenPort(s.Cfg.PhoneWebListen, 8444), Path: phoneweb.Base + "start?t=" + tok, Applied: v.Applied})
}

// phoneRegisteredAddrs are the addresses the phone's extensions are registered from now. Asterisk
// rewrites the contact to the source address of the REGISTER (rewrite_contact=yes).
func (s *Server) phoneRegisteredAddrs(ctx context.Context, p *pbx.Phone) []string {
	contacts := s.contacts
	if contacts == nil {
		if s.Live == nil {
			return nil
		}
		contacts = func(ctx context.Context) []asterisk.Contact { return s.Live.Get(ctx).Contacts }
	}
	ids := append([]int64{}, p.Lines...)
	for _, id := range []*int64{p.ActiveExtensionID(), p.ExtensionID} {
		if id != nil {
			ids = append(ids, *id)
		}
	}
	numbers := map[string]bool{}
	for _, id := range ids {
		if e, err := s.PBX.Extension(ctx, id); err == nil {
			numbers[e.Number] = true
		}
	}
	out := []string{}
	for _, c := range contacts(ctx) {
		if !numbers[c.Endpoint] || strings.EqualFold(c.Status, "Unavailable") {
			continue
		}
		if h := contactHost(c.URI); h != "" {
			out = append(out, h)
		}
	}
	return out
}

// contactHost is the host of a SIP contact such as "sip:101@192.168.1.50:5060;transport=udp".
func contactHost(uri string) string {
	u, _, _ := strings.Cut(uri, ";")
	u = strings.TrimPrefix(strings.TrimPrefix(u, "sips:"), "sip:")
	if _, after, ok := strings.Cut(u, "@"); ok {
		u = after
	}
	if strings.HasPrefix(u, "[") {
		if end := strings.Index(u, "]"); end > 0 {
			return u[1:end]
		}
		return ""
	}
	h, _, _ := strings.Cut(u, ":")
	return h
}

// sameAddr reports whether host is one of addrs (IP addresses compared as addresses).
func sameAddr(host string, addrs []string) bool {
	a, err := netip.ParseAddr(host)
	for _, v := range addrs {
		if b, err2 := netip.ParseAddr(v); err == nil && err2 == nil {
			if a.Unmap() == b.Unmap() {
				return true
			}
		} else if strings.EqualFold(host, v) {
			return true
		}
	}
	return false
}
