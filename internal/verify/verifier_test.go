package verify

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/tunnel"
)

const (
	testAddress = "person@example.com"
	testHost    = "mx.example.com."
)

func expect(t *testing.T, result Result, want verdict) {
	t.Helper()
	if got := (verdict{result.Status, result.Reason}); got != want {
		t.Errorf("got %v, want %v (reply %q)", got, want, result.Reply)
	}
}

func TestReplies(t *testing.T) {
	cases := map[string]struct {
		server *fakeServer
		host   string
		want   verdict
	}{
		"accepted":             {server: &fakeServer{}, want: verdictAccepted},
		"catch-all":            {server: &fakeServer{probe: "250 ok"}, want: verdictCatchAll},
		"probe inconclusive":   {server: &fakeServer{probe: "451 4.7.1 later"}, want: verdictUnverified},
		"probe blocked":        {server: &fakeServer{probe: "550 5.7.1 blocked"}, want: verdictUnverified},
		"not found by code":    {server: &fakeServer{recipient: "550 5.1.1 sorry"}, want: verdictNotFound},
		"not found by wording": {server: &fakeServer{recipient: "550 No such user here"}, want: verdictNotFound},
		"bare 550":             {server: &fakeServer{recipient: "550 rejected"}, want: verdictOther},
		"disabled":             {server: &fakeServer{recipient: "550 5.2.1 disabled"}, want: verdictDisabled},
		"full":                 {server: &fakeServer{recipient: "552 5.2.2 over quota"}, want: verdictFull},
		"full for now":         {server: &fakeServer{recipient: "452 4.2.2 over quota"}, want: verdictFull},
		"blocked":              {server: &fakeServer{recipient: "550 5.7.1 rejected"}, want: verdictBlocked},
		"blocked by Microsoft": {
			server: &fakeServer{recipient: "550 5.7.1 Service unavailable, Client host [192.0.2.1] blocked using Spamhaus."},
			want:   verdictIPBlocked,
		},
		"blocked by Zoho": {
			server: &fakeServer{recipient: "550 5.7.1 We generally do not accept email from dynamic IP's."},
			want:   verdictIPBlocked,
		},
		"blocked by Trend Micro": {
			server: &fakeServer{recipient: "550 5.7.1 <person@example.com>: Recipient address rejected: Mail from <192.0.2.1> was refused due to the sender IP found in ERS-DUL."},
			want:   verdictIPBlocked,
		},
		"no reverse DNS": {
			server: &fakeServer{recipient: "550 Reverse DNS lookup failed for 192.0.2.1"},
			want:   verdictIPBlocked,
		},
		"probe refused for our IP": {
			server: &fakeServer{probe: "550 Reverse DNS lookup failed for 192.0.2.1"},
			want:   verdictUnverified,
		},
		"IP refused at once": {server: &fakeServer{banner: "554 listed on a blocklist"}, want: verdictIPBlocked},
		"our sender refused": {server: &fakeServer{recipient: "550 Sender address rejected: user unknown"}, want: verdictBlocked},
		"greylisted":         {server: &fakeServer{recipient: "451 4.7.1 try later"}, want: verdictTemporary},
		"cannot verify":      {server: &fakeServer{recipient: "252 cannot verify"}, want: verdictOther},
		"banner refused":     {server: &fakeServer{banner: "554 go away"}, want: verdictBlocked},
		"envelope not found": {server: &fakeServer{sender: "550 5.1.1 user unknown"}, want: verdictBlocked},
		"access denied":      {server: &fakeServer{recipient: "550 5.4.1 Recipient address rejected: Access denied."}, want: verdictOther},
		"access denied at Microsoft": {
			server: &fakeServer{recipient: "550 5.4.1 Recipient address rejected: Access denied."},
			host:   "example-com.mail.protection.outlook.com.",
			want:   verdictNotFound,
		},
		"TLS required": {
			server: &fakeServer{requireTLS: true, extensions: []string{"STARTTLS"}},
			want:   verdictAccepted,
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			verifier := newTestVerifier(t, resolverFor(or(test.host, testHost)), test.server.dial)
			expect(t, verifier.Check(context.Background(), testAddress), test.want)
			if test.server.count("DATA")+test.server.count("BDAT") > 0 {
				t.Error("a message was started")
			}
		})
	}
}

