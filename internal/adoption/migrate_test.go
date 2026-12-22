package adoption

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/change"
)

func TestMigrateLegacyShapes(t *testing.T) {
	for _, tc := range []struct{ version, repo, rev string }{
		{`"version":"0.3.2"`, "skills-first-starter", "88928b2c6c663e37f739c80376dae42b5d8e5b4e"},
		{`"release":"v0.6.0"`, "gz-skills-first-starter", "c0a6945b2170e1cf5bee3e80738916f5b62d13a5"},
	} {
		t.Run(tc.rev, func(t *testing.T) {
			tree, r, p := fixture(t)
			origin := "https://github.com/tvproductions/" + tc.repo + ".git"
			parts := `[{"name":"superpowers","repository":"https://example.invalid/orchard/superpowers","revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","enabled_by_default":true,"invented_note":"private-plum-237"},{"name":"gz-skills","repository":"https://example.invalid/orchard/gz-skills","revision":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","enabled_by_default":false}]`
			original := "[marketplaces.\"skills-first-starter\"]\nsource_type = \"git\"\nsource = \"" + origin + "\"\nref = \"" + tc.rev + "\"\n" + `[plugins."superpowers@skills-first-starter"]
enabled = true
[plugins."gz-skills@skills-first-starter"]
enabled = false
[project]
name = "orchard" # retain spelling
`
			put(t, filepath.Join(tree.Root, hostPaths["codex"]), original)
			record := `{"schema_version":1,"starter":{` + tc.version + `,"repository":"https://github.com/tvproductions/` + tc.repo + `.git","revision":"` + tc.rev + `"},"components":` + parts + `,"invented":"orchard"}`
			put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), record)
			put(t, filepath.Join(tree.Root, "AGENTS.md"), "See .skills-first/")
			skill := filepath.Join(tree.Root, ".agents/skills/update-gz-template/SKILL.md")
			put(t, skill, "invented local maintenance notes")
			build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{}) }
			plan, err := build()
			if err != nil {
				t.Fatal(err)
			}
			preview, err := plan.Preview(tree)
			if err != nil || preview.Fingerprint == "" || len(preview.Findings) == 0 {
				t.Fatal(preview, err)
			}
			guidance := filepath.Join(tree.Root, "AGENTS.md")
			put(t, guidance, "independently revised .skills-first/")
			engine := change.Engine{Tree: tree}
			if _, err := engine.Apply(t.Context(), preview.Fingerprint, build); err == nil {
				t.Fatal("review did not bind Markdown bytes")
			}
			put(t, guidance, "See .skills-first/")
			result, err := engine.Apply(t.Context(), preview.Fingerprint, build)
			if err != nil || len(result.Locations) == 0 {
				t.Fatal(result, err)
			}
			for _, v := range []change.Result{preview, result} {
				b, e := json.Marshal(v)
				if e != nil || strings.Contains(string(b), "private-plum-237") {
					t.Error("legacy extra leaked", e)
				}
			}
			if got, err := os.ReadFile(guidance); err != nil || string(got) != "See .skills-first/\n\n"+instructionsLink+"\n" {
				t.Fatal(string(got), err)
			}
			if content, err := os.ReadFile(filepath.Join(tree.Root, InstructionsPath)); err != nil || len(content) == 0 {
				t.Fatal("missing managed instructions", err)
			}
			skillData, err := os.ReadFile(skill)
			if tc.repo == "gz-skills-first-starter" {
				if !os.IsNotExist(err) {
					t.Fatalf("snapshot-owned skill survived retirement: %v", err)
				}
			} else if err != nil || string(skillData) != "invented local maintenance notes" {
				t.Fatal("unowned skill was changed", err)
			}
			data, err := os.ReadFile(filepath.Join(tree.Root, LockPath))
			if err != nil {
				t.Fatal(err)
			}
			lock, err := DecodeLock(data)
			if err != nil || !strings.Contains(string(lock.MigratedFrom), tc.rev) || !strings.Contains(string(lock.LegacyExtra), "orchard") {
				t.Fatal(lock, err)
			}
			var carried struct{ Components []map[string]any }
			var expected []map[string]any
			if err := json.Unmarshal(lock.LegacyExtra, &carried); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(parts), &expected); err != nil || !reflect.DeepEqual(carried.Components, expected) {
				t.Fatal(carried, err)
			}
			native, err := os.ReadFile(filepath.Join(tree.Root, hostPaths["codex"]))
			if err != nil {
				t.Fatal(err)
			}
			for _, token := range []string{p.Marketplace, "superpowers@" + p.Marketplace, "gz-skills@" + p.Marketplace, `name = "orchard" # retain spelling`} {
				if !strings.Contains(string(native), token) {
					t.Fatal("missing native entry", token)
				}
			}
			if strings.Contains(string(native), "skills-first-starter") {
				t.Fatal("historical catalog still present")
			}
			saved, err := os.ReadFile(result.Locations[len(result.Locations)-1])
			if err != nil || !json.Valid(saved) {
				t.Fatal(err)
			}
			var journal struct {
				Steps []struct {
					Path     string
					Original change.Image
				}
			}
			if err := json.Unmarshal(saved, &journal); err != nil {
				t.Fatal(err)
			}
			installed, restorable, nativeSaved := false, false, false
			for _, step := range journal.Steps {
				switch step.Path {
				case hostPaths["codex"]:
					nativeSaved = string(step.Original.Data) == original
				case LockPath:
					installed = true
				case ".skills-first/bundle.lock.json":
					restorable = installed && string(step.Original.Data) == record
				}
			}
			if !restorable || !nativeSaved {
				t.Fatal("missing ordered before-image")
			}
			if _, err := os.Stat(filepath.Join(tree.Root, ".skills-first")); !os.IsNotExist(err) {
				t.Fatal(err)
			}
		})
	}
}

