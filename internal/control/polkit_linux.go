package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const protectedActionID = "org.shaheeranser.elci.protected-action"

// PolkitAuthorizer asks the session agent to authenticate the daemon's user.
// The desktop policy binds the check to a single use and the daemon's process.
func PolkitAuthorizer() func(context.Context, []string) (bool, error) {
	busy := make(chan struct{}, 1)
	return func(ctx context.Context, _ []string) (bool, error) {
		select {
		case busy <- struct{}{}:
			defer func() { <-busy }()
		default:
			return false, errors.New("a protected action is already awaiting authentication")
		}
		data, err := os.ReadFile("/proc/self/stat")
		if err != nil {
			return false, fmt.Errorf("read daemon process identity: %w", err)
		}
		subject, err := processSubject(string(data), os.Getpid(), os.Getuid())
		if err != nil {
			return false, err
		}
		command := exec.CommandContext(ctx, "pkcheck", "--action-id", protectedActionID,
			"--process", subject, "--allow-user-interaction")
		if err := command.Run(); err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			var exit *exec.ExitError
			if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 3) {
				return false, nil
			}
			return false, fmt.Errorf("OS authorization unavailable: %w", err)
		}
		return true, nil
	}
}

func processSubject(stat string, pid, uid int) (string, error) {
	end := strings.LastIndex(stat, ")")
	if end < 0 {
		return "", errors.New("invalid daemon process identity")
	}
	fields := strings.Fields(stat[end+1:])
	// /proc/PID/stat field 22 is the start time. The suffix starts at field 3.
	if len(fields) < 20 {
		return "", errors.New("missing daemon process start time")
	}
	start, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid daemon process start time: %w", err)
	}
	return fmt.Sprintf("%d,%d,%d", pid, start, uid), nil
}
