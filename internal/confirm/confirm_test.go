package confirm

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ifaizk5/email-verifier/internal/confirm/fakegmail"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

const noSuchUser = "550-5.1.1 The email account that you tried to reach does not exist.\n 550 5.1.1 Please try again"

var fastTiming = Timing{Poll: 5 * time.Millisecond, ProbeWait: 300 * time.Millisecond, MinWait: 150 * time.Millisecond}

func isMadeUp(email string) bool { return strings.HasPrefix(email, "no-such-user-") }

func startGmail(t *testing.T, bounce func(string) string) (*fakegmail.Server, Account) {
	t.Helper()
	certificate, trusted, err := fakegmail.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	gmail := &fakegmail.Server{Bounce: bounce}
	stop, err := gmail.Start(certificate)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	credentials, err := NewCredentials("me@gmail.com", "ABCD efgh ijkl mnop")
	if err != nil {
		t.Fatal(err)
	}
	return gmail, Account{Server: Server{SMTP: gmail.SMTP, IMAP: gmail.IMAP, TLS: trusted}, Credentials: credentials}
}

func unknown(email string) verify.Result {
	return verify.Result{Email: email, Status: verify.Unknown, Reason: "ip_blocked", Provider: "Zoho", Reply: "old"}
}

func runWith(t *testing.T, account Account, results ...verify.Result) (map[string]verify.Result, error) {
	t.Helper()
	since, err := account.Mark(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reported := map[string]verify.Result{}
	err = Run(context.Background(), Sender{account, since, fastTiming}, results, func(result verify.Result) {
		reported[result.Email] = result
	})
	return reported, err
}

func TestAnswersFromBounces(t *testing.T) {
	cases := map[string]struct {
		probe, person string
		status        verify.Status
		reason        string
		isEmailed     bool
	}{
		"only the made-up address bounces": {noSuchUser, "", verify.Valid, "confirmed_by_email", true},
		"both bounce":                      {noSuchUser, noSuchUser, verify.Invalid, "mailbox_not_found", true},
		"mailbox is full":                  {noSuchUser, "552 5.2.2 over quota", verify.Risky, "mailbox_full", true},
		"person refused as spam":           {noSuchUser, "550 5.7.1 blocked as spam", verify.Unknown, "email_inconclusive", true},
		"gave up after delays":             {noSuchUser, "451 4.7.1 try later", verify.Unknown, "email_inconclusive", true},
		"nothing bounces":                  {"", "", verify.Unknown, "email_inconclusive", false},
		"made-up address refused as spam":  {"550 5.7.1 blocked as spam", "", verify.Unknown, "email_inconclusive", false},
		"bare refusal":                     {"550 rejected", "", verify.Unknown, "email_inconclusive", false},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gmail, account := startGmail(t, func(recipient string) string {
				if isMadeUp(recipient) {
					return test.probe
				}
				return test.person
			})
			reported, err := runWith(t, account, unknown("Person@example.com"))
			got := reported["Person@example.com"]
			if err != nil || got.Status != test.status || got.Reason != test.reason {
				t.Errorf("got %+v, %v", got, err)
			}
			if isEmailed := slices.Contains(gmail.Sent(), "Person@example.com"); isEmailed != test.isEmailed {
				t.Errorf("emailed the person: %v, want %v", isEmailed, test.isEmailed)
			}
		})
	}
}

func TestOneMadeUpAddressPerDomain(t *testing.T) {
	gmail, account := startGmail(t, func(recipient string) string {
		if isMadeUp(recipient) || strings.HasPrefix(recipient, "gone@") {
			return noSuchUser
		}
		return ""
	})
	reported, err := runWith(t, account, unknown("a@one.example"), unknown("gone@one.example"), unknown("b@two.example"))
	if err != nil || reported["a@one.example"].Status != verify.Valid || reported["gone@one.example"].Status != verify.Invalid || reported["b@two.example"].Status != verify.Valid {
		t.Errorf("got %+v, %v", reported, err)
	}
	if sent := gmail.Sent(); len(sent) != 5 {
		t.Errorf("sent %q", sent)
	}
}

