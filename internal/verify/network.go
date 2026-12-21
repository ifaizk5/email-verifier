package verify

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	detectTimeout = 8 * time.Second
	// Used only to greet the reference servers, before the real name is known.
	placeholderHelo = "[127.0.0.1]"
)

// These servers repeat the caller's public IP in their greeting, so no separate
// "what is my IP" service has to be contacted.
var referenceHosts = []string{
	"gmail-smtp-in.l.google.com",
	"outlook-com.olc.protection.outlook.com",
}

var bracketedIP = regexp.MustCompile(`\[(?:IPv6:)?([0-9A-Fa-f.:]+)\]`)

// Network describes how this computer, or the user's own server, appears to mail servers.
type Network struct {
	CanReachMailServers bool   `json:"canReachMailServers"`
	Helo                string `json:"helo"`
	HasReverseDNS       bool   `json:"hasReverseDNS"`
}

// DetectNetwork finds out whether full checks can work, and which name to use for them.
// It describes the place dialer connects from. A nil dialer means this computer.
func DetectNetwork(ctx context.Context, dialer Dialer) Network {
	return detectNetwork(ctx, net.DefaultResolver, dialPublic(net.DefaultResolver, dialer))
}

// Complete fills in the settings the user left empty. Without access to mail
// servers it switches to fast mode, unless the user named a host themselves.
func (n Network) Complete(config Config) Config {
	if config.Fast || config.Helo != "" {
		return config
	}
	config.Helo = n.Helo
	config.Fast = !n.CanReachMailServers
	return config
}

func detectNetwork(ctx context.Context, resolver Resolver, dial dialFunc) Network {
	ctx, cancel := context.WithTimeout(ctx, detectTimeout)
	defer cancel()
	for _, host := range referenceHosts {
		ip, err := publicIPSeenBy(ctx, dial, host)
		if err != nil {
			continue
		}
		if name, isFound := confirmedName(ctx, resolver, ip); isFound {
			return Network{CanReachMailServers: true, Helo: name, HasReverseDNS: true}
		}
		return Network{CanReachMailServers: true, Helo: addressLiteral(ip)}
	}
	return Network{}
}

func publicIPSeenBy(ctx context.Context, dial dialFunc, host string) (netip.Addr, error) {
	conn, err := dial(ctx, host)
	if err != nil {
		return netip.Addr{}, err
	}
	defer conn.Close()
	stopWatching := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopWatching()

	s := newSession(conn)
	defer s.quit()
	if _, err := s.read(); err != nil {
		return netip.Addr{}, err
	}
	greeting, err := s.hello(placeholderHelo)
	if err != nil {
		return netip.Addr{}, err
	}
	return publicIPIn(greeting.text)
}

func publicIPIn(greeting string) (netip.Addr, error) {
	for _, match := range bracketedIP.FindAllStringSubmatch(greeting, -1) {
		if ip, err := netip.ParseAddr(match[1]); err == nil && isPublic(ip.Unmap()) {
			return ip.Unmap(), nil
		}
	}
	return netip.Addr{}, errors.New("greeting did not include a public IP address")
}

// confirmedName returns the IP's reverse DNS name, if that name also points back to the IP.
func confirmedName(ctx context.Context, resolver Resolver, ip netip.Addr) (string, bool) {
	names, err := resolver.LookupAddr(ctx, ip.String())
	if err != nil {
		return "", false
	}
	for _, name := range names {
		domain, err := NormalizeDomain(strings.TrimSuffix(name, "."))
		if err != nil {
			continue
		}
		addresses, err := resolver.LookupNetIP(ctx, "ip", domain+".")
		pointsBack := slices.ContainsFunc(addresses, func(a netip.Addr) bool { return a.Unmap() == ip })
		if err == nil && pointsBack {
			return domain, true
		}
	}
	return "", false
}

// addressLiteral is the standard greeting for a computer without a hostname (RFC 5321).
func addressLiteral(ip netip.Addr) string {
	if ip.Is4() {
		return "[" + ip.String() + "]"
	}
	return "[IPv6:" + ip.String() + "]"
}

func normalizeHelo(input string) (string, error) {
	if match := bracketedIP.FindStringSubmatch(input); match != nil && match[0] == input {
		ip, err := netip.ParseAddr(match[1])
		if err != nil {
			return "", err
		}
		return addressLiteral(ip.Unmap()), nil
	}
	return NormalizeDomain(input)
}
