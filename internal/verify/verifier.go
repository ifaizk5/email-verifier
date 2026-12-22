// Package verify checks whether an email address can receive mail, without sending one.
package verify

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/ifaizk5/inboxtruth/internal/tunnel"
)

const (
	checkTimeout     = 10 * time.Second
	catchAllLifetime = 7 * 24 * time.Hour
	maxHostsTried    = 3
)

var (
	errHelo        = errors.New("server hostname must be a full name, such as verify.example.com")
	errSender      = errors.New("sender mailbox must be a valid email address")
	errPerProvider = errors.New("connections per provider must be at least 1")
)

// Config holds the settings for a Verifier. Helo is required unless Fast is set;
// Network.Complete can fill it in. An empty Sender uses the null sender, "<>", which
// is how mail servers send notices that nobody should reply to. Dialer is nil to connect
// from this computer.
type Config struct {
	Helo        string
	Sender      string
	PerProvider int
	Fast        bool
	Dialer      Dialer
}

// Flags describe an address without changing its status.
type Flags struct {
	Role       bool `json:"role"`
	Disposable bool `json:"disposable"`
}

// Result is the answer for one address. Reply is the mail server's own wording.
type Result struct {
	Email        string    `json:"email"`
	Status       Status    `json:"status"`
	Reason       string    `json:"reason"`
	Flags        Flags     `json:"flags"`
	Provider     string    `json:"provider,omitempty"`
	Suggestion   string    `json:"suggestion,omitempty"`
	Mode         string    `json:"mode"`
	Retryable    bool      `json:"retryable"`
	Cached       bool      `json:"cached"`
	Reply        string    `json:"smtp_reply,omitempty"`
	RulesVersion string    `json:"rules_version"`
	CheckedAt    time.Time `json:"checked_at"`
	DurationMS   int64     `json:"duration_ms"`
}

// IsBusy reports whether the mail server asked to try again later.
func (r Result) IsBusy() bool { return r.Reason == reasonTemporary }

// CanRetrySoon also includes addresses skipped while their provider was given a pause.
func (r Result) CanRetrySoon() bool { return r.IsBusy() || r.Reason == verdictPaused.reason }

// Verifier is safe for concurrent use. Reuse one so its caches and limits take effect.
type Verifier struct {
	isFast   bool
	hosts    *mailHostFinder
	catchAll *ttlCache[bool]
	probes   *ttlCache[string]
	lanes    *lanes
	prober   *prober
}

// New returns a Verifier that uses the system's DNS resolver.
func New(config Config) (*Verifier, error) {
	return newVerifier(config, net.DefaultResolver)
}

func newVerifier(config Config, resolver Resolver) (*Verifier, error) {
	v := &Verifier{
		isFast:   config.Fast,
		hosts:    newMailHostFinder(resolver),
		catchAll: newTTLCache[bool](catchAllLifetime),
		probes:   newTTLCache[string](catchAllLifetime),
	}
	if config.Fast {
		return v, nil
	}
	helo, err := normalizeHelo(config.Helo)
	if err != nil {
		return nil, errHelo
	}
	sender, err := normalizeSender(config.Sender)
	if err != nil {
		return nil, errSender
	}
	if config.PerProvider < 1 {
		return nil, errPerProvider
	}
	v.lanes = newLanes(config.PerProvider)
	v.prober = &prober{dial: dialPublic(resolver, config.Dialer), helo: helo, sender: sender}
	return v, nil
}

// Validate checks the settings a user typed. An empty Helo is fine: it is detected later.
func (c Config) Validate() error {
	if c.Helo != "" {
		if _, err := normalizeHelo(c.Helo); err != nil {
			return errHelo
		}
	}
	if _, err := normalizeSender(c.Sender); err != nil {
		return errSender
	}
	if c.PerProvider < 1 {
		return errPerProvider
	}
	return nil
}

func normalizeSender(input string) (string, error) {
	if input == "" {
		return "", nil
	}
	address, err := ParseAddress(input)
	return address.String(), err
}

// Check always returns a result. Problems reaching the mail server appear as Unknown.
func (v *Verifier) Check(ctx context.Context, email string) Result {
	started := time.Now()
	result := Result{
		Email:        strings.TrimSpace(email),
		Mode:         v.mode(),
		RulesVersion: RulesVersion,
		CheckedAt:    started.UTC(),
	}
	answer := v.check(ctx, &result)
	result.Status, result.Reason, result.Retryable = answer.status, answer.reason, retryable[answer]
	result.DurationMS = time.Since(started).Milliseconds()
	return result
}

