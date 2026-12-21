package vendor

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func PlanStandalone(tree worktree.Tree, s Snapshot, names []string, surface string) (change.Plan, error) {
	inputs := map[string]change.Identity{}
	state, err := observe(tree, surface, nil, inputs, "")
	if err != nil {
		return change.Plan{}, err
	}
	p, err := PlanInstall(tree, s, names, Discovery{surface: state})
	if err == nil {
		maps.Copy(p.Inputs, inputs)
	}
	return p, err
}

func PlanInstall(tree worktree.Tree, s Snapshot, names []string, d Discovery) (change.Plan, error) {
	return planInstall(tree, s, names, d, false)
}

// PlanAddition fills missing destinations without refreshing existing snapshots.
// Only the standalone vendor workflow updates a previously recorded copy.
func PlanAddition(tree worktree.Tree, s Snapshot, names []string, d Discovery) (change.Plan, error) {
	return planInstall(tree, s, names, d, true)
}

func planInstall(tree worktree.Tree, s Snapshot, names []string, d Discovery, preserveExisting bool) (change.Plan, error) {
	wanted := map[string]string{}
	if len(names) == 0 || len(d) == 0 {
		return change.Plan{}, fmt.Errorf("select skills and surfaces")
	}
	for _, surface := range slices.Sorted(maps.Keys(d)) {
		if (surface != "agents" && surface != "claude") || d[surface] != Clear {
			return change.Plan{}, fmt.Errorf("unresolved %s discovery: %s", surface, d[surface])
		}
		for _, name := range names {
			if !validName(name) {
				return change.Plan{}, fmt.Errorf("invalid skill %q", name)
			}
			wanted["."+surface+"/skills/"+name] = name
		}
	}
	return plan(tree, s, Lock, wanted, preserveExisting)
}

func PlanUpdate(tree worktree.Tree, lock string, s Snapshot) (change.Plan, error) {
	return plan(tree, s, lock, nil, false)
}

func plan(tree worktree.Tree, s Snapshot, lock string, wanted map[string]string, preserveExisting bool) (change.Plan, error) {
	if err := worktree.CheckOwnership(tree); err != nil {
		return change.Plan{}, err
	}
	install := wanted != nil
	doc, original, err := readLock(tree, lock, install)
	if err != nil {
		return change.Plan{}, err
	}
	p := change.Plan{Operation: "vendor install", To: s.Revision, Target: s.Repository, Inputs: map[string]change.Identity{Lock: original.Identity()}, Options: map[string]string{"lock": Lock}}
	if !install {
		p.Operation = "vendor update"
		wanted = map[string]string{}
	}
	entries := map[string]Entry{}
	images := map[string]change.Image{}
	checked := map[string]bool{}
	for _, entry := range doc.Skills {
		path := entry.InstalledPath
		if !revision.MatchString(entry.Source.Revision) {
			return change.Plan{}, fmt.Errorf("%s has no immutable source revision", path)
		}
		if !install {
			surface, _, _ := strings.Cut(path[1:], "/")
			if !checked[surface] {
				state, err := observe(tree, surface, nil, p.Inputs, "")
				if err != nil {
					return change.Plan{}, err
				}
				if state != Clear {
					return change.Plan{}, fmt.Errorf("%s discovery: %s", surface, state)
				}
				checked[surface] = true
			}
			wanted[path] = entry.Name
		}
		img, e := change.Capture(tree, path)
		if e != nil {
			return change.Plan{}, e
		}
		if st := state(img, entry); st != "current" {
			return change.Plan{}, fmt.Errorf("%s is %s", path, st)
		}
		p.Inputs[path] = img.Identity()
		entries[path] = entry
		images[path] = img
	}
	catalog := map[string]Skill{}
	for _, skill := range s.Skills {
		catalog[skill.Name] = skill
	}
	for _, path := range slices.Sorted(maps.Keys(wanted)) {
		name := wanted[path]
		skill, ok := catalog[name]
		if !ok || !version.MatchString(skill.Version) || s.Repository == "" || !revision.MatchString(s.Revision) || skill.image.Kind != "directory" || digestTree(skill.image) != skill.SHA256 {
			return change.Plan{}, fmt.Errorf("unknown or invalid skill %q", name)
		}
		p.Options[path] = skill.SHA256
		img, ok := images[path]
		if ok && preserveExisting {
			continue
		}
		if !ok {
			img, err = change.Capture(tree, path)
			if err != nil {
				return change.Plan{}, err
			}
			if img.Kind != "absent" {
				return change.Plan{}, fmt.Errorf("unowned destination %s", path)
			}
		}
		entry := Entry{name, skill.Version, provenance{s.Repository, s.Revision, "skills/" + name}, skill.SHA256, path}
		after, e := preserve(path, img, skill.image)
		if e != nil {
			return change.Plan{}, e
		}
		if !ok || entries[path].SHA256 != skill.SHA256 {
			p.Changes = append(p.Changes, change.New(path, "vendor", name+" "+skill.Version+" "+skill.SHA256, img, after))
		}
		entries[path] = entry
	}
	next := document{1, slices.Collect(maps.Values(entries))}
	slices.SortFunc(next.Skills, compare)
	if !slices.Equal(next.Skills, doc.Skills) {
		data, err := json.MarshalIndent(next, "", "  ")
		if err != nil {
			return change.Plan{}, err
		}
		mode := original.Mode
		if original.Kind == "absent" {
			mode = 0644
		}
		c := change.New(Lock, "write", "record skill provenance", original, change.File(append(data, '\n'), mode))
		c.Diff = string(data)
		p.Changes = append(p.Changes, c)
	}
	return p, nil
}

// Transient entries are excluded from provenance and remain adopter-owned.
func preserve(path string, old, next change.Image) (change.Image, error) {
	if old.Kind == "file" && next.Kind == "file" {
		// Git records only the owner execute bit. The shared lock records no
		// modes, so a mismatch could be either a local edit or an upstream change.
		if old.Mode&0100 != next.Mode&0100 {
			return change.Image{}, fmt.Errorf("reconcile executable permission at %s", path)
		}
		next.Mode = old.Mode
	}
	if old.Kind != "directory" || next.Kind == "file" {
		return next, nil
	}
	if next.Kind == "" {
		next = change.Directory(old.Mode, map[string]change.Image{})
	}
	next.Mode = old.Mode
	next.Children = maps.Clone(next.Children)
	for _, k := range slices.Sorted(maps.Keys(old.Children)) {
		v := old.Children[k]
		if transient(k) {
			next.Children[k] = v
			continue
		}
		if v.Kind == "directory" || next.Children[k].Kind == "file" {
			child, e := preserve(path+"/"+k, v, next.Children[k])
			if e != nil {
				return change.Image{}, e
			}
			if child.Kind == "file" || len(child.Children) > 0 || len(v.Children) == 0 {
				next.Children[k] = child
			}
		}
	}
	return next, nil
}
