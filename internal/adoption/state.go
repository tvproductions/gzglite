// Package adoption plans and inspects project-scoped Go Lite adoption.
package adoption

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const LockPath = ".gzglite/bundle.lock.json"
const ReadmePath = ".gzglite/README.md"

type Managed struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
	Keys   Groups `json:"keys,omitempty"`
}

type Component struct {
	Name    string `json:"name"`
	Source  string `json:"source"`
	Release string `json:"release"`
	Commit  string `json:"commit"`
	Enabled bool   `json:"enabled"`
}

type Lock struct {
	SchemaVersion int             `json:"schema_version"`
	Tier          string          `json:"tier"`
	Release       bundle.Release  `json:"release"`
	Hosts         []string        `json:"hosts"`
	SkillSource   string          `json:"skill_source"`
	Components    []Component     `json:"components"`
	Managed       []Managed       `json:"managed"`
	MigratedFrom  json.RawMessage `json:"migrated_from,omitempty"`
	LegacyExtra   json.RawMessage `json:"legacy_extra,omitempty"`
}

type Report struct {
	SchemaVersion int             `json:"schema_version"`
	State         string          `json:"state"`
	Target        bundle.Release  `json:"target"`
	Release       *bundle.Release `json:"release,omitempty"`
	Hosts         []string        `json:"hosts"`
	Operation     string          `json:"operation,omitempty"`
	Recovery      []string        `json:"recovery_command,omitempty"`
	Findings      []string        `json:"findings,omitempty"`
}

func digest(s string, n int) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == n && s == strings.ToLower(s)
}

func validRelease(r bundle.Release) bool {
	return r.Version != "" && r.Repository == "https://github.com/tvproductions/gzglite" && digest(r.Commit, 40) && digest(r.PayloadSHA256, 64)
}

func DecodeLock(data []byte) (Lock, error) {
	var l Lock
	if err := validateJSON(data); err != nil {
		return l, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&l); err != nil {
		return l, err
	}
	if l.SchemaVersion != 1 || l.Tier != "gzglite" || !validRelease(l.Release) || l.SkillSource != "native" || len(l.Hosts) == 0 || !slices.IsSorted(l.Hosts) || len(l.Components) == 0 {
		return l, fmt.Errorf("invalid adoption lock")
	}
	p := bundle.Payload{Marketplace: "gzglite-" + strings.ReplaceAll(l.Release.Version, ".", "-")}
	names := map[string]bool{}
	for _, c := range l.Components {
		if c.Name == "" || names[c.Name] || c.Source == "" || c.Release == "" || !digest(c.Commit, 40) {
			return l, fmt.Errorf("invalid component %q", c.Name)
		}
		names[c.Name] = true
		p.Components = append(p.Components, bundle.Component{Name: c.Name, EnabledByDefault: c.Enabled})
	}
	expected := map[string]bool{ReadmePath: true}
	for _, h := range l.Hosts {
		p := hostPaths[h]
		if p == "" || expected[p] {
			return l, fmt.Errorf("invalid recorded host %q", h)
		}
		expected[p] = true
	}
	for _, m := range l.Managed {
		if !expected[m.Path] {
			return l, fmt.Errorf("unexpected managed path %q", m.Path)
		}
		delete(expected, m.Path)
		if m.Path == ReadmePath {
			if !digest(m.SHA256, 64) || len(m.Keys) != 0 {
				return l, fmt.Errorf("invalid README baseline")
			}
		} else if host := hostForPath(m.Path); m.SHA256 != "" || !reflect.DeepEqual(m.Keys, nativeKeys(host, l.Release, p)) {
			return l, fmt.Errorf("invalid native baseline")
		}
	}
	if len(expected) != 0 {
		return l, fmt.Errorf("missing managed paths")
	}
	return l, nil
}

func hostForPath(path string) string {
	if path == hostPaths["claude"] {
		return "claude"
	}
	return "codex"
}

