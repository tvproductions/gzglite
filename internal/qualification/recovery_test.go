package qualification

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

// Inject cancellation in the publisher test process at a known journal step.
// Recovery previews, refusals and the final retry use the unmodified archive.
type stopAtLock struct {
	context.Context
	path    string
	present bool
}

func (c stopAtLock) Err() error {
	_, e := os.Stat(c.path)
	if c.present && e == nil || !c.present && os.IsNotExist(e) {
		return context.Canceled
	}
	return c.Context.Err()
}

func (f fixture) interruptSwitch() {
	tree, e := worktree.Open(f.Context(), f.root)
	if e != nil {
		f.Fatal(e)
	}
	p, e := bundle.Embedded()
	if e != nil {
		f.Fatal(e)
	}
	var id bundle.Release
	if e = json.Unmarshal([]byte(f.run(0, "version", "--json")), &id); e != nil {
		f.Fatal(e)
	}
	snap, e := vendor.Resolve(f.Context(), vendor.Source{}, adoption.SkillRevision(p))
	if e != nil {
		f.Fatal(e)
	}
	build := func() (change.Plan, error) {
		return adoption.Freshen(tree, id, p, adoption.Selection{SkillSource: "vendor", Skills: []string{"gzs-project-setup"}, Snapshot: &snap})
	}
	plan, e := build()
	if e != nil {
		f.Fatal(e)
	}
	token, e := plan.Fingerprint(tree)
	if e != nil {
		f.Fatal(e)
	}
	before := map[string]change.Identity{}
	for _, path := range []string{".agents", ".claude", ".codex", ".gzglite", vendor.Lock} {
		img, e := change.Capture(tree, path)
		if e != nil {
			f.Fatal(e)
		}
		before[path] = img.Identity()
	}
	engine := change.Engine{Tree: tree}
	lock := filepath.Join(f.root, vendor.Lock)
	if _, e = engine.Apply(stopAtLock{f.Context(), lock, true}, token, build); e == nil {
		f.Fatal("missed interrupt")
	}
	args := []string{"freshen", "--project", ".", "--recover"}
	recovery := f.review(args...)
	refuse := func(fp string) { f.run(1, append(args, "--apply", "--fingerprint", fp)...) }
	refuse(token)
	path := ".codex/config.toml"
	config := f.read(path)
	f.put(path, "conflict")
	refuse(recovery)
	if f.read(path) != "conflict" || f.read(vendor.Lock) == "" {
		f.Fatal("partial recovery")
	}
	f.put(path, config)
	if _, e = engine.Recover(stopAtLock{f.Context(), lock, false}, "freshen", recovery); e == nil {
		f.Fatal("missed second interrupt")
	}
	refuse(recovery)
	f.apply(args...)
	for path, want := range before {
		img, e := change.Capture(tree, path)
		if e != nil || img.Identity() != want {
			f.Fatal(path, e)
		}
	}
}

func (f fixture) interruptVendor(src fixture, update bool) {
	tree, e := worktree.Open(f.Context(), f.root)
	if e != nil {
		f.Fatal(e)
	}
	snap, e := vendor.Resolve(f.Context(), vendor.Source{Directory: src.root}, "")
	if e != nil {
		f.Fatal(e)
	}
	build := func() (change.Plan, error) {
		if update {
			return vendor.PlanUpdate(tree, vendor.Lock, snap)
		}
		return vendor.PlanStandalone(tree, snap, snap.Names(), "agents")
	}
	plan, e := build()
	if e != nil {
		f.Fatal(e)
	}
	token, e := plan.Fingerprint(tree)
	if e != nil {
		f.Fatal(e)
	}
	ctx := stopAtLock{f.Context(), filepath.Join(tree.GitDir, "gzglite-journal.json"), true}
	if update {
		// Existing completed journal is present before the update. Interrupt after publishing a new file.
		ctx.path = filepath.Join(tree.Root, ".agents/skills/orchard/new.md")
	}
	if _, e = (change.Engine{Tree: tree}).Apply(ctx, token, build); e == nil {
		f.Fatal("missed vendor interruption")
	}
	outside := fixture{f.T, f.TempDir(), f.exe}
	var report adoption.Report
	if e = json.Unmarshal([]byte(outside.run(0, "status", "--project", tree.Root)), &report); e != nil || report.State != "interrupted" || len(report.Recovery) < 2 {
		f.Fatal(report, e)
	}
	outside.apply(report.Recovery[1:]...)
}
