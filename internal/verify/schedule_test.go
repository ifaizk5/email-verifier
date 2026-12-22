package verify

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// newTimedVerifier answers after one second. Each domain is its own provider.
func newTimedVerifier(t *testing.T) *Verifier {
	server := &fakeServer{}
	dial := func(ctx context.Context, host string) (net.Conn, error) {
		time.Sleep(time.Second)
		return server.dial(ctx, host)
	}
	resolver := &fakeResolver{mxErr: &net.DNSError{IsNotFound: true}, ips: []netip.Addr{netip.MustParseAddr("8.8.8.8")}}
	return newTestVerifier(t, resolver, dial)
}

func numbered(count int, domain string) []string {
	addresses := make([]string, count)
	for i := range addresses {
		addresses[i] = fmt.Sprintf("user%d@%s", i, domain)
	}
	return addresses
}

// Without queues, the first provider would fill every worker and hold up the second.
func TestBusyProviderDoesNotHoldUpOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started, others := time.Now(), 0
		var otherDone time.Duration
		addresses := append(numbered(30, "big.com"), numbered(5, "small.com")...)
		err := newTimedVerifier(t).CheckAsReady(t.Context(), addresses, 4, func(result Result, _ time.Duration) error {
			if strings.HasSuffix(result.Email, "small.com") {
				others++
				otherDone = time.Since(started)
			}
			return nil
		})
		if err != nil || others != 5 || otherDone > 6*time.Second {
			t.Errorf("%d others done after %v, %v", others, otherDone, err)
		}
		if took := time.Since(started); took < 30*time.Second || took > 31*time.Second {
			t.Errorf("took %v, want one address per second at the big provider", took)
		}
	})
}

func TestTimeLeftFollowsTheBiggestProvider(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started, answers := time.Now(), 0
		var estimate time.Duration
		var estimatedAt time.Time
		addresses := append(numbered(100, "big.com"), numbered(20, "small.com")...)
		err := newTimedVerifier(t).CheckAsReady(t.Context(), addresses, 10, func(_ Result, left time.Duration) error {
			answers++
			if answers == 1 && left != 0 {
				t.Errorf("first answer already claimed %v", left)
			}
			if answers == 60 {
				estimate, estimatedAt = left, time.Now()
			}
			return nil
		})
		left := 100*time.Second - estimatedAt.Sub(started)
		if err != nil || estimate < left-3*time.Second || estimate > left+3*time.Second {
			t.Errorf("estimated %v with %v left, %v", estimate, left, err)
		}
	})
}

func TestCancelledCheckAllKeepsFinishedAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 4500*time.Millisecond)
		defer cancel()
		addresses := append(numbered(20, "big.com"), "a@one.com", "b@two.com", "c@three.com")
		var got []string
		err := newTimedVerifier(t).CheckAll(ctx, addresses, 5, func(result Result) error {
			got = append(got, result.Email)
			return nil
		})
		time.Sleep(2 * time.Second) // Lets the checks that were cut short end.
		isInOrder := slices.IsSortedFunc(got, func(a, b string) int { return slices.Index(addresses, a) - slices.Index(addresses, b) })
		if !errors.Is(err, context.DeadlineExceeded) || !isInOrder || len(got) < 6 || !slices.Contains(got, "c@three.com") {
			t.Errorf("got %q, %v", got, err)
		}
	})
}
