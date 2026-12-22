package confirm

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"regexp"
	"strings"
	"time"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

const connectionTimeout = 45 * time.Second

// Subject and body of every message. They say plainly why the person received it.
const (
	Subject = "Checking that this email address works"
	Body    = "Hello,\n\nThis is a one-time message to check that this email address works. " +
		"You do not need to reply or do anything.\n\nSorry for the interruption."
)

var (
	errAppPassword = errors.New("an app password has 16 letters. Create one in your Google account, and do not use your normal password")
	errSignIn      = errors.New("Google did not accept this address and app password")

	appPasswordPattern = regexp.MustCompile(`^[a-z]{16}$`)
)

// Server is where a mail provider accepts and stores mail. TLS is nil except in tests.
type Server struct {
	SMTP string
	IMAP string
	TLS  *tls.Config
}

// Gmail also serves Google Workspace addresses.
var Gmail = Server{SMTP: "smtp.gmail.com:465", IMAP: "imap.gmail.com:993"}

// Credentials open a Gmail mailbox.
type Credentials struct {
	Address     string `json:"address"`
	AppPassword string `json:"appPassword"`
}

// NewCredentials checks what the user typed. Google shows app passwords in groups of four.
func NewCredentials(address, appPassword string) (Credentials, error) {
	parsed, err := verify.ParseAddress(address)
	if err != nil {
		return Credentials{}, errors.New("enter a full Gmail or Google Workspace address")
	}
	appPassword = strings.ToLower(strings.Join(strings.Fields(appPassword), ""))
	if !appPasswordPattern.MatchString(appPassword) {
		return Credentials{}, errAppPassword
	}
	return Credentials{Address: parsed.String(), AppPassword: appPassword}, nil
}

// Account is a Gmail mailbox used to send messages and read bounces.
type Account struct {
	Server      Server
	Credentials Credentials
}

// Test signs in for sending and for reading, without sending anything.
func (a Account) Test(ctx context.Context) error {
	client, err := a.signInToSend(ctx)
	if err != nil {
		return err
	}
	defer client.Close()
	if _, err := a.Mark(ctx); err != nil {
		return err
	}
	return client.Quit()
}

// Send emails one address.
func (a Account) Send(ctx context.Context, to string) error {
	client, err := a.signInToSend(ctx)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := a.deliver(client, to); err != nil {
		return fmt.Errorf("the email was not sent: %w", err)
	}
	// Google already accepted the message, so a failed goodbye changes nothing.
	_ = client.Quit()
	return nil
}

func (a Account) deliver(client *smtp.Client, to string) error {
	if err := client.Mail(a.Credentials.Address); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(a.message(to)); err != nil {
		return err
	}
	return writer.Close()
}

func (a Account) message(to string) []byte {
	from := a.Credentials.Address
	domain := from[strings.LastIndexByte(from, '@')+1:]
	lines := []string{
		"From: <" + from + ">",
		"To: <" + to + ">",
		"Subject: " + Subject,
		"Date: " + time.Now().Format(time.RFC1123Z),
		"Message-ID: <" + strings.ToLower(rand.Text()) + "@" + domain + ">",
		"Auto-Submitted: auto-generated", // Keeps holiday replies away.
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		strings.ReplaceAll(Body, "\n", "\r\n"),
		"",
	}
	return []byte(strings.Join(lines, "\r\n"))
}

func (a Account) signInToSend(ctx context.Context) (*smtp.Client, error) {
	conn, err := a.dial(ctx, a.Server.SMTP)
	if err != nil {
		return nil, err
	}
	host, _, _ := net.SplitHostPort(a.Server.SMTP)
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("Gmail did not respond: %w", err)
	}
	if err := client.Auth(smtp.PlainAuth("", a.Credentials.Address, a.Credentials.AppPassword, host)); err != nil {
		client.Close()
		return nil, signInError(err)
	}
	return client, nil
}

// signInError tells a refused password from a lost connection.
func signInError(err error) error {
	var refusal *textproto.Error
	if errors.As(err, &refusal) && refusal.Code/100 == 5 {
		return errSignIn
	}
	return fmt.Errorf("Gmail did not respond: %w", err)
}

// dial opens an encrypted connection that ends by itself when time runs out.
func (a Account) dial(ctx context.Context, address string) (net.Conn, error) {
	dialer := &tls.Dialer{NetDialer: &net.Dialer{Timeout: connectionTimeout}, Config: a.Server.TLS}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("Gmail could not be reached: %w", err)
	}
	if err := conn.SetDeadline(time.Now().Add(connectionTimeout)); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
