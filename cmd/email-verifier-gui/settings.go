package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/tunnel"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

const (
	maxPerProvider = 5
	maxWorkers     = 100
)

var (
	themes        = []string{"system", "light", "dark"}
	exportFormats = []string{"csv", "txt", "json"}
)

// Settings are the user's choices. Every one has a working default.
type Settings struct {
	Theme            string `json:"theme"`
	ExportFormat     string `json:"exportFormat"`
	KeepHistory      bool   `json:"keepHistory"`
	SidebarCollapsed bool   `json:"sidebarCollapsed"`
	QuickOnly        bool   `json:"quickOnly"`
	Hostname         string `json:"hostname"`
	Sender           string `json:"sender"`
	PerProvider      int    `json:"perProvider"`
	Workers          int    `json:"workers"`
	Server           string `json:"server"`
	RetryBusy        bool   `json:"retryBusy"`
}

func defaultSettings() Settings {
	return Settings{
		Theme: "system", ExportFormat: "csv", KeepHistory: true,
		PerProvider: 1, Workers: verify.DefaultWorkers, RetryBusy: true,
	}
}

// loadSettings falls back to the defaults when the file is missing or damaged,
// because a bad settings file must not stop the app from opening.
func loadSettings(path string) (Settings, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultSettings(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	settings := defaultSettings()
	if json.Unmarshal(content, &settings) != nil || settings.validate() != nil {
		return defaultSettings(), nil
	}
	return settings, nil
}

func (s Settings) config() verify.Config {
	return verify.Config{Helo: s.Hostname, Sender: s.Sender, Fast: s.QuickOnly, PerProvider: s.PerProvider}
}

func (s Settings) validate() error {
	if !slices.Contains(themes, s.Theme) || !slices.Contains(exportFormats, s.ExportFormat) {
		return errors.New("unknown theme or export format")
	}
	if s.PerProvider > maxPerProvider {
		return fmt.Errorf("connections per provider can be at most %d", maxPerProvider)
	}
	if s.Workers < 1 || s.Workers > maxWorkers {
		return fmt.Errorf("addresses at the same time must be between 1 and %d", maxWorkers)
	}
	if s.Server != "" {
		if err := tunnel.Validate(s.Server); err != nil {
			return err
		}
	}
	return s.config().Validate()
}

// Settings returns the current settings.
func (a *App) Settings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

// SaveSettings checks and stores new settings. They apply from the next check.
func (a *App) SaveSettings(settings Settings) (Settings, error) {
	settings.Hostname = strings.TrimSpace(settings.Hostname)
	settings.Sender = strings.TrimSpace(settings.Sender)
	settings.Server = strings.TrimSpace(settings.Server)
	if err := settings.validate(); err != nil {
		return a.Settings(), err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil && settings.Server != a.settings.Server {
		return a.settings, errors.New("wait for the current check to finish, or stop it, before changing the server")
	}
	if err := history.WriteJSON(a.settingsPath, settings); err != nil {
		return a.settings, fmt.Errorf("settings could not be saved: %w", err)
	}
	a.settings = settings
	return settings, nil
}
