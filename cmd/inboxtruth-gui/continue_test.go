package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/history"
	"github.com/ifaizk5/inboxtruth/internal/verify"
)

func newQuickApp(t *testing.T) *App {
	t.Helper()
	app := newTestApp(t)
	settings := app.Settings()
	settings.QuickOnly = true
	if _, err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	return app
}

// interrupted leaves what a crash leaves: a saved list and one recorded answer.
func interrupted(t *testing.T, app *App, mode string, first verify.Result) string {
	t.Helper()
	session := history.NewSession(mode, "Name,Email\nAnn,one@\nBob,two@\nCara,three@", 3)
	if err := app.store.Save(session); err != nil {
		t.Fatal(err)
	}
	if err := app.store.Append(session.Summary.ID, []verify.Result{first}); err != nil {
		t.Fatal(err)
	}
	return session.Summary.ID
}

func TestContinueChecksOnlyTheRest(t *testing.T) {
	app := newQuickApp(t)
	id := interrupted(t, app, "fast", verify.Result{Email: "one@", Status: verify.Valid})
	if sessions := app.Sessions(); len(sessions) != 1 || sessions[0].Total != 1 || !sessions[0].HasSource {
		t.Fatalf("got %+v", sessions)
	}
	summary, err := app.Continue(id)
	if err != nil || summary.Total != 3 || summary.Counts[verify.Valid] != 1 || summary.Counts[verify.Invalid] != 2 {
		t.Fatalf("got %+v, %v", summary, err)
	}
	session, err := app.OpenSession(id)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "out.csv")
	if hasLostColumns, err := saveResults(path, "csv", session, []string{"one@", "two@", "three@"}); err != nil || hasLostColumns {
		t.Fatal(hasLostColumns, err)
	}
	content, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(content), "\nAnn,one@,one@,valid") || !strings.Contains(string(content), "\nCara,three@,three@,invalid") {
		t.Errorf("got %s, %v", content, err)
	}
}

func TestContinueRefusesAnotherKindOfCheck(t *testing.T) {
	app := newQuickApp(t)
	id := interrupted(t, app, "full", verify.Result{Email: "one@", Status: verify.Valid})
	if _, err := app.Continue(id); err == nil || app.Sessions()[0].Total != 1 {
		t.Errorf("got %v, %+v", err, app.Sessions())
	}
}

// The server was busy before the crash, so its address still gets another chance.
func TestContinueRetriesEarlierBusyServers(t *testing.T) {
	app := newQuickApp(t)
	app.retryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	id := interrupted(t, app, "fast", verify.Result{Email: "one@", Status: verify.Unknown, Reason: "temporary_failure"})
	waits := 0
	app.emit = func(event string, _ any) {
		if event == waitingEvent {
			waits++
		}
	}
	summary, err := app.Continue(id)
	if err != nil || waits != 1 || summary.Counts[verify.Invalid] != 3 {
		t.Errorf("got %+v after %d waits, %v", summary, waits, err)
	}
}
