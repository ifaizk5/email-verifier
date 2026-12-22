package confirm

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ifaizk5/email-verifier/internal/history"
)

// DailyLimit keeps bounces rare enough that Google does not suspend the mailbox.
const DailyLimit = 20

const day = 24 * time.Hour

// Log remembers who was emailed in the last 24 hours, so nobody is emailed twice.
type Log struct {
	Path string
}

// Left returns how many more addresses can be confirmed now.
func (l Log) Left() (int, error) {
	recent, err := l.recent()
	return max(0, DailyLimit-len(recent)), err
}

// Reserve records the addresses before they are emailed. It records none if any is refused.
func (l Log) Reserve(emails []string) error {
	recent, err := l.recent()
	if err != nil {
		return err
	}
	if left := max(0, DailyLimit-len(recent)); len(emails) > left {
		return fmt.Errorf("you can confirm %d more addresses now. The limit is %d in 24 hours, to protect your mailbox", left, DailyLimit)
	}
	for _, email := range emails {
		if _, isRepeat := recent[email]; isRepeat {
			return fmt.Errorf("%s was already tried in the last 24 hours", email)
		}
		recent[email] = time.Now()
	}
	return history.WriteJSON(l.Path, recent)
}

func (l Log) recent() (map[string]time.Time, error) {
	recent := map[string]time.Time{}
	content, err := os.ReadFile(l.Path)
	if errors.Is(err, os.ErrNotExist) {
		return recent, nil
	}
	if err != nil {
		return recent, err
	}
	if err := json.Unmarshal(content, &recent); err != nil {
		return recent, fmt.Errorf("the list of emailed addresses is damaged: %w", err)
	}
	for email, sentAt := range recent {
		if time.Since(sentAt) >= day {
			delete(recent, email)
		}
	}
	return recent, nil
}