const orchardLock = `{"schema_version":1,"starter":{"version":"0.3.2","repository":"https://github.com/tvproductions/skills-first-starter.git","revision":"88928b2c6c663e37f739c80376dae42b5d8e5b4e"},"components":[]}`

func TestMigrationRefusesUnknownDualOrUnsupported(t *testing.T) {
	for _, c := range []string{"revision", "directories", "ownership", "source", "vendor", "link", "opencode", "invalid-policy"} {
		t.Run(c, func(t *testing.T) {
			tree, r, p := fixture(t)
			record := orchardLock
			config := "opencode.jsonc"
			switch c {
			case "revision":
				record = strings.Replace(record, "88928", "99999", 1)
			case "directories":
				put(t, filepath.Join(tree.Root, ".gz-starter/other"), "")
			case "ownership":
				put(t, filepath.Join(tree.Root, ".gzkit/other"), "")
			case "source":
				record = strings.Replace(record, `"components"`, `"skill_source":"mystery","components"`, 1)
			case "invalid-policy":
				record = strings.Replace(record, `"components"`, `"adr_policy":{"mode":"unknown"},"components"`, 1)
			case "vendor":
				put(t, filepath.Join(tree.Root, "gz-skills.lock.json"), "{}")
			case "link":
				if err := os.Symlink(t.TempDir(), filepath.Join(tree.Root, ".codex")); err != nil {
					t.Skip(err)
				}
			case "opencode":
				put(t, filepath.Join(tree.Root, config), "{/* untouched */}")
			}
			put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), record)
			plan, err := Migrate(tree, r, p, Selection{})
			if err != nil {
				t.Fatal(err)
			}
			review, err := plan.Preview(tree)
			if err != nil || review.Status != "blocked" || review.Fingerprint != "" || len(review.Changes) != 0 {
				t.Fatal(review, err)
			}
			if _, err := os.Stat(filepath.Join(tree.Root, ".gzglite")); !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if c == "opencode" {
				build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{Hosts: []string{"codex"}}) }
				plan, err = build()
				if err != nil {
					t.Fatal(err)
				}
				review, err = plan.Preview(tree)
				if err != nil {
					t.Fatal(review, err)
				}
				_, err = (change.Engine{Tree: tree}).Apply(t.Context(), review.Fingerprint, build)
				if err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(filepath.Join(tree.Root, config))
				if err != nil || string(got) != "{/* untouched */}" {
					t.Fatal(string(got), err)
				}
			}
		})
	}
}

