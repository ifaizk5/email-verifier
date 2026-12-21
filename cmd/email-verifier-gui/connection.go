package main

import (
	"errors"

	"github.com/ifaizk5/email-verifier/internal/tunnel"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

// Connection is what full checks connect with. Problem says why the user's server failed.
type Connection struct {
	verify.Network
	Problem string `json:"problem"`
}

// Network reports what the current connection allows. It detects once, then reuses the
// answer until the user picks another server.
func (a *App) Network() Connection {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	return *a.detect()
}

// RetryNetwork detects the connection again.
func (a *App) RetryNetwork() Connection {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	a.connection = nil
	return *a.detect()
}

// complete fills in what the user left empty. A server the user chose is never skipped
// silently, because checks from here would reveal this computer's address instead.
func (a *App) complete(config verify.Config) (verify.Config, error) {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	connection := a.detect()
	if connection.Problem != "" {
		return config, errors.New(connection.Problem)
	}
	config.Dialer = a.dialer()
	return connection.Complete(config), nil
}

// detect needs the detecting lock.
func (a *App) detect() *Connection {
	server := a.Settings().Server
	if a.connection != nil && a.server == server {
		return a.connection
	}
	if a.server != server {
		a.closeTunnel()
		a.server = server
	}
	a.connection = &Connection{}
	if err := a.openTunnel(); err != nil {
		a.connection.Problem = err.Error()
		return a.connection
	}
	a.connection.Network = verify.DetectNetwork(a.ctx, a.dialer())
	return a.connection
}

func (a *App) openTunnel() error {
	if a.server == "" {
		return nil
	}
	if a.tunnel != nil {
		return a.tunnel.Connect(a.ctx)
	}
	opened, err := tunnel.Open(a.ctx, a.server)
	if err != nil {
		return err
	}
	a.tunnel = opened
	return nil
}

func (a *App) closeTunnel() {
	if a.tunnel != nil {
		a.tunnel.Close()
		a.tunnel = nil
	}
}

// dialer returns a plain nil without a tunnel: a nil *Tunnel inside the interface would not be nil.
func (a *App) dialer() verify.Dialer {
	if a.tunnel == nil {
		return nil
	}
	return a.tunnel
}