func TestDisposableDomainIsRisky(t *testing.T) {
	verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{}).dial)
	expect(t, verifier.Check(context.Background(), "a@mailinator.com"), verdictDisposable)
}

func TestCatchAllIsRemembered(t *testing.T) {
	server := &fakeServer{probe: "250 ok"}
	verifier := newTestVerifier(t, resolverFor(testHost), server.dial)
	verifier.Check(context.Background(), testAddress)
	second := verifier.Check(context.Background(), "other@example.com")
	expect(t, second, verdictCatchAll)
	if !second.Cached || server.sessions != 1 {
		t.Errorf("cached=%v sessions=%d, want one session", second.Cached, server.sessions)
	}
}

func TestNormalDomainIsProbedOnce(t *testing.T) {
	server := &fakeServer{}
	verifier := newTestVerifier(t, resolverFor(testHost), server.dial)
	for range 3 {
		expect(t, verifier.Check(context.Background(), testAddress), verdictAccepted)
	}
	if probes := server.count(probePrefix); probes != 1 {
		t.Errorf("got %d probes, want 1", probes)
	}
}

func TestProviderPausesAfterRepeatedBlocks(t *testing.T) {
	server := &fakeServer{recipient: "550 5.7.1 blocked"}
	verifier := newTestVerifier(t, resolverFor(testHost), server.dial)
	for range blocksBeforePause {
		expect(t, verifier.Check(context.Background(), testAddress), verdictBlocked)
	}
	expect(t, verifier.Check(context.Background(), testAddress), verdictPaused)
	if server.sessions != blocksBeforePause {
		t.Errorf("got %d sessions, want %d", server.sessions, blocksBeforePause)
	}
}

func TestFallsBackToNextMailServer(t *testing.T) {
	server := &fakeServer{}
	var tried []string
	dial := func(ctx context.Context, host string) (net.Conn, error) {
		tried = append(tried, host)
		if host == "mx1.example.com" {
			return nil, errors.New("connection refused")
		}
		return server.dial(ctx, host)
	}
	verifier := newTestVerifier(t, resolverFor("mx1.example.com.", "mx2.example.com."), dial)
	expect(t, verifier.Check(context.Background(), testAddress), verdictAccepted)
	if len(tried) != 2 {
		t.Errorf("tried %v, want both servers", tried)
	}
}

func TestSilentServerTimesOut(t *testing.T) {
	verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{silent: true}).dial)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	expect(t, verifier.Check(ctx, testAddress), verdictTimeout)
}

func TestDNS(t *testing.T) {
	notFound := &net.DNSError{IsNotFound: true}
	broken := &net.DNSError{IsTemporary: true}
	address := []netip.Addr{netip.MustParseAddr("8.8.8.8")}
	cases := map[string]struct {
		resolver *fakeResolver
		want     verdict
	}{
		"no such domain":      {&fakeResolver{mxErr: notFound, ipErr: notFound}, verdictNoMail},
		"null MX":             {resolverFor("."), verdictNoMail},
		"address without MX":  {&fakeResolver{mxErr: notFound, ips: address}, verdictAccepted},
		"MX lookup fails":     {&fakeResolver{mxErr: broken}, verdictDNSFailure},
		"address lookup fail": {&fakeResolver{mxErr: notFound, ipErr: broken}, verdictDNSFailure},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			verifier := newTestVerifier(t, test.resolver, (&fakeServer{}).dial)
			expect(t, verifier.Check(context.Background(), testAddress), test.want)
		})
	}
}

func TestMXPreferenceOrder(t *testing.T) {
	hosts, err := hostsByPreference([]*net.MX{{Host: "b.", Pref: 20}, {Host: "a.", Pref: 10}})
	if err != nil || strings.Join(hosts, " ") != "a b" {
		t.Errorf("got %v, %v", hosts, err)
	}
}

func TestPrivateMailServerIsRefused(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.5", "169.254.169.254", "100.64.0.1", "::1", "fd00::1", "::ffff:192.168.1.1"} {
		resolver := resolverFor(testHost)
		resolver.ips = []netip.Addr{netip.MustParseAddr(ip)}
		verifier := newTestVerifier(t, resolver, dialPublic(resolver, nil))
		expect(t, verifier.Check(context.Background(), testAddress), verdictUnsafe)
	}
}

