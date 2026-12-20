package change

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/tvproductions/gzglite/internal/worktree"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	return string(data)
}

func fixture(t *testing.T) Engine {
	root := t.TempDir()
	git(t, root, "init", "-q")
	check(t, os.Mkdir(filepath.Join(root, "skill"), 0755))
	for _, p := range []string{"a", "skill/b", "z"} {
		check(t, os.WriteFile(filepath.Join(root, p), []byte("old"), 0644))
	}
	return openEngine(t, root)
}

func openEngine(t *testing.T, root string) Engine {
	tree, err := worktree.Open(t.Context(), root)
	check(t, err)
	return Engine{Tree: tree}
}

func capture(t *testing.T, e Engine, p string) Image {
	t.Helper()
	i, err := Capture(e.Tree, p)
	check(t, err)
	return i
}

func plan(t *testing.T, e Engine) Plan {
	f := File([]byte("new"), 0644)
	dir := Directory(0755, map[string]Image{"b": f, "empty": Directory(0755, nil)})
	return Plan{Operation: "freshen", Target: "release", Changes: []Change{
		New("a", "replace", "test", capture(t, e, "a"), f),
		New("skill", "replace", "test", capture(t, e, "skill"), dir),
		New("sub/c", "create", "test", capture(t, e, "sub/c"), f),
		New("z", "remove", "test", capture(t, e, "z"), Absent()),
	}}
}

func token(t *testing.T, e Engine, p Plan) string {
	t.Helper()
	s, err := p.Fingerprint(e.Tree)
	check(t, err)
	return s
}

func build(p Plan) func() (Plan, error) { return func() (Plan, error) { return p, nil } }
func TestFingerprintDrift(t *testing.T) {
	e := fixture(t)
	p := plan(t, e)
	s := token(t, e, p)
	if s != token(t, e, p) {
		t.Fatal("unstable")
	}
	if _, err := os.Stat(e.location()); !os.IsNotExist(err) {
		t.Fatal("preview wrote journal")
	}
	check(t, os.WriteFile(filepath.Join(e.Tree.Root, "z"), []byte("edit"), 0644))
	if s == token(t, e, plan(t, e)) {
		t.Fatal("no drift")
	}
	if _, err := e.Apply(t.Context(), s, build(p)); err == nil || string(capture(t, e, "a").Data) != "old" {
		t.Fatal("stale plan")
	}
	for _, bad := range []string{"../x", "/a", ".git/config", "a/../x", "x\\..\\y"} {
		if _, err := Capture(e.Tree, bad); err == nil {
			t.Fatal(bad)
		}
	}
}

// crashContext kills the child at the next cancellation check after a
// selected state reaches disk. Production contains no failure hooks.
type crashContext struct {
	context.Context
	stop func() bool
}

func (c crashContext) Err() error {
	if c.stop() {
		os.Exit(77)
	}
	return c.Context.Err()
}

func TestCrashChild(t *testing.T) {
	root := os.Getenv("CHANGE_TEST_ROOT")
	if root == "" {
		t.Skip()
	}
	e := openEngine(t, root)
	phase := os.Getenv("CHANGE_TEST_PHASE")
	ctx := crashContext{t.Context(), func() bool {
		p, err := e.Pending()
		check(t, err)
		switch phase {
		case "staging":
			return len(capture(t, e, "skill").Children) > 1 && string(capture(t, e, "skill/b").Data) == "old"
		case "zero":
			return p.State == "pending"
		case "tree":
			return string(capture(t, e, "skill/b").Data) == "new"
		case "partial":
			return capture(t, e, "sub/c").Identity().Exists
		case "recover":
			return !capture(t, e, "sub/c").Identity().Exists
		}
		return false
	}}
	s := os.Getenv("CHANGE_TEST_TOKEN")
	if phase == "recover" {
		_, err := e.Recover(ctx, "freshen", s)
		check(t, err)
	} else {
		_, err := e.Apply(ctx, s, build(plan(t, e)))
		check(t, err)
	}
	if phase == "completed" {
		os.Exit(77)
	}
	t.Fatal("missed crash")
}

