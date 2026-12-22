package verify

import (
	"regexp"
	"strings"
	"time"
)

var smtpCodePattern = regexp.MustCompile(`^([245]\d\d)[ -]`)

// Bounce is what a mail server wrote when it returned a message. Host is the server that
// refused it, Status is a code such as 5.1.1, and Text is the server's own wording.
type Bounce struct {
	Host   string
	Status string
	Text   string
}

func (b Bounce) reply() reply {
	text := strings.TrimSpace(b.Text)
	answer := reply{code: 550, enhanced: b.Status}
	if strings.HasPrefix(b.Status, "4") {
		answer.code = 450
	}
	if found := smtpCodePattern.FindString(text); found != "" {
		if found[0] == '4' {
			answer.code = 450
		}
		text = text[len(found):]
	}
	if own := enhancedPattern.FindString(text); own != "" {
		answer.enhanced = own
	}
	answer.text = text
	return answer
}

func (b Bounce) verdict() verdict { return classifyRefusal(providerOf(b.Host), b.reply()) }

// SaysNoMailbox reports whether the bounce clearly means that the mailbox does not exist.
func (b Bounce) SaysNoMailbox() bool { return b.verdict() == verdictNotFound }

// CanConfirm reports whether sending an email could settle this result.
func (r Result) CanConfirm() bool { return r.Status == Unknown && r.Provider != "" }

// Bounced returns the result after a message to the address came back. Only a bounce about
// the mailbox decides anything: a message refused as spam says nothing about the address.
func (r Result) Bounced(bounce Bounce) Result {
	answer := bounce.verdict()
	switch answer {
	case verdictNotFound, verdictDisabled, verdictFull:
	default:
		answer = verdictUnconfirmed
	}
	return r.settled(answer, bounce.Text)
}

// Delivered returns the result after a message to a made-up address at the same domain came
// back and the message to this address did not.
func (r Result) Delivered() Result {
	if r.Flags.Disposable {
		return r.settled(verdictDisposable, "")
	}
	return r.settled(verdictConfirmed, "")
}

// Unconfirmed returns the result when the domain's bounces could not settle it.
func (r Result) Unconfirmed() Result { return r.settled(verdictUnconfirmed, "") }

func (r Result) settled(answer verdict, text string) Result {
	r.Status, r.Reason, r.Retryable = answer.status, answer.reason, retryable[answer]
	r.Reply, r.Cached = text, false
	r.RulesVersion, r.CheckedAt = RulesVersion, time.Now().UTC()
	return r
}

// MadeUpAddress returns a random address at the domain that nobody can own.
func MadeUpAddress(domain string) string { return randomAddress(domain) }
