package adoption

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func (s Selection) ValidateSource() error {
	switch s.SkillSource {
	case "", "native":
		if !s.All && len(s.Skills) == 0 && s.Snapshot == nil {
			return nil
		}
	case "vendor":
		if s.All != (len(s.Skills) > 0) && !slices.Contains(s.Skills, "") {
			return nil
		}
	}
	return fmt.Errorf("choose native or vendor with either --skill NAME or --all")
}

func SkillRevision(p bundle.Payload) string {
	for _, c := range p.Components {
		if c.Name == "gz-skills" {
			return c.Revision
		}
	}
	return ""
}

func activation(p bundle.Payload, source string) bundle.Payload {
	if source == "vendor" {
		p.Components = slices.Clone(p.Components)
		for i, c := range p.Components {
			if c.Name == "gz-skills" {
				p.Components[i].EnabledByDefault = false
			}
		}
	}
	return p
}

func surface(host string) string {
	if host == "codex" {
		return "agents"
	}
	return host
}

// PlanSkillSource checks the selected discovery paths against the exact project
// settings to be published. Its observations and changes join the caller's plan.
func PlanSkillSource(tree worktree.Tree, payload bundle.Payload, current Lock, s Selection, projected map[string]change.Image) (change.Plan, error) {
	p := change.Plan{Inputs: map[string]change.Identity{}, Options: map[string]string{}}
	lock, err := change.CaptureFile(tree, vendor.Lock, 16<<20)
	if err != nil {
		return p, err
	}
	p.Inputs[vendor.Lock] = lock.Identity()
	var report vendor.Report
	if lock.Kind != "absent" {
		report, err = vendor.Status(tree, vendor.Lock)
		if err != nil {
			return p, err
		}
	}
	pins := map[string]string{}
	names := s.Skills
	if s.Snapshot != nil {
		if s.Snapshot.Revision != SkillRevision(payload) {
			return p, fmt.Errorf("wrong pinned gz-skills revision")
		}
		for _, skill := range s.Snapshot.Skills {
			pins[skill.Name] = skill.SHA256
		}
		if s.All {
			names = s.Snapshot.Names()
		}
	}
	if current.SkillSource == "vendor" && s.SkillSource == "vendor" {
		for _, host := range s.Hosts {
			if slices.Contains(current.Hosts, host) {
				continue
			}
			// Every recorded selection must have a reviewed destination on the new host.
			for _, entry := range report.Skills {
				if !slices.Contains(names, entry.Name) {
					return p, fmt.Errorf("include %s in the reviewed vendor installation for %s", entry.Name, host)
				}
			}
		}
	}
	d := vendor.Discovery{}
	for _, host := range s.Hosts {
		dest := surface(host)
		scope := "." + dest + "/skills"
		recorded := current.SkillSource == "vendor" && slices.Contains(current.Hosts, host)
		owned := map[string]bool{}
		for _, entry := range report.Skills {
			if strings.HasPrefix(entry.InstalledPath, scope+"/") {
				if s.SkillSource == "native" || entry.State != "current" {
					return p, fmt.Errorf("reconcile %s (%s) before %s adoption", entry.InstalledPath, entry.State, s.SkillSource)
				}
				// A new host must start on the reviewed pin. Previously adopted
				// hosts retain their independently updated copies.
				if !recorded && s.Snapshot != nil && slices.Contains(names, entry.Name) && (entry.SHA256 != pins[entry.Name] || entry.Source.Revision != s.Snapshot.Revision || entry.Source.Repository != s.Snapshot.Repository) {
					return p, fmt.Errorf("reconcile %s with pinned source", entry.InstalledPath)
				}
				owned[entry.Name] = true
			}
		}
		returning := current.SkillSource == "vendor" && s.SkillSource == "native"
		if err := checkCopies(tree, p.Inputs, host, owned, names, returning); err != nil {
			return p, err
		}
		image := projected[host]
		if s.SkillSource == "native" {
			state, e := vendor.ObserveNative(tree, dest, image, payload.Marketplace)
			if e != nil {
				return p, e
			}
			if state != vendor.Clear {
				return p, fmt.Errorf("unresolved %s discovery: %s", host, state)
			}
			continue
		}
		if s.Snapshot == nil && (len(owned) == 0 || current.SkillSource == "vendor" && !recorded) {
			return p, fmt.Errorf("%s requires a reviewed vendor installation", host)
		}
		if recorded && len(owned) == 0 {
			return p, fmt.Errorf("missing recorded vendor installation for %s", host)
		}
		state, e := vendor.Observe(tree, dest, &image)
		if e != nil {
			return p, e
		}
		if state != vendor.Clear {
			return p, fmt.Errorf("unresolved %s discovery: %s", host, state)
		}
		d[dest] = state
	}
	if s.Snapshot == nil {
		return p, nil
	}
	install, err := vendor.PlanAddition(tree, *s.Snapshot, names, d)
	if err != nil {
		return p, err
	}
	maps.Copy(p.Inputs, install.Inputs)
	delete(install.Options, "lock") // recovery routes through adoption
	p.Options = install.Options
	p.Options["vendor_source"] = install.Target + "@" + install.To
	p.Options["vendor_all"] = fmt.Sprint(s.All)
	p.Changes = install.Changes
	return p, nil
}

func checkCopies(tree worktree.Tree, inputs map[string]change.Identity, host string, owned map[string]bool, names []string, returning bool) error {
	return inspectCopies(tree, inputs, host, owned, func(id string) bool { return strings.HasPrefix(id, "gzs-") || owned[id] || slices.Contains(names, id) }, returning, "gz-skills")
}

func checkUpdateCopies(tree worktree.Tree, inputs map[string]change.Identity, host string) error {
	return inspectCopies(tree, inputs, host, nil, func(id string) bool { return id == "gzgl-update" }, false, "gzgl-update")
}

func inspectCopies(tree worktree.Tree, inputs map[string]change.Identity, host string, owned map[string]bool, conflict func(string) bool, returning bool, component string) error {
	scope := "." + surface(host) + "/skills"
	scopes := []string{scope}
	if host == "codex" {
		scopes = append(scopes, ".codex/skills")
	}
	for _, path := range scopes {
		entries, e := change.Capture(tree, path)
		if e != nil {
			return e
		}
		inputs[path] = entries.Identity()
		if entries.Kind != "absent" && entries.Kind != "directory" {
			return fmt.Errorf("invalid skill discovery directory %s", path)
		}
		for _, name := range slices.Sorted(maps.Keys(entries.Children)) {
			if path == scope && owned[name] {
				continue
			}
			data := entries.Children[name].Children["SKILL.md"].Data
			if returning && vendor.HasSkillMetadata(data) {
				return fmt.Errorf("reconcile possible remaining vendor copy in %s/%s", path, name)
			}
			header := skillHeaderName(data)
			for _, id := range []string{name, header} {
				if conflict(id) {
					return fmt.Errorf("ambiguous local %s source in %s/%s", component, path, name)
				}
			}
		}
	}

	return nil
}