func crash(t *testing.T, e Engine, phase, s string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashChild$")
	cmd.Env = append(os.Environ(), "CHANGE_TEST_ROOT="+e.Tree.Root, "CHANGE_TEST_PHASE="+phase, "CHANGE_TEST_TOKEN="+s)
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 77 {
		t.Fatalf("missed crash %s: %v %s", phase, err, out)
	}
}

func preview(t *testing.T, e Engine) string {
	t.Helper()
	r, err := e.Recover(t.Context(), "freshen", "")
	check(t, err)
	if r.Fingerprint == "" {
		t.Fatal(r)
	}
	return r.Fingerprint
}

func TestPendingRecoveryRefusesWholeBatch(t *testing.T) {
	e := fixture(t)
	s := token(t, e, plan(t, e))
	crash(t, e, "partial", s)
	r := preview(t, e)
	if r != preview(t, e) {
		t.Fatal("unstable")
	}
	refuse := func(s string) {
		t.Helper()
		before := snapshot(t, e)
		if _, err := e.Recover(t.Context(), "freshen", s); err == nil || snapshot(t, e) != before {
			t.Fatal("partial restoration")
		}
	}
	refuse(s)
	if _, err := e.WriteSingle(t.Context(), nil); err == nil {
		t.Fatal("settings during pending")
	}
	a := filepath.Join(e.Tree.Root, "a")
	check(t, os.WriteFile(a, []byte("edit"), 0644))
	refuse(r)
	if string(capture(t, e, "a").Data) != "edit" {
		t.Fatal("edit lost")
	}
	check(t, os.WriteFile(a, []byte("old"), 0644))
	refuse(r)
	r = preview(t, e)
	check(t, os.Remove(a))
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "mklink", "/J", a, t.TempDir())
		check(t, cmd.Run())
	} else {
		check(t, os.Symlink(t.TempDir(), a))
	}
	refuse(r)
	result, err := e.Recover(t.Context(), "freshen", "")
	if err == nil || result.Fingerprint != "" || !strings.Contains(strings.Join(result.Findings, " "), "a") {
		t.Fatal(result)
	}
	check(t, os.Remove(a))
	check(t, os.WriteFile(a, []byte("old"), 0644))
	extra := filepath.Join(e.Tree.Root, "skill", "extra")
	check(t, os.Mkdir(extra, 0755))
	refuse(r)
	check(t, os.Remove(extra))
	_, err = e.Recover(t.Context(), "freshen", preview(t, e))
	check(t, err)
}

func TestRecoveryNeedsNewPreviewAfterInterruption(t *testing.T) {
	for _, phase := range []string{"zero", "tree", "partial", "completed"} {
		t.Run(phase, func(t *testing.T) {
			e := fixture(t)
			s := token(t, e, plan(t, e))
			crash(t, e, phase, s)
			p, err := e.Pending()
			check(t, err)
			if phase == "completed" {
				if p.State != "completed" {
					t.Fatal(p)
				}
				return
			}
			if p.State != "pending" {
				t.Fatal(p)
			}
			if runtime.GOOS != "windows" {
				i, err := os.Stat(p.Location)
				check(t, err)
				if i.Mode().Perm() != 0600 {
					t.Fatal(i.Mode())
				}
			}
			r := preview(t, e)
			if phase == "partial" {
				crash(t, e, "recover", r)
				if _, err := e.Recover(t.Context(), "freshen", r); err == nil {
					t.Fatal("reused token")
				}
				r = preview(t, e)
			}
			_, err = e.Recover(t.Context(), "freshen", r)
			check(t, err)
			if token(t, e, plan(t, e)) == s {
				t.Fatal("forward token reused")
			}
			if string(capture(t, e, "skill/b").Data) != "old" || capture(t, e, "skill/empty").Identity().Exists || capture(t, e, "sub").Identity().Exists {
				t.Fatal("incomplete restore")
			}
		})
	}
}

