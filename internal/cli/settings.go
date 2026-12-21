package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/tvproductions/gzglite/internal/settings"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func runSettings(ctx context.Context, args []string, out, diag io.Writer) int {
	const usage = "usage: gzglite project-settings inspect|initialize --project ROOT\n       gzglite project-settings select --project ROOT --profile lite|heavy"
	invalid := func() int {
		fmt.Fprintln(diag, usage)
		return exitInvalid
	}
	if len(args) == 0 {
		return invalid()
	}
	action := args[0]
	switch action {
	case "inspect", "initialize", "select":
	default:
		return invalid()
	}
	options := make(map[string]string, 2)
	for args = args[1:]; len(args) > 0; {
		name, value, assigned := strings.Cut(args[0], "=")
		args = args[1:]
		if name != "--project" && (name != "--profile" || action != "select") {
			return invalid()
		}
		if !assigned {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return invalid()
			}
			value, args = args[0], args[1:]
		}
		if value == "" || options[name] != "" {
			return invalid()
		}
		options[name] = value
	}
	project, profile := options["--project"], options["--profile"]
	if project == "" || (action == "select" && profile != "lite" && profile != "heavy") {
		return invalid()
	}
	tree, err := worktree.Open(ctx, project)
	if err != nil {
		fmt.Fprintln(diag, err)
		return exitInvalid
	}

	var report settings.Report
	switch action {
	case "inspect":
		report, err = settings.Inspect(tree)
	case "initialize":
		report, err = settings.Initialize(ctx, tree)
	case "select":
		report, err = settings.Select(ctx, tree, profile)
	}
	return finishSettings(report, err, out, diag)
}

func finishSettings(report settings.Report, err error, out, diag io.Writer) int {
	code := exitOK
	if err != nil {
		fmt.Fprintln(diag, err)
		if errors.Is(err, settings.ErrInvalidSettings) {
			return exitInvalid
		}
		if report.Status != "published" && report.Status != "publication_uncertain" {
			return exitBlocked
		}
		code = exitBlocked
	}
	if err := json.NewEncoder(out).Encode(report); err != nil {
		fmt.Fprintln(diag, err)
		return exitBlocked
	}
	return code
}
