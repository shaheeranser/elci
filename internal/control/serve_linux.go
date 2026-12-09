package control

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
)

const (
	maxClients     = 16
	sessionTimeout = 3 * time.Minute
)

// Serve dispatches one conversation per connection and closes active
// connections at shutdown so pending approvals cannot outlive the daemon.
func Serve(ctx context.Context, path string, handler func(context.Context, net.Conn), worker func(context.Context)) error {
	listener, lock, err := listen(ctx, path)
	if err != nil {
		return err
	}
	defer lock.Close()
	defer listener.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	var active sync.WaitGroup
	slots := make(chan struct{}, maxClients)
	defer func() {
		cancel()
		active.Wait()
	}()
	if worker != nil {
		active.Add(1)
		go func() {
			defer active.Done()
			worker(ctx)
		}()
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case slots <- struct{}{}:
		}
		conn, err := listener.AcceptUnix()
		if err != nil {
			<-slots
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		active.Add(1)
		go func() {
			defer active.Done()
			defer func() { <-slots }()
			defer conn.Close()
			session, cancel := context.WithTimeout(ctx, sessionTimeout)
			defer cancel()
			stop := context.AfterFunc(session, func() { conn.Close() })
			defer stop()
			handler(session, conn)
		}()
	}
}
