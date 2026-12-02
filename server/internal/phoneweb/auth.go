package phoneweb

import (
	"crypto/md5" //nolint:gosec // HTTP Digest (RFC 7616) as phones speak it
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"strings"
)

// challenge is what the phone asked for in WWW-Authenticate.
type challenge struct {
	scheme string // basic or digest
	params map[string]string
}

// authTransport signs requests in for phones that use HTTP authentication (Basic or Digest) instead
// of a sign-in form. After the first challenge it answers up front, so the browser never sees one.
type authTransport struct {
	base http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s := sessionOf(req)
	if s == nil {
		return t.base.RoundTrip(req)
	}
	if h := s.authorization(req.Method, req.URL.RequestURI()); h != "" {
		req.Header.Set("Authorization", h)
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		return resp, err
	}
	if !s.learn(resp.Header.Values("WWW-Authenticate")) {
		return resp, nil
	}
	// Send the request again with the answer, when its body can be sent twice.
	retry := req.Clone(req.Context())
	if req.Body != nil && req.Body != http.NoBody {
		if req.GetBody == nil {
			return resp, nil
		}
		b, err := req.GetBody()
		if err != nil {
			return resp, nil
		}
		retry.Body = b
	}
	h := s.authorization(retry.Method, retry.URL.RequestURI())
	if h == "" {
		return resp, nil
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	retry.Header.Set("Authorization", h)
	return t.base.RoundTrip(retry)
}

// learn keeps the strongest challenge the phone offered. It reports whether there is one to answer.
func (s *session) learn(values []string) bool {
	var best *challenge
	for _, v := range values {
		for _, c := range parseChallenges(v) {
			if c.scheme == "digest" && digestHash(c.params["algorithm"]) == nil {
				continue
			}
			if best == nil || (c.scheme == "digest" && best.scheme == "basic") {
				best = c
			}
		}
	}
	if best == nil {
		return false
	}
	s.mu.Lock()
	s.auth, s.nc = best, 0
	s.mu.Unlock()
	return true
}

// authorization is the Authorization header for a request, or "" before the phone asked for one.
func (s *session) authorization(method, uri string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auth == nil {
		return ""
	}
	user, pass := s.target.User, s.target.Password
	if s.auth.scheme == "basic" {
		return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
	}
	p := s.auth.params
	newHash := digestHash(p["algorithm"])
	h := func(v string) string {
		x := newHash()
		x.Write([]byte(v))
		return hex.EncodeToString(x.Sum(nil))
	}
	realm, nonce := p["realm"], p["nonce"]
	cnonce := randomID()[:16]
	ha1 := h(user + ":" + realm + ":" + pass)
	if strings.HasSuffix(strings.ToLower(p["algorithm"]), "-sess") {
		ha1 = h(ha1 + ":" + nonce + ":" + cnonce)
	}
	ha2 := h(method + ":" + uri)
	var b strings.Builder
	fmt.Fprintf(&b, `Digest username="%s", realm="%s", nonce="%s", uri="%s"`, quote(user), quote(realm), quote(nonce), quote(uri))
	if alg := p["algorithm"]; alg != "" {
		fmt.Fprintf(&b, ", algorithm=%s", alg)
	}
	if qopAuth(p["qop"]) {
		s.nc++
		nc := fmt.Sprintf("%08x", s.nc)
		resp := h(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":auth:" + ha2)
		fmt.Fprintf(&b, `, response="%s", qop=auth, nc=%s, cnonce="%s"`, resp, nc, cnonce)
	} else {
		fmt.Fprintf(&b, `, response="%s"`, h(ha1+":"+nonce+":"+ha2))
	}
	if o, ok := p["opaque"]; ok {
		fmt.Fprintf(&b, `, opaque="%s"`, quote(o))
	}
	return b.String()
}

func qopAuth(v string) bool {
	for _, q := range strings.Split(v, ",") {
		if strings.EqualFold(strings.TrimSpace(q), "auth") {
			return true
		}
	}
	return false
}

func digestHash(alg string) func() hash.Hash {
	switch strings.TrimSuffix(strings.ToUpper(alg), "-SESS") {
	case "", "MD5":
		return md5.New
	case "SHA-256":
		return sha256.New
	}
	return nil
}

func quote(v string) string { return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) }

// parseChallenges reads a WWW-Authenticate value, which can hold several challenges:
// `Digest realm="a, b", nonce="x", qop="auth", Basic realm="y"`.
func parseChallenges(v string) []*challenge {
	var out []*challenge
	var cur *challenge
	i := 0
	for i < len(v) {
		for i < len(v) && (v[i] == ' ' || v[i] == ',' || v[i] == '\t') {
			i++
		}
		start := i
		for i < len(v) && v[i] != ' ' && v[i] != '=' && v[i] != ',' {
			i++
		}
		tok := v[start:i]
		if tok == "" {
			break
		}
		if i < len(v) && v[i] == '=' {
			// A parameter of the current challenge.
			i++
			var val string
			if i < len(v) && v[i] == '"' {
				i++
				var b strings.Builder
				for i < len(v) && v[i] != '"' {
					if v[i] == '\\' && i+1 < len(v) {
						i++
					}
					b.WriteByte(v[i])
					i++
				}
				i++
				val = b.String()
			} else {
				vs := i
				for i < len(v) && v[i] != ',' {
					i++
				}
				val = strings.TrimSpace(v[vs:i])
			}
			if cur != nil {
				cur.params[strings.ToLower(tok)] = val
			}
			continue
		}
		cur = &challenge{scheme: strings.ToLower(tok), params: map[string]string{}}
		if cur.scheme == "basic" || cur.scheme == "digest" {
			out = append(out, cur)
		}
	}
	return out
}