func TestLinkedWorktreeWriter(t *testing.T) {
	e := fixture(t)
	root := e.Tree.Root
	git(t, root, "add", ".")
	git(t, root, "-c", "user.email=test@example.org", "-c", "user.name=Test", "commit", "-m", "base")
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, root, "worktree", "add", "--detach", linked)
	other := openEngine(t, linked)
	state := func() string {
		return git(t, linked, "ls-files", "--stage") + git(t, linked, "rev-parse", "HEAD") + git(t, linked, "stash", "list")
	}
	check(t, os.WriteFile(filepath.Join(linked, "a"), []byte("stashed"), 0644))
	git(t, linked, "-c", "user.email=test@example.org", "-c", "user.name=Test", "stash", "push", "-m", "keep")
	if git(t, linked, "stash", "list") == "" {
		t.Fatal("missing stash")
	}
	before := state()
	crash(t, other, "partial", token(t, other, plan(t, other)))
	crash(t, other, "recover", preview(t, other))
	contended := false
	ctx := cancelWhen{t.Context(), func() bool {
		if !contended {
			contended = true
			if unlock, err := other.guard(t.Context()); err == nil {
				unlock()
				t.Fatal("entered during recovery")
			}
		}
		return false
	}}
	_, restoreErr := other.Recover(ctx, "freshen", preview(t, other))
	check(t, restoreErr)
	if !contended || state() != before {
		t.Fatal("recovery changed Git state or missed contender")
	}
	p := plan(t, other)
	_, err := other.Apply(t.Context(), token(t, other, p), func() (Plan, error) {
		if _, err := other.WriteSingle(t.Context(), nil); err == nil {
			t.Fatal("lock bypass")
		}
		_, err := e.WriteSingle(t.Context(), func() (Change, error) { return plan(t, e).Changes[0], nil })
		check(t, err)
		return p, nil
	})
	check(t, err)
	if state() != before || capture(t, other, "z").Identity().Exists {
		t.Fatal("linked apply")
	}
}

func TestInitializeSettings(t *testing.T) {
	e := fixture(t)
	init := func() (Change, error) {
		return New(".gz-skills/settings.json", "initialize", "test", Absent(), File([]byte("{}"), 0600)), nil
	}
	_, err := e.WriteSingle(t.Context(), init)
	check(t, err)
	if _, err := e.WriteSingle(t.Context(), init); err == nil {
		t.Fatal("overwrote existing settings")
	}
	if string(capture(t, e, ".gz-skills/settings.json").Data) != "{}" {
		t.Fatal("settings lost")
	}
}

func TestStagingInterruption(t *testing.T) {
	e := fixture(t)
	s := token(t, e, plan(t, e))
	crash(t, e, "staging", s)
	r := preview(t, e)
	_, err := e.Recover(t.Context(), "freshen", r)
	check(t, err)
	if len(capture(t, e, "skill").Children) != 1 {
		t.Fatal("staging residue")
	}
}

func TestSettingsCleanupAndNoOp(t *testing.T) {
	e := fixture(t)
	dir := filepath.Join(e.Tree.Root, "created")
	ctx := cancelWhen{t.Context(), func() bool { _, err := os.Stat(dir); return err == nil }}
	_, err := e.WriteSingle(ctx, func() (Change, error) {
		return New("created/settings", "create", "test", Absent(), File([]byte("settings"), 0644)), nil
	})
	if err == nil || capture(t, e, "created").Identity().Exists {
		t.Fatal("parent cleanup failed")
	}
	i := capture(t, e, "skill")
	p := Plan{Operation: "configure", Changes: []Change{New("skill", "leave", "identical", i, i)}}
	r, err := e.Apply(t.Context(), token(t, e, p), build(p))
	check(t, err)
	if r.Status != "unchanged" {
		t.Fatal(r)
	}
	pending, err := e.Pending()
	check(t, err)
	if pending.State != "" {
		t.Fatal(pending)
	}
}

type cancelWhen struct {
	context.Context
	when func() bool
}

func (c cancelWhen) Err() error {
	if c.when() {
		return context.Canceled
	}
	return c.Context.Err()
}

func TestRefuseRedirectedRoots(t *testing.T) {
	e := fixture(t)
	if runtime.GOOS == "windows" {
		t.Skip("junction checked in whole-batch test")
	}
	alias := filepath.Join(t.TempDir(), "alias")
	check(t, os.Symlink(e.Tree.Root, alias))
	bad := e
	bad.Tree.Root = alias
	if _, err := Capture(bad.Tree, "a"); err == nil {
		t.Fatal("traversed redirected root")
	}
	alias = filepath.Join(t.TempDir(), "admin")
	check(t, os.Symlink(e.Tree.GitDir, alias))
	bad = e
	bad.Tree.GitDir = alias
	if _, err := bad.Pending(); err == nil {
		t.Fatal("traversed redirected admin directory")
	}
}

