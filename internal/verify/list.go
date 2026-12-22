package verify

import (
	"context"
	"maps"
	"slices"
	"time"
)

// DefaultWorkers is how many addresses are checked at the same time.
const DefaultWorkers = 20

// RetryDelays is how long to wait before each new try at a busy server. Many servers turn
// away strangers for five minutes, to see whether they come back.
var RetryDelays = []time.Duration{6 * time.Minute, 15 * time.Minute, time.Hour}

// Wait pauses for delay, or until ctx is cancelled.
func Wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type indexedResult struct {
	index  int
	result Result
	left   time.Duration
}

// CheckAll checks addresses in parallel and calls emit with each result in input order.
// It stops at the first emit error, or when ctx is cancelled. A cancelled check still emits
// what was finished out of order, so no answer is lost.
func (v *Verifier) CheckAll(ctx context.Context, addresses []string, workers int, emit func(Result) error) error {
	waiting := map[int]Result{}
	next := 0
	err := v.checkEach(ctx, addresses, workers, func(found indexedResult) error {
		waiting[found.index] = found.result
		for {
			result, isReady := waiting[next]
			if !isReady {
				return nil
			}
			delete(waiting, next)
			next++
			if err := emit(result); err != nil {
				return err
			}
		}
	})
	if ctx.Err() == nil {
		return err
	}
	for _, index := range slices.Sorted(maps.Keys(waiting)) {
		if err := emit(waiting[index]); err != nil {
			return err
		}
	}
	return err
}

// CheckAsReady is CheckAll without the ordering: a slow address never holds back the others.
// It also estimates the time left, which is 0 while unknown.
func (v *Verifier) CheckAsReady(ctx context.Context, addresses []string, workers int, emit func(Result, time.Duration) error) error {
	return v.checkEach(ctx, addresses, workers, func(found indexedResult) error { return emit(found.result, found.left) })
}

func (v *Verifier) checkEach(ctx context.Context, addresses []string, workers int, emit func(indexedResult) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ready := v.startWorkers(ctx, addresses, workers)
	for range addresses {
		select {
		case found := <-ready:
			// A check cut short by cancellation says nothing about its address.
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err := emit(found); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
