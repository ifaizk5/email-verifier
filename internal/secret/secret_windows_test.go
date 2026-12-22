package secret

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSecretIsEncryptedOnDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.bin")
	var loaded string
	if isSaved, err := Load(path, &loaded); isSaved || err != nil {
		t.Fatalf("got %v, %v", isSaved, err)
	}
	if err := Save(path, "hunter2hunter2"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil || bytes.Contains(content, []byte("hunter2")) {
		t.Fatalf("the secret is readable, %v", err)
	}
	if isSaved, err := Load(path, &loaded); !isSaved || err != nil || loaded != "hunter2hunter2" {
		t.Fatalf("got %q, %v, %v", loaded, isSaved, err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, &loaded); err == nil {
		t.Error("a damaged file was accepted")
	}
	if Remove(path) != nil || Remove(path) != nil {
		t.Error("removing failed")
	}
}
