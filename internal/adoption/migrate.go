package adoption

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

var renamedSkillReference = regexp.MustCompile(`(?:^|[^a-zA-Z0-9_-])(gzs-cross-platform-python|gzs-pythonic-pattern-detect|gzs-pythonic-pattern-apply)(?:$|[^a-zA-Z0-9_-])`)

type migration struct {
	dir, version, origin, revision, market string
	provenance, extra                      json.RawMessage
	components                             map[string]bool
	managed                                map[string][]string
}

func readMigration(dir string, data, history []byte) (migration, string, string, error) {
	m := migration{dir: dir, components: map[string]bool{}}
	if err := validateJSON(data); err != nil {
		return m, "", "", err
	}
	var lock struct {
		SchemaVersion int `json:"schema_version"`
		Starter       struct{ Version, Release, Repository, Revision string }
		Components    []struct{ Name, Repository, Revision string }
		Host          string
		Source        string                 `json:"skill_source"`
		Policy        *struct{ Mode string } `json:"adr_policy"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return m, "", "", err
	}
	if lock.Policy != nil && lock.Policy.Mode != "link" && lock.Policy.Mode != "local" {
		return m, "", "", fmt.Errorf("unknown legacy adr_policy.mode")
	}
	var h struct {
		Revisions map[string]struct{ Snapshot string }
		Snapshots map[string]struct {
			Version, Marketplace, Origin string
			Directory                    string              `json:"state_directory"`
			Managed                      map[string][]string `json:"managed_paths"`
		}
	}
	if err := json.Unmarshal(history, &h); err != nil {
		return m, "", "", err
	}
	m.origin = lock.Starter.Repository
	m.revision = strings.ToLower(lock.Starter.Revision)
	snapshot := h.Revisions[m.revision].Snapshot
	s := h.Snapshots[snapshot]
	if lock.SchemaVersion != 1 || lock.Components == nil || snapshot == "" || s.Directory != dir || strings.TrimSuffix(s.Origin, ".git") != strings.TrimSuffix(m.origin, ".git") {
		return m, "", "", fmt.Errorf("unrecognized legacy identity in %s", dir)
	}
	m.version = s.Version
	m.market = s.Marketplace
	m.managed = s.Managed
	version := lock.Starter.Version
	if version == "" {
		version = lock.Starter.Release
	}
	if strings.TrimPrefix(version, "v") != s.Version || lock.Starter.Release != "" && strings.TrimPrefix(lock.Starter.Release, "v") != s.Version {
		return m, "", "", fmt.Errorf("legacy version disagrees with snapshot")
	}
	for _, c := range lock.Components {
		if c.Name == "" || c.Repository == "" || c.Revision == "" {
			return m, "", "", fmt.Errorf("invalid legacy component")
		}
		m.components[c.Name] = true
	}
	m.provenance, _ = json.Marshal(map[string]string{"repository": m.origin, "revision": m.revision, "snapshot": snapshot, "version": s.Version})
	var extra map[string]json.RawMessage
	if err := json.Unmarshal(data, &extra); err != nil {
		return m, "", "", err
	}
	// Keep the original starter and component metadata alongside project extensions.
	for _, k := range []string{"schema_version", "host", "skill_source"} {
		delete(extra, k)
	}
	m.extra, _ = json.Marshal(extra)
	if lock.Host == "" {
		lock.Host = "codex"
	}
	return m, lock.Host, lock.Source, nil
}

func Migrate(tree worktree.Tree, target bundle.Release, payload bundle.Payload, s Selection) (change.Plan, error) {
	p := change.Plan{Operation: "migrate", To: target.Version, Inputs: map[string]change.Identity{}}
	block := func(msg string) (change.Plan, error) { p.Findings = []string{msg}; return p, nil }
	read := func(path string) (change.Image, error) {
		i, e := change.Capture(tree, path)
		if e == nil {
			p.Inputs[path] = i.Identity()
		}
		return i, e
	}
	if err := checkOwner(tree); err != nil {
		return block(err.Error())
	}
	var dir string
	var legacy change.Image
	for _, path := range []string{".gz-starter", ".skills-first"} {
		i, err := read(path)
		if err != nil {
			return block(err.Error())
		}
		if i.Kind == "absent" {
			continue
		}
		if dir != "" {
			return block("multiple legacy state directories")
		}
		dir, legacy = path, i
	}
	record := legacy.Children["bundle.lock.json"]
	if record.Kind != "file" {
		return block("one recognized legacy lock is required")
	}
	m, host, source, err := readMigration(dir, record.Data, payload.History)
	if err != nil {
		return block(err.Error())
	}
	if source != "" && source != "native" && source != "vendor" {
		return block("unknown legacy skill source " + source)
	}
	vendor, err := read("gz-skills.lock.json")
	if err != nil {
		return block(err.Error())
	}
	if source == "vendor" || vendor.Kind != "absent" {
		return block("vendored skill source requires vendor lock verification")
	}
	inferred := []string{host}
	for _, path := range []string{"opencode.json", "opencode.jsonc", hostPaths["codex"], hostPaths["claude"]} {
		i, err := read(path)
		if err != nil {
			return block(err.Error())
		}
		if i.Kind == "absent" {
			continue
		}
		if i.Kind != "file" {
			return block("unsafe host configuration " + path)
		}
		if len(s.Hosts) > 0 {
			continue
		}
		switch path {
		case hostPaths["claude"], hostPaths["codex"]:
			h, group, plugins := "codex", "marketplaces", "plugins"
			if path == hostPaths["claude"] {
				h, group, plugins = "claude", "extraKnownMarketplaces", "enabledPlugins"
			}
			doc, e := parseNative(h, i.Data)
			if e != nil {
				return block(path + ": " + e.Error())
			}
			catalogs, _ := doc[group].(map[string]any)
			entries, _ := doc[plugins].(map[string]any)
			_, configured := catalogs[m.market]
			for key := range entries {
				configured = configured || strings.HasSuffix(key, "@"+m.market)
			}
			if configured {
				inferred = append(inferred, h)
			}
		default:
			// JSONC and unknown plugin forms require an explicit decision.
			var config struct{ Plugins []string }
			configured := json.Unmarshal(i.Data, &config) != nil
			for _, plugin := range config.Plugins {
				for name := range m.components {
					if plugin == "-"+name || strings.Contains(plugin, "/"+name+".git") {
						configured = true
					}
				}
			}
			if configured {
				inferred = append(inferred, "opencode")
			}
		}
	}
	if len(s.Hosts) == 0 {
		s.Hosts = inferred
	}
	s.Hosts = slices.Clone(s.Hosts)
	slices.Sort(s.Hosts)
	s.Hosts = slices.Compact(s.Hosts)
	for _, h := range s.Hosts {
		if hostPaths[h] == "" {
			return block("unsupported legacy host " + h + " requires explicit supported target")
		}
	}
	// Observe discovery scopes before enabling a native gz-skills source.
	for _, h := range s.Hosts {
		scope := ".agents/skills"
		if h == "claude" {
			scope = ".claude/skills"
		}
		entries, e := read(scope)
		if e != nil {
			return block(e.Error())
		}
		if entries.Kind != "absent" && entries.Kind != "directory" {
			return block("invalid skill discovery directory " + scope)
		}
		for _, name := range slices.Sorted(maps.Keys(entries.Children)) {
			if strings.HasPrefix(name, "gzs-") {
				return block("ambiguous local gz-skills source in " + scope)
			}
		}
	}
	plan, err := installNative(tree, target, payload, s, &m)
	if err != nil || len(plan.Findings) > 0 {
		return plan, err
	}
	maps.Copy(plan.Inputs, p.Inputs)
	// Retire snapshot-owned files outside state only after the installed lock.
	retired := map[string]bool{}
	for _, h := range s.Hosts {
		for _, path := range m.managed[h] {
			if strings.Contains(path, ":") || strings.HasPrefix(path, dir+"/") || retired[path] {
				continue
			}
			retired[path] = true
			i, e := read(path)
			if e != nil {
				return block(e.Error())
			}
			plan.Inputs[path] = i.Identity()
			if i.Kind == "absent" {
				continue
			}
			if i.Kind != "file" {
				return block("unsafe managed path " + path)
			}
			plan.Changes = append(plan.Changes, change.New(path, "retire", "save legacy managed file in private journal", i, change.Absent()))
		}
	}
	// WalkDir does not follow symlinks. Capture checks the path again before reading.
	err = filepath.WalkDir(tree.Root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(tree.Root, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == dir || d.Name() == ".git" || rel == ".gzglite" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(rel), ".md") || retired[rel] || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		i, e := change.Capture(tree, rel)
		if e != nil {
			return e
		}
		if renamedSkillReference.Match(i.Data) {
			plan.Inputs[rel] = i.Identity()
			plan.Observations = append(plan.Observations, "review renamed skill reference in "+rel)
			return nil
		}
		for _, v := range []string{".skills-first", ".gz-starter", "skills-first-starter", "AGENTS.skills-first", "update-gz-template"} {
			if bytes.Contains(i.Data, []byte(v)) {
				plan.Inputs[rel] = i.Identity()
				plan.Observations = append(plan.Observations, "review legacy reference in "+rel)
				break
			}
		}
		return nil
	})
	if err != nil {
		return block(err.Error())
	}
	slices.Sort(plan.Observations)
	plan.Changes = append(plan.Changes, change.New(dir, "retire", "save original legacy state in private journal", legacy, change.Absent()))
	return plan, nil
}
