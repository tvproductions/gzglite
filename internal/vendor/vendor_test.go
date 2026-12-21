package vendor

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func gitFixture(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Example", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("%v %s", e, out)
	}
	return strings.TrimSpace(string(out))
}

func writeExample(t *testing.T, dir, name, text string) {
	p := filepath.Join(dir, name)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(text), 0644); e != nil {
		t.Fatal(e)
	}
}

func sourceExample(t *testing.T, dir, version string) Snapshot {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(key, home)
	}
	gitFixture(t, dir, "init", "-q")
	writeExample(t, dir, "skills/example/SKILL.md", "---\nname: example\nmetadata:\n  govzero-version: '"+version+"'\n---\n")
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "example")
	s, e := Resolve(t.Context(), Source{dir, gitFixture(t, dir, "rev-parse", "HEAD")}, "")
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func installExample(t *testing.T, root string, s Snapshot) worktree.Tree {
	if e := os.MkdirAll(root, 0755); e != nil {
		t.Fatal(e)
	}
	gitFixture(t, root, "init", "-q")
	tree, e := worktree.Open(t.Context(), root)
	if e != nil {
		t.Fatal(e)
	}
	build := func() (change.Plan, error) {
		return PlanInstall(tree, s, []string{"example"}, Discovery{"agents": Clear, "claude": Clear})
	}
	p, e := build()
	if e != nil {
		t.Fatal(e)
	}
	r, e := p.Preview(tree)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = (change.Engine{Tree: tree}).Apply(t.Context(), r.Fingerprint, build); e != nil {
		t.Fatal(e)
	}
	return tree
}

func TestVendorFrozenSchemaAndTreeIdentity(t *testing.T) {
	tree := change.Directory(0755, map[string]change.Image{"SKILL.md": change.File([]byte("hello"), 0644), "a-z": change.File([]byte("z"), 0644), "a": change.Directory(0755, map[string]change.Image{"x": change.File([]byte("x"), 0644)}), ".ruff_cache": change.File([]byte("ignored"), 0644)})
	if digestTree(tree) != "07df0f09c7c150cd1a3861131239dc1db679ea5c5ab3dcaa79c06e91dd809c7b" {
		t.Fatal(digestTree(tree))
	}
	dir := t.TempDir()
	s := sourceExample(t, dir, "1.0.0")
	w := installExample(t, t.TempDir(), s)
	b, e := os.ReadFile(filepath.Join(w.Root, Lock))
	if e != nil {
		t.Fatal(e)
	}
	checkFrozen(t, b)
	var l document
	if e = json.Unmarshal(b, &l); e != nil || len(l.Skills) != 2 || l.Skills[0].InstalledPath != ".agents/skills/example" || l.Skills[0].Source.Revision != s.Revision {
		t.Fatalf("%s %v", b, e)
	}
	if _, e = Resolve(t.Context(), Source{dir, strings.Repeat("a", 40)}, ""); e == nil {
		t.Fatal("revision mismatch")
	}
	writeExample(t, dir, "dirty", "untracked")
	if _, e = Resolve(t.Context(), Source{Directory: dir}, ""); e == nil {
		t.Fatal("dirty")
	}
	writeExample(t, w.Root, ".codex/config.toml", "[plugins.'gz-skills@other']\nenabled=true\n")
	if _, e = PlanUpdate(w, Lock, s); e == nil {
		t.Fatal("overlap")
	}
	writeExample(t, w.Root, ".codex/config.toml", "")
	writeExample(t, w.Root, ".claude/skills/example/SKILL.md", "edit")
	if _, e = PlanUpdate(w, Lock, s); e == nil {
		t.Fatal("edited")
	}
	if e = os.RemoveAll(filepath.Join(w.Root, ".agents/skills/example")); e != nil {
		t.Fatal(e)
	}
	r, e := Status(w, Lock)
	if e != nil || r.Skills[0].State != "missing" || r.Skills[1].State != "changed" {
		t.Fatal(r, e)
	}
}