func TestFastModeNeedsNoMailServer(t *testing.T) {
	verifier, err := newVerifier(Config{Fast: true}, resolverFor(testHost))
	if err != nil {
		t.Fatal(err)
	}
	expect(t, verifier.Check(context.Background(), testAddress), verdictNotChecked)
}

func TestConcurrentChecksShareWork(t *testing.T) {
	server := &fakeServer{}
	resolver := resolverFor(testHost)
	verifier := newTestVerifier(t, resolver, server.dial)
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() { expect(t, verifier.Check(context.Background(), testAddress), verdictAccepted) })
	}
	group.Wait()
	if probes := server.count(probePrefix); probes != 1 {
		t.Errorf("got %d probes, want 1", probes)
	}
}

func TestParseAddress(t *testing.T) {
	long := strings.Repeat("a", maxLocalLength+1)
	cases := map[string]struct {
		want string
		err  error
	}{
		"  Person.Name+tag@EXAMPLE.com ": {want: "Person.Name+tag@example.com"},
		"a@bücher.de":                    {want: "a@xn--bcher-kva.de"},
		"":                               {err: errBadSyntax},
		"plain":                          {err: errBadSyntax},
		"@example.com":                   {err: errBadSyntax},
		"a@":                             {err: errBadSyntax},
		"a@localhost":                    {err: errBadSyntax},
		"a..b@example.com":               {err: errBadSyntax},
		".a@example.com":                 {err: errBadSyntax},
		"a b@example.com":                {err: errBadSyntax},
		"a@-bad.com":                     {err: errBadSyntax},
		"a@example..com":                 {err: errBadSyntax},
		long + "@example.com":            {err: errBadSyntax},
		"a>\r\nDATA\r\n@example.com":     {err: errBadSyntax},
		"a@example.com>\r\nDATA":         {err: errBadSyntax},
		`"a b"@example.com`:              {err: errUnsupported},
		"a@[127.0.0.1]":                  {err: errUnsupported},
		"用户@example.com":                 {err: errUnsupported},
	}
	for input, test := range cases {
		address, err := ParseAddress(input)
		if !errors.Is(err, test.err) || err == nil && address.String() != test.want {
			t.Errorf("%q: got %q, %v", input, address, err)
		}
	}
}

func TestFlagsAndSuggestion(t *testing.T) {
	verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{}).dial)
	result := verifier.Check(context.Background(), "info@gmial.com")
	if !result.Flags.Role || result.Suggestion != "info@gmail.com" || result.Email != "info@gmial.com" {
		t.Errorf("got %+v", result)
	}
}

func TestReadAddresses(t *testing.T) {
	cases := map[string]string{
		byteOrderMark + "a@example.com\r\n\r\n  b@example.com \n": "a@example.com|b@example.com",
		"name,email\nAnn,a@example.com\nBob,\n":                   "a@example.com",
		"\"Lee, Ann\" <a@example.com>; b@example.com":             "a@example.com|b@example.com",
		"Email\n\"a@example.com\"\nmistyped.example.com":          "a@example.com|mistyped.example.com",
	}
	for input, want := range cases {
		got, err := ReadAddresses(strings.NewReader(input))
		if err != nil || strings.Join(got, "|") != want {
			t.Errorf("%q: got %q, %v", input, got, err)
		}
	}
}

func TestCheckAllKeepsOrder(t *testing.T) {
	verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{}).dial)
	want := []string{"a@example.com", "bad", "c@example.com", "d@example.com"}
	var got []string
	err := verifier.CheckAll(context.Background(), want, 4, func(result Result) error {
		got = append(got, result.Email)
		return nil
	})
	if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestCheckAllStopsWhenCancelled(t *testing.T) {
	verifier := newTestVerifier(t, resolverFor(testHost), (&fakeServer{silent: true}).dial)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	err := verifier.CheckAll(ctx, []string{testAddress, testAddress}, 1, func(Result) error { return nil })
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestPipelinedReplies(t *testing.T) {
	cases := map[string]struct {
		server *fakeServer
		want   verdict
	}{
		"accepted":        {&fakeServer{}, verdictAccepted},
		"catch-all":       {&fakeServer{probe: "250 ok"}, verdictCatchAll},
		"not found":       {&fakeServer{recipient: "550 5.1.1 no"}, verdictNotFound},
		"sender refused":  {&fakeServer{sender: "550 5.7.1 no", recipient: "503 no sender"}, verdictBlocked},
		"TLS is required": {&fakeServer{requireTLS: true}, verdictAccepted},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			test.server.extensions = []string{"PIPELINING", "STARTTLS"}
			verifier := newTestVerifier(t, resolverFor(testHost), test.server.dial)
			expect(t, verifier.Check(context.Background(), testAddress), test.want)
		})
	}
}

