package verify

import (
	"slices"
	"strings"
)

// RulesVersion changes whenever a rule below changes, so results can be compared over time.
const RulesVersion = "4"

// Status is the overall answer for an address.
type Status string

const (
	Valid   Status = "valid"
	Invalid Status = "invalid"
	Risky   Status = "risky"
	Unknown Status = "unknown"
)

// ReasonConnectionFailed means no mail server for the domain could be reached.
const ReasonConnectionFailed = "connection_failed"

const reasonTemporary = "temporary_failure"

type verdict struct {
	status Status
	reason string
}

// isBlock reports whether the server refused us rather than the address.
func (v verdict) isBlock() bool { return v == verdictBlocked || v == verdictIPBlocked }

var (
	verdictBadSyntax   = verdict{Invalid, "bad_syntax"}
	verdictNoMail      = verdict{Invalid, "domain_no_mail"}
	verdictNotFound    = verdict{Invalid, "mailbox_not_found"}
	verdictDisabled    = verdict{Invalid, "mailbox_disabled"}
	verdictFull        = verdict{Risky, "mailbox_full"}
	verdictCatchAll    = verdict{Risky, "catch_all"}
	verdictUnverified  = verdict{Risky, "catch_all_unverified"}
	verdictDisposable  = verdict{Risky, "disposable"}
	verdictAccepted    = verdict{Valid, "mailbox_accepted"}
	verdictConfirmed   = verdict{Valid, "confirmed_by_email"}
	verdictUnconfirmed = verdict{Unknown, "email_inconclusive"}
	verdictBlocked     = verdict{Unknown, "blocked"}
	verdictIPBlocked   = verdict{Unknown, "ip_blocked"}
	verdictNoServer    = verdict{Unknown, "own_server_unavailable"}
	verdictPaused      = verdict{Unknown, "provider_paused"}
	verdictTemporary   = verdict{Unknown, reasonTemporary}
	verdictTimeout     = verdict{Unknown, "timeout"}
	verdictUnreachable = verdict{Unknown, ReasonConnectionFailed}
	verdictUnsafe      = verdict{Unknown, "unsafe_mail_server"}
	verdictDNSFailure  = verdict{Unknown, "dns_failure"}
	verdictUnsupported = verdict{Unknown, "unsupported_address"}
	verdictNotChecked  = verdict{Unknown, "smtp_not_checked"}
	verdictOther       = verdict{Unknown, "unrecognised_reply"}
)

var retryable = map[verdict]bool{
	verdictBlocked: true, verdictPaused: true, verdictTemporary: true,
	verdictTimeout: true, verdictUnreachable: true, verdictDNSFailure: true,
	verdictNoServer: true,
}

// rule matches a refusal by enhanced code prefix or by phrase. An empty provider
// list applies to every mail server.
type rule struct {
	providers []string
	codes     []string
	phrases   []string
	verdict   verdict
}

// ipRule matches a refusal of the IP address we connect from.
var ipRule = rule{
	phrases: []string{
		"spamhaus", "blocklist", "block list", "blacklist", "dnsbl", "client host", "dynamic ip",
		"sender ip", "reverse dns",
	},
	verdict: verdictIPBlocked,
}

// The first match wins. A bare 550 matches nothing, so it never means "invalid".
var permanentRules = []rule{
	{
		providers: []string{"outlook.com", "mx.microsoft"},
		phrases:   []string{"recipient address rejected: access denied"},
		verdict:   verdictNotFound,
	},
	// These describe our sender, even when the text also says "user unknown".
	{
		phrases: []string{"sender address", "sender rejected", "sender verify"},
		verdict: verdictBlocked,
	},
	ipRule,
	{
		codes: []string{"5.1.1"},
		phrases: []string{
			"user unknown", "unknown user", "no such user", "no such recipient",
			"no such mailbox", "user not found", "mailbox not found", "recipient not found",
			"user does not exist", "mailbox does not exist", "account does not exist",
			"user doesn't exist",
		},
		verdict: verdictNotFound,
	},
	{codes: []string{"5.2.1"}, verdict: verdictDisabled},
	{codes: []string{"5.2.2"}, verdict: verdictFull},
	{
		codes:   []string{"5.7."},
		phrases: []string{"blocked", "reputation"},
		verdict: verdictBlocked,
	},
}

func (r rule) matches(provider string, answer reply) bool {
	if len(r.providers) > 0 && !slices.Contains(r.providers, provider) {
		return false
	}
	text := strings.ToLower(answer.text)
	return slices.ContainsFunc(r.codes, func(code string) bool { return hasCode(answer.enhanced, code) }) ||
		slices.ContainsFunc(r.phrases, func(phrase string) bool { return strings.Contains(text, phrase) })
}

// hasCode treats a code ending in a dot as a family: "5.7." covers 5.7.1 and 5.7.26.
func hasCode(actual, wanted string) bool {
	if strings.HasSuffix(wanted, ".") {
		return strings.HasPrefix(actual, wanted)
	}
	return actual == wanted
}

func classifyRefusal(provider string, answer reply) verdict {
	if answer.enhanced == "4.2.2" {
		return verdictFull
	}
	if answer.isTemporary() {
		return verdictTemporary
	}
	if !answer.isPermanent() {
		return verdictOther
	}
	for _, candidate := range permanentRules {
		if candidate.matches(provider, answer) {
			return candidate.verdict
		}
	}
	return verdictOther
}

// classifySessionRefusal covers a server that refused us before hearing the
// recipient, so the answer can never be "invalid".
func classifySessionRefusal(provider string, refusal reply) verdict {
	switch {
	case refusal.isTemporary():
		return verdictTemporary
	case ipRule.matches(provider, refusal):
		return verdictIPBlocked
	default:
		return verdictBlocked
	}
}

type catchAllState int

const (
	catchAllUnknown catchAllState = iota
	catchAllYes
	catchAllNo
)

func classifyProbe(provider string, probe *reply) catchAllState {
	switch {
	case probe == nil:
		return catchAllUnknown
	case probe.isAccepted():
		return catchAllYes
	case isRecipientLimit(*probe):
		return catchAllUnknown
	case probe.isPermanent() && !classifyRefusal(provider, *probe).isBlock():
		return catchAllNo
	default:
		return catchAllUnknown
	}
}

// isRecipientLimit spots servers that allow one recipient per message, which is common
// for the null sender. Such a refusal says nothing about the address itself.
func isRecipientLimit(answer reply) bool {
	text := strings.ToLower(answer.text)
	return answer.enhanced == "5.5.3" || strings.Contains(text, "recipients") || strings.Contains(text, "one recipient")
}

func classifyAccepted(state catchAllState, isDisposable bool) verdict {
	switch {
	case state == catchAllYes:
		return verdictCatchAll
	case state == catchAllUnknown:
		return verdictUnverified
	case isDisposable:
		return verdictDisposable
	default:
		return verdictAccepted
	}
}
