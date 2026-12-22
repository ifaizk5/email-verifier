package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ifaizk5/email-verifier/internal/history"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

const (
	startedEvent = "started"
	resultsEvent = "results"
	waitingEvent = "waiting"
	// Results reach the window in groups, so a long list does not redraw it for every address.
	batchInterval = 120 * time.Millisecond
)

// Progress carries newly finished results to the window.
type Progress struct {
	SessionID string          `json:"sessionId"`
	Results   []verify.Result `json:"results"`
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
	session := history.NewSession(mode, len(entries.Addresses))
	a.mu.Lock()
	a.current = session
	a.mu.Unlock()
	a.emit(startedEvent, session.Summary)
	return a.run(ctx, job{verifier, session, a.Settings().KeepHistory}, entries.Addresses)
}

// Recheck tests some addresses of a session again and replaces their results. It updates
// History only if the session is still there, so a deleted session does not come back.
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
	return a.run(ctx, job{verifier, session, a.store.Has(sessionID)}, emails)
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

// job is one check in progress. isKept says whether its results belong in History.
type job struct {
	verifier *verify.Verifier
	session  *history.Session
	isKept   bool
}

// run checks the addresses, then gives busy mail servers a second chance. Results are saved
// before the wait, so closing the app during it loses nothing.
func (a *App) run(ctx context.Context, work job, emails []string) (history.Summary, error) {
	busy, err := a.checkOnce(ctx, work, emails)
	if err != nil {
		return history.Summary{}, err
	}
	summary, err := a.finish(work.session, work.isKept)
	if err != nil || len(busy) == 0 || !a.Settings().RetryBusy || ctx.Err() != nil {
		return summary, err
	}
	a.emit(waitingEvent, Waiting{SessionID: summary.ID, Count: len(busy), RetryAt: time.Now().Add(a.retryDelay)})
	if verify.Wait(ctx, a.retryDelay) != nil {
		return summary, nil // The user stopped it, and the first results are already saved.
	}
	if _, err := a.checkOnce(ctx, work, busy); err != nil {
		return summary, err
	}
	return a.finish(work.session, work.isKept && a.store.Has(summary.ID))
}

// checkOnce returns the addresses whose mail server was busy.
func (a *App) checkOnce(ctx context.Context, work job, emails []string) (busy []string, err error) {
	batch := &batch{send: func(results []verify.Result) { a.publish(work.session, results) }}
	stopFlushing := batch.flushEvery(batchInterval)
	err = work.verifier.CheckAsReady(ctx, emails, a.Settings().Workers, func(result verify.Result) error {
		if result.IsBusy() {
			busy = append(busy, result.Email)
		}
		batch.add(result)
		return nil
	})
	stopFlushing()
	if errors.Is(err, context.Canceled) {
		return busy, nil
	}
	return busy, err
}

// publish stores results in the session and shows them in the window.
func (a *App) publish(session *history.Session, results []verify.Result) {
	a.mu.Lock()
	session.Put(results...)
	a.mu.Unlock()
	a.emit(resultsEvent, Progress{SessionID: session.Summary.ID, Results: results})
}

func (a *App) finish(session *history.Session, isKept bool) (history.Summary, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !isKept || session.Summary.Total == 0 {
		return session.Summary, nil
	}
	if err := a.store.Save(session); err != nil {
		return session.Summary, fmt.Errorf("the results are shown, but could not be added to History: %w", err)
	}
	return session.Summary, nil
}

// batch collects results and sends them together.
type batch struct {
	send func([]verify.Result)

	mu      sync.Mutex
	pending []verify.Result
}

func (b *batch) add(result verify.Result) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pending = append(b.pending, result)
}

func (b *batch) flush() {
	b.mu.Lock()
	results := b.pending
	b.pending = nil
	b.mu.Unlock()
	if len(results) > 0 {
		b.send(results)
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
