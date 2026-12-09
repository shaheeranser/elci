package control

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const DefaultSocketName = "control.sock"

func SocketPath(runtimeDir string) string {
	if runtimeDir == "" {
		return filepath.Join(os.TempDir(), fmt.Sprintf("elci-%d", os.Getuid()), DefaultSocketName)
	}
	return filepath.Join(runtimeDir, "elci", DefaultSocketName)
}

// listen keeps a lock for the listener lifetime so two Elçi processes cannot
// race to remove and replace the same stale socket.
func listen(ctx context.Context, path string) (*net.UnixListener, *os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || stat.Uid != uint32(os.Getuid()) || info.Mode().Perm()&0077 != 0 {
		return nil, nil, errors.New("control socket directory must be private and owned by the current user")
	}
	fd, err := syscall.Open(path+".lock", syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, nil, fmt.Errorf("open control socket lock: %w", err)
	}
	lock := os.NewFile(uintptr(fd), path+".lock")
	live := false
	defer func() {
		if !live {
			lock.Close()
		}
	}()
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, nil, fmt.Errorf("lock control socket: %w", err)
	}
	if current, err := os.Lstat(path); err == nil {
		if current.Mode()&os.ModeSocket == 0 {
			return nil, nil, fmt.Errorf("control path already exists and is not a socket: %s", path)
		}
		dialer := net.Dialer{Timeout: time.Second}
		conn, err := dialer.DialContext(ctx, "unix", path)
		if err == nil {
			conn.Close()
			return nil, nil, errors.New("control socket is already serving")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, nil, fmt.Errorf("probe control socket: %w", err)
		}
		if err := os.Remove(path); err != nil {
			return nil, nil, fmt.Errorf("remove stale control socket: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, nil, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		listener.Close()
		return nil, nil, err
	}
	live = true
	return listener, lock, nil
}
