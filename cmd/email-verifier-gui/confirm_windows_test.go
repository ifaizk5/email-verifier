package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ifaizk5/email-verifier/internal/confirm"
	"github.com/ifaizk5/email-verifier/internal/confirm/fakegmail"
	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

func newMailApp(t *testing.T) (*App, *fakegmail.Server, string) {
	t.Helper()
	certificate, trusted, err := fakegmail.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	gmail := &fakegmail.Server{Bounce: func(recipient string) string {
		if strings.HasPrefix(recipient, "no-such-user-") {
			return "550 5.1.1 no such user"
		}
		return ""
	}}
	stop, err := gmail.Start(certificate)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	app := newTestApp(t)
	app.mail.server = confirm.Server{SMTP: gmail.SMTP, IMAP: gmail.IMAP, TLS: trusted}
	app.mail.timing = confirm.Timing{Poll: 5 * time.Millisecond, ProbeWait: time.Second, MinWait: 50 * time.Millisecond}
	session := history.NewSession("full", 2)
	session.Put(
		verify.Result{Email: "a@example.com", Status: verify.Unknown, Reason: "ip_blocked", Provider: "Zoho"},
		verify.Result{Email: "b@example.com", Status: verify.Invalid, Reason: "mailbox_not_found", Provider: "Zoho"},
	)
	if err := app.store.Save(session); err != nil {
		t.Fatal(err)
	}
	return app, gmail, session.Summary.ID
}

func TestConfirmNeedsAMailbox(t *testing.T) {
	app, gmail, id := newMailApp(t)
	if _, err := app.Confirm(id, []string{"a@example.com"}); err == nil {
		t.Error("it ran without a mailbox")
	}
	if _, err := app.ConnectMailbox("me@gmail.com", "wrongwrongwrongw"); err == nil || app.Mailbox().Address != "" {
		t.Error("a wrong password was saved")
	}
	if sent := gmail.Sent(); len(sent) != 0 {
		t.Errorf("sent %q", sent)
	}
}

func TestConfirmUpdatesHistory(t *testing.T) {
	app, gmail, id := newMailApp(t)
	mailbox, err := app.ConnectMailbox("me@gmail.com", fakegmail.AppPassword)
	if err != nil || mailbox.Address != "me@gmail.com" || mailbox.Left != confirm.DailyLimit {
		t.Fatalf("got %+v, %v", mailbox, err)
	}
	saved, err := os.ReadFile(app.mail.path)
	if err != nil || strings.Contains(string(saved), fakegmail.AppPassword) {
		t.Fatalf("the password is readable, %v", err)
	}
	if _, err := app.Confirm(id, []string{"a@example.com", "b@example.com"}); err == nil || len(gmail.Sent()) != 0 {
		t.Fatalf("a settled result was emailed: %v, %q", err, gmail.Sent())
	}
	summary, err := app.Confirm(id, []string{"a@example.com"})
	if err != nil || summary.Counts[verify.Valid] != 1 || summary.Counts[verify.Unknown] != 0 {
		t.Fatalf("got %+v, %v", summary, err)
	}
	session, err := app.store.Load(id)
	if err != nil || session.Results[0].Reason != "confirmed_by_email" {
		t.Errorf("got %+v, %v", session, err)
	}
	if left := app.Mailbox().Left; left != confirm.DailyLimit-1 {
		t.Errorf("%d left", left)
	}
	if mailbox, err := app.RemoveMailbox(); err != nil || mailbox.Address != "" {
		t.Errorf("got %+v, %v", mailbox, err)
	}
}
