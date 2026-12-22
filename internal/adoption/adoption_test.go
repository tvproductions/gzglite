package adoption

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func fixture(t *testing.T) (worktree.Tree, bundle.Release, bundle.Payload) {
	t.Helper()
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	tree, err := worktree.Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	return tree, bundle.Release{Version: version, Repository: "https://github.com/tvproductions/gzglite", Commit: strings.Repeat("a", 40), PayloadSHA256: p.Digest}, p
}

func TestConfigurePreviewAndNoop(t *testing.T) {
	tree, r, p := fixture(t)
	build := func() (change.Plan, error) {
		return Configure(tree, r, p, Selection{Hosts: []string{"claude", "codex"}})
	}
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	preview, err := plan.Preview(tree)
	if err != nil || preview.Fingerprint == "" || len(preview.Changes) != 6 {
		t.Fatalf("%+v %v", preview, err)
	}
	if _, err := os.Stat(filepath.Join(tree.Root, LockPath)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	engine := change.Engine{Tree: tree}
	if _, err := engine.Apply(t.Context(), "invalid", build); err == nil {
		t.Fatal("accepted invalid token")
	}
	if _, err := engine.Apply(t.Context(), preview.Fingerprint, build); err != nil {
		t.Fatal(err)
	}
	plan, err = build()
	if err != nil || len(plan.Changes)+len(plan.Findings) != 0 {
		t.Fatalf("%+v %v", plan, err)
	}
	report, err := Status(tree, r)
	if err != nil || report.State != "adopted" {
		t.Fatalf("%+v %v", report, err)
	}
}

func TestNativeParseFailure(t *testing.T) {
	for _, host := range []string{"claude", "codex"} {
		tree, r, p := fixture(t)
		name := filepath.Join(tree.Root, hostPaths[host])
		put(t, name, "{invalid")
		plan, err := Configure(tree, r, p, Selection{Hosts: []string{host}})
		if err == nil && len(plan.Findings) == 0 {
			t.Fatal(host)
		}
	}
}

type interruptAtJournal struct {
	context.Context
	journal string
}

func (c interruptAtJournal) Err() error {
	if _, err := os.Stat(c.journal); err == nil {
		return context.Canceled
	}
	return c.Context.Err()
}

func TestStatusStates(t *testing.T) {
	tree, r, p := fixture(t)
	check := func(state string) Report {
		t.Helper()
		v, e := Status(tree, r)
		if e != nil || v.State != state {
			t.Fatalf("want %s got %+v %v", state, v, e)
		}
		return v
	}
	check("unadopted")
	if _, err := os.Stat(filepath.Join(tree.GitDir, "gzglite.lock")); !os.IsNotExist(err) {
		t.Fatal("status created lock")
	}
	legacy := filepath.Join(tree.Root, ".skills-first", "bundle.lock.json")
	put(t, legacy, `{"schema_version":1,"starter":{"repository":"https://github.com/tvproductions/skills-first-starter.git","version":"0.3.2","revision":"88928b2c6c663e37f739c80376dae42b5d8e5b4e"},"components":[]}`)
	check("legacy")
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	engine := change.Engine{Tree: tree}
	build := func() (change.Plan, error) {
		return Configure(tree, r, p, Selection{Hosts: []string{"codex", "claude"}})
	}
	codex := "# private comment\n[other]\nname = 'fictional' # keep\n"
	claude := `{ "unrelated" : [ 1.0 , "invented" ], "enabledPlugins" : { "another@local" : true } }`
	put(t, filepath.Join(tree.Root, hostPaths["codex"]), codex)
	put(t, filepath.Join(tree.Root, hostPaths["claude"]), claude)
	put(t, filepath.Join(tree.Root, "AGENTS.md"), "Invented user instructions.\n")
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	preview, err := plan.Preview(tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range preview.Changes {
		if strings.Contains(c.Diff, "fictional") || strings.Contains(c.Diff, "another@local") {
			t.Fatal("unrelated config in diff")
		}
	}
	ctx := interruptAtJournal{t.Context(), filepath.Join(tree.GitDir, "gzglite-journal.json")}
	_, err = engine.Apply(ctx, preview.Fingerprint, func() (change.Plan, error) { check("in_progress"); return build() })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	v := check("interrupted")
	if v.Operation != "configure" || !slices.Contains(v.Recovery, "--recover") {
		t.Fatal(v)
	}
	completion := func(state, want string) {
		b, err := json.Marshal(check(state))
		if err != nil || !strings.Contains(string(b), `"last_transaction":`) || !strings.Contains(string(b), want) || !strings.Contains(string(b), preview.Fingerprint) || !strings.Contains(string(b), "gzglite-journal.json") {
			t.Error("missing transaction", string(b), err)
		}
	}
	recovery, err := engine.Recover(t.Context(), "configure", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Recover(t.Context(), "configure", recovery.Fingerprint); err != nil {
		t.Fatal(err)
	}
	completion("unadopted", "recovered")
	plan, err = build()
	if err != nil {
		t.Fatal(err)
	}
	preview, err = plan.Preview(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Apply(t.Context(), preview.Fingerprint, build); err != nil {
		t.Fatal(err)
	}
	completion("adopted", "completed")
	for path, needle := range map[string]string{"AGENTS.md": "Invented user instructions.\n", hostPaths["codex"]: codex, hostPaths["claude"]: `"unrelated" : [ 1.0 , "invented" ]`} {
		data, err := os.ReadFile(filepath.Join(tree.Root, path))
		if err != nil || !strings.Contains(string(data), needle) {
			t.Fatal(path, err)
		}
	}
	put(t, filepath.Join(tree.Root, ReadmePath), "edited\n")
	check("drifted")
}

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestConflictingPluginSource(t *testing.T) {
	for h, data := range map[string]string{"codex": "[plugins.'superpowers@elsewhere']\nenabled=true\n", "claude": `{"enabledPlugins":{"superpowers@elsewhere":true}}`} {
		tree, r, p := fixture(t)
		put(t, filepath.Join(tree.Root, hostPaths[h]), data)
		plan, err := Configure(tree, r, p, Selection{Hosts: []string{h}})
		if err != nil || len(plan.Findings) == 0 || len(plan.Changes) != 0 {
			t.Fatalf("%s accepted duplicate source", h)
		}
	}
}

func TestNativeSettings(t *testing.T) {
	_, r, p := fixture(t)
	for _, host := range []string{"claude", "codex"} {
		data, err := patchNative(host, nil, true, nativeKeys(host, r, p))
		if err != nil {
			t.Fatal(err)
		}
		var config map[string]any
		var enabled map[string]any
		if host == "claude" {
			if err := json.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			market := config["extraKnownMarketplaces"].(map[string]any)[p.Marketplace].(map[string]any)
			source := market["source"].(map[string]any)
			if source["ref"] != r.Commit || source["url"] != r.Repository+".git" || market["autoUpdate"] != false {
				t.Fatal(source)
			}
			enabled = config["enabledPlugins"].(map[string]any)
		} else {
			if err := toml.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			source := config["marketplaces"].(map[string]any)[p.Marketplace].(map[string]any)
			if source["ref"] != r.Commit || source["source"] != r.Repository+".git" || source["source_type"] != "git" {
				t.Fatal(source)
			}
			enabled = config["plugins"].(map[string]any)
		}
		for name, on := range map[string]bool{"superpowers": true, "superpowers-backplane": false, "gzglite": true, "gz-skills": true} {
			v := enabled[name+"@"+p.Marketplace]
			if host == "codex" {
				v = v.(map[string]any)["enabled"]
			}
			if v != on {
				t.Fatalf("%s %s = %v", host, name, v)
			}
		}
	}
}

func TestRecordedIdentity(t *testing.T) {
	tree, r, p := fixture(t)
	reviewSkills(t, tree, func() (change.Plan, error) { return Configure(tree, r, p, Selection{Hosts: []string{"claude"}}) }, true)
	b, err := os.ReadFile(filepath.Join(tree.Root, LockPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(string(b), "{", `{"TIER":"wrong",`, 1),
		strings.Replace(string(b), `"commit"`, `"COMMIT"`, 1),
		strings.Replace(string(b), p.Components[0].Revision, strings.Repeat("e", 40), 1),
	} {
		if _, err := DecodeLock([]byte(bad)); err == nil {
			t.Error("accepted ambiguous or inconsistent lock")
		}
	}
	if _, err := DecodeLock([]byte(strings.Replace(string(b), "{", `{"legacy_extra":{"tier":"x","TIER":"y"},`, 1))); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(tree.Root, ".claude/settings.local.json"), `{"enabledPlugins":{"superpowers@`+p.Marketplace+`":false}}`)
	checkDrift(t, tree, r, ".claude/settings.local.json")
}

func checkDrift(t *testing.T, tree worktree.Tree, r bundle.Release, path string) {
	t.Helper()
	for _, limit := range []int64{0, 4 << 20} {
		got, err := status(tree, r, limit)
		if err != nil || got.State != "drifted" || !slices.Contains(got.Findings, path) {
			t.Error(path, got, err)
		}
	}
}
