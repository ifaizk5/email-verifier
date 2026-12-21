package verify

import (
	"bufio"
	"context"
	"io"
	"strings"
)

// DefaultWorkers is how many addresses are checked at the same time.
const DefaultWorkers = 20

const byteOrderMark = string(rune(0xFEFF))

// ReadAddresses returns one address per non-empty line.
func ReadAddresses(input io.Reader) ([]string, error) {
	var addresses []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		// Windows editors may start a file with an invisible byte order mark.
		if line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), byteOrderMark)); line != "" {
			addresses = append(addresses, line)
		}
	}
	return addresses, scanner.Err()
}

// CheckAll checks addresses in parallel and calls emit with each result in input order.
// It stops at the first emit error, or when ctx is cancelled.
func (v *Verifier) CheckAll(ctx context.Context, addresses []string, workers int, emit func(Result) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for _, pending := range v.startChecks(ctx, addresses, workers) {
		select {
		case result := <-pending:
			if err := emit(result); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// startChecks returns one channel per address, so results can be read in input order.
func (v *Verifier) startChecks(ctx context.Context, addresses []string, workers int) []chan Result {
	pending := make([]chan Result, len(addresses))
	for i := range pending {
		pending[i] = make(chan Result, 1)
	}
	next := make(chan int)
	for range workers {
		go func() {
			for i := range next {
				pending[i] <- v.Check(ctx, addresses[i])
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
	return pending
}
