package adoption

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type Selection struct {
	Hosts       []string
	SkillSource string
	Skills      []string
	All         bool
	Snapshot    *vendor.Snapshot
}

func Configure(tree worktree.Tree, target bundle.Release, payload bundle.Payload, s Selection) (change.Plan, error) {
	return installNative(tree, target, payload, s, "configure", nil)
}

func installNative(tree worktree.Tree, target bundle.Release, payload bundle.Payload, s Selection, operation string, legacy *migration) (change.Plan, error) {
	hosts := slices.Clone(s.Hosts)
	slices.Sort(hosts)
	hosts = slices.Compact(hosts)
	p := change.Plan{Operation: operation, From: "unadopted", To: target.Version, Target: target.Repository + "@" + target.Commit + ":" + target.PayloadSHA256, Options: map[string]string{"hosts": strings.Join(hosts, ","), "skill_source": "native"}, Inputs: map[string]change.Identity{}}
	block := func(msg string) (change.Plan, error) { p.Changes = nil; p.Findings = []string{msg}; return p, nil }
	if !validRelease(target) || payload.Digest != target.PayloadSHA256 {
		return p, fmt.Errorf("invalid target identity")
	}
	if len(hosts) == 0 && operation != "freshen" || legacy == nil && s.ValidateSource() != nil {
		return p, fmt.Errorf("%s requires a supported selection", operation)
	}
	read := func(path string) (change.Image, error) {
		i, err := change.Capture(tree, path)
		if err == nil {
			p.Inputs[path] = i.Identity()
		}
		return i, err
	}
	if err := worktree.CheckOwnership(tree); err != nil {
		return block(err.Error())
	}
	p.Inputs[".gzkit"] = change.Absent().Identity()
	for _, path := range []string{".gz-starter/bundle.lock.json", ".skills-first/bundle.lock.json"} {
		i, err := read(path)
		if err != nil {
			return p, err
		}
		if i.Kind != "absent" && (legacy == nil || path != legacy.dir+"/bundle.lock.json") {
			return block("existing project ownership at " + path)
		}
	}
	old, err := read(LockPath)
	if err != nil {
		return p, err
	}
	var prior Lock
	base := map[string]Managed{}
	if operation == "freshen" {
		if old.Kind != "file" {
			return block("freshen requires an existing Go adoption lock")
		}
		prior, err = DecodeLock(old.Data)
		if err != nil {
			return block(err.Error())
		}
		if len(hosts) == 0 {
			hosts = prior.Hosts
		}
		p.From = prior.Release.Version
		p.Options["hosts"] = strings.Join(hosts, ",")
		for _, managed := range prior.Managed {
			base[managed.Path] = managed
		}
	}
	s.Hosts = hosts
	if s.SkillSource == "" {
		s.SkillSource = prior.SkillSource
	}
	if s.SkillSource == "" {
		s.SkillSource = "native"
	}
	if legacy == nil && s.SkillSource == "vendor" && (s.All || len(s.Skills) > 0) && s.Snapshot == nil {
		return p, fmt.Errorf("missing pinned snapshot")
	}
	p.Options["skill_source"] = s.SkillSource
	payload = activation(payload, s.SkillSource)
	projected := map[string]change.Image{}
	l := Lock{SchemaVersion: 1, Tier: "gzglite", Release: target, Hosts: hosts, SkillSource: s.SkillSource}
	l.MigratedFrom, l.LegacyExtra = prior.MigratedFrom, prior.LegacyExtra
	if legacy != nil {
		p.From = legacy.version
		l.MigratedFrom = legacy.provenance
		l.LegacyExtra = legacy.extra
		if old.Kind != "absent" {
			return block("existing Go adoption and legacy state")
		}
	}
	for _, c := range payload.Components {
		l.Components = append(l.Components, Component{c.Name, c.Repository, c.Release, c.Revision, c.EnabledByDefault})
	}
	add := func(path string, before change.Image, after []byte, diff string) {
		if before.Kind == "file" && bytes.Equal(after, before.Data) {
			return
		}
		mode := fs.FileMode(0644)
		action := "create"
		if before.Kind == "file" {
			mode = before.Mode
			action = "update"
		}
		c := change.New(path, action, p.Operation+" project adoption", before, change.File(after, mode))
		c.Diff = diff
		p.Changes = append(p.Changes, c)
	}
	readme, err := fs.ReadFile(payload.Files, "managed/README.md")
	if err != nil {
		return p, err
	}
	ri, err := read(ReadmePath)
	if err != nil {
		return p, err
	}
	if ri.Kind != "file" && ri.Kind != "absent" {
		return block("unsafe managed README")
	}
	if operation != "freshen" && ri.Kind != "absent" && (old.Kind == "absent" || !bytes.Equal(ri.Data, readme)) {
		return block("existing managed README requires review")
	}
	reviewReadme := string(readme)
	if operation == "freshen" && ri.Kind == "file" && ri.Identity().SHA256 != base[ReadmePath].SHA256 && !bytes.Equal(ri.Data, readme) {
		reviewReadme = fmt.Sprintf("Save reviewed original %q in private journal and replace with %q", ri.Data, readme)
	}
	add(ReadmePath, ri, readme, reviewReadme)
	l.Managed = append(l.Managed, Managed{Path: ReadmePath, SHA256: change.File(readme, 0644).Identity().SHA256})
	instructions, err := fs.ReadFile(payload.Files, "managed/"+InstructionsPath)
	if err == nil {
		managed, err := planInstructions(tree, &p, instructions, base[InstructionsPath])
		if err != nil {
			return block(err.Error())
		}
		l.Managed = append(l.Managed, managed)
	} else if !errors.Is(err, fs.ErrNotExist) || requiresInstructions(target.Version) {
		return p, err
	}
	for _, h := range hosts {
		path := hostPaths[h]
		if path == "" {
			return p, fmt.Errorf("unsupported host %q", h)
		}
		i, err := read(path)
		if err != nil {
			return p, err
		}
		if i.Kind != "absent" && i.Kind != "file" {
			return block("unsafe native path " + path)
		}
		keys := nativeKeys(h, target, payload)
		input := i.Data
		var repair string
		if operation == "configure" && h == "claude" {
			if e := checkFreshenOverlay(read, "", keys); e != nil {
				return block(e.Error())
			}
		}
		if operation == "freshen" {
			if h == "claude" {
				// DecodeLock validates one catalog per recorded host. A newly
				// selected Claude host has no recorded registrations to retire.
				retired := ""
				for catalog := range base[path].Keys["extraKnownMarketplaces"] {
					if _, present := keys["extraKnownMarketplaces"][catalog]; !present {
						retired = catalog
					}
				}
				if e := checkFreshenOverlay(read, retired, keys); e != nil {
					return block(e.Error())
				}
			}
			input, repair, err = reconcileNative(h, i, base[path].Keys, keys)
			if err != nil {
				return block(path + ": " + err.Error())
			}
		}
		if legacy != nil && i.Kind == "file" {
			input, err = legacy.stripNative(h, input)
			if err != nil {
				return block(path + ": " + err.Error())
			}
		}
		after, err := patchNative(h, input, i.Kind == "absent", keys)
		if err != nil {
			return block(path + ": " + err.Error())
		}
		diff, _ := json.MarshalIndent(keys, "", "  ")
		review := string(diff)
		if legacy != nil && !bytes.Equal(input, i.Data) {
			review = "Retire recorded entries from " + legacy.market + "\n" + review
		}
		if repair != "" && reflect.DeepEqual(base[path].Keys, keys) {
			review = repair
		} else if operation == "freshen" && !bytes.Equal(input, i.Data) {
			oldKeys, _ := json.Marshal(base[path].Keys)
			review = "Reconcile recorded entries " + string(oldKeys) + " to " + review
			if repair != "" {
				review = repair + "\n" + review
			}
		}
		projected[h] = change.File(after, 0644)
		add(path, i, after, review)
		l.Managed = append(l.Managed, Managed{Path: path, Keys: keys})
	}
	skills, err := PlanSkillSource(tree, payload, prior, s, projected)
	if err != nil {
		return block(err.Error())
	}
	maps.Copy(p.Options, skills.Options)
	maps.Copy(p.Inputs, skills.Inputs)
	p.Changes = append(p.Changes, skills.Changes...)
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return p, err
	}
	data = append(data, '\n')
	if operation == "freshen" && reflect.DeepEqual(prior, l) {
		return p, nil
	}
	if operation != "freshen" && old.Kind != "absent" {
		previous, err := DecodeLock(old.Data)
		if err != nil {
			return p, err
		}
		p.From = previous.Release.Version
		if !reflect.DeepEqual(previous, l) || len(p.Changes) > 0 {
			return block("existing adoption requires freshen")
		}
		return p, nil
	}
	if _, err := DecodeLock(data); err != nil {
		return p, err
	}
	lockReview := string(data)
	if len(l.LegacyExtra) > 0 || len(l.MigratedFrom) > 0 {
		// Historical fields can include private adopter values. Only redact the public diff.
		review := l
		review.LegacyExtra, review.MigratedFrom = nil, nil
		scoped, err := json.MarshalIndent(review, "", "  ")
		if err != nil {
			return p, err
		}
		lockReview = string(scoped)
	}
	add(LockPath, old, data, lockReview)
	return p, nil
}
