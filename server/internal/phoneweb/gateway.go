// Package phoneweb opens the own web interface of a provisioned phone from the admin portal,
// already signed in with the phone's admin password ("one click sign-in").
//
// Phones sit on the office network and the admin's browser often cannot reach them, and every brand
// signs in differently. So Kiestoon serves the phone's web interface through a gateway on its own
// port (8444 by default; a separate port because the phone's pages use absolute paths that would
// clash with the portal's own). The gateway:
//
//   - only opens after an admin asked for it in the portal: the portal hands out a one-time link
//     that is valid for a minute, and the gateway turns it into a short session cookie;
//   - forwards every request to that one phone and nothing else;
//   - answers Basic and Digest challenges itself (Snom, Fanvil, Cisco and others);
//   - adds a small script to the phone's pages that fills in and submits a sign-in form
//     (Yealink, Grandstream, Gigaset, Poly and other phones with a form), so the phone's own
//     page does the sign-in the way its firmware expects;
//   - keeps the phone's cookies apart from the portal's and never passes the portal's cookies on.
package phoneweb

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/tls"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// TokenTTL is how long the link from the portal can be used.
	TokenTTL = time.Minute
	// IdleTTL ends a session nobody used for this long.
	IdleTTL = 20 * time.Minute
	// MaxTTL ends every session after this long, however busy.
	MaxTTL = 4 * time.Hour
	// CookieName holds the gateway session.
	CookieName = "kiestoon_phoneweb"
	// cookiePrefix is put in front of the phone's own cookies, so they cannot overwrite or read the
	// portal's (cookies do not keep ports apart).
	cookiePrefix = "kpw_"
	// Base is the path of the gateway's own pages; everything else goes to the phone.
	Base = "/__kiestoon/"
	// maxInject is the largest HTML page the sign-in script is added to.
	maxInject = 8 << 20
	// maxReplay is the largest request body kept to send again after an authentication challenge.
	maxReplay = 1 << 20
)

//go:embed autologin.js
var autologinJS []byte

// Target is the phone a session opens.
type Target struct {
	PhoneID int64
	Label   string
	Vendor  string
	// Host is the phone's address, with a port when it does not use 80 / 443.
	Host string
	// Scheme is http or https.
	Scheme   string
	User     string
	Password string
}

type pending struct {
	t       Target
	expires time.Time
}

// Gateway serves the web interfaces of phones. Create it with New.
type Gateway struct {
	Log *slog.Logger
	// Transport reaches the phones; tests replace it.
	Transport http.RoundTripper
	// Dial is used to check that a phone answers; tests replace it.
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
	now  func() time.Time

	mu       sync.Mutex
	tokens   map[string]pending
	sessions map[string]*session
}

// New returns a gateway with a transport for phones: their certificates are self-signed, so they are
// not checked (the address comes from the phone's own provisioning request).
func New(log *slog.Logger) *Gateway {
	d := &net.Dialer{Timeout: 5 * time.Second}
	return &Gateway{
		Log: log,
		Transport: &http.Transport{
			DialContext:           d.DialContext,
			TLSClientConfig:       &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // phones have self-signed certificates
			ResponseHeaderTimeout: 2 * time.Minute,
			IdleConnTimeout:       30 * time.Second,
			MaxIdleConnsPerHost:   4,
		},
		Dial:     d.DialContext,
		now:      time.Now,
		tokens:   map[string]pending{},
		sessions: map[string]*session{},
	}
}

// ErrUnreachable means the phone answers on neither port 80 nor 443.
var ErrUnreachable = errors.New("phone unreachable")

// Probe finds out whether the phone's web interface answers on http (80) or https (443).
func (g *Gateway) Probe(ctx context.Context, host string) (string, error) {
	if _, _, err := net.SplitHostPort(host); err == nil {
		return "http", nil
	}
	for _, c := range []struct{ port, scheme string }{{"80", "http"}, {"443", "https"}} {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		conn, err := g.Dial(cctx, "tcp", net.JoinHostPort(host, c.port))
		cancel()
		if err == nil {
			conn.Close()
			return c.scheme, nil
		}
	}
	return "", ErrUnreachable
}

// Issue makes the one-time link for a phone. The portal sends the browser to Base+"start?t=<token>"
// on the gateway's port.
func (g *Gateway) Issue(t Target) string {
	tok := randomID()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.gc()
	g.tokens[tok] = pending{t: t, expires: g.now().Add(TokenTTL)}
	return tok
}

