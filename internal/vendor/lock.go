package vendor

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const Lock = "gz-skills.lock.json"

var (
	namePattern = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	version     = regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+(-[0-9A-Za-z.-]+)?([+][0-9A-Za-z.-]+)?$")
	revision    = regexp.MustCompile("^[a-f0-9]{40}$")
	hashPattern = regexp.MustCompile("^[a-f0-9]{64}$")
)

func validName(s string) bool { return len(s) <= 64 && namePattern.MatchString(s) }

type provenance struct {
	Repository string `json:"repository"`
	Revision   string `json:"revision"`
	Path       string `json:"path"`
}

type Entry struct {
	Name          string     `json:"name"`
	Version       string     `json:"version"`
	Source        provenance `json:"source"`
	SHA256        string     `json:"sha256"`
	InstalledPath string     `json:"installed_path"`
}

type document struct {
	SchemaVersion int     `json:"schema_version"`
	Skills        []Entry `json:"skills"`
}

type Observation struct {
	Entry
	State string `json:"state"`
}

type Report struct {
	Skills []Observation `json:"skills"`
}

func transient(s string) bool {
	switch s {
	case ".git", "__pycache__", ".mypy_cache", ".pytest_cache", ".ruff_cache":
		return true
	}
	return false
}

func digestTree(img change.Image) string {
	files := map[string][]byte{}
	var visit func(string, change.Image)
	visit = func(prefix string, img change.Image) {
		for name, c := range img.Children {
			if transient(name) {
				continue
			}
			if c.Kind == "file" {
				files[prefix+name] = c.Data
			} else {
				visit(prefix+name+"/", c)
			}
		}
	}
	visit("", img)
	h := sha256.New()
	for _, p := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s\x00", p)
		h.Write(files[p])
		h.Write([]byte{0})
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Reject duplicate members before encoding/json can merge objects.
func uniqueJSON(d *json.Decoder) error {
	v, e := d.Token()
	if e != nil {
		return e
	}
	if v != json.Delim('{') && v != json.Delim('[') {
		return nil
	}
	seen := map[any]bool{}
	for d.More() {
		if v == json.Delim('{') {
			key, e := d.Token()
			if e != nil || seen[key] {
				return fmt.Errorf("duplicate or invalid JSON key %v", key)
			}
			seen[key] = true
		}
		if e := uniqueJSON(d); e != nil {
			return e
		}
	}
	_, e = d.Token()
	return e
}

func compare(a, b Entry) int {
	if a.Name != b.Name {
		return strings.Compare(a.Name, b.Name)
	}
	return strings.Compare(a.InstalledPath, b.InstalledPath)
}

func readLock(tree worktree.Tree, lock string, allowMissing bool) (document, change.Image, error) {
	return readLockLimited(tree, lock, allowMissing, 16<<20)
}

func readLockLimited(tree worktree.Tree, lock string, allowMissing bool, limit int64) (document, change.Image, error) {
	var doc document
	var img change.Image
	if lock != Lock {
		return doc, img, fmt.Errorf("expected %s at worktree root", Lock)
	}
	img, e := change.CaptureFile(tree, Lock, limit)
	if e != nil {
		return doc, img, e
	}
	if img.Kind == "absent" && allowMissing {
		return document{1, []Entry{}}, img, nil
	}
	d := json.NewDecoder(bytes.NewReader(img.Data))
	d.DisallowUnknownFields()
	if !utf8.Valid(img.Data) || !json.Valid(img.Data) || uniqueJSON(json.NewDecoder(bytes.NewReader(img.Data))) != nil || d.Decode(&doc) != nil || doc.SchemaVersion != 1 || doc.Skills == nil {
		return doc, img, fmt.Errorf("missing or invalid %s", Lock)
	}
	// Exact JSON key spelling, including fields the Go decoder folds.
	var supplied any
	json.Unmarshal(img.Data, &supplied)
	encoded, _ := json.Marshal(doc)
	var canonical any
	json.Unmarshal(encoded, &canonical)
	if !reflect.DeepEqual(supplied, canonical) {
		return doc, img, fmt.Errorf("invalid lock fields")
	}
	seen := map[string]bool{}
	for _, s := range doc.Skills {
		p := s.InstalledPath
		if !validName(s.Name) || !version.MatchString(s.Version) || s.Source.Repository == "" || s.Source.Revision == "" || s.Source.Path != "skills/"+s.Name || !hashPattern.MatchString(s.SHA256) || seen[p] || (p != ".agents/skills/"+s.Name && p != ".claude/skills/"+s.Name) {
			return doc, img, fmt.Errorf("invalid or duplicate lock entry %q", p)
		}
		seen[p] = true
	}
	slices.SortFunc(doc.Skills, compare)
	return doc, img, nil
}

func state(img change.Image, entry Entry) string {
	if img.Kind == "absent" {
		return "missing"
	}
	if img.Kind != "directory" || img.Children["SKILL.md"].Kind != "file" || digestTree(img) != entry.SHA256 {
		return "changed"
	}
	return "current"
}

func Status(tree worktree.Tree, lock string) (Report, error) {
	return inspect(tree, lock, false, 0)
}

// InspectAdoption treats an absent lock as missing host coverage. A positive
// limit bounds both the lock and the combined tree observations.
func InspectAdoption(tree worktree.Tree, limit int64) (Report, error) {
	return inspect(tree, Lock, true, limit)
}

func inspect(tree worktree.Tree, lock string, allowMissing bool, limit int64) (Report, error) {
	lockLimit := int64(16 << 20)
	capture := func(name string) (change.Image, error) { return change.Capture(tree, name) }
	if limit > 0 {
		lockLimit = min(limit, lockLimit)
		capture = change.TreeReader(tree, limit)
	}
	report := Report{[]Observation{}}
	doc, _, e := readLockLimited(tree, lock, allowMissing, lockLimit)
	if e != nil {
		return report, e
	}
	for _, entry := range doc.Skills {
		img, e := capture(entry.InstalledPath)
		if e != nil {
			return report, e
		}
		report.Skills = append(report.Skills, Observation{entry, state(img, entry)})
	}
	return report, nil
}
