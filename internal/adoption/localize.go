package adoption

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
	"golang.org/x/mod/semver"
)

const localSettings = worktree.ClaudeOverlay

// CatalogLookup provides the independently verified publisher identity for a host and version.
type CatalogLookup func(context.Context, string, string) (bundle.Release, bundle.Payload, error)

// Localize repairs activation for one previously adopted host without changing its pin.
func Localize(ctx context.Context, tree worktree.Tree, host string, build bundle.Release, lookup CatalogLookup) (change.Plan, error) {
	p := change.Plan{Operation: "localize", Options: map[string]string{"host": host}, Inputs: map[string]change.Identity{}}
	err := planLocalize(ctx, tree, host, build, lookup, &p)
	if err != nil {
		p.Changes = nil
		p.Findings = []string{err.Error()}
	}
	return p, nil
}

func planLocalize(ctx context.Context, tree worktree.Tree, host string, build bundle.Release, lookup CatalogLookup, p *change.Plan) error {
	if err := worktree.CheckOwnership(tree); err != nil {
		return err
	}
	read := func(path string) (change.Image, error) {
		img, err := change.CaptureFile(tree, path, 16<<20)
		if err == nil {
			p.Inputs[path] = img.Identity()
		}
		return img, err
	}
	for _, path := range []string{".gz-starter/bundle.lock.json", ".skills-first/bundle.lock.json"} {
		i, err := read(path)
		if err != nil || i.Kind != "absent" {
			return fmt.Errorf("conflicting project ownership at %s", path)
		}
	}
	img, err := read(LockPath)
	if err != nil || img.Kind != "file" {
		return fmt.Errorf("localize requires an adoption lock")
	}
	lock, err := DecodeLock(img.Data)
	if err != nil || hostPaths[host] == "" || !slices.Contains(lock.Hosts, host) {
		return fmt.Errorf("invalid lock or unrecorded host")
	}
	release := lock.Release
	if !validRelease(build) || build.Repository != release.Repository {
		return fmt.Errorf("invalid publisher identity")
	}
	var payload bundle.Payload
	// A pre-release checkout may still carry the previous version label.
	// Use the embedded definition only for the very same publisher commit.
	if release.Commit == build.Commit {
		if release != build {
			return fmt.Errorf("locked release differs from running build")
		}
		payload, err = bundle.Embedded()
	} else {
		var verified bundle.Release
		verified, payload, err = lookup(ctx, host, release.Version)
		if err == nil && verified != release {
			return fmt.Errorf("publisher disagrees with lock %s", release.Version)
		}
	}
	if err != nil || payload.Digest != release.PayloadSHA256 {
		return fmt.Errorf("cannot verify locked release %s", release.Version)
	}
	payload = activation(payload, lock.SkillSource)
	if len(payload.Components) != len(lock.Components) {
		return fmt.Errorf("inconsistent component count")
	}
	for _, c := range payload.Components {
		if !slices.Contains(lock.Components, Component{c.Name, c.Repository, c.Release, c.Revision, c.EnabledByDefault}) {
			return fmt.Errorf("inconsistent publisher component %s", c.Name)
		}
	}
	p.From = release.Version
	p.To = release.Version
	p.Target = release.Repository + "@" + release.Commit + ":" + payload.Digest
	p.Options["skill_source"] = lock.SkillSource
	p.Observations = []string{fmt.Sprintf("%s locked at %s. Verify discovery in a fresh root session.", host, release.Commit)}
	current, err := read(hostPaths[host])
	if err != nil {
		return err
	}
	source, err := PlanSkillSource(tree, payload, lock, Selection{Hosts: []string{host}, SkillSource: lock.SkillSource}, map[string]change.Image{host: current})
	if err != nil || len(source.Changes) != 0 || len(source.Findings) != 0 {
		return fmt.Errorf("reconcile %s companion skills before repair", host)
	}
	maps.Copy(p.Inputs, source.Inputs)
	if err := checkUpdateCopies(tree, p.Inputs, host); err != nil {
		return err
	}
	layers, err := readLayers(tree, host, p, read)
	if err != nil {
		return err
	}
	want := nativeKeys(host, release, payload)
	changes, err := layers.decide(ctx, host, release, payload, lookup, p.Options)
	if err != nil {
		return err
	}
	if len(changes.local) > 0 {
		if err := tree.CheckPrivateOverlay(ctx); err != nil {
			return err
		}
	}
	return layers.edit(tree, host, release, want, changes, p)
}

