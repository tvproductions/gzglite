package adoption

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/testfixture"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const oldPlugin = "gzglite@gzglite-0-2-0"
const lockedPlugin = "gzglite@gzglite-0-2-1"

type repairFixture struct {
	tree     worktree.Tree
	releases map[string]bundle.Release
	payloads map[string]bundle.Payload
}

func repairHistory(t *testing.T) repairFixture {
	t.Helper()
	h := testfixture.Catalog(t)
	f := repairFixture{releases: map[string]bundle.Release{}, payloads: map[string]bundle.Payload{}}
	for version, sha := range h.Commits {
		var def struct{ Components []bundle.Component }
		var m struct {
			Digest string `json:"payload_sha256"`
		}
		for path, dest := range map[string]any{"internal/bundle/payload/bundle.json": &def, bundle.ManifestPath: &m} {
			data := h.Git(t, "show", sha+":"+path)
			if err := json.Unmarshal([]byte(data), dest); err != nil {
				t.Fatal(err)
			}
		}
		f.releases[version] = bundle.Release{Version: version, Repository: testfixture.Publisher, Commit: sha, PayloadSHA256: m.Digest}
		f.payloads[version] = bundle.Payload{Components: def.Components, Marketplace: "gzglite-" + strings.ReplaceAll(version, ".", "-"), Digest: m.Digest, Files: fstest.MapFS{"managed/README.md": {Data: []byte(version + "\n")}, "managed/" + InstructionsPath: {Data: []byte("Guidance " + version + "\n")}}}
	}
	return f
}

func (f repairFixture) adopt(t *testing.T, host string) repairFixture {
	t.Helper()
	f.tree, _, _ = fixture(t)
	build := func() (change.Plan, error) {
		return Configure(f.tree, f.releases["0.2.1"], f.payloads["0.2.1"], Selection{Hosts: []string{host}})
	}
	applyRepair(t, f.tree, build)
	return f
}

func applyRepair(t *testing.T, tree worktree.Tree, build func() (change.Plan, error)) {
	t.Helper()
	plan, err := build()
	if err != nil || len(plan.Findings) > 0 {
		t.Fatalf("preview: %v %v", err, plan.Findings)
	}
	token, err := plan.Fingerprint(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
		t.Fatal(err)
	}
}

func (f repairFixture) plan(t *testing.T, host string) (change.Plan, error) {
	t.Helper()
	return Localize(t.Context(), f.tree, host, f.releases["0.3.0"], func(_ context.Context, h, v string) (bundle.Release, bundle.Payload, error) {
		if h != host || f.releases[v].Commit == "" {
			return bundle.Release{}, bundle.Payload{}, fmt.Errorf("unexpected lookup")
		}
		return f.releases[v], f.payloads[v], nil
	})
}

func (f repairFixture) profile(t *testing.T, host string) {
	t.Helper()
	r := f.releases["0.2.0"]
	if host == "codex" {
		put(t, filepath.Join(os.Getenv("CODEX_HOME"), "config.toml"), fmt.Sprintf("[plugins.'%s']\nenabled=true\n[marketplaces.gzglite-0-2-0]\nsource_type='git'\nsource='%s.git'\nref='%s'\n", oldPlugin, r.Repository, r.Commit))
	} else {
		keys := nativeKeys(host, r, f.payloads[r.Version])
		keys["enabledPlugins"] = map[string]any{oldPlugin: true}
		data, err := json.Marshal(keys)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"), string(data))
	}
}

func requireRepair(t *testing.T, f repairFixture, host string, paths ...string) change.Result {
	t.Helper()
	p, err := f.plan(t, host)
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.Preview(f.tree)
	if err != nil || r.Fingerprint == "" || len(r.Changes) != len(paths) {
		t.Fatalf("preview %+v: %v", r, err)
	}
	for _, path := range paths {
		if !slices.ContainsFunc(r.Changes, func(c change.Change) bool { return c.Path == path }) {
			t.Fatal(r.Changes)
		}
	}
	return r
}

func refuseRepair(t *testing.T, f repairFixture, host string) {
	t.Helper()
	p, err := f.plan(t, host)
	if err != nil {
		return
	}
	r, err := p.Preview(f.tree)
	if err == nil && (r.Status != "blocked" || len(r.Changes) > 0 || r.Fingerprint != "") {
		t.Fatalf("unsafe preview %s: %d writes", r.Status, len(r.Changes))
	}
}

func TestLocalizeReview(t *testing.T) {
	history := repairHistory(t)
	for _, host := range []string{"codex", "claude"} {
		f := history.adopt(t, host)
		requireRepair(t, f, host)
		f.profile(t, host)
		preview := requireRepair(t, f, host, hostPaths[host])
		for _, want := range []string{host, "user", oldPlugin, "absent", "false", "shared", f.releases["0.2.1"].Commit} {
			if !strings.Contains(preview.Changes[0].Diff, want) {
				t.Error("missing", want)
			}
		}
		if host == "claude" {
			path := filepath.Join(f.tree.Root, localSettings)
			put(t, path, `{"enabledPlugins":{"gzglite@gzglite-0-2-0":false}}`)
			requireRepair(t, f, host)
			put(t, path, `{"enabledPlugins":{"gzglite@gzglite-0-2-0":true}}`)
			put(t, filepath.Join(f.tree.Root, ".gitignore"), "!"+localSettings+"\n")
			refuseRepair(t, f, host)
			put(t, filepath.Join(f.tree.Root, ".gitignore"), localSettings+"\n")
			requireRepair(t, f, host, localSettings, hostPaths[host])
			put(t, path, `{"enabledPlugins":{"gzglite@gzglite-0-2-1":false}}`)
			requireRepair(t, f, host, localSettings, hostPaths[host])
		}
	}
}

