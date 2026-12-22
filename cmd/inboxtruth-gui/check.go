package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/history"
	"github.com/ifaizk5/inboxtruth/internal/verify"
)

const (
	startedEvent = "started"
	resultsEvent = "results"
	waitingEvent = "waiting"
	// The check goes on, but a crash would now lose results.
	unsavedEvent = "unsaved"
	// Results reach the window in groups, so a long list does not redraw it for every address.
	batchInterval = 120 * time.Millisecond
)

// Progress carries newly finished results to the window. SecondsLeft is 0 while unknown.
type Progress struct {
	SessionID   string          `json:"sessionId"`
	Results     []verify.Result `json:"results"`
	SecondsLeft int             `json:"secondsLeft"`
}

// Waiting tells the window that busy mail servers will be checked again.
type Waiting struct {
	SessionID string    `json:"sessionId"`
	Count     int       `json:"count"`
	RetryAt   time.Time `json:"retryAt"`
}

// Inspect reports what the text holds, without checking it.
func (a *App) Inspect(text string) (verify.Entries, error) {
	return verify.ReadUnique(strings.NewReader(text))
}

// Check tests every address in the text. Results arrive through events; the returned
// summary describes the finished or stopped session.
func (a *App) Check(text string) (history.Summary, error) {
	entries, err := a.Inspect(text)
	if err != nil {
		return history.Summary{}, err
	}
	if len(entries.Addresses) == 0 {
		return history.Summary{}, errors.New("enter at least one address")
	}
	ctx, err := a.begin()
	if err != nil {
		return history.Summary{}, err
	}
	defer a.end()
	verifier, mode, err := a.prepare()
	if err != nil {
		return history.Summary{}, err
	}
	session := history.NewSession(mode, text, len(entries.Addresses))
	// Saved before the first answer, so a crash at any moment leaves something to continue.
	if a.Settings().KeepHistory {
		if err := a.store.Save(session); err != nil {
			return history.Summary{}, fmt.Errorf("the check was not started, because its progress cannot be saved: %w", err)
		}
	}
	a.mu.Lock()
	a.current = session
	a.mu.Unlock()
	a.emit(startedEvent, session.Summary)
	return a.run(ctx, job{verifier, session, entries.Addresses}, entries.Addresses)
}

// Continue checks the addresses that a stopped or crashed check did not reach.
func (a *App) Continue(sessionID string) (history.Summary, error) {
	ctx, err := a.begin()
	if err != nil {
		return history.Summary{}, err
	}
	defer a.end()
	session, err := a.session(sessionID)
	if err != nil {
		return history.Summary{}, err
	}
	entries, err := a.Inspect(session.Source)
	if err != nil {
		return history.Summary{}, err
	}
	verifier, mode, err := a.prepare()
	if err != nil {
		return history.Summary{}, err
	}
	if mode != session.Summary.Mode {
		return history.Summary{}, errOtherMode[mode]
	}
	return a.run(ctx, job{verifier, session, entries.Addresses}, session.Remaining(entries.Addresses))
}

// Mixing both kinds in one list would make its results misleading.
var errOtherMode = map[string]error{
	"fast": errors.New("this was a full check, but only quick checks work now. Try again when mail servers can be reached"),
	"full": errors.New("this was a quick check, but full checks are on now. Turn on \"Always use the quick check\" in Settings to continue it, or start a new check"),
}

// Recheck tests some addresses of a session again and replaces their results.
func (a *App) Recheck(sessionID string, emails []string) (history.Summary, error) {
	ctx, err := a.begin()
	if err != nil {
		return history.Summary{}, err
	}
	defer a.end()
	session, err := a.session(sessionID)
	if err != nil {
		return history.Summary{}, err
	}
	verifier, _, err := a.prepare()
	if err != nil {
		return history.Summary{}, err
	}
	return a.run(ctx, job{verifier, session, emails}, emails)
}

// Stop ends the current check, if there is one. Finished results are kept.
func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) begin() (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return nil, errors.New("a check is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.running.Add(1)
	return ctx, nil
}

func (a *App) end() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel()
	a.cancel = nil
	a.running.Done()
}

