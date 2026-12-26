// Package change reviews and applies worktree-local filesystem transactions.
package change

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tvproductions/gzglite/internal/worktree"
)

// Identity records existence, type, permission bits and a content digest.
type Identity struct {
	Kind   string      `json:"kind"`
	Exists bool        `json:"exists"`
	Mode   fs.FileMode `json:"mode"`
	SHA256 string      `json:"sha256,omitempty"`
}

// Image is a private snapshot. Directory children use single component names.
type Image struct {
	Kind     string
	Mode     fs.FileMode
	Data     []byte           `json:",omitempty"`
	Children map[string]Image `json:",omitempty"`
}

func permissions(mode fs.FileMode, dir bool) fs.FileMode {
	if runtime.GOOS == "windows" {
		m := fs.FileMode(0444)
		if mode&0200 != 0 {
			m |= 0222
		}
		if dir {
			m |= 0111
		}
		return m
	}
	return mode.Perm()
}

func File(data []byte, mode fs.FileMode) Image {
	return Image{Kind: "file", Data: slices.Clone(data), Mode: permissions(mode, false)}
}

func Directory(mode fs.FileMode, children map[string]Image) Image {
	return Image{Kind: "directory", Children: children, Mode: permissions(mode, true)}
}

func Absent() Image          { return Image{Kind: "absent"} }
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (i Image) Identity() Identity {
	id := Identity{Kind: i.Kind, Mode: i.Mode, Exists: i.Kind != "absent"}
	switch i.Kind {
	case "file":
		id.SHA256 = digest(i.Data)
	case "directory":
		b, _ := json.Marshal(i.childrenOrEmpty())
		id.SHA256 = digest(b)
	}
	return id
}

func (i Image) childrenOrEmpty() map[string]Image {
	if i.Children == nil {
		return map[string]Image{}
	}
	return i.Children
}

type Change struct {
	Path          string   `json:"path"`
	Action        string   `json:"action"`
	Reason        string   `json:"reason"`
	Before        Identity `json:"before"`
	After         Identity `json:"after"`
	Diff          string   `json:"diff,omitempty"`
	before, after Image
}

func New(name, action, reason string, before, after Image) Change {
	return Change{Path: filepath.ToSlash(name), Action: action, Reason: reason, Before: before.Identity(), After: after.Identity(), before: before, after: after}
}

// Plan.Inputs records additional worktree-relative paths observed by the
// planner. Include non-filesystem provenance in Target and Options. Changes
// execute in caller order. Set Change.Diff only to scoped, public text.
type Plan struct {
	Operation, From, To, Target string
	Options                     map[string]string
	Inputs                      map[string]Identity
	Changes                     []Change
	Observations                []string
	Findings                    []string
}

