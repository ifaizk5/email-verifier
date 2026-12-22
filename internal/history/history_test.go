package history

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ifaizk5/inboxtruth/internal/verify"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(filepath.Join(t.TempDir(), "history"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSaveLoadDelete(t *testing.T) {
	store := newStore(t)
	session := NewSession("full", "", 2)
	session.Put(verify.Result{Email: "a@example.com", Status: verify.Unknown}, verify.Result{Email: "b@example.com", Status: verify.Valid})
	session.Put(verify.Result{Email: "a@example.com", Status: verify.Valid})
	if err := store.Save(session); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(session.Summary.ID)
	if err != nil || len(loaded.Results) != 2 || loaded.Summary.Counts[verify.Valid] != 2 || loaded.Summary.Counts[verify.Unknown] != 0 {
		t.Fatalf("got %+v, %v", loaded, err)
	}
	if err := store.Delete(session.Summary.ID); err != nil {
		t.Fatal(err)
	}
	if summaries, err := store.List(); err != nil || len(summaries) != 0 {
		t.Errorf("got %v, %v", summaries, err)
	}
}

func TestDamagedFileDoesNotHideOthers(t *testing.T) {
	store := newStore(t)
	session := NewSession("fast", "", 0)
	if err := store.Save(session); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(store.folder, "20200101-000000.000"+summarySuffix)
	if err := os.WriteFile(broken, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	summaries, err := store.List()
	if len(summaries) != 1 || err == nil {
		t.Errorf("got %v, %v", summaries, err)
	}
}

func TestPathsCannotEscapeTheFolder(t *testing.T) {
	store := newStore(t)
	for _, id := range []string{"", "../secret", `..\secret`, "20200101-000000.000/../x"} {
		if _, err := store.Load(id); err == nil {
			t.Errorf("%q was loaded", id)
		}
		if err := store.Delete(id); err == nil {
			t.Errorf("%q was deleted", id)
		}
	}
}

func TestSelectKeepsGivenOrder(t *testing.T) {
	session := NewSession("fast", "", 2)
	session.Put(verify.Result{Email: "a"}, verify.Result{Email: "b"})
	got := session.Select([]string{"b", "missing", "a"})
	if len(got) != 2 || got[0].Email != "b" || got[1].Email != "a" {
		t.Errorf("got %v", got)
	}
}

func TestProgressSurvivesACrash(t *testing.T) {
	store := newStore(t)
	session := NewSession("full", "a\nb\nc", 3)
	id := session.Summary.ID
	if err := store.Save(session); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(id, []verify.Result{{Email: "a", Status: verify.Unknown}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.folder, id+progressSuffix)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A power cut in the middle of a line, and then a later start.
	if err := os.WriteFile(path, append(content, `{"email":"b","sta`...), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(id, []verify.Result{{Email: "a", Status: verify.Valid}}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(id)
	if err != nil || len(loaded.Results) != 1 || loaded.Results[0].Status != verify.Valid || loaded.Source != "a\nb\nc" {
		t.Fatalf("got %+v, %v", loaded, err)
	}
	if left := loaded.Remaining([]string{"a", "b", "c"}); len(left) != 2 {
		t.Errorf("remaining %v", left)
	}
	if summaries, err := store.List(); err != nil || summaries[0].Total != 1 || summaries[0].Counts[verify.Valid] != 1 {
		t.Errorf("got %+v, %v", summaries, err)
	}
	if err := store.Save(loaded); err != nil || store.has(id, progressSuffix) {
		t.Errorf("progress file is still there, %v", err)
	}
}

func TestDeletedSessionStaysDeleted(t *testing.T) {
	store := newStore(t)
	session := NewSession("full", "a", 1)
	if err := store.Save(session); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(session.Summary.ID); err != nil {
		t.Fatal(err)
	}
	err := store.Append(session.Summary.ID, []verify.Result{{Email: "a"}})
	if files, _ := os.ReadDir(store.folder); err != nil || len(files) != 0 {
		t.Errorf("%d files left, %v", len(files), err)
	}
}