func TestPreviewKeepsContentPrivateAndExecutionOrdered(t *testing.T) {
	e := fixture(t)
	p := plan(t, e)
	p.Changes[0], p.Changes[3] = p.Changes[3], p.Changes[0]
	p.Changes[0].Diff = "scoped"
	p.Options = map[string]string{"host": "invented"}
	p.Inputs = map[string]Identity{"z": capture(t, e, "z").Identity()}
	r, err := p.Preview(e.Tree)
	check(t, err)
	if r.Changes[0].Path != "a" || p.Changes[0].Path != "z" {
		t.Fatal("preview changed execution order")
	}
	b, err := json.Marshal(r)
	check(t, err)
	if strings.Contains(string(b), "b2xk") || strings.Contains(string(b), "bmV3") || !strings.Contains(string(b), "scoped") {
		t.Fatal(string(b))
	}
	p.Options["host"] = "different"
	if token(t, e, p) == r.Fingerprint {
		t.Fatal("options not bound")
	}
	p.Options["host"] = "invented"
	_, err = e.Apply(t.Context(), r.Fingerprint, build(p))
	check(t, err)
	if _, err = e.Recover(t.Context(), "freshen", ""); err == nil {
		t.Fatal("rollback of completed operation")
	}
}

func TestPrivateJournalAndWholeTreeRemoval(t *testing.T) {
	e := fixture(t)
	check(t, os.Mkdir(filepath.Join(e.Tree.Root, "skill", "nested"), 0755))
	i := capture(t, e, "skill")
	p := Plan{Operation: "migrate", Changes: []Change{New("skill", "remove", "legacy", i, Absent()), New("z", "remove", "legacy", capture(t, e, "z"), Absent())}}
	ctx := cancelWhen{t.Context(), func() bool { return !capture(t, e, "skill").Identity().Exists }}
	_, err := e.Apply(ctx, token(t, e, p), build(p))
	if err == nil {
		t.Fatal("expected interruption")
	}
	info, err := os.Stat(e.location())
	check(t, err)
	if !private(e.location(), info) {
		t.Fatal("unprotected journal")
	}
	r, err := e.Recover(t.Context(), "migrate", "")
	check(t, err)
	_, err = e.Recover(t.Context(), "migrate", r.Fingerprint)
	check(t, err)
	if capture(t, e, "skill").Identity() != i.Identity() {
		t.Fatal("tree not restored")
	}
}

// Snapshot all worktree entries without traversing a redirected boundary.
func snapshot(t *testing.T, e Engine) string {
	t.Helper()
	journal, err := os.ReadFile(e.location())
	check(t, err)
	entries := map[string]string{}
	check(t, filepath.WalkDir(e.Tree.Root, func(n string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		value := info.Mode().String()
		if unsafeEntry(info) {
			dest, err := os.Readlink(n)
			if err != nil {
				return err
			}
			value += dest
		} else if info.Mode().IsRegular() {
			b, err := os.ReadFile(n)
			if err != nil {
				return err
			}
			value += digest(b)
		}
		entries[n] = value
		return nil
	}))
	b, err := json.Marshal(entries)
	check(t, err)
	return digest(b) + digest(journal)
}

func TestMissingRecoveryParent(t *testing.T) {
	e := fixture(t)
	p := Plan{Operation: "freshen", Changes: []Change{
		New("skill/b", "remove", "test", capture(t, e, "skill/b"), Absent()),
		New("a", "replace", "test", capture(t, e, "a"), File([]byte("new"), 0644)),
		New("z", "remove", "test", capture(t, e, "z"), Absent()),
	}}
	ctx := cancelWhen{t.Context(), func() bool { return string(capture(t, e, "a").Data) == "new" }}
	if _, err := e.Apply(ctx, token(t, e, p), build(p)); err == nil {
		t.Fatal("missed interruption")
	}
	reviewed := preview(t, e)
	check(t, os.Remove(filepath.Join(e.Tree.Root, "skill")))
	before := snapshot(t, e)
	for _, s := range []string{"", reviewed} {
		r, err := e.Recover(t.Context(), "freshen", s)
		if err == nil || r.Fingerprint != "" || len(r.Findings) == 0 || before != snapshot(t, e) {
			t.Fatalf("missing restore parent: %v %v", r, err)
		}
	}
}

