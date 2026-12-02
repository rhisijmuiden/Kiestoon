package phoneweb

import (
	"context"
	"crypto/md5" //nolint:gosec // test of HTTP Digest
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func md5hex(s string) string {
	h := md5.Sum([]byte(s)) //nolint:gosec
	return hex.EncodeToString(h[:])
}

// open starts a gateway in front of phone and opens it like the portal does.
func open(t *testing.T, phone *httptest.Server, user, pass string) (*Gateway, *httptest.Server, *http.Client) {
	t.Helper()
	g := New(nil)
	gw := httptest.NewServer(g.Handler())
	t.Cleanup(gw.Close)
	u, _ := url.Parse(phone.URL)
	tok := g.Issue(Target{PhoneID: 1, Label: "Desk", Vendor: "yealink", Host: u.Host, Scheme: "http", User: user, Password: pass})
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	// The portal's own session cookie lives on the same host name (cookies ignore ports).
	gwURL, _ := url.Parse(gw.URL)
	jar.SetCookies(gwURL, []*http.Cookie{{Name: "kiestoon_session", Value: "portal-secret", Path: "/"}})
	resp, err := c.Get(gw.URL + Base + "start?t=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("start: %d", resp.StatusCode)
	}
	return g, gw, c
}

func get(t *testing.T, c *http.Client, u string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", u, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

func TestFormPhone(t *testing.T) {
	var gotCookie, gotOrigin string
	phone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			gotCookie = r.Header.Get("Cookie")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "abc", Path: "/", Domain: "10.0.0.5"})
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<html><head><title>Phone</title></head><body><form><input name=u><input type=password name=p></form><a href="http://%s/servlet">x</a></body></html>`, r.Host)
		case "/servlet":
			gotCookie, gotOrigin = r.Header.Get("Cookie"), r.Header.Get("Origin")
			http.Redirect(w, r, "http://"+r.Host+"/home", http.StatusFound)
		case "/home":
			fmt.Fprint(w, "home")
		}
	}))
	defer phone.Close()
	_, gw, c := open(t, phone, "admin", "s3cret")

	resp, body := get(t, c, gw.URL+"/")
	if !strings.Contains(body, `<script src="/__kiestoon/autologin.js"></script></head>`) {
		t.Fatalf("script not added: %s", body)
	}
	if strings.Contains(body, phone.Listener.Addr().String()) || !strings.Contains(body, `href="/servlet"`) {
		t.Fatalf("absolute link kept: %s", body)
	}
	if resp.Header.Get("Strict-Transport-Security") != "" {
		t.Fatal("HSTS passed on")
	}
	if strings.Contains(gotCookie, "portal-secret") || strings.Contains(gotCookie, CookieName) {
		t.Fatalf("portal cookies sent to the phone: %q", gotCookie)
	}
	gwURL, _ := url.Parse(gw.URL)
	var phoneCookie *http.Cookie
	for _, ck := range c.Jar.Cookies(gwURL) {
		if ck.Name == "JSESSIONID" {
			t.Fatal("phone cookie without prefix")
		}
		if ck.Name == cookiePrefix+"JSESSIONID" {
			phoneCookie = ck
		}
	}
	if phoneCookie == nil || phoneCookie.Value != "abc" {
		t.Fatalf("phone cookie: %v", c.Jar.Cookies(gwURL))
	}

	// The phone gets its own cookie back, without the prefix; a redirect to itself stays in the gateway.
	req, _ := http.NewRequest("GET", gw.URL+"/servlet", nil)
	req.Header.Set("Origin", gw.URL)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if gotCookie != "JSESSIONID=abc" {
		t.Fatalf("cookie to phone: %q", gotCookie)
	}
	if gotOrigin != "http://"+phone.Listener.Addr().String() {
		t.Fatalf("origin: %q", gotOrigin)
	}
	if string(b) != "home" || resp.Request.URL.Host != gwURL.Host {
		t.Fatalf("redirect left the gateway: %s %s", resp.Request.URL, b)
	}

	// The script gets the credentials, but only with its header.
	if r, _ := get(t, c, gw.URL+Base+"login"); r.StatusCode != http.StatusForbidden {
		t.Fatalf("login without header: %d", r.StatusCode)
	}
	if _, body := get(t, c, gw.URL+Base+"login", "X-Kiestoon-Phoneweb", "1"); !strings.Contains(body, `"password":"s3cret"`) || !strings.Contains(body, `"user":"admin"`) {
		t.Fatalf("credentials: %s", body)
	}
	if r, body := get(t, c, gw.URL+Base+"autologin.js"); r.StatusCode != 200 || !strings.Contains(body, "findLogin") {
		t.Fatal("script")
	}

	// Closing ends the session.
	get(t, c, gw.URL+Base+"close")
	if r, _ := get(t, c, gw.URL+"/"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("after close: %d", r.StatusCode)
	}
}

func TestDigestPhone(t *testing.T) {
	const realm, nonce = "Snom", "n0nce"
	var posted string
	phone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		ok := false
		if strings.HasPrefix(h, "Digest ") {
			cs := parseChallenges(h)
			if len(cs) == 1 {
				p := cs[0].params
				ha1 := md5hex("admin:" + realm + ":pw")
				ha2 := md5hex(r.Method + ":" + p["uri"])
				want := md5hex(ha1 + ":" + nonce + ":" + p["nc"] + ":" + p["cnonce"] + ":auth:" + ha2)
				ok = p["response"] == want && p["uri"] == r.URL.RequestURI() && p["opaque"] == "op"
			}
		}
		if !ok {
			w.Header().Set("WWW-Authenticate", `Digest realm="`+realm+`", qop="auth,auth-int", nonce="`+nonce+`", opaque="op", algorithm=MD5`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == "POST" {
			b, _ := io.ReadAll(r.Body)
			posted = string(b)
		}
		fmt.Fprint(w, "welcome")
	}))
	defer phone.Close()
	_, gw, c := open(t, phone, "admin", "pw")
	if r, body := get(t, c, gw.URL+"/index.htm?x=1"); r.StatusCode != 200 || body != "welcome" {
		t.Fatalf("digest: %d %s", r.StatusCode, body)
	}
	// The next request answers up front; a form post is sent again after a new challenge.
	resp, err := c.Post(gw.URL+"/settings.htm", "application/x-www-form-urlencoded", strings.NewReader("a=1"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || posted != "a=1" {
		t.Fatalf("post: %d %q", resp.StatusCode, posted)
	}
}

func TestBasicPhone(t *testing.T) {
	phone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "admin" || p != "pw" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Fanvil"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer phone.Close()
	_, gw, c := open(t, phone, "admin", "pw")
	if r, body := get(t, c, gw.URL+"/"); r.StatusCode != 200 || body != "ok" {
		t.Fatalf("basic: %d %s", r.StatusCode, body)
	}
}

func TestLinkOnceAndExpiry(t *testing.T) {
	phone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "phone") }))
	defer phone.Close()
	g := New(nil)
	now := time.Now()
	g.now = func() time.Time { return now }
	gw := httptest.NewServer(g.Handler())
	defer gw.Close()
	u, _ := url.Parse(phone.URL)
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	tok := g.Issue(Target{Host: u.Host, Scheme: "http"})
	if r, _ := get(t, noRedirect, gw.URL+Base+"start?t="+tok); r.StatusCode != http.StatusSeeOther {
		t.Fatalf("first use: %d", r.StatusCode)
	}
	if r, _ := get(t, noRedirect, gw.URL+Base+"start?t="+tok); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("second use: %d", r.StatusCode)
	}
	tok = g.Issue(Target{Host: u.Host, Scheme: "http"})
	now = now.Add(TokenTTL + time.Second)
	if r, _ := get(t, noRedirect, gw.URL+Base+"start?t="+tok); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired link: %d", r.StatusCode)
	}
	// Without a session nothing reaches the phone.
	if r, body := get(t, noRedirect, gw.URL+"/"); r.StatusCode != http.StatusUnauthorized || strings.Contains(body, "phone") && !strings.Contains(body, "Kiestoon") {
		t.Fatalf("no session: %d", r.StatusCode)
	}
	// A session ends after IdleTTL.
	tok = g.Issue(Target{Host: u.Host, Scheme: "http"})
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	get(t, c, gw.URL+Base+"start?t="+tok)
	if _, body := get(t, c, gw.URL+"/"); body != "phone" {
		t.Fatalf("session: %s", body)
	}
	now = now.Add(IdleTTL + time.Second)
	if r, _ := get(t, c, gw.URL+"/"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("idle session: %d", r.StatusCode)
	}
}

func TestParseChallenges(t *testing.T) {
	cs := parseChallenges(`Digest realm="a, b", nonce="x\"y", qop="auth", Basic realm="z"`)
	if len(cs) != 2 || cs[0].params["realm"] != "a, b" || cs[0].params["nonce"] != `x"y` || cs[1].scheme != "basic" || cs[1].params["realm"] != "z" {
		t.Fatalf("%+v %+v", cs[0], cs[1])
	}
}