func TestOnlyNewBouncesAreReadAndNothingChanges(t *testing.T) {
	gmail, account := startGmail(t, func(string) string { return noSuchUser })
	if _, err := runWith(t, account, unknown("a@example.com")); err != nil {
		t.Fatal(err)
	}
	for _, command := range gmail.Commands() {
		verb := strings.Fields(command)[0]
		isReadOnly := slices.Contains([]string{"LOGIN", "EXAMINE", "LOGOUT"}, verb) ||
			strings.HasPrefix(command, "UID SEARCH") || strings.Contains(command, "BODY.PEEK[]")
		if !isReadOnly || strings.HasPrefix(command, "UID FETCH 1") {
			t.Errorf("unexpected command %q", command)
		}
	}
}

func TestMessageIsHonest(t *testing.T) {
	gmail, account := startGmail(t, func(string) string { return "" })
	if err := account.Send(context.Background(), "a@example.com"); err != nil {
		t.Fatal(err)
	}
	message := gmail.Messages()[0]
	for _, part := range []string{"From: <me@gmail.com>", "To: <a@example.com>", "Subject: " + Subject, "Auto-Submitted: auto-generated", "\n\nHello,\n"} {
		if !strings.Contains(message, part) {
			t.Errorf("%q is missing in %q", part, message)
		}
	}
}

func TestSignIn(t *testing.T) {
	_, account := startGmail(t, func(string) string { return "" })
	if err := account.Test(context.Background()); err != nil {
		t.Error(err)
	}
	account.Credentials.AppPassword = "wrongwrongwrongw"
	if err := account.Test(context.Background()); !errors.Is(err, errSignIn) {
		t.Errorf("got %v", err)
	}
	if _, err := account.Mark(context.Background()); !errors.Is(err, errSignIn) {
		t.Errorf("got %v", err)
	}
	for _, password := range []string{"", "my usual password", "abcdefghijklmno1", "abcdefghijklmnop\"\r\nx"} {
		if _, err := NewCredentials("me@gmail.com", password); !errors.Is(err, errAppPassword) {
			t.Errorf("%q: got %v", password, err)
		}
	}
}

// brokenMailbox cannot read bounces, so silence must not be taken for a delivery.
type brokenMailbox struct{}

func (b *brokenMailbox) Send(context.Context, string) error { return nil }

func (b *brokenMailbox) Bounces(context.Context, Mark) (map[string]verify.Bounce, error) {
	return nil, errors.New("offline")
}

func TestLostConnectionNeverMeansValid(t *testing.T) {
	timing := Timing{Poll: time.Millisecond}
	err := Run(context.Background(), Sender{&brokenMailbox{}, 1, timing}, []verify.Result{unknown("a@example.com")}, func(result verify.Result) {
		t.Errorf("reported %+v", result)
	})
	if err == nil {
		t.Error("the failure was hidden")
	}
}

func TestStopEndsTheWait(t *testing.T) {
	_, account := startGmail(t, func(string) string { return "" })
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	slow := Timing{Poll: 5 * time.Millisecond, ProbeWait: time.Hour, MinWait: time.Hour}
	err := Run(ctx, Sender{account, 1, slow}, []verify.Result{unknown("a@example.com")}, func(verify.Result) {})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestDelayNoticeIsNotABounce(t *testing.T) {
	if found := parseBounce([]byte(fakegmail.Report("a@example.com", "delayed", "451 later"))); len(found) != 0 {
		t.Errorf("got %+v", found)
	}
	for _, content := range []string{"", "Subject: hi\r\n\r\nhello", "Content-Type: multipart/report\r\n\r\n"} {
		if found := parseBounce([]byte(content)); len(found) != 0 {
			t.Errorf("%q gave %+v", content, found)
		}
	}
}

func TestDailyLimit(t *testing.T) {
	log := Log{Path: filepath.Join(t.TempDir(), "emailed.json")}
	if err := log.Reserve([]string{"a@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := log.Reserve([]string{"b@example.com", "a@example.com"}); err == nil {
		t.Error("the same person could be emailed twice")
	}
	if left, err := log.Left(); err != nil || left != DailyLimit-1 {
		t.Errorf("got %d left, %v", left, err)
	}
	if err := log.Reserve(make([]string, DailyLimit)); err == nil {
		t.Error("the limit was passed")
	}
}
