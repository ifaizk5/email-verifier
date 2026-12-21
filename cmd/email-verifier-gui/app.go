package main

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

// App holds the methods the window can call.
type App struct {
	ctx          context.Context
	emit         func(event string, payload any)
	store        *history.Store
	settingsPath string

	detecting sync.Mutex
	network   *verify.Network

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
	return &App{store: store, settingsPath: settingsPath, settings: settings}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.emit = func(event string, payload any) { runtime.EventsEmit(ctx, event, payload) }
}

// shutdown waits for a stopped check to save the results it already has.
func (a *App) shutdown(context.Context) {
	a.Stop()
	a.running.Wait()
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

// Network reports what this connection allows. It detects once, then reuses the answer.
func (a *App) Network() verify.Network {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	if a.network == nil {
		network := verify.DetectNetwork(a.ctx)
		a.network = &network
	}
	return *a.network
}

// RetryNetwork detects the connection again.
func (a *App) RetryNetwork() verify.Network {
	a.detecting.Lock()
	a.network = nil
	a.detecting.Unlock()
	return a.Network()
}
