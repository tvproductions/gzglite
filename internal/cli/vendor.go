package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func runVendor(ctx context.Context, args []string, out, diag io.Writer) int {
	fail := func(code int, err error) int { fmt.Fprintln(diag, err); return code }
	invalid := func() int {
		return fail(exitInvalid, fmt.Errorf("invalid vendor arguments (list, install, status, update or propagate)"))
	}
	emit := func(v any, err error) int {
		if e := json.NewEncoder(out).Encode(v); e != nil {
			return fail(exitBlocked, e)
		}
		if err != nil {
			return fail(exitBlocked, err)
		}
		return exitOK
	}
	if len(args) == 0 || !slices.Contains([]string{"list", "install", "status", "update", "propagate"}, args[0]) {
		return invalid()
	}
	op := args[0]
	args = args[1:]
	f := flag.NewFlagSet("vendor "+op, flag.ContinueOnError)
	f.SetOutput(diag)
	var source vendor.Source
	var project, lock, surface, token string
	var apply, recovering, all bool
	var names []string
	f.Bool("json", false, "JSON output")
	if op != "status" {
		f.StringVar(&source.Directory, "source", "", "clean source checkout")
		f.StringVar(&source.Revision, "revision", "", "full commit SHA")
	}
	if op == "install" {
		f.StringVar(&project, "project", "", "Git worktree root")
		f.StringVar(&surface, "surface", "agents", "agents or claude")
		f.BoolVar(&all, "all", false, "all skills")
		f.Func("skill", "skill name", func(v string) error { names = append(names, v); return nil })
	}
	if op == "status" || op == "update" {
		f.StringVar(&lock, "lock", "", "worktree skill lock")
	}
	if op == "install" || op == "update" {
		f.BoolVar(&recovering, "recover", false, "recover pending operation")
	}
	if op == "install" || op == "update" || op == "propagate" {
		f.BoolVar(&apply, "apply", false, "apply reviewed changes")
		f.StringVar(&token, "fingerprint", "", "reviewed fingerprint")
	}
	for len(args) > 0 {
		if f.Parse(args) != nil {
			return exitInvalid
		}
		args = f.Args()
		if len(args) > 0 {
			names = append(names, args[0])
			args = args[1:]
		}
	}
	if apply != (token != "") {
		return invalid()
	}
	if recovering {
		bad := false
		f.Visit(func(v *flag.Flag) {
			if !slices.Contains([]string{"json", "recover", "project", "lock", "apply", "fingerprint"}, v.Name) {
				bad = true
			}
		})
		if bad || len(names) > 0 {
			return invalid()
		}
	}
	switch op {
	case "install":
		if project == "" || surface != "agents" && surface != "claude" || !recovering && all == (len(names) > 0) {
			return invalid()
		}
	case "status", "update":
		lock = filepath.FromSlash(lock)
		clean := filepath.Clean(lock)
		if lock == "."+string(filepath.Separator)+clean {
			lock = clean
		}
		if len(names) > 0 || filepath.Base(lock) != vendor.Lock || clean != lock {
			return invalid()
		}
		project = filepath.Dir(lock)
	case "propagate":
		if len(names) != 1 || names[0] == "" {
			return invalid()
		}
	case "list":
		if len(names) > 0 {
			return invalid()
		}
	}
	var tree worktree.Tree
	var err error
	if project != "" {
		tree, err = worktree.Open(ctx, project)
		if err != nil {
			return fail(exitInvalid, err)
		}
	}
	engine := change.Engine{Tree: tree}
	if op == "status" {
		report, e := vendor.Status(tree, vendor.Lock)
		if e != nil {
			return fail(exitInvalid, e)
		}
		for _, item := range report.Skills {
			if item.State != "current" {
				e = fmt.Errorf("vendored skill drift")
			}
		}
		return emit(report, e)
	}
	var result change.Result
	if recovering {
		pending, e := engine.Pending()
		if e != nil {
			return fail(exitBlocked, e)
		}
		if pending.Operation != "vendor "+op || pending.Options["lock"] != vendor.Lock {
			return fail(exitBlocked, fmt.Errorf("no matching vendor operation for %s", vendor.Lock))
		}
		result, err = engine.Recover(ctx, "vendor "+op, token)
	} else {
		payload, e := bundle.Embedded()
		if e != nil {
			return fail(exitBlocked, e)
		}
		var pin string
		for _, c := range payload.Components {
			if c.Name == "gz-skills" {
				pin = c.Revision
			}
		}
		s, e := vendor.Resolve(ctx, source, pin)
		if e != nil {
			return fail(exitBlocked, e)
		}
		switch op {
		case "list":
			return emit(s, nil)
		case "propagate":
			return emit(vendor.Propagate(ctx, names[0], s, token))
		}
		if all {
			names = s.Names()
		}
		build := func() (change.Plan, error) {
			if op == "install" {
				return vendor.PlanStandalone(tree, s, names, surface)
			}
			return vendor.PlanUpdate(tree, vendor.Lock, s)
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
	if result.SchemaVersion == 0 && err != nil {
		return fail(exitBlocked, err)
	}
	if result.Status == "blocked" && err == nil {
		err = fmt.Errorf("vendor %s blocked", op)
	}
	return emit(result, err)
}