// gc drops expired links and sessions; g.mu is held.
func (g *Gateway) gc() {
	now := g.now()
	for k, p := range g.tokens {
		if now.After(p.expires) {
			delete(g.tokens, k)
		}
	}
	for k, s := range g.sessions {
		if s.expired(now) {
			delete(g.sessions, k)
		}
	}
}

func randomID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// session is one opened phone.
type session struct {
	target   Target
	clientIP string
	created  time.Time

	mu       sync.Mutex
	lastUse  time.Time
	scheme   string
	auth     *challenge
	nc       int
	attempts int
}

func (s *session) expired(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return now.Sub(s.lastUse) > IdleTTL || now.Sub(s.created) > MaxTTL
}

func (s *session) currentScheme() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scheme
}

func (s *session) setScheme(v string) {
	s.mu.Lock()
	s.scheme = v
	s.mu.Unlock()
}

type ctxKey struct{}

func sessionOf(r *http.Request) *session {
	s, _ := r.Context().Value(ctxKey{}).(*session)
	return s
}

// ServeHTTP serves the gateway's own pages and forwards everything else to the session's phone.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case Base + "start":
		g.start(w, r)
		return
	case Base + "autologin.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(autologinJS)
		return
	}
	sess := g.lookup(r)
	if sess == nil {
		g.page(w, r, http.StatusUnauthorized, "expired")
		return
	}
	switch r.URL.Path {
	case Base + "login":
		g.credentials(w, r, sess)
	case Base + "close":
		g.close(w, r)
	default:
		g.proxy(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, sess)), sess)
	}
}

// start turns the one-time link into a session.
func (g *Gateway) start(w http.ResponseWriter, r *http.Request) {
	tok := r.URL.Query().Get("t")
	g.mu.Lock()
	g.gc()
	p, ok := g.tokens[tok]
	delete(g.tokens, tok)
	var sid string
	if ok {
		now := g.now()
		sid = randomID()
		g.sessions[sid] = &session{target: p.t, clientIP: hostOf(r.RemoteAddr), created: now, lastUse: now, scheme: p.t.Scheme}
	}
	g.mu.Unlock()
	if !ok {
		g.page(w, r, http.StatusUnauthorized, "expired")
		return
	}
	// One phone at a time per browser: the cookie belongs to the gateway's address, not to a phone.
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: sid, Path: "/", HttpOnly: true, Secure: r.TLS != nil,
		SameSite: http.SameSiteLaxMode, MaxAge: int(MaxTTL.Seconds())})
	// Cookies of the phone opened before would belong to another phone.
	for _, c := range r.Cookies() {
		if strings.HasPrefix(c.Name, cookiePrefix) {
			http.SetCookie(w, &http.Cookie{Name: c.Name, Value: "", Path: "/", MaxAge: -1})
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (g *Gateway) lookup(r *http.Request) *session {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	s := g.sessions[c.Value]
	if s == nil {
		return nil
	}
	now := g.now()
	if s.expired(now) {
		delete(g.sessions, c.Value)
		return nil
	}
	// The link was opened by one browser; a stolen cookie does not work from elsewhere.
	if s.clientIP != hostOf(r.RemoteAddr) {
		return nil
	}
	s.mu.Lock()
	s.lastUse = now
	s.mu.Unlock()
	return s
}

func (g *Gateway) close(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		g.mu.Lock()
		delete(g.sessions, c.Value)
		g.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", HttpOnly: true, Secure: r.TLS != nil, MaxAge: -1})
	g.page(w, r, http.StatusOK, "closed")
}

// credentials gives the sign-in script the phone's user name and password. The script runs on the
// gateway's own origin; the custom header keeps other sites from reading it.
func (g *Gateway) credentials(w http.ResponseWriter, r *http.Request, s *session) {
	if r.Header.Get("X-Kiestoon-Phoneweb") != "1" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	s.mu.Lock()
	s.attempts++
	attempts := s.attempts
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"user": s.target.User, "password": s.target.Password, "vendor": s.target.Vendor,
		"label": s.target.Label, "attempt": attempts,
	})
}

func hostOf(addr string) string {
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	return addr
}

// ---- proxy ------------------------------------------------------------------

func (g *Gateway) proxy(w http.ResponseWriter, r *http.Request, s *session) {
	// Keep a small body so it can be sent again after an authentication challenge.
	if r.Body != nil && r.Body != http.NoBody && r.ContentLength >= 0 && r.ContentLength <= maxReplay {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxReplay+1))
		r.Body.Close()
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }
	}
	rp := &httputil.ReverseProxy{
		Rewrite:        func(pr *httputil.ProxyRequest) { g.rewrite(pr, s) },
		Transport:      &authTransport{base: g.Transport},
		ModifyResponse: func(resp *http.Response) error { return g.modify(resp, s) },
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if g.Log != nil {
				g.Log.Warn("phone web interface", "phone", s.target.PhoneID, "host", s.target.Host, "err", err)
			}
			g.page(w, r, http.StatusBadGateway, "unreachable")
		},
	}
	rp.ServeHTTP(w, r)
}

