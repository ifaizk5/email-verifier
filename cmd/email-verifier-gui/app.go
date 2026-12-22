package main

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ifaizk5/email-verifier/internal/confirm"
	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/tunnel"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

// App holds the methods the window can call.
type App struct {
	ctx          context.Context
	emit         func(event string, payload any)
	store        *history.Store
	retryDelay   time.Duration
	settingsPath string
	mail         mailSetup

	detecting  sync.Mutex
	connection *Connection
	server     string
	tunnel     *tunnel.Tunnel

	running sync.WaitGroup

	mu       sync.Mutex
	settings Settings
	cancel   context.CancelFunc
	current  *history.Session
	verifier *verify.Verifier
	config   verify.Config
}

func newApp(folder string) (*App, error) {
	store, err := history.NewStore(filepath.Join(folder, "history"))
	if err != nil {
		return nil, err
	}
	settingsPath := filepath.Join(folder, "settings.json")
	settings, err := loadSettings(settingsPath)
	if err != nil {
		return nil, err
	}
	return &App{
		store: store, retryDelay: verify.RetryDelay, settingsPath: settingsPath, settings: settings,
		mail: mailSetup{
			server: confirm.Gmail,
			timing: confirm.DefaultTiming,
			log:    confirm.Log{Path: filepath.Join(folder, "emailed.json")},
			path:   filepath.Join(folder, "mailbox.bin"),
		},
	}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.emit = func(event string, payload any) { runtime.EventsEmit(ctx, event, payload) }
}

// shutdown waits for a stopped check to save the results it already has.
func (a *App) shutdown(context.Context) {
	a.Stop()
	a.running.Wait()
	// If a detection is still running, closing the program ends its connection too.
	if a.detecting.TryLock() {
		defer a.detecting.Unlock()
		a.closeTunnel()
	}
}

// Info is what the window needs once, when it opens.
type Info struct {
	Version  string                        `json:"version"`
	Statuses map[verify.Status]string      `json:"statuses"`
	Reasons  map[string]verify.Explanation `json:"reasons"`
	Terms    map[string]string             `json:"terms"`
}

// Info returns the version and the shared explanations.
func (a *App) Info() Info {
	return Info{Version: version, Statuses: verify.Statuses, Reasons: verify.Reasons, Terms: verify.Terms}
}
