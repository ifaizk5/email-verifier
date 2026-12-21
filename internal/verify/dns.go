package verify

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sort"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	dnsTimeout = 2 * time.Second
	// Go's resolver hides the record lifetime, so use the shortest one the SRS allows.
	mxLifetime = 5 * time.Minute
)

var errNoMail = errors.New("domain does not accept mail")

// Resolver is the part of net.Resolver that the checker needs.
type Resolver interface {
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
	LookupAddr(ctx context.Context, address string) ([]string, error)
}

type mailHostFinder struct {
	resolver Resolver
	cache    *ttlCache[[]string]
	inFlight singleflight.Group
}

func newMailHostFinder(resolver Resolver) *mailHostFinder {
	return &mailHostFinder{resolver: resolver, cache: newTTLCache[[]string](mxLifetime)}
}

// find returns mail servers in preference order, or errNoMail when the domain has none.
func (f *mailHostFinder) find(ctx context.Context, domain string) ([]string, error) {
	if hosts, isCached := f.cache.get(domain); isCached {
		return hosts, nil
	}
	hosts, err, _ := f.inFlight.Do(domain, func() (any, error) {
		hosts, err := f.lookup(ctx, domain)
		if err == nil {
			f.cache.set(domain, hosts)
		}
		return hosts, err
	})
	if err != nil {
		return nil, err
	}
	return hosts.([]string), nil
}

func (f *mailHostFinder) lookup(ctx context.Context, domain string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()

	// The trailing dot stops the resolver from trying local search domains.
	records, err := f.resolver.LookupMX(ctx, domain+".")
	if len(records) > 0 {
		return hostsByPreference(records)
	}
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	return f.lookupImplicitHost(ctx, domain)
}

// A domain without MX records still receives mail at its own address (RFC 5321).
func (f *mailHostFinder) lookupImplicitHost(ctx context.Context, domain string) ([]string, error) {
	addresses, err := f.resolver.LookupNetIP(ctx, "ip", domain+".")
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if len(addresses) == 0 {
		return nil, errNoMail
	}
	return []string{domain}, nil
}

func hostsByPreference(records []*net.MX) ([]string, error) {
	sort.SliceStable(records, func(i, j int) bool { return records[i].Pref < records[j].Pref })
	var hosts []string
	for _, record := range records {
		if host := strings.ToLower(strings.TrimSuffix(record.Host, ".")); host != "" {
			hosts = append(hosts, host)
		}
	}
	// Only "." was published: a null MX, meaning the domain refuses mail (RFC 7505).
	if len(hosts) == 0 {
		return nil, errNoMail
	}
	return hosts, nil
}

func isNotFound(err error) bool {
	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr) && dnsErr.IsNotFound
}
