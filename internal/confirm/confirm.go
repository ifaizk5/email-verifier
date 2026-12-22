// Package confirm settles unknown results by sending a real email and watching for bounces.
package confirm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

// A lost connection must not end a wait that may take many minutes.
const maxFailedReads = 5

// Mailbox sends messages and reads the bounces that come back.
type Mailbox interface {
	Send(ctx context.Context, to string) error
	// Bounces returns every bounce since the mark, by lowercase recipient.
	Bounces(ctx context.Context, since Mark) (map[string]verify.Bounce, error)
}

// Timing says how often to look for bounces and how long to wait for them.
type Timing struct {
	Poll      time.Duration
	ProbeWait time.Duration
	MinWait   time.Duration
}

// DefaultTiming suits real mail servers, which usually bounce within a minute or two.
var DefaultTiming = Timing{Poll: 20 * time.Second, ProbeWait: 10 * time.Minute, MinWait: 3 * time.Minute}

// Run settles the results, one test per domain, and reports each result as soon as it is
// known. A made-up address is emailed first. The real people are emailed only when that
// message bounces, because otherwise silence would prove nothing.
func Run(ctx context.Context, sender Sender, results []verify.Result, report func(verify.Result)) error {
	waiting, problem := startAll(ctx, sender.Mailbox, trialsFor(results))
	failedReads := 0
	for len(waiting) > 0 {
		if err := verify.Wait(ctx, sender.Timing.Poll); err != nil {
			return err
		}
		// Taken before reading, so every bounce up to this moment has been seen.
		now := time.Now()
		bounces, err := sender.Mailbox.Bounces(ctx, sender.Since)
		if err != nil {
			if failedReads++; failedReads == maxFailedReads {
				return errors.Join(problem, err)
			}
			continue
		}
		failedReads = 0
		waiting, err = advanceAll(ctx, sender, waiting, reading{now, bounces, report})
		problem = errors.Join(problem, err)
	}
	return problem
}

// startAll returns the tests whose first email was sent.
func startAll(ctx context.Context, mailbox Mailbox, trials []*trial) (started []*trial, problem error) {
	for _, t := range trials {
		if err := t.start(ctx, mailbox); err != nil {
			problem = errors.Join(problem, err)
			continue
		}
		started = append(started, t)
	}
	return started, problem
}

// advanceAll returns the tests that still wait for an answer.
func advanceAll(ctx context.Context, sender Sender, trials []*trial, latest reading) (waiting []*trial, problem error) {
	for _, t := range trials {
		isDone, err := t.advance(ctx, sender, latest)
		problem = errors.Join(problem, err)
		if !isDone {
			waiting = append(waiting, t)
		}
	}
	return waiting, problem
}

// Sender is a mailbox with the place in it where new bounces start.
type Sender struct {
	Mailbox Mailbox
	Since   Mark
	Timing  Timing
}

type reading struct {
	now     time.Time
	bounces map[string]verify.Bounce
	report  func(verify.Result)
}

func (r reading) bounceFor(email string) (verify.Bounce, bool) {
	bounce, isFound := r.bounces[strings.ToLower(email)]
	return bounce, isFound
}

// trial is the test of one domain. wait is zero until the real people have been emailed.
type trial struct {
	probe  string
	people []verify.Result
	sentAt time.Time
	wait   time.Duration
}

func trialsFor(results []verify.Result) []*trial {
	trials := []*trial{}
	byDomain := map[string]*trial{}
	for _, result := range results {
		domain := result.Email[strings.LastIndexByte(result.Email, '@')+1:]
		t, isKnown := byDomain[domain]
		if !isKnown {
			t = &trial{probe: verify.MadeUpAddress(domain)}
			byDomain[domain] = t
			trials = append(trials, t)
		}
		t.people = append(t.people, result)
	}
	return trials
}

func (t *trial) start(ctx context.Context, mailbox Mailbox) error {
	t.sentAt = time.Now()
	return mailbox.Send(ctx, t.probe)
}

func (t *trial) advance(ctx context.Context, sender Sender, latest reading) (isDone bool, err error) {
	if t.wait > 0 {
		return t.settle(latest), nil
	}
	bounce, hasBounced := latest.bounceFor(t.probe)
	if hasBounced && bounce.SaysNoMailbox() {
		return t.emailPeople(ctx, sender)
	}
	if !hasBounced && latest.now.Sub(t.sentAt) < sender.Timing.ProbeWait {
		return false, nil
	}
	for _, person := range t.people {
		latest.report(person.Unconfirmed())
	}
	return true, nil
}

// emailPeople waits twice as long for these bounces as the made-up address needed.
func (t *trial) emailPeople(ctx context.Context, sender Sender) (isDone bool, err error) {
	t.wait = max(2*time.Since(t.sentAt), sender.Timing.MinWait)
	var problems []error
	emailed := []verify.Result{}
	for _, person := range t.people {
		if err := sender.Mailbox.Send(ctx, person.Email); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", person.Email, err))
			continue
		}
		emailed = append(emailed, person)
	}
	t.people, t.sentAt = emailed, time.Now()
	return len(emailed) == 0, errors.Join(problems...)
}

func (t *trial) settle(latest reading) (isDone bool) {
	isTimeUp := latest.now.Sub(t.sentAt) >= t.wait
	still := []verify.Result{}
	for _, person := range t.people {
		bounce, hasBounced := latest.bounceFor(person.Email)
		switch {
		case hasBounced:
			latest.report(person.Bounced(bounce))
		case isTimeUp:
			latest.report(person.Delivered())
		default:
			still = append(still, person)
		}
	}
	t.people = still
	return len(still) == 0
}