func (g *Gateway) rewrite(pr *httputil.ProxyRequest, s *session) {
	out := pr.Out
	scheme := s.currentScheme()
	out.URL.Scheme, out.URL.Host, out.Host = scheme, s.target.Host, s.target.Host
	// Only the phone's own cookies, without the prefix; never the portal's session.
	var keep []string
	for _, c := range pr.In.Cookies() {
		if name, ok := strings.CutPrefix(c.Name, cookiePrefix); ok && name != "" {
			keep = append(keep, (&http.Cookie{Name: name, Value: c.Value, Quoted: c.Quoted}).String())
		}
	}
	out.Header.Del("Cookie")
	if len(keep) > 0 {
		out.Header.Set("Cookie", strings.Join(keep, "; "))
	}
	out.Header.Del("Authorization")
	// Pages are changed on the way back; that needs them uncompressed (the phone is on the LAN).
	out.Header.Set("Accept-Encoding", "identity")
	// Some firmware checks that a form was posted from its own pages.
	origin := scheme + "://" + s.target.Host
	if out.Header.Get("Origin") != "" {
		out.Header.Set("Origin", origin)
	}
	if ref := out.Header.Get("Referer"); ref != "" {
		if u, err := url.Parse(ref); err == nil {
			out.Header.Set("Referer", origin+u.RequestURI())
		}
	}
	out.Header.Del("X-Forwarded-For")
	out.Header.Del("Forwarded")
}

func (g *Gateway) modify(resp *http.Response, s *session) error {
	h := resp.Header
	// Headers that would reach beyond the phone: pinning the whole host name to HTTPS would break the
	// portal on plain http, and Clear-Site-Data would sign the admin out of the portal.
	h.Del("Strict-Transport-Security")
	h.Del("Clear-Site-Data")
	h.Del("Content-Security-Policy")
	h.Del("Content-Security-Policy-Report-Only")
	h.Del("Alt-Svc")

	if loc := h.Get("Location"); loc != "" {
		h.Set("Location", g.rewriteLocation(loc, s))
	}
	secure := resp.Request != nil && resp.Request.Context().Value(tlsKey{}) == true
	if cs := h.Values("Set-Cookie"); len(cs) > 0 {
		h.Del("Set-Cookie")
		for _, raw := range cs {
			c, err := http.ParseSetCookie(raw)
			if err != nil {
				continue
			}
			c.Name = cookiePrefix + c.Name
			c.Domain = ""
			c.Secure = secure
			if c.Path == "" {
				c.Path = "/"
			}
			if v := c.String(); v != "" {
				h.Add("Set-Cookie", v)
			}
		}
	}
	if !isHTML(h.Get("Content-Type")) || resp.Body == nil || resp.Request.Method == http.MethodHead {
		return nil
	}
	if resp.ContentLength > maxInject {
		return nil
	}
	var rd io.Reader = resp.Body
	switch strings.ToLower(h.Get("Content-Encoding")) {
	case "", "identity":
	case "gzip":
		zr, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil
		}
		rd = zr
	default:
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(rd, maxInject+1))
	resp.Body.Close()
	if err != nil {
		return err
	}
	if len(body) <= maxInject {
		body = inject(stripHost(body, s.target.Host))
	}
	h.Del("Content-Encoding")
	h.Del("Content-Length")
	h.Set("Cache-Control", "no-store")
	resp.ContentLength = int64(len(body))
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return nil
}

// rewriteLocation keeps redirects to the phone inside the gateway. A redirect from http to https
// (or back) switches the session's scheme.
func (g *Gateway) rewriteLocation(loc string, s *session) string {
	u, err := url.Parse(loc)
	if err != nil || !u.IsAbs() {
		return loc
	}
	if !sameHost(u.Host, s.target.Host, u.Scheme) {
		return loc
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		s.setScheme(u.Scheme)
	}
	return u.RequestURI()
}

// sameHost reports whether a redirect points at the phone, on any of its ports (such as 80 -> 443).
func sameHost(a, b, scheme string) bool {
	ha, _ := splitHostDefault(a, scheme)
	hb, _ := splitHostDefault(b, scheme)
	return strings.EqualFold(ha, hb)
}

