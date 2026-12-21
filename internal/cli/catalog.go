package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tvproductions/gzglite/internal/catalog"
)

// runCheck shares the publisher command grammar and exit contract.
func runCheck(ctx context.Context, command string, args []string, out, diag io.Writer) int {
	invalid := func() int {
		if command == "catalog" {
			fmt.Fprintln(diag, "usage: gzglite catalog check [--root ROOT]")
		} else {
			fmt.Fprintln(diag, "usage: gzglite release check --project ROOT [--published]")
		}
		return exitInvalid
	}
	if len(args) == 0 || args[0] != "check" {
		return invalid()
	}
	args = args[1:]
	option := "--root"
	if command == "release" {
		option = "--project"
	}
	var root string
	var published bool
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if command == "release" && arg == "--published" && !published {
			published = true
			continue
		}
		name, value, ok := strings.Cut(arg, "=")
		if name != option || root != "" {
			return invalid()
		}
		if !ok {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return invalid()
			}
			value, args = args[0], args[1:]
		}
		if value == "" {
			return invalid()
		}
		root = value
	}
	if command == "release" {
		if root == "" {
			return invalid()
		}
		return runRelease(ctx, root, published, out, diag)
	}
	if root == "" {
		root = "."
	}
	findings, err := catalog.Check(root)
	return writeCheck(out, diag, findings, len(findings), err)
}

func writeCheck(out, diag io.Writer, result any, count int, err error) int {
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitInvalid
	}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		fmt.Fprintln(diag, err)
		return exitBlocked
	}
	if count > 0 {
		return exitBlocked
	}
	return exitOK
}
