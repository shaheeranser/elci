package control

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestListenerReclaimsOnlyStaleSockets(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "control.sock")
	stale, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: path})
	if err != nil {
		t.Fatal(err)
	}
	stale.SetUnlinkOnClose(false)
	if err := stale.Close(); err != nil {
		t.Fatal(err)
	}
	listener, lock, err := listen(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	defer listener.Close()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("socket mode = %v", info.Mode().Perm())
	}
	if other, otherLock, err := listen(context.Background(), path); err == nil {
		other.Close()
		otherLock.Close()
		t.Fatal("second listener acquired the socket")
	}
}
