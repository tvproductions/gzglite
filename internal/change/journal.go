package change

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/worktree"
)

type Engine struct{ Tree worktree.Tree }
type Pending struct {
	Operation   string            `json:"operation"`
	Tree        worktree.Tree     `json:"worktree"`
	State       string            `json:"state"`
	Location    string            `json:"location"`
	Fingerprint string            `json:"fingerprint"`
	Options     map[string]string `json:"options,omitempty"`
}

type journal struct {
	Pending
	Generation string
	Steps      []step
}

// Directory steps track mode and existence. Each descendant, including
// unchanged files and empty directories, has its own before and after state.
type step struct {
	Path          string
	Before, After Identity
	Original      Image
	Stage         string
	next          Image
}

func newStep(n string, b, a Image) step {
	return step{n, b.Identity(), a.Identity(), b, "", a}
}

func expand(out *[]step, n string, b, a Image) error {
	if b.Kind != "absent" && a.Kind != "absent" && b.Kind != a.Kind {
		return fmt.Errorf("unsupported type change %s", n)
	}
	if b.Kind != "directory" && a.Kind != "directory" {
		*out = append(*out, newStep(n, b, a))
		return nil
	}
	// Child writes must remain possible in both directions. Refuse
	// restrictive trees and in-place permission changes before journaling.
	if (b.Kind == "directory" && b.Mode&0700 != 0700) || (a.Kind == "directory" && a.Mode&0700 != 0700) || (b.Kind == a.Kind && b.Mode != a.Mode) {
		return fmt.Errorf("unsupported directory permissions %s", n)
	}
	old, newDir := b, a
	old.Children = nil
	newDir.Children = nil
	s := newStep(n, old, newDir)
	if a.Kind != "absent" {
		*out = append(*out, s)
	}
	names := map[string]bool{}
	for k := range b.Children {
		names[k] = true
	}
	for k := range a.Children {
		names[k] = true
	}
	seen := map[string]bool{}
	for _, k := range slices.Sorted(maps.Keys(names)) {
		key := strings.ToLower(k)
		if seen[key] {
			return fmt.Errorf("ambiguous child %s", k)
		}
		seen[key] = true
		before, ok := b.Children[k]
		if !ok {
			before = Absent()
		}
		after, ok := a.Children[k]
		if !ok {
			after = Absent()
		}
		if err := expand(out, path.Join(n, k), before, after); err != nil {
			return err
		}
	}
	if a.Kind == "absent" {
		*out = append(*out, s)
	}
	return nil
}

func (e Engine) location() string          { return filepath.Join(e.Tree.GitDir, "gzglite-journal.json") }
func (e Engine) Pending() (Pending, error) { j, err := e.load(); return j.Pending, err }
func (e Engine) PendingLimited(limit int64) (Pending, error) {
	j, err := e.loadLimited(limit)
	return j.Pending, err
}
func (e Engine) load() (journal, error) { return e.loadLimited(0) }
func (e Engine) loadLimited(limit int64) (journal, error) {
	var j journal
	if err := boundaries(e.Tree); err != nil {
		return j, err
	}
	name := e.location()
	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return j, nil
	}
	if err != nil {
		return j, err
	}
	if unsafeEntry(info) || !info.Mode().IsRegular() || !private(name, info) {
		return j, fmt.Errorf("unsafe journal %s", name)
	}
	f, err := os.Open(name)
	if err != nil {
		return j, err
	}
	data, err := readLimited(f, limit)
	if err != nil {
		return j, err
	}
	if err = json.Unmarshal(data, &j); err != nil {
		return j, err
	}
	if j.Location != name || j.Tree != e.Tree || j.Generation == "" || j.Operation == "" || j.Fingerprint == "" || !slices.Contains([]string{"pending", "completed", "recovered"}, j.State) {
		return j, fmt.Errorf("invalid journal %s", name)
	}
	seen := map[string]bool{}
	for _, s := range j.Steps {
		if safeName(s.Path) != nil || s.Before != s.Original.Identity() || s.Original.validate() != nil || seen[s.Path] {
			return j, fmt.Errorf("invalid journal entry %q", s.Path)
		}
		seen[s.Path] = true
		if s.Stage != "" {
			if safeName(s.Stage) != nil || path.Dir(s.Stage) != path.Dir(s.Path) || !strings.HasPrefix(path.Base(s.Stage), ".gzglite-") || seen[s.Stage] {
				return j, fmt.Errorf("invalid staging entry %q", s.Stage)
			}
			seen[s.Stage] = true
		}
	}
	return j, nil
}

func (j journal) save() error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	tmp := j.Location + "." + rand.Text()
	f, err := createPrivate(tmp)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err = writeSync(f, data); err != nil {
		return err
	}
	return replace(tmp, j.Location)
}

