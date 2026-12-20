// Package cli dispatches GZ Go Lite commands.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime"

	"github.com/tvproductions/gzglite/internal/bundle"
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
		fmt.Fprintln(stderr, "usage: gzglite version [--json]")
		return exitInvalid
	}

	switch args[0] {
	case "version":
		return runVersion(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "gzglite: unknown command %q\n", args[0])
		return exitInvalid
	}
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 && (len(args) != 1 || args[0] != "--json") {
		fmt.Fprintln(stderr, "usage: gzglite version [--json]")
		return exitInvalid
	}
	identity, err := bundle.BuildIdentity()
	if err != nil {
		fmt.Fprintf(stderr, "gzglite: read build identity: %v\n", err)
		return exitBlocked
	}
	if len(args) == 0 {
		_, err = fmt.Fprintln(stdout, identity.Version)
	} else {
		err = json.NewEncoder(stdout).Encode(struct {
			bundle.Release
			GoVersion string `json:"go_version"`
		}{Release: identity, GoVersion: runtime.Version()})
	}
	if err != nil {
		fmt.Fprintf(stderr, "gzglite: write version: %v\n", err)
		return exitBlocked
	}
	return exitOK
}
