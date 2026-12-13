package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/control"
	"github.com/shaheeranser/elci/internal/core"
	"github.com/shaheeranser/elci/internal/engine/kensaku"
)

func controlVerbs() map[string]verbFunc {
	return map[string]verbFunc{"serve": serveCommand, "attach": attachCommand}
}

func serveCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	socket := flags.String("socket", control.SocketPath(os.Getenv("XDG_RUNTIME_DIR")), "Unix socket")
	path := flags.String("config", "", "Elçi config path")
	whitelist := flags.String("whitelist", "", "action whitelist JSON path")
	kensakuCLI := flags.String("kensaku-cli", "", "opt in to supervising this local Kensaku CLI binary")
	kensakuData := flags.String("kensaku-data-dir", "", "isolated data directory for managed Kensaku")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return 2
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return controlError(stderr, err)
	}
	settings, err := config.Load(configDir, os.LookupEnv, config.Overrides{Path: *path})
	if err != nil {
		return controlError(stderr, err)
	}
	interpreter, err := core.NewModelInterpreter(settings, nil)
	if err != nil {
		return controlError(stderr, err)
	}
	service := control.Service{Interpreter: interpreter, Engine: kensakuProbe{settings}, Authenticate: control.PolkitAuthorizer()}
	if *kensakuCLI != "" {
		service.Tracer = engineTracer{kensaku.NewCLITracer(*kensakuCLI, *kensakuData)}
	}
	if *whitelist != "" {
		file, err := os.Open(*whitelist)
		if err != nil {
			return controlError(stderr, err)
		}
		service.Actions, err = core.NewActionExecutor(file, nil)
		file.Close()
		if err != nil {
			return controlError(stderr, err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var worker func(context.Context)
	if *kensakuCLI != "" {
		supervisor, err := managedKensaku(settings, *kensakuCLI, *kensakuData, stderr)
		if err != nil {
			return controlError(stderr, err)
		}
		service.Engine = supervisor
		worker = func(ctx context.Context) {
			if err := supervisor.Run(ctx); err != nil {
				controlError(stderr, err)
			}
		}
	}
	if err := control.Serve(ctx, *socket, service.Handle, worker); err != nil {
		return controlError(stderr, err)
	}
	return 0
}

func attachCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("attach", flag.ContinueOnError)
	flags.SetOutput(stderr)
	socket := flags.String("socket", control.SocketPath(os.Getenv("XDG_RUNTIME_DIR")), "Unix socket")
	state := flags.Bool("state", false, "check engine state without calling the parser")
	aliasProbe := flags.Bool("alias-probe", false, "report which aliases both layers match, without parsing")
	if err := flags.Parse(args); err != nil || (*state && flags.NArg() != 0) {
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *state {
		status, err := control.EngineStatus(ctx, *socket)
		if err != nil {
			return controlError(stderr, err)
		}
		if err := json.NewEncoder(stdout).Encode(status); err != nil {
			return controlError(stderr, err)
		}
		return 0
	}
	if *aliasProbe {
		if flags.NArg() == 0 {
			return 2
		}
		probe, err := control.AliasProbe(ctx, *socket, strings.Join(flags.Args(), " "))
		if err != nil {
			return controlError(stderr, err)
		}
		if len(probe) != 0 {
			fmt.Fprintln(stdout, string(probe))
		}
		return 0
	}
	result, err := control.Request(ctx, *socket, strings.Join(flags.Args(), " "), control.ClientPrompts{
		Confirm: confirmTerminal,
		ShowProtected: func(command []string) error {
			tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
			if err != nil {
				return fmt.Errorf("protected action requires an interactive terminal: %w", err)
			}
			defer tty.Close()
			_, err = fmt.Fprintf(tty, "Protected desktop action: %s\n", formatCommand(command))
			return err
		},
	})
	if result.Action != nil && result.Action.Ran {
		fmt.Fprintf(stdout, "Command: %s\n", formatCommand(result.Action.Command))
		if result.Action.Output != "" {
			fmt.Fprintf(stdout, "Output: %q\n", result.Action.Output)
		}
	}
	if err != nil {
		return controlError(stderr, err)
	}
	if len(result.MatchedAliases) != 0 {
		fmt.Fprintf(stdout, "Aliases: %s\n", strings.Join(result.MatchedAliases, ", "))
	}
	if len(result.Parsed) != 0 {
		fmt.Fprintln(stdout, string(result.Parsed))
	}
	return 0
}

func confirmTerminal(command []string) (bool, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false, fmt.Errorf("desktop action requires an interactive terminal: %w", err)
	}
	defer tty.Close()
	if _, err := fmt.Fprintf(tty, "Run %s? [y/N] ", formatCommand(command)); err != nil {
		return false, err
	}
	answer, err := bufio.NewReaderSize(tty, 32).ReadSlice('\n')
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(string(answer))) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}

func formatCommand(command []string) string {
	quoted := make([]string, len(command))
	for index, argument := range command {
		quoted[index] = strconv.Quote(argument)
	}
	return strings.Join(quoted, " ")
}

func controlError(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "elci:", err)
	return 1
}