func writeSync(f *os.File, data []byte) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func (e Engine) association(ctx context.Context) error {
	if err := boundaries(e.Tree); err != nil {
		return err
	}
	metadata, err := os.Lstat(filepath.Join(e.Tree.Root, ".git"))
	if err != nil {
		return err
	}
	if unsafeEntry(metadata) || (!metadata.IsDir() && !metadata.Mode().IsRegular()) {
		return fmt.Errorf("unsafe Git metadata")
	}
	current, err := worktree.Open(ctx, e.Tree.Root)
	if err != nil {
		return err
	}
	if current != e.Tree {
		return fmt.Errorf("worktree association changed")
	}
	return nil
}

func (e Engine) guard(ctx context.Context) (func(), error) {
	if err := e.association(ctx); err != nil {
		return nil, err
	}
	f, err := lock(filepath.Join(e.Tree.GitDir, "gzglite.lock"))
	if err != nil {
		return nil, fmt.Errorf("lock worktree: %w", err)
	}
	return func() { f.Close() }, nil
}

func (e Engine) ready() (journal, error) {
	j, err := e.load()
	if err != nil {
		return j, err
	}
	if j.State == "pending" {
		return j, fmt.Errorf("%s recovery pending", j.Operation)
	}
	return j, nil
}

// Apply rebuilds and checks the reviewed plan under the per-worktree
// lock. Failures after journal publication leave explicit recovery pending.
func (e Engine) Apply(ctx context.Context, fingerprint string, build func() (Plan, error)) (Result, error) {
	unlock, err := e.guard(ctx)
	if err != nil {
		return Result{}, err
	}
	defer unlock()
	prev, err := e.ready()
	if err != nil {
		return Result{}, err
	}
	p, err := build()
	if err != nil {
		return Result{}, err
	}
	r := p.result("blocked")
	steps, err := p.prepare(e.Tree)
	if err != nil {
		return r, err
	}
	actual, err := p.fingerprint(e.Tree, prev.Generation, steps)
	if err != nil {
		return r, err
	}
	if actual != fingerprint {
		return r, fmt.Errorf("stale forward fingerprint")
	}
	r.Fingerprint = actual
	if !slices.ContainsFunc(steps, func(s step) bool { return s.Before != s.After }) {
		r.Status = "unchanged"
		return r, nil
	}
	if err := ctx.Err(); err != nil {
		return r, err
	}
	// Re-resolve under the lock after the caller has rebuilt the plan.
	if err := e.association(ctx); err != nil {
		return r, err
	}
	evidence, err := e.localSettingsEvidence(ctx, p.Operation, steps)
	if err != nil {
		return r, err
	}
	if evidence != p.Options["overlay_evidence"] {
		return r, fmt.Errorf("local settings eligibility changed")
	}
	if prev.State != "" {
		// Retain the previous recovery copies even when a later operation starts.
		prev.Location = filepath.Join(e.Tree.GitDir, "gzglite-"+rand.Text()+".json")
		if err := prev.save(); err != nil {
			return r, err
		}
		r.Locations = append(r.Locations, prev.Location)
	}
	for k, s := range steps {
		if s.Before != s.After && (s.Before.Kind == "file" || s.After.Kind == "file") {
			steps[k].Stage = stageName(s.Path)
			if err := e.verify(steps[k].Stage, Absent().Identity(), false); err != nil {
				return r, err
			}
		}
	}
	j := journal{Pending: Pending{p.Operation, e.Tree, "pending", e.location(), actual, p.Options}, Generation: rand.Text(), Steps: steps}
	if err := j.save(); err != nil {
		return r, err
	}
	r.Status = "interrupted"
	r.Locations = append(r.Locations, j.Location)
	for _, s := range steps {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		if err := e.write(ctx, s.Path, s.Before, s.next, s.Stage); err != nil {
			return r, err
		}
		// A later retirement step may depend on the newly published file.
		if s.After.Kind == "file" {
			if err := e.verify(s.Path, s.After, false); err != nil {
				return r, err
			}
		}
	}
	for _, c := range p.Changes {
		if err := e.verify(c.Path, c.After, true); err != nil {
			return r, err
		}
	}
	j.State = "completed"
	if err := j.save(); err != nil {
		return r, err
	}
	r.Status = "completed"
	return r, nil
}

// WriteSingle performs one settings file write under the same lock and
// pending-operation guard as multi-file changes. After a publication error,
// "published" reports a verified postimage and "publication_uncertain"
// reports a postimage that could not be verified. Both accompany an error.
func (e Engine) WriteSingle(ctx context.Context, build func() (Change, error)) (Result, error) {
	return e.writeSingle(ctx, build, syncDir)
}

