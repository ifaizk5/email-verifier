package verify

import (
	"context"
	"sync"
	"time"
)

const (
	estimateInterval = 500 * time.Millisecond
	// Too few answers would make the first estimate jump around.
	answersBeforeEstimate = 10
	// How much the newest answer counts, so the estimate follows a provider that slows down.
	paceWeight = 0.2
)

type task struct {
	index    int
	address  string
	provider string
}

type finishedTask struct {
	task
	result Result
	took   time.Duration
}

// queue holds the work of one mail provider.
type queue struct {
	free    int
	waiting []task
	left    int
	pace    time.Duration
}

// schedule keeps workers busy with other providers while one is at its connection limit.
// Only the goroutine in run uses its fields.
type schedule struct {
	verifier *Verifier
	workers  int
	total    int

	queues   map[string]*queue
	runnable []task
	active   int
	answers  int
	pace     time.Duration

	estimate    time.Duration
	estimatedAt time.Time
}

func (v *Verifier) startWorkers(ctx context.Context, addresses []string, workers int) <-chan indexedResult {
	ready := make(chan indexedResult)
	plan := &schedule{verifier: v, workers: workers, total: len(addresses), queues: map[string]*queue{}}
	go plan.run(ctx, v.findProviders(ctx, addresses, workers), ready)
	return ready
}

// findProviders looks up who handles each address. The answers are cached for the check itself.
func (v *Verifier) findProviders(ctx context.Context, addresses []string, workers int) <-chan task {
	next, found := make(chan int), make(chan task)
	var running sync.WaitGroup
	for range workers {
		running.Go(func() {
			for i := range next {
				if !send(ctx, found, task{i, addresses[i], v.providerFor(ctx, addresses[i])}) {
					return
				}
			}
		})
	}
	go func() {
		defer close(found)
		defer running.Wait()
		defer close(next)
		for i := range addresses {
			if !send(ctx, next, i) {
				return
			}
		}
	}()
	return found
}

// providerFor returns "" for an address that needs no mail server.
func (v *Verifier) providerFor(ctx context.Context, email string) string {
	address, err := ParseAddress(email)
	if err != nil || v.isFast {
		return ""
	}
	hosts, err := v.hosts.find(ctx, address.Domain)
	if err != nil {
		return ""
	}
	return providerOf(hosts[0])
}

func (s *schedule) run(ctx context.Context, found <-chan task, ready chan<- indexedResult) {
	finished := make(chan finishedTask)
	for range s.total {
		done, isRunning := s.next(ctx, &found, finished)
		if !isRunning || !send(ctx, ready, indexedResult{done.index, done.result, s.timeLeft()}) {
			return
		}
	}
}

// next starts whatever may start, until one task finishes.
func (s *schedule) next(ctx context.Context, found *<-chan task, finished chan finishedTask) (finishedTask, bool) {
	for {
		s.start(ctx, finished)
		select {
		case added, isOpen := <-*found:
			if !isOpen {
				*found = nil // A nil channel is never ready, so only finished tasks are left.
				continue
			}
			s.add(added)
		case done := <-finished:
			s.finish(done)
			return done, true
		case <-ctx.Done():
			return finishedTask{}, false
		}
	}
}

func (s *schedule) start(ctx context.Context, finished chan<- finishedTask) {
	for s.active < s.workers && len(s.runnable) > 0 {
		current := s.runnable[0]
		s.runnable = s.runnable[1:]
		s.active++
		go func() {
			started := time.Now()
			result := s.verifier.Check(ctx, current.address)
			send(ctx, finished, finishedTask{current, result, time.Since(started)})
		}()
	}
}

func (s *schedule) add(added task) {
	line := s.queues[added.provider]
	if line == nil {
		line = &queue{free: s.limit(added.provider)}
		s.queues[added.provider] = line
	}
	line.left++
	if line.free == 0 {
		line.waiting = append(line.waiting, added)
		return
	}
	line.free--
	s.runnable = append(s.runnable, added)
}

func (s *schedule) limit(provider string) int {
	if provider == "" {
		return s.workers
	}
	return s.verifier.lanes.perLane
}

func (s *schedule) finish(done finishedTask) {
	s.active--
	s.answers++
	s.pace = follow(s.pace, done.took)
	line := s.queues[done.provider]
	line.left--
	line.pace = follow(line.pace, done.took)
	if len(line.waiting) == 0 {
		line.free++
		return
	}
	s.runnable = append(s.runnable, line.waiting[0])
	line.waiting = line.waiting[1:]
}

func follow(pace, latest time.Duration) time.Duration {
	if pace == 0 {
		return latest
	}
	return pace + time.Duration(paceWeight*float64(latest-pace))
}

// timeLeft is 0 until there are enough answers to judge by.
func (s *schedule) timeLeft() time.Duration {
	if s.answers >= answersBeforeEstimate && time.Since(s.estimatedAt) >= estimateInterval {
		s.estimate, s.estimatedAt = s.newEstimate(), time.Now()
	}
	return s.estimate
}

// newEstimate is set by the provider with the most work, or by the number of workers.
func (s *schedule) newEstimate() time.Duration {
	var longest, all time.Duration
	known := 0
	for provider, line := range s.queues {
		pace := line.pace
		if pace == 0 {
			pace = s.pace
		}
		work := time.Duration(line.left) * pace
		longest = max(longest, work/time.Duration(s.limit(provider)))
		all += work
		known += line.left
	}
	if known == 0 {
		return 0
	}
	// Addresses still being looked up are assumed to have the same mix of providers.
	share := float64(s.total-s.answers) / float64(known)
	return time.Duration(share * float64(max(longest, all/time.Duration(s.workers))))
}

// send reports false if ctx ended first.
func send[T any](ctx context.Context, channel chan<- T, value T) bool {
	select {
	case channel <- value:
		return true
	case <-ctx.Done():
		return false
	}
}
