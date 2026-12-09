// Package sidecar supervises an optional local search-engine child.
package sidecar

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

const (
	initialBackoff = time.Second
	maxBackoff     = 30 * time.Second
	healthInterval = time.Second
)

// Child represents a process started with the supervisor context. Canceling
// that context must stop the child so Wait can reap it.
type Child interface {
	Wait() error
}

type Supervisor struct {
	Probe engine.StateReader
	Start func(context.Context) (Child, error)
	Pause func(context.Context, time.Duration) error
}

func (supervisor Supervisor) State(ctx context.Context) (engine.State, error) {
	if supervisor.Probe == nil {
		return engine.State{}, engine.NewError("state", engine.ErrUnsupported, nil)
	}
	return supervisor.Probe.State(ctx)
}

// Run owns the managed child. A refused connection proves the endpoint can
// be considered for launch; other health failures leave its owner alone.
func (supervisor Supervisor) Run(ctx context.Context) error {
	if supervisor.Probe == nil || supervisor.Start == nil {
		return errors.New("sidecar supervision requires a health probe and launcher")
	}
	pause := supervisor.Pause
	if pause == nil {
		pause = wait
	}
	backoff := initialBackoff
	for ctx.Err() == nil {
		_, err := supervisor.State(ctx)
		if ctx.Err() != nil {
			break
		}
		delay := healthInterval
		if errors.Is(err, syscall.ECONNREFUSED) {
			started := time.Now()
			child, startErr := supervisor.Start(ctx)
			if startErr != nil && ctx.Err() == nil && !errors.Is(startErr, syscall.EAGAIN) {
				return fmt.Errorf("start managed sidecar: %w", startErr)
			}
			if startErr == nil {
				// A child can exit normally or fail. In either case it can be
				// restarted once the endpoint has been checked again.
				_ = child.Wait()
			}
			if ctx.Err() != nil {
				break
			}
			if time.Since(started) >= maxBackoff {
				backoff = initialBackoff
			}
			delay = backoff
			backoff = min(backoff*2, maxBackoff)
		} else if err == nil {
			backoff = initialBackoff
		}
		if err := pause(ctx, delay); err != nil {
			if ctx.Err() != nil {
				break
			}
			return fmt.Errorf("wait for sidecar probe: %w", err)
		}
	}
	return nil
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
