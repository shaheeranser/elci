package control

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestServeDoesNotStartWorkerWhenSocketIsOwned(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "control.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listener, lock, err := listen(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	defer listener.Close()
	err = Serve(ctx, path, func(context.Context, net.Conn) {}, func(context.Context) {
		t.Error("background worker started before the socket was acquired")
	})
	if err == nil {
		t.Fatal("second daemon unexpectedly acquired the socket")
	}
}