type repairs struct {
	shared, local map[string]string
}

func (l layers) decide(ctx context.Context, host string, locked bundle.Release, payload bundle.Payload, lookup CatalogLookup, options map[string]string) (repairs, error) {
	edits := repairs{map[string]string{}, map[string]string{}}
	selected := "gzglite@" + payload.Marketplace
	if l.project.plugins[selected] != true {
		return edits, fmt.Errorf("restore the locked project activation with configure or freshen")
	}
	if _, ok := l.local.markets[payload.Marketplace]; ok {
		return edits, fmt.Errorf("remove the selected local marketplace registration before repair")
	}
	if _, ok := l.project.markets[payload.Marketplace]; !ok {
		return edits, fmt.Errorf("missing project marketplace")
	}
	if err := l.verify(host, payload.Marketplace, locked); err != nil {
		return edits, err
	}
	if _, ok := l.local.plugins[selected]; ok {
		edits.local[selected] = "local"
	}
	all := maps.Clone(l.user.plugins)
	for key, enabled := range l.project.plugins {
		if enabled {
			all[key] = true
		}
	}
	for key, enabled := range l.local.plugins {
		if enabled {
			all[key] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(all)) {
		name, market, _ := strings.Cut(id, "@")
		if id == selected || name != "gzglite" {
			continue
		}
		user := l.user.plugins[id]
		project, shared := l.project.plugins[id]
		local, overlay := l.local.plugins[id]
		inherited := user && !shared && (!overlay || local)
		if !project && !local && !inherited {
			continue
		}
		version := strings.ReplaceAll(strings.TrimPrefix(market, "gzglite-"), "-", ".")
		tag := "v" + version
		if !strings.HasPrefix(market, "gzglite-") || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" || semver.Compare(tag, "v"+locked.Version) >= 0 {
			return edits, fmt.Errorf("unverified or non-older update plugin %q", id)
		}
		r, old, err := lookup(ctx, host, version)
		if err != nil || old.Marketplace != market || r.Version != version || !validRelease(r) || r.Repository != locked.Repository || old.Digest != r.PayloadSHA256 {
			return edits, fmt.Errorf("cannot verify published %s catalog %s", host, market)
		}
		if err := l.verify(host, market, r); err != nil {
			return edits, err
		}
		if user && !l.hasUserSource(host, market) {
			return edits, fmt.Errorf("missing inherited publisher evidence for %s", market)
		}
		options[market] = r.Commit + ":" + r.PayloadSHA256
		if local {
			edits.local[id] = "local"
		}
		if project || inherited {
			trigger := "user"
			if project {
				trigger = "project"
			}
			if local {
				trigger += " and local"
			}
			edits.shared[id] = trigger
		}
	}
	return edits, nil
}

func (l layers) hasUserSource(host, market string) bool {
	if _, ok := l.user.markets[market]; ok {
		return true
	}
	return host == "claude" && l.registry.known[market] != nil
}

func (l layers) verify(host, market string, r bundle.Release) error {
	declared := false
	for _, layer := range []settingsLayer{l.user, l.project, l.local} {
		value, exists := layer.markets[market]
		if !exists {
			continue
		}
		if !matchesPin(host, value, r) {
			return fmt.Errorf("%s marketplace %s conflicts with publisher", layer.name, market)
		}
		declared = true
	}
	if host == "claude" {
		return l.registry.verify(market, r, declared, l.root)
	}
	if !declared {
		return fmt.Errorf("missing pinned Codex marketplace %s", market)
	}
	return nil
}

func matchesPin(host string, value any, r bundle.Release) bool {
	source, _ := value.(map[string]any)
	if host == "claude" {
		if policy, ok := source["autoUpdate"]; ok && policy != false {
			return false
		}
		source, _ = source["source"].(map[string]any)
		return source["source"] == "git" && source["url"] == r.Repository+".git" && source["ref"] == r.Commit
	}
	return source["source_type"] == "git" && source["source"] == r.Repository+".git" && source["ref"] == r.Commit
}
