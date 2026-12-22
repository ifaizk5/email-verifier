package main

import (
	"testing"

	"github.com/ifaizk5/inboxtruth/internal/history"
)

func TestDeleteSessionsKeepsTheRest(t *testing.T) {
	app := newTestApp(t)
	ids := []string{"20260101-000000.000", "20260102-000000.000", "20260103-000000.000"}
	for _, id := range ids {
		session := history.NewSession("fast", "a", 1)
		session.Summary.ID = id
		if err := app.store.Save(session); err != nil {
			t.Fatal(err)
		}
	}
	// The bad id is reported, and the ones after it are still deleted.
	if err := app.DeleteSessions([]string{ids[0], "../bad", ids[2]}); err == nil {
		t.Error("the bad id was not reported")
	}
	if left := app.Sessions(); len(left) != 1 || left[0].ID != ids[1] {
		t.Errorf("left %+v", left)
	}
}
