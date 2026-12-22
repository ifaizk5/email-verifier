package main

import (
	"testing"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

// The second pass was stopped after "c", while "a" was still being asked.
func TestSettleKeepsEveryAddressInPlace(t *testing.T) {
	busy := func(email string) verify.Result {
		return verify.Result{Email: email, Status: verify.Unknown, Reason: "temporary_failure"}
	}
	first := []verify.Result{busy("a"), {Email: "b", Status: verify.Valid}, busy("c")}
	got := settle(first, map[string]verify.Result{"c": {Email: "c", Status: verify.Invalid}})
	if len(got) != 3 || got[0] != busy("a") || got[1].Status != verify.Valid || got[2].Email != "c" || got[2].Status != verify.Invalid {
		t.Errorf("got %+v", got)
	}
}
