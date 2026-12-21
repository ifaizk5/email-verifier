package verify

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"time"
)

const (
	smtpPort       = 25
	connectTimeout = 3 * time.Second
)

var errUnsafeHost = errors.New("mail server has no public IP address")

// Dialer opens connections. Tunnel is one that starts them from the user's own server.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

type dialFunc func(ctx context.Context, host string) (net.Conn, error)

var reservedRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

// dialPublic connects to the exact IP it checked, so a DNS change cannot redirect
// the connection into a private network.
func dialPublic(resolver Resolver, dialer Dialer) dialFunc {
	if dialer == nil {
		dialer = &net.Dialer{}
	}
	return func(ctx context.Context, host string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, connectTimeout)
		defer cancel()
		addresses, err := resolver.LookupNetIP(ctx, "ip", host+".")
		if err != nil {
			return nil, err
		}
		ip, isFound := pickPublic(addresses)
		if !isFound {
			return nil, errUnsafeHost
		}
		return dialer.DialContext(ctx, "tcp", netip.AddrPortFrom(ip, smtpPort).String())
	}
}

// pickPublic prefers IPv4, because many mail servers judge IPv6 senders more strictly.
func pickPublic(addresses []netip.Addr) (netip.Addr, bool) {
	var ipv6 netip.Addr
	for _, address := range addresses {
		address = address.Unmap()
		if !isPublic(address) {
			continue
		}
		if address.Is4() {
			return address, true
		}
		if !ipv6.IsValid() {
			ipv6 = address
		}
	}
	return ipv6, ipv6.IsValid()
}

func isPublic(address netip.Addr) bool {
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return false
	}
	for _, reserved := range reservedRanges {
		if reserved.Contains(address) {
			return false
		}
	}
	return true
}
