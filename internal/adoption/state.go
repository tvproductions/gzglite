// Package adoption plans and inspects project-scoped Go Lite adoption.
package adoption

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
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

type Transaction struct {
	Operation   string `json:"operation"`
	State       string `json:"state"`
	Fingerprint string `json:"fingerprint"`
	Location    string `json:"location"`
}

type Report struct {
	LastTransaction *Transaction    `json:"last_transaction,omitempty"`
	SchemaVersion   int             `json:"schema_version"`
	State           string          `json:"state"`
	Target          bundle.Release  `json:"target"`
	Release         *bundle.Release `json:"release,omitempty"`
	Hosts           []string        `json:"hosts"`
	Operation       string          `json:"operation,omitempty"`
	Recovery        []string        `json:"recovery_command,omitempty"`
	Findings        []string        `json:"findings,omitempty"`
}

func digest(s string, n int) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == n && s == strings.ToLower(s)
}

func validRelease(r bundle.Release) bool {
	return r.Version != "" && r.Repository == "https://github.com/tvproductions/gzglite" && digest(r.Commit, 40) && digest(r.PayloadSHA256, 64)
}

// The standard decoder folds field names. Only typed lock objects have
// lowercase ASCII fields. Leave adopter metadata and native maps opaque.
func checkLockFields(data []byte) error {
	type object map[string]json.RawMessage
	var root object
	if err := json.Unmarshal(data, &root); err != nil {
		return err
	}
	objects := []object{root}
	if raw := root["release"]; raw != nil {
		var release object
		if err := json.Unmarshal(raw, &release); err != nil {
			return err
		}
		objects = append(objects, release)
	}
	for _, name := range []string{"components", "managed"} {
		if raw := root[name]; raw != nil {
			var items []object
			if err := json.Unmarshal(raw, &items); err != nil {
				return err
			}
			objects = append(objects, items...)
		}
	}
	for _, obj := range objects {
		for key := range obj {
			if strings.IndexFunc(key, func(r rune) bool { return r > 127 || r >= 'A' && r <= 'Z' }) >= 0 {
				return fmt.Errorf("invalid adoption lock field spelling")
			}
		}
	}
	return nil
}

func requiresInstructions(version string) bool {
	return semver.Compare("v"+version, "v0.2.0") >= 0
}

func DecodeLock(data []byte) (Lock, error) {
	var l Lock
	if err := validateJSON(data); err != nil {
		return l, err
	}
	if err := checkLockFields(data); err != nil {
		return l, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&l); err != nil {
		return l, err
	}
	if l.SchemaVersion != 1 || l.Tier != "gzglite" || !validRelease(l.Release) || (l.SkillSource != "native" && l.SkillSource != "vendor") || len(l.Hosts) == 0 || !slices.IsSorted(l.Hosts) || len(l.Components) == 0 {
		return l, fmt.Errorf("invalid adoption lock")
	}
	p := bundle.Payload{Marketplace: "gzglite-" + strings.ReplaceAll(l.Release.Version, ".", "-")}
	names := map[string]bool{}
	for _, c := range l.Components {
		if c.Name == "" || names[c.Name] || c.Source == "" || c.Release == "" || !digest(c.Commit, 40) {
			return l, fmt.Errorf("invalid component %q", c.Name)
		}
		if c.Name == "gz-skills" && c.Enabled != (l.SkillSource == "native") {
			return l, fmt.Errorf("inconsistent gz-skills activation")
		}
		names[c.Name] = true
		p.Components = append(p.Components, bundle.Component{Name: c.Name, EnabledByDefault: c.Enabled})
	}
	if !names["gz-skills"] {
		return l, fmt.Errorf("missing gz-skills component")
	}
	embedded, err := bundle.Embedded()
	if err != nil {
		return l, err
	}
	if l.Release.PayloadSHA256 == embedded.Digest {
		want := activation(embedded, l.SkillSource)
		if len(l.Components) != len(want.Components) || p.Marketplace != want.Marketplace {
			return l, fmt.Errorf("inconsistent embedded payload")
		}
		for _, c := range want.Components {
			if !slices.Contains(l.Components, Component{c.Name, c.Repository, c.Release, c.Revision, c.EnabledByDefault}) {
				return l, fmt.Errorf("inconsistent embedded component %q", c.Name)
			}
		}
	}
	expected := map[string]bool{ReadmePath: true, InstructionsPath: true}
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
		if m.Path == ReadmePath || m.Path == InstructionsPath {
			if !digest(m.SHA256, 64) || len(m.Keys) != 0 {
				return l, fmt.Errorf("invalid managed file baseline for %s", m.Path)
			}
		} else if host := hostForPath(m.Path); m.SHA256 != "" || !reflect.DeepEqual(m.Keys, nativeKeys(host, l.Release, p)) {
			return l, fmt.Errorf("invalid native baseline")
		}
	}
	if !requiresInstructions(l.Release.Version) {
		delete(expected, InstructionsPath)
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
	return status(tree, target, 0)
}

