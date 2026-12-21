package vendor

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type Target struct {
	Tree           worktree.Tree `json:"-"`
	Lock           string        `json:"lock"`
	DiscoveryError error         `json:"-"`
}

func Inventory(ctx context.Context, root string) ([]Target, error) {
	targets, _, err := inventory(ctx, root)
	for _, target := range targets {
		if target.DiscoveryError != nil {
			err = errors.Join(err, target.DiscoveryError)
		}
	}
	return targets, err
}

func inventory(ctx context.Context, root string) ([]Target, []string, error) {
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return nil, nil, fmt.Errorf("invalid propagation root %q", root)
	}
	var targets []Target
	var roots []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if path == root {
			return nil
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if d.Name() == ".git" {
			roots = append(roots, rel)
		}
		if d.Name() == Lock {
			target := Target{Lock: rel}
			if !d.Type().IsRegular() {
				target.DiscoveryError = fmt.Errorf("unsafe lock %s", rel)
			} else if tree, err := worktree.Open(ctx, filepath.Dir(path)); err != nil {
				target.DiscoveryError = fmt.Errorf("cannot resolve worktree root for %s", rel)
			} else {
				target.Tree = tree
			}
			targets = append(targets, target)
		}
		if d.IsDir() && (transient(d.Name()) || slices.Contains([]string{".tox", ".venv", "venv", "node_modules", "site-packages"}, d.Name())) {
			return filepath.SkipDir
		}
		return nil
	})
	slices.SortFunc(targets, func(a, b Target) int { return strings.Compare(a.Lock, b.Lock) })
	return targets, roots, err
}

type Outcome struct {
	Target
	Plan  change.Result `json:"plan"`
	Error string        `json:"error,omitempty"`
}

type Batch struct {
	Results     []Outcome `json:"results"`
	Fingerprint string    `json:"fingerprint,omitempty"`
}

func preflight(ctx context.Context, root string, s Snapshot) (Batch, error) {
	targets, roots, err := inventory(ctx, root)
	if err != nil {
		return Batch{}, err
	}
	batch := Batch{Results: []Outcome{}}
	blocked := false
	for _, target := range targets {
		o := Outcome{Target: target}
		var p change.Plan
		e := target.DiscoveryError
		if e == nil {
			p, e = PlanUpdate(target.Tree, Lock, s)
		}
		if e == nil {
			o.Plan, e = p.Preview(target.Tree)
		}
		if e != nil {
			o.Error = e.Error()
			blocked = true
		}
		batch.Results = append(batch.Results, o)
	}
	if blocked {
		return batch, fmt.Errorf("propagation preflight failed")
	}
	absolute, e := filepath.Abs(root)
	if e != nil {
		return batch, e
	}
	data, e := json.Marshal([]any{absolute, roots, s.Repository, s.Revision, batch.Results})
	if e != nil {
		return batch, e
	}
	batch.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(data))
	return batch, nil
}

func (b Batch) apply(ctx context.Context, s Snapshot, token string) (Batch, error) {
	if token == "" || token != b.Fingerprint {
		return b, fmt.Errorf("stale propagation fingerprint")
	}
	b.Fingerprint = ""
	var err error
	for i := range b.Results {
		o := &b.Results[i]
		result, e := (change.Engine{Tree: o.Tree}).Apply(ctx, o.Plan.Fingerprint, func() (change.Plan, error) { return PlanUpdate(o.Tree, Lock, s) })
		o.Plan = result
		if e != nil {
			o.Error = e.Error()
			err = fmt.Errorf("one or more worktrees failed")
		}
	}
	return b, err
}

func Propagate(ctx context.Context, root string, s Snapshot, token string) (Batch, error) {
	b, e := preflight(ctx, root, s)
	if e != nil || token == "" {
		return b, e
	}
	return b.apply(ctx, s, token)
}
