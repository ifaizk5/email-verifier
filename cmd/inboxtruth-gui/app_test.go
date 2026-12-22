package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	app, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app.ctx = context.Background()
	app.emit = func(string, any) {}
	return app
}

func TestSettingsAreKeptAndChecked(t *testing.T) {
	app := newTestApp(t)
	settings := app.Settings()
	settings.Theme, settings.Hostname = "dark", " verify.example.com "
	if _, err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadSettings(app.settingsPath)
	if err != nil || loaded.Theme != "dark" || loaded.Hostname != "verify.example.com" {
		t.Errorf("got %+v, %v", loaded, err)
	}
	for name, change := range map[string]func(*Settings){
		"hostname":    func(s *Settings) { s.Hostname = "not a host" },
		"server":      func(s *Settings) { s.Server = "nobody" },
		"sender":      func(s *Settings) { s.Sender = "nobody" },
		"theme":       func(s *Settings) { s.Theme = "pink" },
		"connections": func(s *Settings) { s.PerProvider = 0 },
		"workers":     func(s *Settings) { s.Workers = maxWorkers + 1 },
	} {
		bad := loaded
		change(&bad)
		if _, err := app.SaveSettings(bad); err == nil {
			t.Errorf("a bad %s was accepted", name)
		}
	}
}

func TestDamagedSettingsFallBackToDefaults(t *testing.T) {
	app := newTestApp(t)
	if err := os.WriteFile(app.settingsPath, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if settings, err := loadSettings(app.settingsPath); err != nil || settings != defaultSettings() {
		t.Errorf("got %+v, %v", settings, err)
	}
}

// Unreadable entries need no network, so this covers the whole flow offline.
func TestCheckSavesAndRechecks(t *testing.T) {
	app := newTestApp(t)
	settings := app.Settings()
	settings.QuickOnly = true
	if _, err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	received := 0
	app.emit = func(event string, payload any) {
		if progress, isProgress := payload.(Progress); isProgress && event == resultsEvent {
			received += len(progress.Results)
		}
	}
	summary, err := app.Check("one\ntwo\nONE")
	if err != nil || summary.Total != 2 || summary.Counts[verify.Invalid] != 2 || received != 2 {
		t.Fatalf("got %+v, %v, %d received", summary, err, received)
	}
	if _, err := app.Recheck(summary.ID, []string{"two"}); err != nil {
		t.Fatal(err)
	}
	app.current = nil
	session, err := app.OpenSession(summary.ID)
	if err != nil || len(session.Results) != 2 || len(app.Sessions()) != 1 {
		t.Errorf("got %+v, %v", session, err)
	}
	if err := app.DeleteSessions([]string{summary.ID}); err != nil || len(app.Sessions()) != 0 {
		t.Errorf("session was not deleted: %v", err)
	}
}

func TestHistoryCanBeTurnedOff(t *testing.T) {
	app := newTestApp(t)
	settings := app.Settings()
	settings.QuickOnly, settings.KeepHistory = true, false
	if _, err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Check("one"); err != nil || len(app.Sessions()) != 0 {
		t.Errorf("got %d sessions, %v", len(app.Sessions()), err)
	}
}

func TestBatchSendsEverythingOnce(t *testing.T) {
	sent := 0
	b := &batch{send: func(results []verify.Result, _ time.Duration) { sent += len(results) }}
	stop := b.flushEvery(time.Millisecond)
	for range 500 {
		b.add(verify.Result{}, 0)
	}
	stop()
	if sent != 500 {
		t.Errorf("sent %d", sent)
	}
}

func TestUnusableServerStopsTheCheck(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	app := newTestApp(t)
	settings := app.Settings()
	settings.Server = "me@verify.example.com"
	if _, err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	if connection := app.Network(); connection.Problem == "" || connection.CanReachMailServers {
		t.Errorf("got %+v, want a problem", connection)
	}
	if _, err := app.Check("person@example.com"); err == nil || len(app.Sessions()) != 0 {
		t.Errorf("got %v, want the check to stop instead of using this computer", err)
	}
}
