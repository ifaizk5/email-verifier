package confirm

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

// A bounce states its reason near the top. The returned message follows it.
const maxBounceBytes = 256 << 10

var (
	nextUIDPattern = regexp.MustCompile(`\[UIDNEXT (\d+)\]`)
	literalPattern = regexp.MustCompile(`\{(\d+)\}$`)
)

// Mark is a place in the inbox. Messages that arrive later have this number or a higher one.
type Mark uint32

// Mark returns the place where the next message will arrive.
func (a Account) Mark(ctx context.Context) (Mark, error) {
	box, err := a.openInbox(ctx)
	if err != nil {
		return 0, err
	}
	defer box.close()
	return box.next, nil
}

// Bounces reads only messages that mail servers sent after the mark. It never marks
// anything as read.
func (a Account) Bounces(ctx context.Context, since Mark) (map[string]verify.Bounce, error) {
	box, err := a.openInbox(ctx)
	if err != nil {
		return nil, err
	}
	defer box.close()
	found, err := box.command(fmt.Sprintf(`UID SEARCH UID %d:* OR FROM "mailer-daemon" FROM "postmaster"`, since))
	if err != nil {
		return nil, err
	}
	numbers := numbersFrom(found.lines, since)
	if len(numbers) == 0 {
		return nil, nil
	}
	fetched, err := box.command(fmt.Sprintf("UID FETCH %s (BODY.PEEK[]<0.%d>)", strings.Join(numbers, ","), maxBounceBytes))
	if err != nil {
		return nil, err
	}
	bounces := map[string]verify.Bounce{}
	for _, message := range fetched.literals {
		for recipient, bounce := range parseBounce(message) {
			bounces[recipient] = bounce
		}
	}
	return bounces, nil
}

// numbersFrom drops older messages: a server answers "9:*" with the last message even when
// its number is below 9.
func numbersFrom(lines []string, since Mark) []string {
	numbers := []string{}
	for _, line := range lines {
		list, isSearch := strings.CutPrefix(line, "* SEARCH")
		if !isSearch {
			continue
		}
		for _, field := range strings.Fields(list) {
			if number, err := strconv.ParseUint(field, 10, 32); err == nil && Mark(number) >= since {
				numbers = append(numbers, field)
			}
		}
	}
	return numbers
}

// inbox is a small read-only IMAP client: just the four commands this package needs.
type inbox struct {
	conn   io.ReadWriteCloser
	reader *bufio.Reader
	tag    int
	next   Mark
}

type response struct {
	lines    []string
	literals [][]byte
}

var errRefused = errors.New("Gmail refused the request")

func (a Account) openInbox(ctx context.Context) (*inbox, error) {
	conn, err := a.dial(ctx, a.Server.IMAP)
	if err != nil {
		return nil, err
	}
	box := &inbox{conn: conn, reader: bufio.NewReader(conn)}
	if err := box.open(a.Credentials); err != nil {
		conn.Close()
		return nil, err
	}
	return box, nil
}

func (b *inbox) open(credentials Credentials) error {
	if _, err := b.readLine(); err != nil {
		return fmt.Errorf("Gmail did not respond: %w", err)
	}
	_, err := b.command(fmt.Sprintf(`LOGIN "%s" "%s"`, credentials.Address, credentials.AppPassword))
	if errors.Is(err, errRefused) {
		return errSignIn
	}
	if err != nil {
		return err
	}
	// EXAMINE is the read-only form of SELECT.
	opened, err := b.command("EXAMINE INBOX")
	if err != nil {
		return err
	}
	next := nextUIDPattern.FindStringSubmatch(strings.Join(opened.lines, "\n"))
	if next == nil {
		return errors.New("Gmail did not say where new messages start")
	}
	number, err := strconv.ParseUint(next[1], 10, 32)
	b.next = Mark(number)
	return err
}

func (b *inbox) close() {
	// A courtesy: everything needed has already been read.
	_, _ = b.command("LOGOUT")
	b.conn.Close()
}

func (b *inbox) command(text string) (response, error) {
	b.tag++
	tag := fmt.Sprintf("a%d ", b.tag)
	if _, err := io.WriteString(b.conn, tag+text+"\r\n"); err != nil {
		return response{}, err
	}
	var answer response
	for {
		line, err := b.readFull(&answer)
		if err != nil {
			return answer, fmt.Errorf("the connection to Gmail was lost: %w", err)
		}
		outcome, isLast := strings.CutPrefix(line, tag)
		if !isLast {
			answer.lines = append(answer.lines, line)
			continue
		}
		if !strings.HasPrefix(outcome, "OK") {
			return answer, fmt.Errorf("%w: %s", errRefused, outcome)
		}
		return answer, nil
	}
}

// readFull reads one response line. A line ending in {n} continues after n raw bytes.
func (b *inbox) readFull(answer *response) (string, error) {
	line, err := b.readLine()
	for err == nil {
		size := literalPattern.FindStringSubmatch(line)
		if size == nil {
			return line, nil
		}
		length, convertErr := strconv.Atoi(size[1])
		if convertErr != nil || length > maxBounceBytes {
			return "", errors.New("a message was larger than requested")
		}
		literal := make([]byte, length)
		if _, err = io.ReadFull(b.reader, literal); err != nil {
			break
		}
		answer.literals = append(answer.literals, literal)
		line, err = b.readLine()
	}
	return line, err
}

func (b *inbox) readLine() (string, error) {
	line, err := b.reader.ReadString('\n')
	return strings.TrimRight(line, "\r\n"), err
}