func TestMigrateHostEntries(t *testing.T) {
	tree, r, p := fixture(t)
	const origin = "https://github.com/tvproductions/skills-first-starter.git"
	const rev = "88928b2c6c663e37f739c80376dae42b5d8e5b4e"
	lock := strings.Replace(orchardLock, `"components":[]`, `"components":[{"name":"superpowers","repository":"orchard","revision":"historic"}]`, 1)
	put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), lock)
	put(t, filepath.Join(tree.Root, hostPaths["codex"]), `[marketplaces."skills-first-starter"]
source_type="git"
source="`+origin+`"
ref="`+rev+`"

[plugins."superpowers@skills-first-starter"]
enabled=true
[project]
name = 'orchard' # keep this comment
`)
	put(t, filepath.Join(tree.Root, hostPaths["claude"]), `{"extraKnownMarketplaces":{"skills-first-starter":{"source":{"source":"git","url":"`+origin+`","ref":"`+rev+`"},"autoUpdate":false},"orchard":{"other":true}},"enabledPlugins":{"superpowers@skills-first-starter":true},"user":"orchard"}`)
	build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{}) }
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	review, err := plan.Preview(tree)
	if err != nil || review.Fingerprint == "" {
		t.Fatal(review, err)
	}
	_, err = (change.Engine{Tree: tree}).Apply(t.Context(), review.Fingerprint, build)
	if err != nil {
		t.Fatal(err)
	}
	for host, path := range hostPaths {
		data, err := os.ReadFile(filepath.Join(tree.Root, path))
		if err != nil || strings.Contains(string(data), "skills-first-starter") || !strings.Contains(string(data), p.Marketplace) || !strings.Contains(string(data), "orchard") {
			t.Fatal(host, string(data), err)
		}
	}
}

func TestMigrationReviewedScopes(t *testing.T) {
	for _, tc := range []struct{ name, path, contents, host string }{
		{"active legacy overlay", ".claude/settings.local.json", `{"enabledPlugins":{"superpowers@skills-first-starter":true}}`, "claude"},
		{"target override", ".claude/settings.local.json", `{"enabledPlugins":{"superpowers@TARGET_CATALOG":false}}`, "claude"},
		{"old catalog project field", ".claude/settings.json", `{"extraKnownMarketplaces":{"skills-first-starter":{"source":{"source":"git","url":"https://github.com/tvproductions/skills-first-starter.git","ref":"88928b2c6c663e37f739c80376dae42b5d8e5b4e"},"project":"keep"}}}`, "claude"},
		{"codex skill", ".codex/skills/gzs-orchard/SKILL.md", "---\nname: gzs-orchard\n---\n", "codex"},
		{"renamed skill", ".agents/skills/orchard/SKILL.md", "---\nname: gzs-original\n---\n", "codex"},
		{"ambiguous host", ".skills-first/bundle.lock.json", strings.Replace(orchardLock, `"starter"`, `"host":"opencode","Host":"codex","starter"`, 1), "codex"},
		{"ambiguous starter", ".skills-first/bundle.lock.json", strings.Replace(orchardLock, `"version"`, `"Version":"1.2.3","version"`, 1), "codex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, r, p := fixture(t)
			put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), orchardLock)
			path := filepath.Join(tree.Root, tc.path)
			contents := strings.ReplaceAll(tc.contents, "TARGET_CATALOG", p.Marketplace)
			put(t, path, contents)
			plan, err := Migrate(tree, r, p, Selection{Hosts: []string{tc.host}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := plan.Preview(tree)
			if err != nil || result.Status != "blocked" || result.Fingerprint != "" || len(result.Changes) > 0 {
				t.Fatal(result.Status, result.Findings, err)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != contents {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(tree.Root, ".gzglite")); !os.IsNotExist(err) {
				t.Fatal(err)
			}
		})
	}
}
func TestMigrateOverlayReviewBindsBytes(t *testing.T) {
	tree, r, p := fixture(t)
	put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), orchardLock)
	path := filepath.Join(tree.Root, ".claude/settings.local.json")
	build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{Hosts: []string{"claude"}}) }
	put(t, path, `{"project":"orchard"}`)
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	review, err := plan.Preview(tree)
	if err != nil || review.Fingerprint == "" {
		t.Fatal(review, err)
	}
	put(t, path, `{"project":"pear"}`)
	if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), review.Fingerprint, build); err == nil {
		t.Fatal("stale overlay accepted")
	}
	if _, err := os.Stat(filepath.Join(tree.Root, LockPath)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	plan, err = build()
	if err != nil {
		t.Fatal(err)
	}
	review, err = plan.Preview(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), review.Fingerprint, build); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != `{"project":"pear"}` {
		t.Fatal("overlay changed", err)
	}
}

