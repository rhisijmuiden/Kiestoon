package phoneweb

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"
)

// Serve runs the gateway on addr until ctx ends. The port speaks both HTTPS and plain HTTP (the first
// byte of a connection tells them apart), so the portal can open it with the scheme it is on itself:
// a portal on https never sends the phone's password over plain http. tlsConf may be nil (HTTP only).
func (g *Gateway) Serve(ctx context.Context, addr string, tlsConf *tls.Config) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return g.ServeListener(ctx, l, tlsConf)
}

// ServeListener is Serve on a listener that is already open.
func (g *Gateway) ServeListener(ctx context.Context, l net.Listener, tlsConf *tls.Config) error {
	var err error
	plain, secure := newChanListener(l.Addr()), newChanListener(l.Addr())
	go func() {
		<-ctx.Done()
		l.Close()
	}()
	go func() {
		defer plain.Close()
		defer secure.Close()
		for {
			c, err := l.Accept()
			if err != nil {
				var ne net.Error
				if errors.As(err, &ne) && ne.Timeout() {
					continue
				}
				return
			}
			go sniff(c, plain, secure, tlsConf != nil)
		}
	}()
	srv := &http.Server{
		Handler:           g.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Firmware uploads through the phone's own page can be large.
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
		IdleTimeout:  2 * time.Minute,
	}
	errc := make(chan error, 2)
	go func() { errc <- srv.Serve(plain) }()
	if tlsConf != nil {
		go func() { errc <- srv.Serve(tls.NewListener(secure, tlsConf)) }()
	}
	select {
	case err = <-errc:
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
	if errors.Is(err, http.ErrServerClosed) || errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

// sniff hands a connection to the TLS or the plain server, after peeking at its first byte
// (0x16 starts a TLS handshake).
func sniff(c net.Conn, plain, secure *chanListener, tlsOK bool) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	br := bufio.NewReader(c)
	b, err := br.Peek(1)
	_ = c.SetReadDeadline(time.Time{})
	if err != nil {
		c.Close()
		return
	}
	pc := &peekedConn{Conn: c, r: br}
	if b[0] == 0x16 {
		if !tlsOK {
			c.Close()
			return
		}
		secure.push(pc)
		return
	}
	plain.push(pc)
}

type peekedConn struct {
	net.Conn
	r *bufio.Reader
}

func (p *peekedConn) Read(b []byte) (int, error) { return p.r.Read(b) }

// chanListener is a net.Listener fed by sniff.
type chanListener struct {
	addr net.Addr
	ch   chan net.Conn
	done chan struct{}
	once sync.Once
}

func newChanListener(a net.Addr) *chanListener {
	return &chanListener{addr: a, ch: make(chan net.Conn), done: make(chan struct{})}
}

func (l *chanListener) push(c net.Conn) {
	select {
	case l.ch <- c:
	case <-l.done:
		c.Close()
	}
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *chanListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *chanListener) Addr() net.Addr { return l.addr }
