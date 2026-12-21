package verify

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
)

const probePrefix = "RCPT TO:<no-such-user-"

// fakeServer is a scripted mail server. Empty replies fall back to a normal server
// that accepts the recipient and rejects the random catch-all address.
type fakeServer struct {
	banner     string
	greeting   string
	extensions []string
	sender     string
	recipient  string
	probe      string
	requireTLS bool
	silent     bool

	mu       sync.Mutex
	commands []string
	sessions int
}

func (f *fakeServer) dial(ctx context.Context, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	f.mu.Lock()
	f.sessions++
	f.mu.Unlock()
	go f.serve(server)
	return client, nil
}

func (f *fakeServer) serve(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	isEncrypted := false
	if !f.silent {
		fmt.Fprintf(conn, "%s\r\n", or(f.banner, "220 ready"))
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		f.record(line)
		if f.silent {
			continue
		}
		if line == "STARTTLS" {
			fmt.Fprint(conn, "220 go ahead\r\n")
			conn = tls.Server(conn, testTLSConfig())
			reader = bufio.NewReader(conn)
			isEncrypted = true
			continue
		}
		if _, err := fmt.Fprintf(conn, "%s\r\n", f.answer(line, isEncrypted)); err != nil {
			return
		}
	}
}

func (f *fakeServer) answer(line string, isEncrypted bool) string {
	switch {
	case strings.HasPrefix(line, "EHLO"):
		return ehloReply(or(f.greeting, "hello"), f.extensions)
	case f.requireTLS && !isEncrypted:
		return "530 5.7.0 Must issue a STARTTLS command first"
	case strings.HasPrefix(line, "MAIL"):
		return or(f.sender, "250 2.1.0 ok")
	case strings.HasPrefix(line, probePrefix):
		return or(f.probe, "550 5.1.1 no such user")
	case strings.HasPrefix(line, "RCPT"):
		return or(f.recipient, "250 2.1.5 ok")
	default:
		return "250 ok"
	}
}

func (f *fakeServer) record(line string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commands = append(f.commands, line)
}

func (f *fakeServer) count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	total := 0
	for _, command := range f.commands {
		if strings.HasPrefix(command, prefix) {
			total++
		}
	}
	return total
}

func ehloReply(greeting string, extensions []string) string {
	lines := append([]string{greeting}, extensions...)
	for i := range lines {
		separator := "-"
		if i == len(lines)-1 {
			separator = " "
		}
		lines[i] = "250" + separator + lines[i]
	}
	return strings.Join(lines, "\r\n")
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

var testTLSConfig = sync.OnceValue(func() *tls.Config {
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	return &tls.Config{Certificates: server.TLS.Certificates}
})

type fakeResolver struct {
	mx    []*net.MX
	mxErr error
	ips   []netip.Addr
	ipErr error
	names []string

	mu      sync.Mutex
	lookups int
}

func (r *fakeResolver) LookupMX(context.Context, string) ([]*net.MX, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lookups++
	return r.mx, r.mxErr
}

func (r *fakeResolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return r.ips, r.ipErr
}

func (r *fakeResolver) LookupAddr(context.Context, string) ([]string, error) {
	return r.names, nil
}

func resolverFor(hosts ...string) *fakeResolver {
	resolver := &fakeResolver{}
	for i, host := range hosts {
		resolver.mx = append(resolver.mx, &net.MX{Host: host, Pref: uint16(i)})
	}
	return resolver
}

func newTestVerifier(t *testing.T, resolver Resolver, dial dialFunc) *Verifier {
	t.Helper()
	config := Config{Helo: "verify.example.org", Sender: "check@example.org", PerProvider: 1}
	verifier, err := newVerifier(config, resolver)
	if err != nil {
		t.Fatal(err)
	}
	verifier.prober.dial = dial
	return verifier
}
