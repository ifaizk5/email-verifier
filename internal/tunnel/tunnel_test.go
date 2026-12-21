package tunnel

import (
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// sshServer forwards connections like a real SSH server.
type sshServer struct {
	address string
	hostKey ssh.Signer

	mu    sync.Mutex
	conns []net.Conn
}

func newKey(t *testing.T) (ed25519.PrivateKey, ssh.Signer) {
	t.Helper()
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return private, signer
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

func startServer(t *testing.T, accepted ssh.PublicKey) *sshServer {
	t.Helper()
	_, hostKey := newKey(t)
	config := &ssh.ServerConfig{PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if string(key.Marshal()) != string(accepted.Marshal()) {
			return nil, errors.New("unknown key")
		}
		return nil, nil
	}}
	config.AddHostKey(hostKey)
	listener := listen(t)
	server := &sshServer{address: listener.Addr().String(), hostKey: hostKey}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			server.mu.Lock()
			server.conns = append(server.conns, conn)
			server.mu.Unlock()
			go serve(conn, config)
		}
	}()
	t.Cleanup(server.dropAll)
	return server
}

func (s *sshServer) dropAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, conn := range s.conns {
		conn.Close()
	}
}

func serve(conn net.Conn, config *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for request := range channels {
		go forward(request)
	}
}

func forward(request ssh.NewChannel) {
	var wanted struct {
		Host       string
		Port       uint32
		OriginHost string
		OriginPort uint32
	}
	if err := ssh.Unmarshal(request.ExtraData(), &wanted); err != nil {
		return
	}
	target, err := net.DialTCP("tcp", nil, &net.TCPAddr{IP: net.ParseIP(wanted.Host), Port: int(wanted.Port)})
	if err != nil {
		request.Reject(ssh.ConnectionFailed, "refused")
		return
	}
	defer target.Close()
	channel, requests, err := request.Accept()
	if err != nil {
		return
	}
	defer channel.Close()
	go ssh.DiscardRequests(requests)
	go io.Copy(target, channel)
	io.Copy(channel, target)
}

func startGreeter(t *testing.T) string {
	t.Helper()
	listener := listen(t)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			io.WriteString(conn, "220 hello")
			conn.Close()
		}
	}()
	return listener.Addr().String()
}

// sshFolder holds a private key, and a known server unless known is nil.
func sshFolder(t *testing.T, private ed25519.PrivateKey, address string, known ssh.PublicKey) string {
	t.Helper()
	folder := t.TempDir()
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(folder, "id_ed25519"), pem.EncodeToMemory(block))
	if known != nil {
		write(t, filepath.Join(folder, "known_hosts"), []byte(knownhosts.Line([]string{address}, known)+"\n"))
	}
	return folder
}

func write(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func expectGreeting(t *testing.T, tunnel *Tunnel, address string) {
	t.Helper()
	conn, err := tunnel.DialContext(context.Background(), "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if greeting, err := io.ReadAll(conn); string(greeting) != "220 hello" {
		t.Errorf("got %q, %v", greeting, err)
	}
}

func TestConnectsThroughTheServerAndReconnects(t *testing.T) {
	private, signer := newKey(t)
	server := startServer(t, signer.PublicKey())
	folder := sshFolder(t, private, server.address, server.hostKey.PublicKey())
	tunnel, err := open(context.Background(), "me@"+server.address, folder)
	if err != nil {
		t.Fatal(err)
	}
	defer tunnel.Close()
	greeter := startGreeter(t)
	expectGreeting(t, tunnel, greeter)
	server.dropAll()
	expectGreeting(t, tunnel, greeter)

	closed := listen(t)
	closed.Close()
	if _, err := tunnel.DialContext(context.Background(), "tcp", closed.Addr().String()); err == nil || errors.Is(err, ErrUnavailable) {
		t.Errorf("got %v, want a refusal by the address and not by the server", err)
	}
}

func TestRefusesServersItCannotTrust(t *testing.T) {
	private, signer := newKey(t)
	otherPrivate, other := newKey(t)
	server := startServer(t, signer.PublicKey())
	real := server.hostKey.PublicKey()
	cases := map[string]struct {
		folder string
		want   string
	}{
		"unknown server": {sshFolder(t, private, server.address, nil), "not known"},
		"changed server": {sshFolder(t, private, server.address, other.PublicKey()), "identity has changed"},
		"refused key":    {sshFolder(t, otherPrivate, server.address, real), "did not accept"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := open(context.Background(), "me@"+server.address, test.folder)
			if !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestLockedKeyIsExplained(t *testing.T) {
	private, _ := newKey(t)
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "", []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	write(t, filepath.Join(folder, "id_ed25519"), pem.EncodeToMemory(block))
	if signers, isLocked := fileSigners(folder); len(signers) != 0 || !isLocked {
		t.Errorf("got %d keys, locked=%v", len(signers), isLocked)
	}
}

func TestValidate(t *testing.T) {
	for address, isValid := range map[string]bool{
		"root@verify.example.com": true, "me@example.com:2222": true, "me@192.0.2.1": true, "me@[2001:db8::1]:22": true,
		"": false, "example.com": false, "@example.com": false, "me@": false, "me@example.com:": false,
		"me@example.com:99999": false, "me@-oProxyCommand": false, "me@example.com rm": false,
	} {
		if err := Validate(address); (err == nil) != isValid {
			t.Errorf("%q: got %v", address, err)
		}
	}
}