func TestMigrationInfersLocalClaude(t *testing.T) {
	const registration = `{"extraKnownMarketplaces":{"skills-first-starter":{"source":{"source":"git","url":"https://github.com/tvproductions/skills-first-starter.git","ref":"88928b2c6c663e37f739c80376dae42b5d8e5b4e"}}}}`
	for _, tc := range []struct {
		name, data                string
		blocked, claude, explicit bool
	}{
		{"active", `{"enabledPlugins":{"superpowers@skills-first-starter":true}}`, true, false, false},
		{"registered", registration, false, true, false},
		{"conflicting origin", strings.Replace(registration, "github.com/tvproductions", "example.invalid/orchard", 1), true, false, false},
		{"invalid group", `{"enabledPlugins":[]}`, true, false, false},
		{"registered and overridden", strings.Replace(registration, `{"extraKnownMarketplaces"`, `{"enabledPlugins":{"superpowers@TARGET_CATALOG":false},"extraKnownMarketplaces"`, 1), true, false, false},
		{"unrelated", `{"enabledPlugins":{"orchard@custom":true}}`, false, false, false},
		{"inactive", `{"enabledPlugins":{"superpowers@skills-first-starter":false}}`, false, false, false},
		{"explicit codex", `{"enabledPlugins":{"superpowers@skills-first-starter":true}}`, false, false, true},
		{"absent", "", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, r, p := fixture(t)
			put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), orchardLock)
			const path = ".claude/settings.local.json"
			local := strings.ReplaceAll(tc.data, "TARGET_CATALOG", p.Marketplace)
			if local != "" {
				put(t, filepath.Join(tree.Root, path), local)
			}
			var s Selection
			if tc.explicit {
				s.Hosts = []string{"codex"}
			}
			build := func() (change.Plan, error) { return Migrate(tree, r, p, s) }
			plan, err := build()
			if err != nil {
				t.Fatal(err)
			}
			review, err := plan.Preview(tree)
			if err != nil {
				t.Fatal(err)
			}
			if tc.blocked {
				if review.Status != "blocked" || review.Fingerprint != "" {
					t.Fatal("approved local legacy activation")
				}
				if _, e := os.Stat(filepath.Join(tree.Root, LockPath)); !os.IsNotExist(e) {
					t.Fatal(e)
				}
				got, e := os.ReadFile(filepath.Join(tree.Root, path))
				if e != nil || string(got) != local {
					t.Fatal("local settings changed", e)
				}
				return
			}
			if review.Fingerprint == "" || strings.Contains(plan.Options["hosts"], "claude") != tc.claude {
				t.Fatal(review.Status, plan.Options)
			}
			_, bound := plan.Inputs[path]
			if bound == tc.explicit {
				t.Fatal("incorrect local overlay scope", plan.Inputs)
			}
			put(t, filepath.Join(tree.Root, path), `{"project":"independent edit"}`)
			_, err = (change.Engine{Tree: tree}).Apply(t.Context(), review.Fingerprint, build)
			if (err == nil) != tc.explicit {
				t.Fatal("unexpected apply result", err)
			}
		})
	}
}
