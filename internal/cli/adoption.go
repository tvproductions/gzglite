package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type resolver func(context.Context, string) (bundle.Release, error)

func runAdoption(ctx context.Context, op string, args []string, out, diag io.Writer, resolve resolver) int {
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	flags.SetOutput(diag)
	var project, ref, token string
	var apply, recovering bool
	selection := adoption.Selection{}
	flags.StringVar(&project, "project", "", "Git worktree root")
	flags.Bool("json", false, "JSON output")
	if op != "status" {
		flags.Func("host", "project host", func(h string) error {
			if h != "codex" && h != "claude" {
				return fmt.Errorf("unknown host %q", h)
			}
			selection.Hosts = append(selection.Hosts, h)
			return nil
		})
		flags.StringVar(&ref, "release-ref", "", "full publisher commit")
		flags.BoolVar(&apply, "apply", false, "apply reviewed changes")
		flags.BoolVar(&recovering, "recover", false, "recover pending changes")
		flags.StringVar(&token, "fingerprint", "", "reviewed fingerprint")
		if op == "configure" {
			flags.StringVar(&selection.SkillSource, "skill-source", "native", "native skill source")
		}
	}
	fail := func(code int, err error) int { fmt.Fprintln(diag, err); return code }
	if err := flags.Parse(args); err != nil {
		return exitInvalid
	}
	if op != "status" {
		if op == "configure" && selection.SkillSource != "native" {
			return fail(exitInvalid, fmt.Errorf("configure currently supports --skill-source native"))
		}
		if op == "configure" && !recovering && len(selection.Hosts) == 0 {
			return fail(exitInvalid, fmt.Errorf("configure requires --host"))
		}
		if recovering && (ref != "" || len(selection.Hosts) > 0) {
			return fail(exitInvalid, fmt.Errorf("recovery uses the pending operation's target and hosts"))
		}
	}
	if flags.NArg() != 0 || project == "" || apply != (token != "") {
		return fail(exitInvalid, fmt.Errorf("invalid %s arguments", op))
	}
	tree, err := worktree.Open(ctx, project)
	if err != nil {
		return fail(exitInvalid, err)
	}
	emit := func(v any) int {
		if err := json.NewEncoder(out).Encode(v); err != nil {
			return fail(exitBlocked, err)
		}
		return exitOK
	}
	if op == "status" {
		target, err := bundle.BuildIdentity()
		if err != nil {
			return fail(exitBlocked, err)
		}
		report, err := adoption.Status(tree, target)
		if err != nil {
			return fail(exitInvalid, err)
		}
		return emit(report)
	}
	engine := change.Engine{Tree: tree}
	var result change.Result
	if recovering {
		result, err = engine.Recover(ctx, op, token)
	} else {
		target, e := resolve(ctx, ref)
		if e != nil {
			return fail(exitBlocked, e)
		}
		payload, e := bundle.Embedded()
		if e != nil {
			return fail(exitBlocked, e)
		}
		build := func() (change.Plan, error) {
			if op == "freshen" {
				return adoption.Freshen(tree, target, payload, selection)
			}
			if op == "migrate" {
				return adoption.Migrate(tree, target, payload, selection)
			}
			return adoption.Configure(tree, target, payload, selection)
		}
		if apply {
			result, err = engine.Apply(ctx, token, build)
		} else {
			p, e := build()
			if e != nil {
				return fail(exitBlocked, e)
			}
			result, err = p.Preview(tree)
		}
	}
	if result.SchemaVersion != 0 {
		if code := emit(result); code != 0 {
			return code
		}
	}
	if err != nil {
		return fail(exitBlocked, err)
	}
	if result.Status == "blocked" {
		for _, f := range result.Findings {
			fmt.Fprintln(diag, f)
		}
		return exitBlocked
	}
	return exitOK
}
