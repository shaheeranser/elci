package control

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestListenerPreservesNonSocketFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "control.sock")
	const original = "existing user data"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	listener, lock, err := listen(context.Background(), path)
	if err == nil {
		listener.Close()
		lock.Close()
		t.Fatal("listener replaced a regular file")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("existing file changed: %q, %v", got, err)
	}
}
