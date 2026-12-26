package change

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/tvproductions/gzglite/internal/worktree"
)

// Recover previews without a lock or writes when fingerprint is empty.
// Vendor callers must select the pending lock using Pending.Options.
func (e Engine) Recover(ctx context.Context, operation, fingerprint string) (Result, error) {
	if fingerprint != "" {
		unlock, err := e.guard(ctx)
		if err != nil {
			return Result{}, err
		}
		defer unlock()
	}
	j, err := e.load()
	if err != nil {
		return Result{}, err
	}
	if j.State != "pending" || j.Operation != operation {
		return Result{}, fmt.Errorf("no pending %s transaction", operation)
	}
	eligibility, err := e.localSettingsEvidence(ctx, operation, j.Steps)
	if err != nil {
		return Result{}, err
	}
	r := e.restorePlan(j)
	if len(r.Findings) > 0 {
		return r, fmt.Errorf("recovery conflicts")
	}
	b, err := json.Marshal(struct {
		Journal journal
		Restore []Change
	}{j, r.Changes})
	if err != nil {
		return r, err
	}
	token := digest(append(b, eligibility...))
	if fingerprint == "" {
		r.Fingerprint = token
		r.Status = "preview"
		return r, nil
	}
	if fingerprint != token || fingerprint == j.Fingerprint {
		return r, fmt.Errorf("stale recovery fingerprint")
	}
	if err := ctx.Err(); err != nil {
		return r, err
	}
	if err := e.association(ctx); err != nil {
		return r, err
	}
	j.Generation = rand.Text()
	if err := j.save(); err != nil {
		return r, err
	}
	r.Status = "interrupted"
	observed := map[string]Identity{}
	for _, c := range r.Changes {
		observed[c.Path] = c.Before
	}
	for i := len(j.Steps) - 1; i >= 0; i-- {
		s := j.Steps[i]
		if err := ctx.Err(); err != nil {
			return r, err
		}
		if id, ok := observed[s.Stage]; ok {
			if err := e.write(ctx, s.Stage, id, Absent(), ""); err != nil {
				return r, err
			}
		}
		if err := e.write(ctx, s.Path, observed[s.Path], s.Original, s.Stage); err != nil {
			return r, err
		}
	}
	verified := e.restorePlan(j)
	for _, c := range verified.Changes {
		if c.Action != "leave" {
			return verified, fmt.Errorf("restore failed %s", c.Path)
		}
	}
	j.State = "recovered"
	if err := j.save(); err != nil {
		return r, err
	}
	r.Status = "recovered"
	r.Fingerprint = token
	return r, nil
}

func (e Engine) restorePlan(j journal) Result {
	p := Plan{Operation: j.Operation}
	known := map[string]bool{}
	restoreDirs := map[string]bool{}
	for _, s := range j.Steps {
		known[s.Path] = true
		if s.Before.Kind == "directory" {
			restoreDirs[s.Path] = true
		}
		if s.Stage != "" {
			known[s.Stage] = true
			i, err := inspect(e.Tree, s.Stage, false)
			id := i.Identity()
			if err != nil || id.Exists {
				action := "remove"
				if err != nil || id.Kind != "file" || (id != s.Before && id != s.After) {
					action = "conflict"
					p.Findings = append(p.Findings, "unexpected staging file "+s.Stage)
				}
				p.Changes = append(p.Changes, Change{Path: s.Stage, Action: action, Reason: "interrupted staging", Before: id, After: Absent().Identity()})
			}
		}
	}
	for _, s := range j.Steps {
		got, err := inspect(e.Tree, s.Path, false)
		id := got.Identity()
		if err == nil && id != s.Before && id != s.After {
			err = fmt.Errorf("unexpected identity")
		}
		// An absent leaf may also mean its unjournaled parent vanished.
		// Every journaled directory is checked by its own step.
		if parent := path.Dir(s.Path); err == nil && s.Before.Exists && !id.Exists && parent != "." && !restoreDirs[parent] {
			dir, parentErr := inspect(e.Tree, parent, false)
			if parentErr != nil || dir.Kind != "directory" {
				err = fmt.Errorf("missing or unsafe restore parent %s", parent)
			}
		}
		// A directory's own identity tracks permissions. Its membership must
		// also agree with the union of the two reviewed inventories.
		if err == nil && got.Kind == "directory" {
			var entries []os.DirEntry
			entries, err = os.ReadDir(filepath.Join(e.Tree.Root, filepath.FromSlash(s.Path)))
			for _, entry := range entries {
				name := path.Join(s.Path, entry.Name())
				if !known[name] {
					err = fmt.Errorf("unexpected entry %s", name)
					break
				}
			}
		}
		action := "restore"
		switch {
		case err != nil:
			action = "conflict"
			p.Findings = append(p.Findings, fmt.Sprintf("%s: %v", s.Path, err))
		case id == s.Before:
			action = "leave"
		case !s.Before.Exists:
			action = "remove"
		}
		p.Changes = append(p.Changes, Change{Path: s.Path, Action: action, Reason: "recover " + j.Operation, Before: id, After: s.Before})
	}
	r := p.result("blocked")
	r.Locations = []string{j.Location}
	return r
}

// The journal describes bytes. An ignored settings file can become shared
// without any byte change, so check eligibility for the entire batch first.
func (e Engine) localSettingsEvidence(ctx context.Context, operation string, steps []step) (string, error) {
	if operation != "localize" {
		return "", nil
	}
	for _, s := range steps {
		if s.Path == worktree.ClaudeOverlay {
			return e.Tree.PrivateOverlayEvidence(ctx)
		}
	}
	return "", nil
}
