package sidecar

import (
	"context"
	"errors"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

type probeFunc func(context.Context) (engine.State, error)

func (probe probeFunc) State(ctx context.Context) (engine.State, error) {
	return probe(ctx)
}

type waitFunc func() error

func (wait waitFunc) Wait() error { return wait() }

func TestSupervisorLeavesExistingOrOccupiedEndpointAlone(t *testing.T) {
	for _, probeError := range []error{nil, engine.ErrTimeout, engine.ErrAuthFailed, engine.ErrUnreachable} {
		ctx, cancel := context.WithCancel(context.Background())
		probes := 0
		supervisor := Supervisor{
			Probe: probeFunc(func(context.Context) (engine.State, error) {
				probes++
				return engine.State{WatcherHealthy: true}, probeError
			}),
			Start: func(context.Context) (Child, error) {
				t.Fatalf("started a second sidecar when probe reported %v", probeError)
				return nil, nil
			},
			Pause: func(context.Context, time.Duration) error {
				cancel()
				return context.Canceled
			},
		}
		if err := supervisor.Run(ctx); err != nil || probes != 1 {
			t.Errorf("probe error %v: run=%v, probes=%d", probeError, err, probes)
		}
		cancel()
	}
}

func TestSupervisorBacksOffAfterExitAndCancelsDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var waits []time.Duration
	starts, exits := 0, 0
	supervisor := Supervisor{
		Probe: probeFunc(func(context.Context) (engine.State, error) {
			return engine.State{}, engine.NewError("state", engine.ErrUnreachable, syscall.ECONNREFUSED)
		}),
		Start: func(context.Context) (Child, error) {
			starts++
			return waitFunc(func() error {
				exits++
				return errors.New("fixture process exited")
			}), nil
		},
		Pause: func(_ context.Context, delay time.Duration) error {
			waits = append(waits, delay)
			if len(waits) == 7 {
				cancel()
				return context.Canceled
			}
			return nil
		},
	}
	if err := supervisor.Run(ctx); err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second}
	if !slices.Equal(waits, want) || starts != len(want) || exits != starts {
		t.Fatalf("waits=%v, starts=%d, exits=%d", waits, starts, exits)
	}
}

func TestStateReturnsTypedHealthFailureWithoutStartingChild(t *testing.T) {
	probeErr := engine.NewError("state", engine.ErrTimeout, context.DeadlineExceeded)
	supervisor := Supervisor{
		Probe: probeFunc(func(context.Context) (engine.State, error) {
			return engine.State{}, probeErr
		}),
		Start: func(context.Context) (Child, error) {
			t.Fatal("read-only state started a sidecar")
			return nil, nil
		},
	}
	if _, err := supervisor.State(context.Background()); !errors.Is(err, engine.ErrTimeout) {
		t.Fatalf("state error=%v, want typed timeout", err)
	}
}