func Status(tree worktree.Tree, target bundle.Release) (Report, error) {
	base := Report{SchemaVersion: 1, State: "unadopted", Target: target, Hosts: []string{}}
	e := change.Engine{Tree: tree}
	var r Report
	active, err := e.Observe(func() error {
		var err error
		r, err = readStatus(e, base)
		return err
	})
	if err != nil {
		return r, err
	}
	if active {
		r = base
		r.State = "in_progress"
		return r, nil
	}
	return r, nil
}

func readStatus(e change.Engine, r Report) (Report, error) {
	tree := e.Tree
	pending, err := e.Pending()
	if err != nil {
		return r, err
	}
	if pending.State == "pending" {
		r.State = "interrupted"
		r.Operation = pending.Operation
		r.Recovery = append([]string{"gzglite"}, strings.Fields(pending.Operation)...)
		r.Recovery = append(r.Recovery, "--project", tree.Root, "--recover")
		if lock := pending.Options["lock"]; lock != "" {
			r.Recovery = append(r.Recovery, "--lock", lock)
		}
		return r, nil
	}
	if err := checkOwner(tree); err != nil {
		return r, err
	}
	img, err := change.Capture(tree, LockPath)
	if err != nil {
		return r, err
	}
	for _, dir := range []string{".gz-starter", ".skills-first"} {
		legacy, err := change.Capture(tree, dir+"/bundle.lock.json")
		if err != nil {
			return r, err
		}
		if legacy.Kind == "absent" {
			continue
		}
		if img.Kind != "absent" || r.State == "legacy" {
			return r, fmt.Errorf("ambiguous adoption state")
		}
		if err := recognizeLegacy(dir, legacy.Data); err != nil {
			return r, err
		}
		r.State = "legacy"
	}
	if img.Kind == "absent" {
		return r, nil
	}
	l, err := DecodeLock(img.Data)
	if err != nil {
		return r, err
	}
	r.State = "adopted"
	r.Release = &l.Release
	r.Hosts = l.Hosts
	for _, m := range l.Managed {
		current, err := change.Capture(tree, m.Path)
		if err != nil {
			return r, err
		}
		matches := current.Kind == "file"
		if matches && m.Path == ReadmePath {
			matches = current.Identity().SHA256 == m.SHA256
		} else if matches {
			host := hostForPath(m.Path)
			after, err := patchNative(host, current.Data, false, m.Keys)
			matches = err == nil && bytes.Equal(after, current.Data)
		}
		if !matches {
			r.State = "drifted"
			r.Findings = append(r.Findings, m.Path)
		}
	}
	slices.Sort(r.Findings)
	return r, nil
}

func recognizeLegacy(dir string, data []byte) error {
	if err := validateJSON(data); err != nil {
		return err
	}
	var record struct {
		SchemaVersion int `json:"schema_version"`
		Starter       struct{ Revision, Repository, Version, Release string }
		Components    []struct{ Name, Repository, Revision string }
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	starter := record.Starter
	if record.SchemaVersion != 1 || record.Components == nil || !digest(starter.Revision, 40) || starter.Version == "" && starter.Release == "" || starter.Version != "" && starter.Release != "" && strings.TrimPrefix(starter.Release, "v") != strings.TrimPrefix(starter.Version, "v") {
		return fmt.Errorf("invalid legacy lock in %s", dir)
	}
	for _, c := range record.Components {
		if c.Name == "" || c.Repository == "" || c.Revision == "" {
			return fmt.Errorf("invalid legacy component")
		}
	}
	p, err := bundle.Embedded()
	if err != nil {
		return err
	}
	var history struct {
		Revisions map[string]struct{ Snapshot string }
		Snapshots map[string]struct {
			Origin    string
			Directory string `json:"state_directory"`
		}
	}
	if err = json.Unmarshal(p.History, &history); err != nil {
		return err
	}
	v := history.Snapshots[history.Revisions[starter.Revision].Snapshot]
	if v.Directory != dir || strings.TrimSuffix(v.Origin, ".git") != strings.TrimSuffix(starter.Repository, ".git") {
		return fmt.Errorf("unrecognized legacy identity in %s", dir)
	}
	return nil
}