func splitHostDefault(hp, scheme string) (string, string) {
	if h, p, err := net.SplitHostPort(hp); err == nil {
		return h, p
	}
	if scheme == "https" {
		return strings.Trim(hp, "[]"), "443"
	}
	return strings.Trim(hp, "[]"), "80"
}

func isHTML(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.HasPrefix(ct, "text/html") || strings.HasPrefix(ct, "application/xhtml")
}

// stripHost turns absolute links to the phone into paths, so they stay inside the gateway.
func stripHost(body []byte, host string) []byte {
	for _, scheme := range []string{"https://", "http://"} {
		body = bytes.ReplaceAll(body, []byte(scheme+host+"/"), []byte("/"))
		body = bytes.ReplaceAll(body, []byte(scheme+host+`"`), []byte(`/"`))
		body = bytes.ReplaceAll(body, []byte(scheme+host+`'`), []byte(`/'`))
	}
	return body
}

var scriptTag = []byte(`<script src="` + Base + `autologin.js"></script>`)

// inject adds the sign-in script to a page: before </head>, else before </body>, else at the end.
func inject(body []byte) []byte {
	low := bytes.ToLower(body)
	for _, tag := range [][]byte{[]byte("</head>"), []byte("</body>")} {
		if i := bytes.Index(low, tag); i >= 0 {
			out := make([]byte, 0, len(body)+len(scriptTag))
			out = append(out, body[:i]...)
			out = append(out, scriptTag...)
			return append(out, body[i:]...)
		}
	}
	// A frameset page or a fragment loaded into another page: leave fragments alone.
	if bytes.Contains(low, []byte("<html")) || bytes.Contains(low, []byte("<frameset")) {
		return append(body, scriptTag...)
	}
	return body
}

// ---- own pages --------------------------------------------------------------

var pages = map[string]map[string][2]string{
	"en": {
		"expired":     {"This link has expired", "Open the phone again from the phone list in Kiestoon. Each link works once, for one minute."},
		"closed":      {"Phone closed", "The session with the phone's web interface has ended. You can close this tab."},
		"unreachable": {"The phone does not answer", "Kiestoon cannot reach the phone's web interface. Check that the phone is on and connected to the network."},
	},
	"nl": {
		"expired":     {"Deze link is verlopen", "Open de telefoon opnieuw vanuit de telefoonlijst in Kiestoon. Elke link werkt één keer, één minuut lang."},
		"closed":      {"Telefoon gesloten", "De sessie met de webinterface van de telefoon is beëindigd. Je kunt dit tabblad sluiten."},
		"unreachable": {"De telefoon antwoordt niet", "Kiestoon kan de webinterface van de telefoon niet bereiken. Controleer of de telefoon aan staat en verbonden is met het netwerk."},
	},
}

func (g *Gateway) page(w http.ResponseWriter, r *http.Request, status int, key string) {
	lang := "en"
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "nl") {
		lang = "nl"
	}
	t := pages[lang][key]
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	fmt.Fprintf(w, pageHTML, lang, html.EscapeString(t[0]), html.EscapeString(t[0]), html.EscapeString(t[1]))
}

const pageHTML = `<!doctype html><html lang="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s · Kiestoon</title><style>
:root{--bg:#f6f7fb;--card:#fff;--ink:#0f172a;--muted:#5b6478;--line:#e3e6ee;--accent:#0ea5e9}
@media (prefers-color-scheme:dark){:root{--bg:#070b14;--card:#0e1524;--ink:#e6edf7;--muted:#8a96ad;--line:#1c2638;--accent:#38bdf8}}
body{margin:0;min-height:100vh;display:grid;place-items:center;background:var(--bg);color:var(--ink);font:15px/1.5 Inter,system-ui,sans-serif;padding:16px}
.c{max-width:420px;background:var(--card);border:1px solid var(--line);border-radius:16px;padding:28px}
h1{font-size:18px;margin:0 0 8px}p{margin:0;color:var(--muted)}.b{margin-top:20px;font-size:12px;color:var(--accent);letter-spacing:.08em;text-transform:uppercase}
</style></head><body><div class="c"><h1>%s</h1><p>%s</p><div class="b">Kiestoon</div></div></body></html>`

// ---- serving ----------------------------------------------------------------

type tlsKey struct{}

// Handler is the gateway as an http.Handler that remembers whether the browser came over HTTPS, so
// the phone's cookies get the Secure flag only then.
func (g *Gateway) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			r = r.WithContext(context.WithValue(r.Context(), tlsKey{}, true))
		}
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		g.ServeHTTP(w, r)
	})
}
