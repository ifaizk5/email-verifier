package verify

import (
	"context"
	"errors"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
)

const (
	blocksBeforePause = 3
	pauseDuration     = 15 * time.Minute
)

var (
	errPaused    = errors.New("provider is cooling down")
	errIPRefused = errors.New("provider refuses this IP address")
)

// lane limits work for one mail provider and pauses it after repeated blocks.
type lane struct {
	slots chan struct{}

	mu          sync.Mutex
	blocks      int
	pausedUntil time.Time
	pauseReason error
}

type lanes struct {
	mu         sync.Mutex
	perLane    int
	byProvider map[string]*lane
}

func newLanes(perLane int) *lanes {
	return &lanes{perLane: perLane, byProvider: map[string]*lane{}}
}

func (l *lanes) forProvider(provider string) *lane {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byProvider[provider] == nil {
		l.byProvider[provider] = &lane{slots: make(chan struct{}, l.perLane)}
	}
	return l.byProvider[provider]
}

func (l *lane) enter(ctx context.Context) error {
	select {
	case l.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := l.paused(); err != nil {
		l.leave()
		return err
	}
	return nil
}

func (l *lane) leave() { <-l.slots }

func (l *lane) paused() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if time.Now().Before(l.pausedUntil) {
		return l.pauseReason
	}
	return nil
}

func (l *lane) record(answer verdict) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !answer.isBlock() {
		l.blocks = 0
		return
	}
	l.blocks++
	if l.blocks >= blocksBeforePause {
		l.blocks = 0
		l.pausedUntil = time.Now().Add(pauseDuration)
		l.pauseReason = errPaused
		if answer == verdictIPBlocked {
			l.pauseReason = errIPRefused
		}
	}
}

// providerOf groups mail servers by owner, so mx1.example.com and mx2.example.com share a limit.
func providerOf(host string) string {
	owner, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return host
	}
	return owner
}
