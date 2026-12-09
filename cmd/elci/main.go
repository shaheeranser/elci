// Command elci is the Elçi CLI: it dispatches verbs to the orchestrator
// daemon. In milestone 00 the surface is scaffolded — ask prints a stub,
// version reports the build — and later milestones extend it through the
// verbs map alone (specs/00-scaffolding/tasks.md T4).
package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"sort"
	"strings"
)

// version is replaced by release builds with the Git tag.
var version = "dev"

// verbFunc runs one subcommand against the remaining args and returns the
// process exit code. Streams are injected so dispatch is testable without
// touching the process's own stdout and stderr.
type verbFunc func(args []string, stdout, stderr io.Writer) int

// verbs is the single registration point for subcommands, in watcher's
// dispatch style: a new verb (search, serve) is added here and nowhere else,
// and the grammar is fixed once.
var verbs = cliVerbs()

func cliVerbs() map[string]verbFunc {
	commands := map[string]verbFunc{"ask": askCommand}
	maps.Copy(commands, controlVerbs())
	return commands
}

func main() {
	os.Exit(dispatch(os.Args[1:], verbs, os.Stdout, os.Stderr))
}

// dispatch interprets its first non-flag argument as a verb. `elci version`
// is wired here rather than through the verbs map so it never depends on
// the orchestrator; a bare invocation prints usage instead of guessing a
// verb, and an unknown verb exits 2 with the valid list.
func dispatch(args []string, table map[string]verbFunc, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stdout, table)
		return 0
	}

	if args[0] == "version" {
		fmt.Fprintf(stdout, "elci %s\n", version)
		return 0
	}

	fn, ok := table[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "elci: unknown verb %q\nvalid verbs: %s\n", args[0], verbNames(table))
		return 2
	}
	return fn(args[1:], stdout, stderr)
}

// askCommand is the scaffolded stub for the ask verb: the orchestrator it
// delegates to lands in 04-orchestrator-core and the end-to-end wiring in
// 05-vertical-slice (specs/05-vertical-slice/design.md).
func askCommand(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stdout, "elci ask is not wired yet — the orchestrator lands in milestone 04,")
	fmt.Fprintln(stdout, "end-to-end wiring in milestone 05 (see specs/05-vertical-slice/).")
	return 0
}

// usage summarizes the surface for a bare invocation.
func usage(stdout io.Writer, table map[string]verbFunc) {
	fmt.Fprintln(stdout, "usage: elci <verb> [args]")
	fmt.Fprintf(stdout, "verbs: %s\n", verbNames(table))
}

// verbNames lists the registered verbs plus version, sorted so the message
// is stable whatever iteration order the map gives.
func verbNames(table map[string]verbFunc) string {
	names := make([]string, 0, len(table)+1)
	for name := range table {
		names = append(names, name)
	}
	names = append(names, "version")
	sort.Strings(names)
	return strings.Join(names, ", ")
}