func TestRejectUnrecoverableLayouts(t *testing.T) {
	e := fixture(t)
	f := File([]byte("new"), 0644)
	for _, changes := range [][]Change{
		{New("Foo/a", "create", "test", Absent(), f), New("foo/b", "create", "test", Absent(), f)},
		{New("skill", "replace", "test", capture(t, e, "skill"), Directory(0555, map[string]Image{"b": f}))},
		{New("new", "create", "test", Absent(), Directory(0555, map[string]Image{"b": f}))},
	} {
		p := Plan{Operation: "freshen", Changes: changes}
		if _, err := p.Fingerprint(e.Tree); err == nil {
			t.Errorf("accepted %s", changes[0].Path)
		}
	}
}

func TestChangedWorktreeAssociation(t *testing.T) {
	e := fixture(t)
	root := e.Tree.Root
	git(t, root, "add", ".")
	git(t, root, "-c", "user.email=test@example.org", "-c", "user.name=Test", "commit", "-m", "base")
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, root, "worktree", "add", "--detach", linked)
	other := openEngine(t, linked)
	p := plan(t, other)
	s := token(t, other, p)
	_, err := other.Apply(t.Context(), s, func() (Plan, error) {
		check(t, os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: "+filepath.ToSlash(e.Tree.GitDir)+"\n"), 0644))
		return p, nil
	})
	if err == nil || string(capture(t, other, "a").Data) != "old" {
		t.Fatal("association changed while rebuilding")
	}

	if _, err := other.Apply(t.Context(), s, build(p)); err == nil || string(capture(t, other, "a").Data) != "old" {
		t.Fatal("stale worktree association")
	}
}

func TestRedirectedAncestor(t *testing.T) {
	e := fixture(t)
	alias := filepath.Join(t.TempDir(), "alias")
	if runtime.GOOS == "windows" {
		check(t, exec.Command("cmd", "/c", "mklink", "/J", alias, filepath.Dir(e.Tree.Root)).Run())
	} else {
		check(t, os.Symlink(filepath.Dir(e.Tree.Root), alias))
	}
	for _, field := range []string{"root", "git"} {
		bad := e
		redirected := filepath.Join(alias, filepath.Base(e.Tree.Root))
		if field == "root" {
			bad.Tree.Root = redirected
		} else {
			bad.Tree.GitDir = filepath.Join(redirected, ".git")
		}
		if _, err := bad.Pending(); err == nil {
			t.Errorf("redirected %s ancestor", field)
		}
	}
}

func TestObserveFirstWriter(t *testing.T) {
	e := fixture(t)
	calls := 0
	active, err := e.Observe(func() error {
		calls++
		release, err := e.guard(t.Context())
		if calls == 1 {
			if err != nil {
				t.Fatal(err)
			}
			release()
			return errors.New("stale observation")
		}
		if err == nil {
			release()
			t.Fatal("writer acquired lock during guarded retry")
		}
		return nil
	})
	if err != nil || active || calls != 2 {
		t.Fatalf("calls=%d active=%v err=%v", calls, active, err)
	}
}

func TestObserveDuringFirstActiveWriter(t *testing.T) {
	e := fixture(t)
	readStarted := make(chan struct{})
	releaseRead := make(chan struct{})
	done := make(chan struct{})
	var active bool
	var observedErr error
	go func() {
		defer close(done)
		active, observedErr = e.Observe(func() error { close(readStarted); <-releaseRead; return errors.New("discard partial observation") })
	}()
	<-readStarted
	unlock, err := e.guard(t.Context())
	close(releaseRead)
	<-done
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if !active || observedErr != nil {
		t.Fatalf("active=%v err=%v", active, observedErr)
	}
}
