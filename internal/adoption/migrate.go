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
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

var renamedSkillReference = regexp.MustCompile(`(?:^|[^a-zA-Z0-9_-])(gzs-cross-platform-python|gzs-pythonic-pattern-detect|gzs-pythonic-pattern-apply)(?:$|[^a-zA-Z0-9_-])`)

type migration struct {
	dir, version, origin, revision, market string
	provenance, extra                      json.RawMessage
	components                             map[string]bool
	managed                                map[string][]string
}

// encoding/json matches struct keys case-insensitively. Check the original
// member names at each control-bearing object before decoding into structs.
func exactLegacyKeys(obj map[string]json.RawMessage, names ...string) error {
	for _, key := range slices.Sorted(maps.Keys(obj)) {
		for _, name := range names {
			if key != name && strings.EqualFold(key, name) {
				return fmt.Errorf("ambiguous legacy field %q (expected %q)", key, name)
			}
		}
	}
	return nil
}

func validateLegacyKeys(data []byte) (map[string]json.RawMessage, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	if err := exactLegacyKeys(root, "schema_version", "starter", "components", "host", "skill_source", "adr_policy"); err != nil {
		return nil, err
	}
	for _, entry := range []struct {
		key    string
		fields []string
	}{{"starter", []string{"version", "release", "repository", "revision"}}, {"adr_policy", []string{"mode"}}} {
		if raw, ok := root[entry.key]; ok {
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(raw, &obj); err != nil {
				return nil, err
			}
			if err := exactLegacyKeys(obj, entry.fields...); err != nil {
				return nil, err
			}
		}
	}
	var parts []map[string]json.RawMessage
	if err := json.Unmarshal(root["components"], &parts); err != nil {
		return nil, err
	}
	for _, part := range parts {
		if err := exactLegacyKeys(part, "name", "repository", "revision"); err != nil {
			return nil, err
		}
	}
	return root, nil
}

func readMigration(dir string, data, history []byte) (migration, string, string, error) {
	m := migration{dir: dir, components: map[string]bool{}}
	if err := validateJSON(data); err != nil {
		return m, "", "", err
	}
	extra, err := validateLegacyKeys(data)
	if err != nil {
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
	// Keep the original starter and component metadata alongside project extensions.
	for _, k := range []string{"schema_version", "host", "skill_source"} {
		delete(extra, k)
	}
	m.extra, _ = json.Marshal(extra)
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
	if err := worktree.CheckOwnership(tree); err != nil {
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
	if s.SkillSource != "" || s.All || len(s.Skills) != 0 || s.Snapshot != nil {
		return block("migration infers the existing skill source")
	}
	lock, err := read(vendor.Lock)
	if err != nil {
		return block(err.Error())
	}
	var inferred []string
	if host != "" {
		inferred = append(inferred, host)
	}
	if source == "vendor" || lock.Kind != "absent" {
		if source == "native" {
			return block("ambiguous native and vendor sources")
		}
		report, e := vendor.Status(tree, vendor.Lock)
		if e != nil {
			return block(e.Error())
		}
		if len(report.Skills) == 0 {
			return block("missing vendor skill records")
		}
		for _, entry := range report.Skills {
			for _, paths := range m.managed {
				for _, path := range paths {
					if strings.HasPrefix(path, entry.InstalledPath+"/") {
						return block("legacy management overlaps " + entry.InstalledPath)
					}
				}
			}
			if _, err := read(entry.InstalledPath); err != nil {
				return block(err.Error())
			}
			if entry.State != "current" {
				return block("reconcile " + entry.InstalledPath)
			}
			if strings.HasPrefix(entry.InstalledPath, ".claude/") {
				inferred = append(inferred, "claude")
			} else {
				inferred = append(inferred, "codex")
			}
		}
		s.SkillSource = "vendor"
	} else if host == "" {
		inferred = append(inferred, "codex")
	}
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
	const localClaudePath = ".claude/settings.local.json"
	var overlay claudeOverlay
	if len(s.Hosts) == 0 || slices.Contains(s.Hosts, "claude") {
		img, e := read(localClaudePath)
		if e != nil {
			return block(e.Error())
		}
		switch img.Kind {
		case "file":
			overlay, e = parseClaudeOverlay(img.Data)
			if e != nil {
				return block(localClaudePath + ": " + e.Error())
			}
			configured, e := overlay.legacyEvidence(m)
			if e != nil {
				return block(localClaudePath + ": " + e.Error())
			}
			if configured {
				inferred = append(inferred, "claude")
			}
		case "absent":
		default:
			return block("unsafe Claude local settings")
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
	if slices.Contains(s.Hosts, "claude") {
		if e := overlay.check(m.market, nativeKeys("claude", target, activation(payload, s.SkillSource))); e != nil {
			return block(localClaudePath + ": " + e.Error())
		}
	}
	if s.SkillSource == "vendor" {
		for _, h := range s.Hosts {
			state, e := vendor.Observe(tree, surface(h), nil)
			if e != nil {
				return block(e.Error())
			}
			if state != vendor.Clear {
				return block("ambiguous legacy discovery: " + string(state))
			}
		}
	}
	plan, err := installNative(tree, target, payload, s, "migrate", &m)
	if err != nil || len(plan.Findings) > 0 {
		return plan, err
	}
	maps.Copy(plan.Inputs, p.Inputs)
	// Retire snapshot-owned files outside state only after the installed lock.
	retired := map[string]bool{}
	for _, h := range s.Hosts {
		for _, path := range m.managed[h] {
			if strings.Contains(path, ":") || strings.HasPrefix(path, dir+"/") || retired[path] || strings.EqualFold(path, agentsPath) || strings.EqualFold(path, InstructionsPath) {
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
	err = observeMarkdown(tree, &plan, dir, retired, func(data []byte) string {
		if renamedSkillReference.Match(data) {
			return "review renamed skill reference"
		}
		for _, v := range []string{".skills-first", ".gz-starter", "skills-first-starter", "AGENTS.skills-first", "update-gz-template"} {
			if bytes.Contains(data, []byte(v)) {
				return "review legacy reference"
			}
		}
		return ""
	})
	if err != nil {
		return block(err.Error())
	}
	slices.Sort(plan.Observations)
	plan.Changes = append(plan.Changes, change.New(dir, "retire", "save original legacy state in private journal", legacy, change.Absent()))
	return plan, nil
}

func observeMarkdown(tree worktree.Tree, plan *change.Plan, dir string, retired map[string]bool, finding func([]byte) string) error {
	// WalkDir does not follow symlinks. Capture checks the path again before reading.
	return filepath.WalkDir(tree.Root, func(path string, d fs.DirEntry, e error) error {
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
		if msg := finding(i.Data); msg != "" {
			plan.Inputs[rel] = i.Identity()
			plan.Observations = append(plan.Observations, msg+" in "+rel)
		}
		return nil
	})
}

// Read only the front matter so a reference in the body of an unrelated
// project skill does not make it a duplicate gz-skills installation.
func skillHeaderName(data []byte) string {
	text := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	front, ok := bytes.CutPrefix(text, []byte("---\n"))
	if !ok {
		return ""
	}
	header, _, ok := bytes.Cut(front, []byte("\n---"))
	if !ok {
		return ""
	}
	for line := range strings.SplitSeq(string(header), "\n") {
		if name, ok := strings.CutPrefix(line, "name:"); ok {
			return strings.Trim(strings.TrimSpace(name), "'\"")
		}
	}
	return ""
}