func TestReadUnique(t *testing.T) {
	input := "Ann Doe ann@example.com\nANN@example.com; Bob <bob@Example.com>\nx@a.com y@b.com\nmistyped.example.com\nbad..dots@example.com"
	got, err := ReadUnique(strings.NewReader(input))
	want := "ann@example.com|bob@example.com|x@a.com|y@b.com|mistyped.example.com|bad..dots@example.com"
	if err != nil || strings.Join(got.Addresses, "|") != want || got.Duplicates != 1 || len(got.Unreadable) != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestLongLineIsRead(t *testing.T) {
	got, err := ReadAddresses(strings.NewReader(strings.Repeat("someone@example.com,", 20000)))
	if err != nil || len(got) != 20000 {
		t.Errorf("got %d addresses, %v", len(got), err)
	}
}

func TestCheckAsReadyDoesNotWaitForSlowAddress(t *testing.T) {
	quick := &fakeServer{}
	release := make(chan struct{})
	dial := func(ctx context.Context, host string) (net.Conn, error) {
		if host == "slow.com" {
			<-release
		}
		return quick.dial(ctx, host)
	}
	resolver := &fakeResolver{mxErr: &net.DNSError{IsNotFound: true}, ips: []netip.Addr{netip.MustParseAddr("8.8.8.8")}}
	verifier := newTestVerifier(t, resolver, dial)
	var got []string
	err := verifier.CheckAsReady(context.Background(), []string{"a@slow.com", "b@quick.com"}, 2, func(result Result, _ time.Duration) error {
		if len(got) == 0 {
			close(release)
		}
		got = append(got, result.Email)
		return nil
	})
	if err != nil || strings.Join(got, "|") != "b@quick.com|a@slow.com" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestProviderIsNamed(t *testing.T) {
	for host, want := range map[string]string{"alt1.gmail-smtp-in.l.google.com.": "Google", "mx.mail.example.org.": "example.org"} {
		verifier := newTestVerifier(t, resolverFor(host), (&fakeServer{}).dial)
		if got := verifier.Check(context.Background(), testAddress).Provider; got != want {
			t.Errorf("%s: got %q, want %q", host, got, want)
		}
	}
}

func TestPauseKeepsTheBlockedIPReason(t *testing.T) {
	server := &fakeServer{recipient: "550 5.7.1 listed at Spamhaus"}
	verifier := newTestVerifier(t, resolverFor(testHost), server.dial)
	for range blocksBeforePause + 1 {
		expect(t, verifier.Check(context.Background(), testAddress), verdictIPBlocked)
	}
	if server.sessions != blocksBeforePause {
		t.Errorf("got %d sessions, want %d", server.sessions, blocksBeforePause)
	}
}

func TestBusyServerSeesTheSameProbeAgain(t *testing.T) {
	server := &fakeServer{recipient: "451 4.7.1 later", probe: "451 4.7.1 later"}
	verifier := newTestVerifier(t, resolverFor(testHost), server.dial)
	if first := verifier.Check(context.Background(), testAddress); !first.IsBusy() {
		t.Fatalf("got %v, want a busy server", first.Reason)
	}
	server.recipient, server.probe = "", ""
	expect(t, verifier.Check(context.Background(), testAddress), verdictAccepted)
	probes := map[string]bool{}
	for _, command := range server.commands {
		if strings.HasPrefix(command, probePrefix) {
			probes[command] = true
		}
	}
	if len(probes) != 1 || server.count(probePrefix) != 2 {
		t.Errorf("got %d probes of %d kinds, want the same one twice", server.count(probePrefix), len(probes))
	}
}

func TestLostServerIsNotBlamedOnTheAddress(t *testing.T) {
	dial := func(context.Context, string) (net.Conn, error) { return nil, tunnel.ErrUnavailable }
	verifier := newTestVerifier(t, resolverFor(testHost), dial)
	expect(t, verifier.Check(context.Background(), testAddress), verdictNoServer)
}