func (v *Verifier) mode() string {
	if v.isFast {
		return "fast"
	}
	return "full"
}

func (v *Verifier) check(ctx context.Context, result *Result) verdict {
	address, err := ParseAddress(result.Email)
	if err != nil {
		return verdictForError(err)
	}
	result.Email = address.String()
	result.Flags = Flags{Role: isRole(address.Local), Disposable: disposableDomains[address.Domain]}
	result.Suggestion = suggestionFor(address)

	hosts, err := v.hosts.find(ctx, address.Domain)
	if errors.Is(err, errNoMail) {
		return verdictNoMail
	}
	if err != nil {
		return verdictDNSFailure
	}
	result.Provider = providerName(hosts[0])
	if v.isFast {
		return verdictNotChecked
	}
	return v.checkMailbox(ctx, address, hosts, result)
}

func (v *Verifier) checkMailbox(ctx context.Context, address Address, hosts []string, result *Result) verdict {
	provider := providerOf(hosts[0])
	lane := v.lanes.forProvider(provider)
	if err := lane.enter(ctx); err != nil {
		return verdictForError(err)
	}
	defer lane.leave()

	// Read after waiting: the check ahead of this one may have just learned it.
	isCatchAll, isKnown := v.catchAll.get(address.Domain)
	if isCatchAll {
		result.Cached = true
		return verdictCatchAll
	}
	mail := envelope{recipient: address.String()}
	if !isKnown {
		mail.probe = v.probeFor(address.Domain)
	}
	found, err := v.askHosts(ctx, hosts, mail)
	if err != nil {
		return verdictForError(err)
	}
	result.Reply = found.answer().String()
	if !isKnown {
		v.learnCatchAll(provider, address.Domain, found)
	}
	answer := v.judge(provider, address.Domain, found)
	lane.record(answer)
	return answer
}

// askHosts moves to the next mail server only when one gives no lasting answer.
func (v *Verifier) askHosts(ctx context.Context, hosts []string, mail envelope) (found outcome, err error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	for _, host := range hosts[:min(len(hosts), maxHostsTried)] {
		found, err = v.prober.check(ctx, host, mail)
		isBusy := err == nil && found.refusal != nil && found.refusal.isTemporary()
		if err == nil && !isBusy {
			return found, nil
		}
	}
	return found, err
}

func (v *Verifier) learnCatchAll(provider, domain string, found outcome) {
	if state := classifyProbe(provider, found.probe); state != catchAllUnknown {
		v.catchAll.set(domain, state == catchAllYes)
	}
}

func (v *Verifier) judge(provider, domain string, found outcome) verdict {
	if found.refusal != nil {
		return classifySessionRefusal(provider, *found.refusal)
	}
	if !found.recipient.isAccepted() {
		return classifyRefusal(provider, found.recipient)
	}
	return classifyAccepted(v.catchAllState(domain), disposableDomains[domain])
}

func (v *Verifier) catchAllState(domain string) catchAllState {
	isCatchAll, isKnown := v.catchAll.get(domain)
	switch {
	case !isKnown:
		return catchAllUnknown
	case isCatchAll:
		return catchAllYes
	default:
		return catchAllNo
	}
}

func verdictForError(err error) verdict {
	switch {
	case errors.Is(err, errUnsupported):
		return verdictUnsupported
	case errors.Is(err, errBadSyntax):
		return verdictBadSyntax
	case errors.Is(err, errPaused):
		return verdictPaused
	case errors.Is(err, errIPRefused):
		return verdictIPBlocked
	case errors.Is(err, tunnel.ErrUnavailable):
		return verdictNoServer
	case errors.Is(err, errUnsafeHost):
		return verdictUnsafe
	case errors.Is(err, errConnect):
		return verdictUnreachable
	default:
		return verdictTimeout
	}
}

// probeFor reuses the made-up address for a domain. A server that asks strangers to come
// back later would otherwise treat every retry as a new stranger.
func (v *Verifier) probeFor(domain string) string {
	probe, isKnown := v.probes.get(domain)
	if !isKnown {
		probe = randomAddress(domain)
		v.probes.set(domain, probe)
	}
	return probe
}

func randomAddress(domain string) string {
	return "no-such-user-" + strings.ToLower(rand.Text()) + "@" + domain
}