func TestPropagateDriftAndMixedResults(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	old := sourceExample(t, dir, "1.0.0")
	a := installExample(t, filepath.Join(root, "a"), old)
	next := sourceExample(t, dir, "1.1.0")
	preview, e := Propagate(t.Context(), root, next, "")
	if e != nil {
		t.Fatal(e)
	}
	b := installExample(t, filepath.Join(root, "b"), old)
	if _, e = Propagate(t.Context(), root, next, preview.Fingerprint); e == nil {
		t.Fatal("stale aggregate")
	}
	batch, e := preflight(t.Context(), root, next)
	if e != nil {
		t.Fatal(e)
	}
	writeExample(t, a.Root, ".claude/skills/example/SKILL.md", "edit")
	result, e := batch.apply(t.Context(), next, batch.Fingerprint)
	if e == nil || result.Results[0].Error == "" || result.Results[1].Plan.Status != "completed" {
		t.Fatal(result, e)
	}
	for w, rev := range map[worktree.Tree]string{a: old.Revision, b: next.Revision} {
		lock, e := os.ReadFile(filepath.Join(w.Root, Lock))
		if e != nil || !strings.Contains(string(lock), rev) {
			t.Fatal(string(lock), e)
		}
	}
}

func TestVendorScopesAndProvenance(t *testing.T) {
	dir := t.TempDir()
	s := sourceExample(t, dir, "1.0.0")
	w := installExample(t, t.TempDir(), s)
	home := os.Getenv("CODEX_HOME")
	user := "[plugins.'gz-skills@private']\nenabled=true\n"
	writeExample(t, home, "config.toml", user)
	if _, e := PlanStandalone(w, s, s.Names(), "agents"); e == nil {
		t.Fatal("ignored inherited source")
	}
	if _, e := PlanStandalone(w, s, s.Names(), "claude"); e != nil {
		t.Fatal(e)
	}
	off := change.File([]byte(strings.Replace(user, "true", "false", 1)), 0644)
	if state, e := Observe(w, "agents", &off); e != nil || state != Clear {
		t.Fatal(state, e)
	}
	writeExample(t, w.Root, ".claude/settings.local.json", `{"enabledPlugins":{"gz-skills@private":true}}`)
	if _, e := PlanStandalone(w, s, s.Names(), "claude"); e == nil {
		t.Fatal("ignored local settings")
	}
	if data, e := os.ReadFile(filepath.Join(home, "config.toml")); e != nil || string(data) != user {
		t.Fatal(e)
	}
	if !strings.HasPrefix(s.Repository, "local-git:tree:") || s.Repository == repository {
		t.Fatalf("unsafe local provenance %v", s.Repository)
	}
	copyDir := t.TempDir()
	gitFixture(t, copyDir, "clone", "--quiet", "--no-local", dir, ".")
	copySnapshot, e := Resolve(t.Context(), Source{copyDir, s.Revision}, "")
	if e != nil || copySnapshot.Repository != s.Repository {
		t.Fatal("relocated source", e)
	}
}

func TestVendorRejectUnsafeLocks(t *testing.T) {
	s := sourceExample(t, t.TempDir(), "1.0.0")
	w := installExample(t, t.TempDir(), s)
	raw, e := os.ReadFile(filepath.Join(w.Root, Lock))
	if e != nil {
		t.Fatal(e)
	}
	for old, bad := range map[string]string{"schema_version": "Schema_version", `"skills":`: `"skills":[], "skills":`, ".agents/skills/example": "../example", "1.0.0": "invalid", "skills/example": "skills/wrong"} {
		writeExample(t, w.Root, Lock, strings.Replace(string(raw), old, bad, 1))
		if _, e := Status(w, Lock); e == nil {
			t.Fatal("accepted", bad)
		}
	}
}

// The frozen schema requires every property and disallows extra keys.
func checkFrozen(t *testing.T, data []byte) {
	t.Helper()
	raw, err := os.ReadFile("../bundle/payload/schemas/skill-lock.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema, doc map[string]any
	if json.Unmarshal(raw, &schema) != nil || json.Unmarshal(data, &doc) != nil {
		t.Fatal("invalid JSON")
	}
	object := func(def, val map[string]any) map[string]any {
		props := def["properties"].(map[string]any)
		if len(props) != len(val) {
			t.Fatalf("wrong fields %v", val)
		}
		for _, k := range def["required"].([]any) {
			if val[k.(string)] == nil {
				t.Fatal("missing", k)
			}
		}
		for k, item := range props {
			field := item.(map[string]any)
			if pattern, ok := field["pattern"].(string); ok && !regexp.MustCompile(pattern).MatchString(val[k].(string)) {
				t.Fatal(k, val[k])
			}
			if c, ok := field["const"]; ok && c != val[k] {
				t.Fatal(k, val[k])
			}
		}
		return props
	}
	object(schema, doc)
	skill := schema["$defs"].(map[string]any)["skill"].(map[string]any)
	for _, item := range doc["skills"].([]any) {
		entry := item.(map[string]any)
		props := object(skill, entry)
		object(props["source"].(map[string]any), entry["source"].(map[string]any))
	}
}
