package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/ifaizk5/email-verifier/internal/confirm"
	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/secret"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

var errNoMailbox = errors.New("connect a Gmail mailbox in Settings first")

// mailSetup is what confirming by email needs. path holds the encrypted app password.
type mailSetup struct {
	server confirm.Server
	timing confirm.Timing
	log    confirm.Log
	path   string
}

func (m mailSetup) account() (confirm.Account, error) {
	var credentials confirm.Credentials
	isSaved, err := secret.Load(m.path, &credentials)
	if err != nil {
		return confirm.Account{}, fmt.Errorf("the saved mailbox could not be read. Connect it again in Settings: %w", err)
	}
	if !isSaved {
		return confirm.Account{}, errNoMailbox
	}
	return confirm.Account{Server: m.server, Credentials: credentials}, nil
}

// Mailbox tells the window which mailbox is connected and what it would send. It never
// includes the password. Address is empty when none is connected.
type Mailbox struct {
	Address string `json:"address"`
	Problem string `json:"problem"`
	Left    int    `json:"left"`
	Limit   int    `json:"limit"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// Mailbox returns the connected mailbox.
func (a *App) Mailbox() Mailbox {
	mailbox := Mailbox{Limit: confirm.DailyLimit, Subject: confirm.Subject, Body: confirm.Body}
	account, err := a.mail.account()
	if errors.Is(err, errNoMailbox) {
		return mailbox
	}
	if err == nil {
		mailbox.Address = account.Credentials.Address
		mailbox.Left, err = a.mail.log.Left()
	}
	if err != nil {
		mailbox.Problem = err.Error()
	}
	return mailbox
}

// ConnectMailbox signs in once to test the password, then saves it encrypted.
func (a *App) ConnectMailbox(address, appPassword string) (Mailbox, error) {
	credentials, err := confirm.NewCredentials(address, appPassword)
	if err != nil {
		return a.Mailbox(), err
	}
	if err := (confirm.Account{Server: a.mail.server, Credentials: credentials}).Test(a.ctx); err != nil {
		return a.Mailbox(), err
	}
	if err := secret.Save(a.mail.path, credentials); err != nil {
		return a.Mailbox(), fmt.Errorf("the app password could not be saved: %w", err)
	}
	return a.Mailbox(), nil
}

// RemoveMailbox forgets the mailbox and its password.
func (a *App) RemoveMailbox() (Mailbox, error) {
	if err := secret.Remove(a.mail.path); err != nil {
		return a.Mailbox(), fmt.Errorf("the mailbox could not be removed: %w", err)
	}
	return a.Mailbox(), nil
}

// Confirm sends emails to settle unknown results of a session. It runs only when the user
// asks for it, never as part of a check.
func (a *App) Confirm(sessionID string, emails []string) (history.Summary, error) {
	ctx, err := a.begin()
	if err != nil {
		return history.Summary{}, err
	}
	defer a.end()
	session, err := a.session(sessionID)
	if err != nil {
		return history.Summary{}, err
	}
	sender, chosen, err := a.prepareToSend(ctx, session, emails)
	if err != nil {
		return history.Summary{}, err
	}
	isKept := a.store.Has(sessionID)
	problem := confirm.Run(ctx, sender, chosen, func(result verify.Result) {
		a.publish(session, []verify.Result{result})
	})
	summary, err := a.finish(session, isKept && a.store.Has(sessionID))
	if errors.Is(problem, context.Canceled) {
		problem = errors.New("stopped before every answer arrived. Emails that were already sent cannot be taken back")
	}
	return summary, errors.Join(problem, err)
}

// prepareToSend signs in before anything is recorded or sent.
func (a *App) prepareToSend(ctx context.Context, session *history.Session, emails []string) (confirm.Sender, []verify.Result, error) {
	account, err := a.mail.account()
	if err != nil {
		return confirm.Sender{}, nil, err
	}
	a.mu.Lock()
	chosen := session.Select(emails)
	a.mu.Unlock()
	if len(chosen) == 0 {
		return confirm.Sender{}, nil, errors.New("choose at least one address")
	}
	for _, result := range chosen {
		if !result.CanConfirm() {
			return confirm.Sender{}, nil, fmt.Errorf("%s cannot be confirmed by email", result.Email)
		}
	}
	since, err := account.Mark(ctx)
	if err != nil {
		return confirm.Sender{}, nil, err
	}
	return confirm.Sender{Mailbox: account, Since: since, Timing: a.mail.timing}, chosen, a.mail.log.Reserve(emails)
}
