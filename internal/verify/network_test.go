package verify

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

const testIP = "8.8.4.4"

func TestDetectNetwork(t *testing.T) {
	greeting := "at your service, [" + testIP + "]"
	refuse := func(context.Context, string) (net.Conn, error) { return nil, errors.New("blocked") }
	cases := map[string]struct {
		dial  dialFunc
		names []string
		ips   []string
		want  Network
	}{
		"port blocked": {dial: refuse, want: Network{}},
		"matching reverse DNS": {
			dial: (&fakeServer{greeting: greeting}).dial, names: []string{"Host.Example.org."}, ips: []string{testIP},
			want: Network{CanReachMailServers: true, Helo: "host.example.org", HasReverseDNS: true},
		},
		"no reverse DNS": {
			dial: (&fakeServer{greeting: greeting}).dial,
			want: Network{CanReachMailServers: true, Helo: "[8.8.4.4]"},
		},
		"name points elsewhere": {
			dial: (&fakeServer{greeting: greeting}).dial, names: []string{"host.example.org."}, ips: []string{"1.1.1.1"},
			want: Network{CanReachMailServers: true, Helo: "[8.8.4.4]"},
		},
		"no IP in greeting":      {dial: (&fakeServer{}).dial, want: Network{}},
		"private IP in greeting": {dial: (&fakeServer{greeting: "hi [10.0.0.1]"}).dial, want: Network{}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			resolver := &fakeResolver{names: test.names}
			for _, ip := range test.ips {
				resolver.ips = append(resolver.ips, netip.MustParseAddr(ip))
			}
			if got := detectNetwork(context.Background(), resolver, test.dial); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestComplete(t *testing.T) {
	ready := Network{CanReachMailServers: true, Helo: "[8.8.4.4]"}
	cases := map[string]struct {
		network Network
		config  Config
		want    Config
	}{
		"fills hostname":         {ready, Config{}, Config{Helo: "[8.8.4.4]"}},
		"falls back to fast":     {Network{}, Config{}, Config{Fast: true}},
		"keeps the user's host":  {Network{}, Config{Helo: "a.example.org"}, Config{Helo: "a.example.org"}},
		"keeps fast when chosen": {ready, Config{Fast: true}, Config{Fast: true}},
	}
	for name, test := range cases {
		if got := test.network.Complete(test.config); got != test.want {
			t.Errorf("%s: got %+v, want %+v", name, got, test.want)
		}
	}
}

func TestEmptySenderIsSentAsNullSender(t *testing.T) {
	server := &fakeServer{}
	verifier, err := newVerifier(Config{Helo: "[8.8.4.4]", PerProvider: 1}, resolverFor(testHost))
	if err != nil {
		t.Fatal(err)
	}
	verifier.prober.dial = server.dial
	expect(t, verifier.Check(context.Background(), testAddress), verdictAccepted)
	if server.count("EHLO [8.8.4.4]") != 1 || server.count("MAIL FROM:<>") != 1 {
		t.Errorf("got commands %q", server.commands)
	}
}

func TestBadHostnamesAreRefused(t *testing.T) {
	for _, helo := range []string{"", "localhost", "[not-an-ip]", "[1.2.3.4]\r\nDATA", "a b.com"} {
		if _, err := newVerifier(Config{Helo: helo, PerProvider: 1}, resolverFor(testHost)); err == nil {
			t.Errorf("%q was accepted", helo)
		}
	}
}

// A limit on recipients says nothing about the random address, so it must not lead to "valid".
func TestRecipientLimitDoesNotProveMailbox(t *testing.T) {
	for _, probe := range []string{"550 5.5.3 too many recipients", "550 only one recipient allowed for null sender"} {
		verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{probe: probe}).dial)
		expect(t, verifier.Check(context.Background(), testAddress), verdictUnverified)
	}
}

func TestEveryReasonIsExplained(t *testing.T) {
	for _, answer := range []verdict{
		verdictBadSyntax, verdictNoMail, verdictNotFound, verdictDisabled, verdictFull, verdictCatchAll,
		verdictUnverified, verdictDisposable, verdictAccepted, verdictBlocked, verdictPaused, verdictTemporary,
		verdictTimeout, verdictUnreachable, verdictUnsafe, verdictDNSFailure, verdictUnsupported,
		verdictNotChecked, verdictOther, verdictIPBlocked, verdictNoServer, verdictConfirmed, verdictUnconfirmed,
	} {
		if Reasons[answer.reason].Title == "" || Reasons[answer.reason].Detail == "" || Statuses[answer.status] == "" {
			t.Errorf("%v is not explained", answer)
		}
	}
}