func TestInject(t *testing.T) {
	for in, want := range map[string]string{
		"<HTML><HEAD></HEAD></HTML>":         `<HTML><HEAD>` + string(scriptTag) + `</HEAD></HTML>`,
		"<html><body>x</body></html>":        `<html><body>x` + string(scriptTag) + `</body></html>`,
		"<frameset></frameset>":              "<frameset></frameset>" + string(scriptTag),
		"<div>fragment loaded by ajax</div>": "<div>fragment loaded by ajax</div>",
	} {
		if got := string(inject([]byte(in))); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

// The port answers HTTPS and plain HTTP.
func TestServeBothSchemes(t *testing.T) {
	phone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "phone") }))
	defer phone.Close()
	g := New(nil)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cert := httptest.NewTLSServer(nil)
	tc := cert.TLS.Clone()
	cert.Close()
	go g.ServeListener(ctx, l, tc)
	addr := l.Addr().String()

	if r, _ := get(t, http.DefaultClient, "http://"+addr+"/"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("http: %d", r.StatusCode)
	}
	insecure := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} //nolint:gosec
	r, _ := get(t, insecure, "https://"+addr+"/")
	if r.StatusCode != http.StatusUnauthorized || r.TLS == nil {
		t.Fatalf("https: %d", r.StatusCode)
	}
}
