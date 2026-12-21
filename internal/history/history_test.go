package history

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ifaizk5/email-verifier/internal/verify"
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
	session := NewSession("full", 2)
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
	session := NewSession("fast", 0)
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
	session := NewSession("fast", 2)
	session.Put(verify.Result{Email: "a"}, verify.Result{Email: "b"})
	got := session.Select([]string{"b", "missing", "a"})
	if len(got) != 2 || got[0].Email != "b" || got[1].Email != "a" {
		t.Errorf("got %v", got)
	}
}