// prepare reuses the last verifier while its settings are unchanged. That keeps what it
// learned about each domain, and any pause a provider earned by refusing checks.
func (a *App) prepare() (*verify.Verifier, string, error) {
	config := a.Settings().config()
	if !config.Fast {
		completed, err := a.complete(config)
		if err != nil {
			return nil, "", err
		}
		config = completed
	}
	mode := "full"
	if config.Fast {
		mode = "fast"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.verifier != nil && a.config == config {
		return a.verifier, mode, nil
	}
	verifier, err := verify.New(config)
	if err != nil {
		return nil, "", err
	}
	a.verifier, a.config = verifier, config
	return verifier, mode, nil
}

// job is one check in progress. addresses are the ones it must settle, including any that
// were answered before the app was last closed.
type job struct {
	verifier  *verify.Verifier
	session   *history.Session
	addresses []string
}

// run checks the addresses, then gives busy mail servers more chances. Results are saved
// before each wait, so the user can stop waiting without losing anything.
func (a *App) run(ctx context.Context, work job, emails []string) (history.Summary, error) {
	delays := a.retryDelays
	if !a.Settings().RetryBusy {
		delays = nil
	}
	for {
		if err := a.checkOnce(ctx, work, emails); err != nil {
			return history.Summary{}, err
		}
		summary, err := a.finish(work.session)
		emails = a.unsettled(work)
		if err != nil || len(emails) == 0 || len(delays) == 0 || ctx.Err() != nil {
			return summary, err
		}
		a.emit(waitingEvent, Waiting{SessionID: summary.ID, Count: len(emails), RetryAt: time.Now().Add(delays[0])})
		if verify.Wait(ctx, delays[0]) != nil {
			return summary, nil
		}
		delays = delays[1:]
	}
}

// unsettled returns the addresses whose mail server may answer if asked again later.
func (a *App) unsettled(work job) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var emails []string
	for _, result := range work.session.Select(work.addresses) {
		if result.CanRetrySoon() {
			emails = append(emails, result.Email)
		}
	}
	return emails
}

// checkOnce returns without an error when the user stops it.
func (a *App) checkOnce(ctx context.Context, work job, emails []string) error {
	batch := &batch{send: func(results []verify.Result, left time.Duration) { a.publish(work.session, results, left) }}
	stopFlushing := batch.flushEvery(batchInterval)
	err := work.verifier.CheckAsReady(ctx, emails, a.Settings().Workers, func(result verify.Result, left time.Duration) error {
		batch.add(result, left)
		return nil
	})
	stopFlushing()
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// publish stores results in the session, shows them in the window and records them on disk.
func (a *App) publish(session *history.Session, results []verify.Result, left time.Duration) {
	a.mu.Lock()
	session.Put(results...)
	a.mu.Unlock()
	a.emit(resultsEvent, Progress{SessionID: session.Summary.ID, Results: results, SecondsLeft: int(left.Seconds())})
	if err := a.store.Append(session.Summary.ID, results); err != nil {
		a.emit(unsavedEvent, err.Error())
	}
}

// finish updates History only if the session is still there, so a deleted one does not come back.
func (a *App) finish(session *history.Session) (history.Summary, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.store.Has(session.Summary.ID) {
		return session.Summary, nil
	}
	if err := a.store.Save(session); err != nil {
		return session.Summary, fmt.Errorf("the results are shown, but could not be added to History: %w", err)
	}
	return session.Summary, nil
}

// batch collects results and sends them together, with the latest estimate of the time left.
type batch struct {
	send func([]verify.Result, time.Duration)

	mu      sync.Mutex
	pending []verify.Result
	left    time.Duration
}

func (b *batch) add(result verify.Result, left time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pending = append(b.pending, result)
	b.left = left
}

func (b *batch) flush() {
	b.mu.Lock()
	results, left := b.pending, b.left
	b.pending = nil
	b.mu.Unlock()
	if len(results) > 0 {
		b.send(results, left)
	}
}

// flushEvery sends pending results on a timer. The returned function stops the timer
// and sends whatever is left.
func (b *batch) flushEvery(interval time.Duration) func() {
	stop := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				b.flush()
			case <-stop:
				b.flush()
				return
			}
		}
	}()
	return func() {
		close(stop)
		<-stopped
	}
}