type Result struct {
	SchemaVersion int      `json:"schema_version"`
	Operation     string   `json:"operation"`
	Status        string   `json:"status"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	Changes       []Change `json:"changes"`
	Findings      []string `json:"findings"`
	Fingerprint   string   `json:"fingerprint,omitempty"`
	Locations     []string `json:"recovery_locations,omitempty"`
}

func (p Plan) result(status string) Result {
	changes := append([]Change{}, p.Changes...)
	slices.SortFunc(changes, func(a, b Change) int { return strings.Compare(a.Path, b.Path) })
	return Result{SchemaVersion: 1, Operation: p.Operation, From: p.From, To: p.To, Status: status, Changes: changes, Findings: append(append([]string{}, p.Findings...), p.Observations...)}
}

// Preview returns a sorted public view without opening the writer lock.
func (p Plan) Preview(tree worktree.Tree) (Result, error) {
	r := p.result("preview")
	if len(p.Findings) > 0 {
		r.Status = "blocked"
		return r, nil
	}
	s, err := p.Fingerprint(tree)
	if err != nil {
		r.Status = "blocked"
		r.Findings = append(r.Findings, err.Error())
		return r, err
	}
	r.Fingerprint = s
	return r, nil
}

// Fingerprint preserves execution order and includes the journal generation,
// so completing recovery invalidates even a byte-identical forward plan.
func (p Plan) Fingerprint(tree worktree.Tree) (string, error) {
	e := Engine{Tree: tree}
	j, err := e.load()
	if err != nil {
		return "", err
	}
	if j.State == "pending" {
		return "", fmt.Errorf("%s recovery pending", j.Operation)
	}
	steps, err := p.prepare(tree)
	if err != nil {
		return "", err
	}
	return p.fingerprint(tree, j.Generation, steps)
}

func (p Plan) fingerprint(tree worktree.Tree, generation string, steps []step) (string, error) {
	b, err := json.Marshal(struct {
		Tree       worktree.Tree
		Plan       Plan
		Generation string
		Steps      []step
	}{tree, p, generation, steps})
	if err != nil {
		return "", err
	}
	return digest(b), nil
}

func safeName(name string) error {
	if !fs.ValidPath(name) || name == "." || !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\:\x00") {
		return fmt.Errorf("unsafe path %q", name)
	}
	for part := range strings.SplitSeq(name, "/") {
		if strings.EqualFold(part, ".git") || strings.EqualFold(part, "git~1") || strings.TrimRight(part, " .") != part {
			return fmt.Errorf("unsafe path %q", name)
		}
	}
	return nil
}

// Capture reads an entire file or tree without following links or creating parents.
func Capture(tree worktree.Tree, name string) (Image, error) {
	return inspect(tree, filepath.ToSlash(name), true)
}

func boundaries(tree worktree.Tree) error {
	for _, boundary := range []string{tree.Root, tree.GitDir} {
		if !filepath.IsAbs(boundary) || filepath.Clean(boundary) != boundary {
			return fmt.Errorf("invalid worktree boundary %q", boundary)
		}
		for dir := boundary; ; dir = filepath.Dir(dir) {
			info, err := os.Lstat(dir)
			if err != nil {
				return err
			}
			if !info.IsDir() || unsafeEntry(info) {
				return fmt.Errorf("unsafe worktree boundary %q", dir)
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	return nil
}

func inspect(tree worktree.Tree, name string, deep bool) (Image, error) {
	return inspectLimited(tree, name, deep, 0, nil)
}

// CaptureFile reads a regular file or observes its absence, with a byte limit.
func CaptureFile(tree worktree.Tree, name string, limit int64) (Image, error) {
	if limit <= 0 {
		return Image{}, fmt.Errorf("positive size limit required")
	}
	return inspectLimited(tree, filepath.ToSlash(name), false, limit, nil)
}

// ReadProfile reads one external settings file. Never expose the profile
// location in planner errors. Lstat before opening to reject pipes and links.
func ReadProfile(name string) (Image, error) {
	const limit = 16 << 20
	img := Absent()
	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return img, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return img, fmt.Errorf("unsafe profile input")
	}
	f, err := os.Open(name)
	if err != nil {
		return img, fmt.Errorf("cannot open profile input")
	}
	data, err := readLimited(f, limit)
	if err != nil {
		return img, fmt.Errorf("cannot read profile input")
	}
	return File(data, info.Mode()), nil
}

func readLimited(file *os.File, limit int64) ([]byte, error) {
	defer file.Close()
	if limit == 0 {
		return io.ReadAll(file)
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", file.Name())
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s exceeds size limit", file.Name())
	}
	b, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%s exceeds size limit", file.Name())
	}
	return b, err
}

// TreeReader shares one assessment budget across all captured trees.
// Charge names and entries as well as file bytes to bound empty directories.
func TreeReader(tree worktree.Tree, budget int64) func(string) (Image, error) {
	return func(name string) (Image, error) {
		return inspectLimited(tree, filepath.ToSlash(name), true, 0, &budget)
	}
}

func inspectLimited(tree worktree.Tree, name string, deep bool, limit int64, budget *int64) (Image, error) {
	if budget != nil {
		*budget -= int64(len(name)) + 128
		if *budget <= 0 {
			return Image{}, fmt.Errorf("tree exceeds assessment size limit")
		}
		limit = *budget
	}
	if err := boundaries(tree); err != nil {
		return Image{}, err
	}
	if err := safeName(name); err != nil {
		return Image{}, err
	}
	root, err := os.OpenRoot(tree.Root)
	if err != nil {
		return Image{}, err
	}
	defer root.Close()
	var prefix string
	for part := range strings.SplitSeq(name, "/") {
		prefix = filepath.Join(prefix, part)
		info, err := root.Lstat(prefix)
		if os.IsNotExist(err) {
			return Absent(), nil
		}
		if err != nil {
			return Image{}, err
		}
		if unsafeEntry(info) || (!info.IsDir() && !info.Mode().IsRegular()) || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
			return Image{}, fmt.Errorf("unsafe entry %s", prefix)
		}
		if info.IsDir() {
			admin, err := os.Stat(tree.GitDir)
			if err != nil {
				return Image{}, err
			}
			if os.SameFile(info, admin) {
				return Image{}, fmt.Errorf("Git storage %s", prefix)
			}
		}
		if filepath.ToSlash(prefix) != name {
			if !info.IsDir() {
				return Image{}, fmt.Errorf("non-directory %s", prefix)
			}
			continue
		}
		if !info.IsDir() {
			file, err := root.Open(prefix)
			if err != nil {
				return Image{}, err
			}
			data, err := readLimited(file, limit)
			if err != nil {
				return Image{}, err
			}
			if budget != nil {
				*budget -= int64(len(data))
			}
			return File(data, info.Mode()), nil
		}
		if limit > 0 && !deep {
			return Image{}, fmt.Errorf("%s must be a regular file", name)
		}
		var children map[string]Image
		if deep {
			dir, err := root.Open(prefix)
			if err != nil {
				return Image{}, err
			}
			// Read at most one name beyond the remaining entry budget.
			n := -1
			if budget != nil {
				n = int(*budget/128) + 1
			}
			names, err := dir.Readdirnames(n)
			dir.Close()
			if err != nil && err != io.EOF {
				return Image{}, err
			}
			if n > 0 && len(names) == n {
				return Image{}, fmt.Errorf("tree exceeds assessment size limit")
			}
			slices.Sort(names)
			children = map[string]Image{}
			for _, entry := range names {
				child, err := inspectLimited(tree, path.Join(name, entry), true, 0, budget)
				if err != nil {
					return Image{}, err
				}
				children[entry] = child
			}
		}
		return Directory(info.Mode(), children), nil
	}
	return Image{}, fmt.Errorf("invalid path %q", name)
}

func (i Image) validate() error {
	switch i.Kind {
	case "file":
		if i.Mode == permissions(i.Mode, false) && len(i.Children) == 0 {
			return nil
		}
	case "absent":
		if i.Mode == 0 && len(i.Children) == 0 && len(i.Data) == 0 {
			return nil
		}
	case "directory":
		if i.Mode != permissions(i.Mode, true) || len(i.Data) > 0 {
			break
		}
		for n, c := range i.Children {
			if strings.Contains(n, "/") || safeName(n) != nil || c.Kind == "absent" {
				return fmt.Errorf("invalid child %q", n)
			}
			if err := c.validate(); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("invalid image %q", i.Kind)
}

func (p Plan) prepare(tree worktree.Tree) ([]step, error) {
	if p.Operation == "" || !utf8.ValidString(p.Operation) || len(p.Findings) > 0 {
		return nil, fmt.Errorf("unreviewable operation")
	}
	for _, name := range slices.Sorted(maps.Keys(p.Inputs)) {
		id := p.Inputs[name]
		i, err := Capture(tree, name)
		if err != nil {
			return nil, err
		}
		if i.Identity() != id {
			return nil, fmt.Errorf("input changed: %s", name)
		}
	}
	var steps []step
	parents := map[string]bool{}
	for idx, c := range p.Changes {
		if err := safeName(c.Path); err != nil {
			return nil, err
		}
		if c.Action == "" || c.Reason == "" || c.Before != c.before.Identity() || c.After != c.after.Identity() {
			return nil, fmt.Errorf("invalid change %s", c.Path)
		}
		for _, other := range p.Changes[:idx] {
			a, b := strings.ToLower(c.Path)+"/", strings.ToLower(other.Path)+"/"
			if strings.HasPrefix(a, b) || strings.HasPrefix(b, a) {
				return nil, fmt.Errorf("overlapping paths %s and %s", c.Path, other.Path)
			}
		}
		actual, err := Capture(tree, c.Path)
		if err != nil {
			return nil, err
		}
		if actual.Identity() != c.Before {
			return nil, fmt.Errorf("changed preimage %s", c.Path)
		}
		if err := c.after.validate(); err != nil {
			return nil, err
		}
		if c.After.Exists {
			var missing []string
			for dir := path.Dir(c.Path); dir != "." && !parents[dir]; dir = path.Dir(dir) {
				i, err := inspect(tree, dir, false)
				if err != nil {
					return nil, err
				}
				if i.Kind != "absent" {
					break
				}
				parents[dir] = true
				missing = append(missing, dir)
			}
			for _, dir := range slices.Backward(missing) {
				steps = append(steps, newStep(dir, Absent(), Directory(0755, nil)))
			}
		}
		if err := expand(&steps, c.Path, actual, c.after); err != nil {
			return nil, err
		}
	}
	// Include implicit parents and whole-tree descendants. Even distinct
	// leaves must agree on each ancestor spelling on case-folding systems.
	spellings := map[string]string{}
	for _, s := range steps {
		for n := s.Path; n != "."; n = path.Dir(n) {
			key := strings.ToLower(n)
			if old, ok := spellings[key]; ok && old != n {
				return nil, fmt.Errorf("ambiguous paths %s and %s", old, n)
			}
			spellings[key] = n
		}
	}
	return steps, nil
}
