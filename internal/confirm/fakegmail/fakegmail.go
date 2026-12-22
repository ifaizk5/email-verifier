// Package fakegmail is a small stand-in for Gmail, so tests never email anyone.
package fakegmail

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// AppPassword is the only password the server accepts.
const AppPassword = "abcdefghijklmnop"

var (
	recipientPattern = regexp.MustCompile(`(?i)^RCPT TO:<(.+)>`)
	fetchPattern     = regexp.MustCompile(`UID FETCH ([\d,]+) `)
)

// Server accepts mail and bounces it. Bounce returns the refusal for a recipient, such as
// "550 5.1.1 no such user", or an empty string to stay silent.
type Server struct {
	Bounce func(recipient string) string
	SMTP   string
	IMAP   string

	mu       sync.Mutex
	sent     []string
	messages []string
	inbox    []string
	commands []string
}

// Start listens on two free local ports until the returned function is called.
func (s *Server) Start(certificate tls.Certificate) (stop func(), err error) {
	config := &tls.Config{Certificates: []tls.Certificate{certificate}}
	outgoing, err := tls.Listen("tcp", orAnyPort(s.SMTP), config)
	if err != nil {
		return nil, err
	}
	incoming, err := tls.Listen("tcp", orAnyPort(s.IMAP), config)
	if err != nil {
		outgoing.Close()
		return nil, err
	}
	s.SMTP, s.IMAP = outgoing.Addr().String(), incoming.Addr().String()
	// An older message, which must never be read.
	s.inbox = []string{"From: friend@example.com\r\n\r\nprivate"}
	go serve(outgoing, s.speakSMTP)
	go serve(incoming, s.speakIMAP)
	return func() { outgoing.Close(); incoming.Close() }, nil
}

func orAnyPort(address string) string {
	if address == "" {
		return "127.0.0.1:0"
	}
	return address
}

func serve(listener net.Listener, speak func(net.Conn)) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			speak(conn)
		}()
	}
}

// Sent returns the recipients in the order they were emailed.
func (s *Server) Sent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.sent...)
}

// Messages returns every message as it was sent.
func (s *Server) Messages() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.messages...)
}

// Commands returns every request to read mail.
func (s *Server) Commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.commands...)
}

func (s *Server) speakSMTP(conn net.Conn) {
	lines := bufio.NewScanner(conn)
	say := func(text string) { fmt.Fprint(conn, text+"\r\n") }
	recipient := ""
	say("220 fake")
	for lines.Scan() {
		line := lines.Text()
		switch verb := strings.ToUpper(strings.Fields(line + " ?")[0]); verb {
		case "EHLO":
			say("250-fake\r\n250 AUTH PLAIN")
		case "AUTH":
			if !isRightPassword(line) {
				say("535 5.7.8 Username and Password not accepted")
				continue
			}
			say("235 ok")
		case "RCPT":
			recipient = recipientPattern.FindStringSubmatch(line)[1]
			say("250 ok")
		case "DATA":
			say("354 go on")
			s.accept(recipient, readMessage(lines))
			say("250 ok")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func readMessage(lines *bufio.Scanner) string {
	text := []string{}
	for lines.Scan() && lines.Text() != "." {
		text = append(text, lines.Text())
	}
	return strings.Join(text, "\n")
}

func (s *Server) accept(recipient, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, recipient)
	s.messages = append(s.messages, message)
	if refusal := s.Bounce(recipient); refusal != "" {
		s.inbox = append(s.inbox, Report(recipient, "failed", refusal))
	}
}

func (s *Server) speakIMAP(conn net.Conn) {
	lines := bufio.NewScanner(conn)
	fmt.Fprint(conn, "* OK fake\r\n")
	for lines.Scan() {
		tag, command, _ := strings.Cut(lines.Text(), " ")
		s.mu.Lock()
		s.commands = append(s.commands, command)
		answer, isOK := s.answer(command)
		s.mu.Unlock()
		outcome := "OK done"
		if !isOK {
			outcome = "NO [AUTHENTICATIONFAILED] Invalid credentials"
		}
		fmt.Fprintf(conn, "%s%s %s\r\n", answer, tag, outcome)
	}
}

func (s *Server) answer(command string) (text string, isOK bool) {
	switch {
	case strings.HasPrefix(command, "LOGIN"):
		return "", strings.HasSuffix(command, `"`+AppPassword+`"`)
	case strings.HasPrefix(command, "EXAMINE"):
		return fmt.Sprintf("* OK [UIDNEXT %d] Predicted next UID.\r\n", len(s.inbox)+1), true
	case strings.HasPrefix(command, "UID SEARCH"):
		return s.search(command), true
	case strings.HasPrefix(command, "UID FETCH"):
		return s.fetch(fetchPattern.FindStringSubmatch(command)[1]), true
	default:
		return "", true
	}
}

// search copies a habit of real servers: "9:*" returns the last message even below 9.
func (s *Server) search(command string) string {
	var first int
	fmt.Sscanf(command, "UID SEARCH UID %d:*", &first)
	numbers := []string{}
	for number := min(first, len(s.inbox)); number <= len(s.inbox); number++ {
		numbers = append(numbers, strconv.Itoa(number))
	}
	return "* SEARCH " + strings.Join(numbers, " ") + "\r\n"
}

func (s *Server) fetch(numbers string) string {
	text := ""
	for _, field := range strings.Split(numbers, ",") {
		number, _ := strconv.Atoi(field)
		message := s.inbox[number-1]
		text += fmt.Sprintf("* %d FETCH (UID %d BODY[]<0> {%d}\r\n%s)\r\n", number, number, len(message), message)
	}
	return text
}

// Report builds a delivery report in the layout Gmail uses.
func Report(recipient, action, refusal string) string {
	text := `From: Mail Delivery Subsystem <mailer-daemon@googlemail.com>
Subject: Delivery Status Notification
Content-Type: multipart/report; boundary="b1"; report-type=delivery-status

--b1
Content-Type: multipart/related; boundary="b2"

--b2
Content-Type: text/plain; charset="UTF-8"

Address not found
--b2--
--b1
Content-Type: message/delivery-status

Reporting-MTA: dns; googlemail.com
Arrival-Date: Tue, 22 Dec 2026 01:00:00 -0800 (PST)

Final-Recipient: rfc822; ` + recipient + `
Action: ` + action + `
Status: 5.0.0
Remote-MTA: dns; mx.example.com. (192.0.2.1, the server for the domain example.com.)
Diagnostic-Code: smtp; ` + refusal + `
Last-Attempt-Date: Tue, 22 Dec 2026 01:00:01 -0800 (PST)

--b1
Content-Type: message/rfc822

Subject: the returned message

--b1--
`
	return strings.ReplaceAll(text, "\n", "\r\n")
}
