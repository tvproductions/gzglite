package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tvproductions/gzglite/internal/portability"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func runPortability(ctx context.Context, args []string, out, diag io.Writer) int {
	invalid := func() int {
		fmt.Fprintln(diag, "usage: gzglite portability --root ROOT [--path DIR]")
		return exitInvalid
	}
	var root string
	var paths []string
	for len(args) > 0 {
		name, value, assigned := strings.Cut(args[0], "=")
		args = args[1:]
		if !assigned {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return invalid()
			}
			value, args = args[0], args[1:]
		}
		if value == "" {
			return invalid()
		}
		switch name {
		case "--root":
			if root != "" {
				return invalid()
			}
			root = value
		case "--path":
			paths = append(paths, value)
		default:
			return invalid()
		}
	}
	if root == "" {
		return invalid()
	}
	tree, err := worktree.Open(ctx, root)
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitInvalid
	}
	findings, err := portability.Check(ctx, tree, paths)
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitInvalid
	}
	if err := json.NewEncoder(out).Encode(findings); err != nil {
		fmt.Fprintln(diag, err)
		return exitBlocked
	}
	if len(findings) != 0 {
		return exitBlocked
	}
	return exitOK
}