func TestLocalizeSources(t *testing.T) {
	history := repairHistory(t)
	for _, host := range []string{"claude", "codex"} {
		f := history.adopt(t, host)
		f.profile(t, host)
		requireRepair(t, f, host, hostPaths[host])
		root, path := os.Getenv("CODEX_HOME"), "config.toml"
		if host == "claude" {
			root, path = os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"
		}
		file := filepath.Join(root, path)
		original, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]string{{testfixture.Publisher, testfixture.Publisher + ".invalid"}, {history.releases["0.2.0"].Commit, strings.Repeat("c", 40)}, {"gzglite-0-2-0", "gzglite-0-3-0"}, {"gzglite-0-2-0", "other"}} {
			put(t, file, strings.ReplaceAll(string(original), pair[0], pair[1]))
			refuseRepair(t, f, host)
		}
		if host != "claude" {
			continue
		}
		put(t, file, `{"enabledPlugins":{"gzglite@gzglite-0-2-0":true}}`)
		refuseRepair(t, f, host)
		known := filepath.Join(root, "plugins", "known_marketplaces.json")
		installs := filepath.Join(root, "plugins", "installed_plugins.json")
		put(t, known, fmt.Sprintf(`{"gzglite-0-2-0":{"source":{"source":"git","url":"%s.git"}}}`, testfixture.Publisher))
		refuseRepair(t, f, host)
		put(t, installs, fmt.Sprintf(`{"version":2,"plugins":{"%s":[{"scope":"user","gitCommitSha":"%s"}]}}`, oldPlugin, history.releases["0.2.0"].Commit))
		requireRepair(t, f, host, hostPaths[host])
		put(t, known, "{}")
		refuseRepair(t, f, host)
		put(t, file, string(original))
		refuseRepair(t, f, host)
	}
}

func TestLocalizeInputs(t *testing.T) {
	history := repairHistory(t)
	f := history.adopt(t, "codex")
	refuseRepair(t, f, "claude")
	put(t, filepath.Join(f.tree.Root, ".agents/skills/extra/SKILL.md"), "---\nname: gzgl-update\n---\n")
	refuseRepair(t, f, "codex")
	f = history.adopt(t, "claude")
	put(t, filepath.Join(f.tree.Root, ".claude/skills/gzgl-update/SKILL.md"), "local")
	refuseRepair(t, f, "claude")
	f = history.adopt(t, "claude")
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(f.tree.Root, ".claude"))
	refuseRepair(t, f, "claude")
	f = history.adopt(t, "claude")
	put(t, filepath.Join(f.tree.Root, LockPath), "{}")
	refuseRepair(t, f, "claude")
}

func TestLocalizeEdits(t *testing.T) {
	for _, tc := range []struct {
		host, entry string
		ok          bool
	}{
		{"codex", "[plugins.'" + oldPlugin + "']\r\nenabled = true # keep\r\nmode='test'\r\n", true},
		{"codex", "plugins.'" + oldPlugin + "'.enabled = true\n", false},
		{"codex", "plugins = { '" + oldPlugin + "' = {enabled=true} }\n", false},
		{"claude", `{"enabledPlugins":{"` + oldPlugin + `" : true},"other":1e1}`, true},
		{"claude", `{"enabledPlugins":{"` + oldPlugin + `":true,"` + oldPlugin + `":true}}`, false},
	} {
		got, err := disablePlugin(tc.host, []byte(tc.entry), oldPlugin)
		if tc.ok && (err != nil || string(got) != strings.Replace(tc.entry, "true", "false", 1)) {
			t.Errorf("%q => %s %v", tc.entry, got, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("accepted %s", tc.entry)
		}
	}
	for _, members := range []string{`"old":true`, `"old":true,"x":1`, `"x":1,"old":true,"y":2`, `"x":1,"old":true`} {
		raw := []byte(`{"enabledPlugins":{` + members + `},"z":42}`)
		got, err := dropJSONEntry(raw, "enabledPlugins", "old")
		if err != nil || !json.Valid(got) || strings.Contains(string(got), "old") || !strings.Contains(string(got), `"z":42`) {
			t.Fatalf("%s %v", got, err)
		}
	}
}

func TestLocalizePublisherInputs(t *testing.T) {
	history := repairHistory(t)
	f := history.adopt(t, "claude")
	file := filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json")
	put(t, file, `{"enabledPlugins":{"gz-skills@other":true}}`)
	refuseRepair(t, f, "claude")
	put(t, file, `{}`)
	requireRepair(t, f, "claude")
	r := f.releases["0.2.1"]
	for _, bad := range []bundle.Release{{Version: r.Version, Repository: r.Repository, Commit: strings.Repeat("1", 40), PayloadSHA256: r.PayloadSHA256}, {Version: r.Version, Repository: r.Repository, Commit: r.Commit, PayloadSHA256: strings.Repeat("2", 64)}} {
		f.releases[r.Version] = bad
		refuseRepair(t, f, "claude")
	}
	f.releases[r.Version] = r
	p := f.payloads[r.Version]
	p.Components[0].Revision = strings.Repeat("e", 40)
	refuseRepair(t, f, "claude")
}