// BoundedStatus limits each journal, lock and managed artifact read for assessment.
func BoundedStatus(tree worktree.Tree, target bundle.Release, limit int64) (Report, error) {
	if limit <= 0 {
		return Report{}, fmt.Errorf("positive size limit required")
	}
	return status(tree, target, limit)
}
func status(tree worktree.Tree, target bundle.Release, limit int64) (Report, error) {
	base := Report{SchemaVersion: 1, State: "unadopted", Target: target, Hosts: []string{}}
	e := change.Engine{Tree: tree}
	var r Report
	active, err := e.Observe(func() error {
		var err error
		r, err = readStatus(e, base, limit)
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

func readStatus(e change.Engine, r Report, limit int64) (Report, error) {
	tree := e.Tree
	capture := change.Capture
	if limit > 0 {
		capture = func(t worktree.Tree, p string) (change.Image, error) { return change.CaptureFile(t, p, limit) }
	}
	pending, err := e.PendingLimited(limit)
	if err != nil {
		return r, err
	}
	if pending.State == "pending" {
		r.State = "interrupted"
		r.Operation = pending.Operation
		r.Recovery = append([]string{"gzglite"}, strings.Fields(pending.Operation)...)
		if pending.Operation == "vendor update" {
			r.Recovery = append(r.Recovery, "--lock", filepath.Join(tree.Root, vendor.Lock))
		} else {
			r.Recovery = append(r.Recovery, "--project", tree.Root)
		}
		r.Recovery = append(r.Recovery, "--recover")
		return r, nil
	}
	if pending.State != "" {
		r.LastTransaction = &Transaction{pending.Operation, pending.State, pending.Fingerprint, pending.Location}
	}
	if err := worktree.CheckOwnership(tree); err != nil {
		return r, err
	}
	img, err := capture(tree, LockPath)
	if err != nil {
		return r, err
	}
	for _, dir := range []string{".gz-starter", ".skills-first"} {
		legacy, err := capture(tree, dir+"/bundle.lock.json")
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
		if m.Path == hostPaths["claude"] {
			read := func(path string) (change.Image, error) { return capture(tree, path) }
			if err := checkFreshenOverlay(read, "", m.Keys); err != nil {
				r.Findings = append(r.Findings, ".claude/settings.local.json")
			}
		}
		current, err := capture(tree, m.Path)
		if err != nil {
			return r, err
		}
		matches := current.Kind == "file"
		if matches && (m.Path == ReadmePath || m.Path == InstructionsPath) {
			matches = current.Identity().SHA256 == m.SHA256
		} else if matches {
			host := hostForPath(m.Path)
			after, err := patchNative(host, current.Data, false, m.Keys)
			matches = err == nil && bytes.Equal(after, current.Data)
		}
		if m.Path == InstructionsPath {
			agents, err := capture(tree, agentsPath)
			if err != nil {
				return r, err
			}
			linked, _ := instructionsLinkState(agents.Data)
			if agents.Kind != "file" || !linked {
				r.Findings = append(r.Findings, agentsPath)
			}
		}
		if !matches {
			r.Findings = append(r.Findings, m.Path)
		}
	}
	if l.SkillSource == "vendor" {
		report, err := vendor.InspectAdoption(tree, limit)
		if err != nil {
			return r, err
		}
		for _, host := range l.Hosts {
			prefix := "." + surface(host) + "/skills/"
			covered := false
			for _, item := range report.Skills {
				if strings.HasPrefix(item.InstalledPath, prefix) {
					covered = true
					if item.State != "current" {
						r.Findings = append(r.Findings, item.InstalledPath)
					}
				}
			}
			if !covered {
				r.Findings = append(r.Findings, vendor.Lock)
			}
		}
	}
	if len(r.Findings) > 0 {
		r.State = "drifted"
		slices.Sort(r.Findings)
		r.Findings = slices.Compact(r.Findings)
	}
	return r, nil
}

func recognizeLegacy(dir string, data []byte) error {
	payload, err := bundle.Embedded()
	if err != nil {
		return err
	}
	_, _, _, err = readMigration(dir, data, payload.History)
	return err
}
