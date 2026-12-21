// Package tunnel makes connections from a server the user owns, over SSH. Mail servers
// then see that server's address instead of this computer's.
package tunnel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	defaultPort       = "22"
	connectTimeout    = 15 * time.Second
	keepAliveInterval = 15 * time.Second
	// While the server is down, a long list must not wait for it once per address.
	retryInterval = 10 * time.Second
)

var (
	// ErrUnavailable means the user's server itself could not be used.
	ErrUnavailable = errors.New("your server could not be used")
	errDropped     = fmt.Errorf("%w: the connection was lost", ErrUnavailable)
	errAddress     = errors.New("your server must be written as user@host, such as root@verify.example.com")
)

// Tunnel is safe for concurrent use. It connects again by itself if the connection drops.
type Tunnel struct {
	target    target
	sshFolder string

	mu       sync.Mutex
	client   *ssh.Client
	failure  error
	failedAt time.Time
}

type target struct {
	user string
	host string // Includes the port.
}

// Validate checks how the server is written. It does not connect.
func Validate(address string) error {
	_, err := parse(address)
	return err
}

func parse(address string) (target, error) {
	user, host, _ := strings.Cut(address, "@")
	if user == "" || host == "" || strings.ContainsAny(address, " \t/\\") || strings.HasPrefix(host, "-") {
		return target{}, errAddress
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(strings.Trim(host, "[]"), defaultPort)
	}
	name, port, err := net.SplitHostPort(host)
	if err != nil || name == "" {
		return target{}, errAddress
	}
	if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
		return target{}, errAddress
	}
	return target{user: user, host: host}, nil
}

// Open connects to the server with the user's own SSH keys and list of known servers.
func Open(ctx context.Context, address string) (*Tunnel, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return open(ctx, address, filepath.Join(home, ".ssh"))
}

func open(ctx context.Context, address, sshFolder string) (*Tunnel, error) {
	target, err := parse(address)
	if err != nil {
		return nil, err
	}
	t := &Tunnel{target: target, sshFolder: sshFolder}
	return t, t.Connect(ctx)
}

// Connect makes sure the connection works now, and says why if it does not.
func (t *Tunnel) Connect(ctx context.Context) error {
	t.mu.Lock()
	client := t.client
	t.failure = nil
	t.mu.Unlock()
	if client != nil && !isAlive(client) {
		t.forget(client)
	}
	_, err := t.connected(ctx)
	return err
}

// Close ends the connection.
func (t *Tunnel) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.client != nil {
		t.client.Close()
	}
}

// DialContext connects to address from the user's server. A dropped SSH connection is
// often noticed only here, so it gets a second chance with a new one.
func (t *Tunnel) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := t.dial(ctx, network, address)
	if errors.Is(err, errDropped) {
		conn, err = t.dial(ctx, network, address)
	}
	return conn, err
}

func (t *Tunnel) dial(ctx context.Context, network, address string) (net.Conn, error) {
	client, err := t.connected(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := client.DialContext(ctx, network, address)
	if err == nil {
		return conn, nil
	}
	var refused *ssh.OpenChannelError
	if errors.As(err, &refused) || ctx.Err() != nil {
		return nil, err // The server works, but the address behind it does not.
	}
	t.forget(client)
	return nil, errDropped
}

func (t *Tunnel) connected(ctx context.Context) (*ssh.Client, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.client != nil {
		return t.client, nil
	}
	if t.failure != nil && time.Since(t.failedAt) < retryInterval {
		return nil, t.failure
	}
	client, err := t.connect(ctx)
	if err != nil {
		t.failure, t.failedAt = fmt.Errorf("%w: %w", ErrUnavailable, err), time.Now()
		return nil, t.failure
	}
	t.client, t.failure = client, nil
	go t.watch(client)
	return client, nil
}

func (t *Tunnel) connect(ctx context.Context) (*ssh.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	config, closeAgent, err := clientConfig(t.target, t.sshFolder)
	if err != nil {
		return nil, err
	}
	defer closeAgent()
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", t.target.host)
	if err != nil {
		return nil, fmt.Errorf("no answer from %s", t.target.host)
	}
	stopWatching := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopWatching()
	sshConn, channels, requests, err := ssh.NewClientConn(conn, t.target.host, config)
	if err != nil {
		conn.Close()
		return nil, explain(err)
	}
	return ssh.NewClient(sshConn, channels, requests), nil
}

// watch notices a dead connection, for example after the computer slept. Otherwise every
// check would wait for an answer that never comes.
func (t *Tunnel) watch(client *ssh.Client) {
	defer t.forget(client)
	ticker := time.NewTicker(keepAliveInterval)
	defer ticker.Stop()
	for range ticker.C {
		if !isAlive(client) {
			return
		}
	}
}

func isAlive(client *ssh.Client) bool {
	answered := make(chan error, 1)
	go func() {
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		answered <- err
	}()
	select {
	case err := <-answered:
		return err == nil
	case <-time.After(keepAliveInterval):
		return false
	}
}

func (t *Tunnel) forget(client *ssh.Client) {
	client.Close()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.client == client {
		t.client = nil
	}
}