func (e Engine) writeSingle(ctx context.Context, build func() (Change, error), syncDirectory func(string) error) (Result, error) {
	unlock, err := e.guard(ctx)
	if err != nil {
		return Result{}, err
	}
	defer unlock()
	if _, err := e.ready(); err != nil {
		return Result{}, err
	}
	c, err := build()
	if err != nil {
		return Result{}, err
	}
	p := Plan{Operation: "settings", Changes: []Change{c}}
	r := p.result("blocked")
	steps, err := p.prepare(e.Tree)
	if err != nil {
		return r, err
	}
	if c.After.Kind != "file" {
		return r, fmt.Errorf("expected one settings file")
	}
	if err := ctx.Err(); err != nil {
		return r, err
	}
	if err := e.association(ctx); err != nil {
		return r, err
	}
	// Record the identity immediately after mkdir, before chmod or sync can
	// fail. Cleanup must preserve populated or replaced directories.
	type createdParent struct {
		path string
		info os.FileInfo
	}
	var created []createdParent
	recordParent := func(name string) {
		full := filepath.Join(e.Tree.Root, filepath.FromSlash(name))
		info, err := os.Lstat(full)
		if err == nil && info.IsDir() && !unsafeEntry(info) {
			created = append(created, createdParent{name, info})
		}
	}
	defer func() {
		if r.Status == "completed" || r.Status == "unchanged" {
			return
		}
		for _, parent := range slices.Backward(created) {
			image, err := inspect(e.Tree, parent.path, false)
			if err != nil || image.Kind != "directory" {
				continue
			}
			full := filepath.Join(e.Tree.Root, filepath.FromSlash(parent.path))
			info, err := os.Lstat(full)
			if err == nil && info.IsDir() && !unsafeEntry(info) && os.SameFile(info, parent.info) {
				// Remove refuses nonempty directories.
				os.Remove(full)
			}
		}
	}()
	var publicationErr postPublicationError
	for _, s := range steps {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		err := e.writeWith(ctx, s.Path, s.Before, s.next, stageName(s.Path), syncDirectory, recordParent)
		if err != nil {
			if !errors.As(err, &publicationErr) {
				return r, err
			}
			break
		}
	}
	if err := e.verify(c.Path, c.After, true); err != nil {
		if c.Before != c.After {
			r.Status = "publication_uncertain"
			return r, fmt.Errorf("%s was published, but the resulting file could not be verified: %w", c.Path, errors.Join(publicationErr.error, err))
		}
		return r, err
	}
	if publicationErr.error != nil {
		r.Status = "published"
		return r, fmt.Errorf("%s was published and verified, but the write could not be completed: %w", c.Path, publicationErr)
	}

	r.Status = "completed"
	if c.Before == c.After {
		r.Status = "unchanged"
	}
	return r, nil
}

func (e Engine) verify(n string, want Identity, deep bool) error {
	i, err := inspect(e.Tree, n, deep)
	if err != nil {
		return err
	}
	if i.Identity() != want {
		return fmt.Errorf("unexpected identity %s", n)
	}
	return nil
}

// postPublicationError means the target name already received the staged file.
type postPublicationError struct{ error }

func (e postPublicationError) Unwrap() error { return e.error }

func stageName(n string) string { return path.Join(path.Dir(n), ".gzglite-"+rand.Text()) }
func (e Engine) write(ctx context.Context, n string, from Identity, to Image, stage string) error {
	return e.writeWith(ctx, n, from, to, stage, syncDir, nil)
}

func (e Engine) writeWith(ctx context.Context, n string, from Identity, to Image, stage string, syncDirectory func(string) error, recordParent func(string)) error {
	if err := e.verify(n, from, false); err != nil {
		return err
	}
	if from == to.Identity() {
		return nil
	}
	dest := filepath.Join(e.Tree.Root, filepath.FromSlash(n))
	parent := filepath.Dir(dest)
	switch to.Kind {
	case "file":
		f, err := os.OpenFile(filepath.Join(e.Tree.Root, filepath.FromSlash(stage)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		defer os.Remove(f.Name())
		if err = f.Chmod(to.Mode); err != nil {
			f.Close()
			return err
		}
		if err = writeSync(f, to.Data); err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = e.verify(stage, to.Identity(), false); err != nil {
			return err
		}
		if err = e.verify(n, from, false); err != nil {
			return err
		}
		if !from.Exists {
			return publish(f.Name(), dest, syncDirectory)
		}
		return replaceWithSync(f.Name(), dest, syncDirectory)
	case "absent":
		if err := os.Remove(dest); err != nil {
			return err
		}
	case "directory":
		if !from.Exists {
			if err := os.Mkdir(dest, to.Mode); err != nil {
				return err
			}
			if recordParent != nil {
				recordParent(n)
			}
		}
		if err := os.Chmod(dest, to.Mode); err != nil {
			if !from.Exists && recordParent == nil {
				os.Remove(dest)
			}
			return err
		}
		if err := syncDirectory(dest); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid destination %s", n)
	}
	return syncDirectory(parent)
}

// Observe holds a shared lock across read whenever a writer lock file exists.
// Before the first writer, read optimistically, then retry if a lock appeared.
// An active writer suppresses the read result.
func (e Engine) Observe(read func() error) (bool, error) {
	if err := boundaries(e.Tree); err != nil {
		return false, err
	}
	name := filepath.Join(e.Tree.GitDir, "gzglite.lock")
	guard, active, err := readLock(name)
	if err != nil || active {
		return active, err
	}
	if guard == nil {
		first := read()
		guard, active, err = readLock(name)
		if err != nil || active {
			return active, err
		}
		if guard == nil {
			return false, first
		}
	}
	defer guard.Close()
	return false, read()
}
