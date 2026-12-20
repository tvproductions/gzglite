// Package cli dispatches GZ Go Lite commands.
package cli

import (
	"context"
	"fmt"
	"io"
)

const (
	exitOK = iota
	exitBlocked
	exitInvalid
)

// Run sends command results to stdout and diagnostics to stderr.
// It returns 0 on success, 1 for a finding or blocked operation, and 2 for
// invalid invocation or unusable input.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: gzglite version")
		return exitInvalid
	}

	switch args[0] {
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "usage: gzglite version")
			return exitInvalid
		}
		if _, err := fmt.Fprintln(stdout, "(devel)"); err != nil {
			fmt.Fprintf(stderr, "gzglite: write version: %v\n", err)
			return exitBlocked
		}
		return exitOK
	default:
		fmt.Fprintf(stderr, "gzglite: unknown command %q\n", args[0])
		return exitInvalid
	}
}
