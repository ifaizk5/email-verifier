package verify

import (
	"context"
	"time"
)

// DefaultWorkers is how many addresses are checked at the same time.
const DefaultWorkers = 20

// RetryDelay is how long to wait before checking a busy server again. Many servers turn
// away strangers for five minutes, to see whether they come back.
const RetryDelay = 6 * time.Minute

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
}

// CheckAll checks addresses in parallel and calls emit with each result in input order.
// It stops at the first emit error, or when ctx is cancelled.
func (v *Verifier) CheckAll(ctx context.Context, addresses []string, workers int, emit func(Result) error) error {
	waiting := map[int]Result{}
	next := 0
	return v.checkEach(ctx, addresses, workers, func(found indexedResult) error {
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
}

// CheckAsReady is CheckAll without the ordering: a slow address never holds back the others.
func (v *Verifier) CheckAsReady(ctx context.Context, addresses []string, workers int, emit func(Result) error) error {
	return v.checkEach(ctx, addresses, workers, func(found indexedResult) error { return emit(found.result) })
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

func (v *Verifier) startWorkers(ctx context.Context, addresses []string, workers int) <-chan indexedResult {
	next := make(chan int)
	ready := make(chan indexedResult)
	for range workers {
		go func() {
			for i := range next {
				select {
				case ready <- indexedResult{i, v.Check(ctx, addresses[i])}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		defer close(next)
		for i := range addresses {
			select {
			case next <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ready
}
