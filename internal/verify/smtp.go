package verify

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"regexp"
	"strings"
)

const maxSessionBytes = 64 << 10

var (
	errConnect      = errors.New("could not connect to mail server")
	enhancedPattern = regexp.MustCompile(`^[245]\.\d{1,3}\.\d{1,3}\b`)
)

type reply struct {
	code     int
	enhanced string
	text     string
}

func (r reply) isAccepted() bool  { return r.code == 250 || r.code == 251 }
func (r reply) isTemporary() bool { return r.code/100 == 4 }
func (r reply) isPermanent() bool { return r.code/100 == 5 }
func (r reply) String() string    { return fmt.Sprintf("%d %s", r.code, r.text) }

// outcome holds what one SMTP session revealed. refusal is set when the server
// turned us away before judging the recipient. probe is nil when it was not answered.
type outcome struct {
	refusal   *reply
	recipient reply
	probe     *reply
}

// answer is the reply that decided the session.
func (o outcome) answer() reply {
	if o.refusal != nil {
		return *o.refusal
	}
	return o.recipient
}

// envelope lists the recipients to test. An empty probe skips the catch-all test.
type envelope struct {
	recipient string
	probe     string
}

type prober struct {
	dial   dialFunc
	helo   string
	sender string
}

func (p *prober) check(ctx context.Context, host string, mail envelope) (outcome, error) {
	conn, err := p.dial(ctx, host)
	if err != nil {
		return outcome{}, fmt.Errorf("%w: %w", errConnect, err)
	}
	defer conn.Close()
	// Closing the connection unblocks any read when time runs out or the user stops.
	stopWatching := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopWatching()

	s := newSession(conn)
	defer s.quit()
	return s.run(p, host, mail)
}

type session struct {
	conn       net.Conn
	reader     *textproto.Reader
	extensions map[string]bool
}

func newSession(conn net.Conn) *session {
	s := &session{}
	s.attach(conn)
	return s
}

// attach starts a fresh reader, which also drops plaintext buffered before a TLS upgrade.
func (s *session) attach(conn net.Conn) {
	s.conn = conn
	s.reader = textproto.NewReader(bufio.NewReader(io.LimitReader(conn, maxSessionBytes)))
}

func (s *session) run(p *prober, host string, mail envelope) (outcome, error) {
	banner, err := s.read()
	if err != nil {
		return outcome{}, err
	}
	if banner.code != 220 {
		return outcome{refusal: &banner}, nil
	}
	found, err := s.greetAndTest(p, mail)
	if err != nil || !s.needsTLS(found) {
		return found, err
	}
	if err := s.startTLS(host); err != nil {
		return outcome{}, err
	}
	return s.greetAndTest(p, mail)
}

func (s *session) greetAndTest(p *prober, mail envelope) (outcome, error) {
	greeting, err := s.hello(p.helo)
	if err != nil {
		return outcome{}, err
	}
	if greeting.code != 250 {
		return outcome{refusal: &greeting}, nil
	}
	from := "MAIL FROM:<" + p.sender + ">"
	if s.extensions["PIPELINING"] {
		return s.testPipelined(from, mail)
	}
	return s.testInTurn(from, mail)
}

func (s *session) hello(name string) (reply, error) {
	greeting, err := s.command("EHLO " + name)
	if err != nil {
		return reply{}, err
	}
	if greeting.isPermanent() {
		s.extensions = nil
		return s.command("HELO " + name)
	}
	s.extensions = parseExtensions(greeting.text)
	return greeting, nil
}

func parseExtensions(text string) map[string]bool {
	extensions := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			extensions[strings.ToUpper(fields[0])] = true
		}
	}
	return extensions
}

// testPipelined sends every command at once, which saves up to two round trips.
func (s *session) testPipelined(from string, mail envelope) (outcome, error) {
	commands := []string{from, rcptTo(mail.recipient)}
	if mail.probe != "" {
		commands = append(commands, rcptTo(mail.probe))
	}
	if err := s.write(commands...); err != nil {
		return outcome{}, err
	}
	sender, err := s.read()
	if err != nil {
		return outcome{}, err
	}
	recipient, recipientErr := s.read()
	var probe *reply
	if mail.probe != "" && recipientErr == nil {
		probe = optional(s.read())
	}
	if !sender.isAccepted() {
		return outcome{refusal: &sender}, nil
	}
	return outcome{recipient: recipient, probe: probe}, recipientErr
}

func (s *session) testInTurn(from string, mail envelope) (outcome, error) {
	sender, err := s.command(from)
	if err != nil {
		return outcome{}, err
	}
	if !sender.isAccepted() {
		return outcome{refusal: &sender}, nil
	}
	recipient, err := s.command(rcptTo(mail.recipient))
	if err != nil {
		return outcome{}, err
	}
	found := outcome{recipient: recipient}
	// A busy server must see the made-up address now, or it would ask it to wait again later.
	if mail.probe != "" && (recipient.isAccepted() || recipient.isTemporary()) {
		found.probe = optional(s.command(rcptTo(mail.probe)))
	}
	return found, nil
}

// optional drops a failed catch-all test: the recipient's own answer still counts.
func optional(r reply, err error) *reply {
	if err != nil {
		return nil
	}
	return &r
}

func rcptTo(address string) string { return "RCPT TO:<" + address + ">" }

func (s *session) needsTLS(found outcome) bool {
	answer := found.answer()
	asksForTLS := answer.code == 530 ||
		answer.isPermanent() && strings.Contains(strings.ToUpper(answer.text), "STARTTLS")
	return asksForTLS && s.extensions["STARTTLS"]
}

func (s *session) startTLS(host string) error {
	ready, err := s.command("STARTTLS")
	if err != nil {
		return err
	}
	if ready.code != 220 {
		return fmt.Errorf("STARTTLS refused: %s", ready)
	}
	// Mail servers often use certificates that don't match their name. Encryption here
	// only satisfies the server's policy: no message or credential is ever sent.
	s.attach(tls.Client(s.conn, &tls.Config{ServerName: host, InsecureSkipVerify: true}))
	return nil
}

func (s *session) command(line string) (reply, error) {
	if err := s.write(line); err != nil {
		return reply{}, err
	}
	return s.read()
}

func (s *session) write(lines ...string) error {
	_, err := io.WriteString(s.conn, strings.Join(lines, "\r\n")+"\r\n")
	return err
}

func (s *session) read() (reply, error) {
	code, text, err := s.reader.ReadResponse(0)
	if err != nil {
		return reply{}, err
	}
	return reply{code: code, enhanced: enhancedPattern.FindString(text), text: text}, nil
}

// quit is a courtesy: the answer is already known, so a failure changes nothing.
func (s *session) quit() { _ = s.write("QUIT") }
