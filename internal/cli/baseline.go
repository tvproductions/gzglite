package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/tvproductions/gzglite/internal/baseline"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func runBaseline(ctx context.Context, op string, args []string, out, diag io.Writer) int {
	if op == "baseline" {
		if len(args) == 0 || args[0] != "diff" {
			fmt.Fprintln(diag, "usage: gzglite baseline diff --project ROOT")
			return exitInvalid
		}
		args = args[1:]
	}
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	flags.SetOutput(diag)
	project := flags.String("project", "", "Git worktree root")
	flags.Bool("json", false, "JSON output")
	if err := flags.Parse(args); err != nil {
		return exitInvalid
	}
	if *project == "" || flags.NArg() != 0 {
		fmt.Fprintln(diag, "expected --project ROOT")
		return exitInvalid
	}
	tr, e := worktree.Open(ctx, *project)
	if e != nil {
		fmt.Fprintln(diag, e)
		return exitInvalid
	}
	observe := baseline.Diff
	if op == "verify" {
		observe = baseline.Verify
	}
	report, e := observe(ctx, tr)
	if e != nil {
		fmt.Fprintln(diag, e)
		return exitInvalid
	}
	if e = json.NewEncoder(out).Encode(report); e != nil {
		fmt.Fprintln(diag, e)
		return exitBlocked
	}
	if report.HasFindings() {
		return exitBlocked
	}
	return exitOK
}
