package adoption

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func earlier(t *testing.T, hosts ...string) (worktree.Tree, bundle.Release, bundle.Payload) {
	t.Helper()
	if len(hosts) == 0 {
		hosts = []string{"claude", "codex"}
	}
	tree, r, p := fixture(t)
	old, prior := r, p
	old.Version = "0.0.7"
	old.Commit = strings.Repeat("7", 40)
	prior.Digest = strings.Repeat("1", 64)
	old.PayloadSHA256 = prior.Digest
	prior.Marketplace = "gzglite-0-0-7"
	prior.Files = fstest.MapFS{"managed/README.md": {Data: []byte("earlier guidance\n")}}
	put(t, filepath.Join(tree.Root, hostPaths["codex"]), "plugins = { 'orchard@local' = { enabled = true } } # retained inline\n")
	build := func() (change.Plan, error) {
		return Configure(tree, old, prior, Selection{Hosts: hosts})
	}
	plan, e := build()
	if e != nil {
		t.Fatal(e)
	}
	token, e := plan.Fingerprint(tree)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); e != nil {
		t.Fatal(e)
	}
	return tree, r, p
}

func TestFreshenThreeIdentities(t *testing.T) {
	for _, before := range []string{"earlier guidance\n", "edited locally\n", "target"} {
		t.Run(before, func(t *testing.T) {
			tree, r, p := earlier(t)
			if before == "target" {
				b, e := fs.ReadFile(p.Files, "managed/README.md")
				if e != nil {
					t.Fatal(e)
				}
				before = string(b)
			}
			put(t, filepath.Join(tree.Root, ReadmePath), before)
			path := filepath.Join(tree.Root, hostPaths["codex"])
			b, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			put(t, path, string(b)+"\n[marketplaces.orchard]\nlocal = true # retained\n")
			build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{}) }
			plan, e := build()
			if e != nil {
				t.Fatal(e)
			}
			hasReadme := false
			for _, c := range plan.Changes {
				if c.Path == ReadmePath {
					hasReadme = true
				}
			}
			if hasReadme != (before == "earlier guidance\n" || before == "edited locally\n") {
				t.Fatal("wrong README action", plan.Changes)
			}
			token, e := plan.Fingerprint(tree)
			if e != nil {
				t.Fatal(e)
			}
			res, e := (change.Engine{Tree: tree}).Apply(t.Context(), token, build)
			if e != nil {
				t.Fatal(e)
			}
			if before == "edited locally\n" {
				saved, e := os.ReadFile(res.Locations[len(res.Locations)-1])
				if e != nil {
					t.Fatal(e)
				}
				var j struct {
					Steps []struct {
						Path     string
						Original change.Image
					}
				}
				if e = json.Unmarshal(saved, &j); e != nil {
					t.Fatal(e)
				}
				ok := false
				for _, s := range j.Steps {
					if s.Path == ReadmePath {
						ok = string(s.Original.Data) == before
					}
				}
				if !ok {
					t.Fatal("missing original")
				}
			}
			plan, e = build()
			if e != nil || len(plan.Changes)+len(plan.Findings) != 0 {
				t.Fatal(plan, e)
			}
			b, e = os.ReadFile(path)
			if e != nil || !bytes.Contains(b, []byte("local = true # retained")) || bytes.Contains(b, []byte("gzglite-0-0-7")) {
				t.Fatal(string(b), e)
			}
		})
	}
}

func TestFreshenClaudeRegistration(t *testing.T) {
	tree, r, p := fixture(t)
	reviewSkills(t, tree, func() (change.Plan, error) {
		return Configure(tree, r, p, Selection{Hosts: []string{"claude"}})
	}, true)
	path := filepath.Join(tree.Root, hostPaths["claude"])
	// Claude's project registration keeps the pinned source but omits the policy.
	source := fmt.Sprintf(`{"source":"git","url":"%s.git","ref":"%s"}`, r.Repository, r.Commit)
	entry := `{"source":` + source + `}`
	plugins, err := json.Marshal(nativeKeys("claude", r, p)["enabledPlugins"])
	if err != nil {
		t.Fatal(err)
	}
	doc := `{"enabledPlugins":` + string(plugins) + `,"projectOnly": 9007199254740993, "extraKnownMarketplaces":{"orchard":{"custom":true},"` + p.Marketplace + `":` + entry + `}}`
	put(t, path, doc)
	build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{}) }
	plan, err := build()
	if err != nil || len(plan.Findings) != 0 || len(plan.Changes) != 1 || plan.Changes[0].Path != hostPaths["claude"] ||
		!strings.Contains(plan.Changes[0].Diff, p.Marketplace+".autoUpdate") || strings.Contains(plan.Changes[0].Diff, "projectOnly") {
		t.Fatalf("expected only a reviewed policy repair: %v %v %v", err, plan.Findings, plan.Changes)
	}
	assertContents(t, path, doc)
	token := reviewSkills(t, tree, build, false)
	for name, replacement := range map[string]string{
		"changed ref": strings.Replace(entry, r.Commit, strings.Repeat("b", 40), 1),
		"changed URL": strings.Replace(entry, r.Repository, "https://example.invalid/other", 1),
		"enabled":     `{"autoUpdate":true,"source":` + source + `}`,
		"null":        `{"autoUpdate":null,"source":` + source + `}`,
		"extra field": `{"custom":true,"source":` + source + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			edited := strings.Replace(doc, entry, replacement, 1)
			put(t, path, edited)
			conflict, err := build()
			if err != nil || len(conflict.Changes) != 0 || len(conflict.Findings) == 0 {
				t.Fatal("expected registration conflict", conflict, err)
			}
			assertContents(t, path, edited)
		})
	}
	changed := strings.Replace(doc, "9007199254740993", "123", 1)
	put(t, path, changed)
	if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err == nil {
		t.Fatal("accepted stale fingerprint")
	}
	assertContents(t, path, changed)
	reviewSkills(t, tree, build, true)
	assertContents(t, path, strings.Replace(changed, entry, `{"source":`+source+`,"autoUpdate":false}`, 1))
	if status, err := Status(tree, r); err != nil || status.State != "adopted" {
		t.Fatal(status, err)
	}
	if repeat, err := build(); err != nil || len(repeat.Changes)+len(repeat.Findings) != 0 {
		t.Fatal(repeat, err)
	}
}

func TestFreshenClaudeRegistrationDuringVendorSwitch(t *testing.T) {
	tree, r, p := fixture(t)
	vendored := skillFixture(t, &r, &p)
	reviewSkills(t, tree, func() (change.Plan, error) {
		return Configure(tree, r, p, Selection{Hosts: []string{"claude", "codex"}})
	}, true)
	omitClaudePolicy(t, filepath.Join(tree.Root, hostPaths["claude"]))
	build := func() (change.Plan, error) { return Freshen(tree, r, p, vendored) }
	plan, err := build()
	if err != nil || len(plan.Findings) != 0 {
		t.Fatal(err, plan.Findings)
	}
	idx := slices.IndexFunc(plan.Changes, func(c change.Change) bool { return c.Path == hostPaths["claude"] })
	if idx < 0 || !strings.Contains(plan.Changes[idx].Diff, ".autoUpdate") ||
		!strings.Contains(plan.Changes[idx].Diff, `"gz-skills@`+p.Marketplace+`": false`) {
		t.Fatal("incomplete registration and vendor switch preview")
	}
	reviewSkills(t, tree, build, true)
	verifySwitch(t, tree, p)
	if status, err := Status(tree, r); err != nil || status.State != "adopted" {
		t.Fatal(status, err)
	}
}

func omitClaudePolicy(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	registered := bytes.Replace(b, []byte(`"autoUpdate":false,`), nil, 1)
	if bytes.Equal(b, registered) {
		t.Fatal("expected a recorded marketplace policy")
	}
	put(t, path, string(registered))
}

func TestFreshenClaudeRegistrationUpgrade(t *testing.T) {
	tree, r, p := earlier(t, "claude")
	path := filepath.Join(tree.Root, hostPaths["claude"])
	omitClaudePolicy(t, path)
	reviewSkills(t, tree, func() (change.Plan, error) { return Freshen(tree, r, p, Selection{}) }, true)
	got, err := os.ReadFile(path)
	if err != nil || bytes.Contains(got, []byte("gzglite-0-0-7")) {
		t.Fatal(string(got), err)
	}
	if status, err := Status(tree, r); err != nil || status.State != "adopted" {
		t.Fatal(status, err)
	}
}

func TestNativeConflictAndStaleEdit(t *testing.T) {
	tree, r, p := earlier(t)
	build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{}) }
	plan, e := build()
	if e != nil {
		t.Fatal(e)
	}
	token, e := plan.Fingerprint(tree)
	if e != nil {
		t.Fatal(e)
	}
	overlay := filepath.Join(tree.Root, ".claude/settings.local.json")
	put(t, overlay, `{"enabledPlugins":{"orchard@gzglite-0-0-7":true}}`)
	if _, e = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); e == nil {
		t.Fatal("accepted changed overlay")
	}
	plan, e = build()
	if e != nil || !strings.Contains(strings.Join(plan.Findings, " "), "orchard@gzglite-0-0-7") {
		t.Fatal(plan, e)
	}
	plan, e = Freshen(tree, r, p, Selection{Hosts: []string{"codex"}})
	if e != nil || len(plan.Findings) != 0 {
		t.Fatal(plan, e)
	}
	for _, c := range plan.Changes {
		if strings.HasPrefix(c.Path, ".claude/") {
			t.Fatal(c.Path)
		}
	}
	put(t, overlay, "{}")
	path := filepath.Join(tree.Root, hostPaths["claude"])
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	plan, e = build()
	if e != nil {
		t.Fatal(e)
	}
	token, e = plan.Fingerprint(tree)
	if e != nil {
		t.Fatal(e)
	}
	put(t, path, strings.Replace(string(b), strings.Repeat("7", 40), "local", 1))
	before, e := change.Capture(tree, ".gzglite")
	if e != nil {
		t.Fatal(e)
	}
	priorNative, e := change.Capture(tree, ".claude")
	if e != nil {
		t.Fatal(e)
	}
	priorCodex, e := change.Capture(tree, ".codex")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); e == nil {
		t.Fatal("accepted localized native drift")
	}
	for name, prior := range map[string]change.Image{".gzglite": before, ".claude": priorNative, ".codex": priorCodex} {
		after, e := change.Capture(tree, name)
		if e != nil || after.Identity() != prior.Identity() {
			t.Fatal("modified", name, e)
		}
	}
	plan, e = build()
	if e != nil || !strings.Contains(strings.Join(plan.Findings, " "), "extraKnownMarketplaces.gzglite-0-0-7") {
		t.Fatal(plan, e)
	}
}

func TestFreshenSelectedAndReference(t *testing.T) {
	tree, r, p := earlier(t)
	path := filepath.Join(tree.Root, hostPaths["claude"])
	prior, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(tree.Root, ".claude/settings.local.json")
	overlay := `{"enabledPlugins":{"gzglite@` + p.Marketplace + `":false}}`
	put(t, local, overlay)
	plan, err := Freshen(tree, r, p, Selection{})
	if err != nil || !strings.Contains(strings.Join(plan.Findings, " "), "conflicting local enabledPlugins.gzglite@"+p.Marketplace) {
		t.Fatal(plan, err)
	}
	put(t, filepath.Join(tree.Root, "PROJECT.md"), "Project guide for gzglite-0-0-7")
	build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{Hosts: []string{"codex"}}) }
	plan, err = build()
	if err != nil || len(plan.Observations) != 1 || !strings.Contains(plan.Observations[0], "PROJECT.md") {
		t.Fatal(plan, err)
	}
	token, err := plan.Fingerprint(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{path: string(prior), local: overlay} {
		got, e := os.ReadFile(name)
		if e != nil || string(got) != want {
			t.Fatal(name, e)
		}
	}
}

func TestFreshenRetiredCatalogConsumers(t *testing.T) {
	tree, r, p := earlier(t)
	path := filepath.Join(tree.Root, hostPaths["claude"])
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	after, err := addJSON(b, []string{"enabledPlugins", "orchard@gzglite-0-0-7"}, true)
	if err != nil {
		t.Fatal(err)
	}
	put(t, path, string(after))
	plan, err := Freshen(tree, r, p, Selection{})
	if err != nil || !strings.Contains(strings.Join(plan.Findings, " "), "orchard@gzglite-0-0-7") {
		t.Fatal("retirement would orphan a project plugin", err, plan.Findings)
	}
}

func TestFreshenAdditiveClaudeOverlay(t *testing.T) {
	tree, r, p := earlier(t, "codex")
	path := filepath.Join(tree.Root, ".claude/settings.local.json")
	local := `{"enabledPlugins":{"orchard@gzglite-0-0-7":true}}`
	put(t, path, local)
	build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{Hosts: []string{"codex", "claude"}}) }
	plan, err := build()
	if err != nil || len(plan.Findings) > 0 {
		t.Fatal(plan.Findings, err)
	}
	token, err := plan.Fingerprint(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != local {
		t.Fatal(string(b), err)
	}
}

func TestFreshenCodexGroupAssignments(t *testing.T) {
	for _, layout := range []string{"inline", "dotted"} {
		t.Run(layout, func(t *testing.T) {
			tree, r, p := earlier(t, "codex")
			path := filepath.Join(tree.Root, hostPaths["codex"])
			prior, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := parseNative("codex", prior)
			if err != nil {
				t.Fatal(err)
			}
			var fixture strings.Builder
			for _, group := range []string{"plugins", "marketplaces"} {
				fmt.Fprintf(&fixture, "[%s]\n", group)
				entries := doc[group].(map[string]any)
				for _, key := range slices.Sorted(maps.Keys(entries)) {
					fields := entries[key].(map[string]any)
					var pairs []string
					for _, field := range slices.Sorted(maps.Keys(fields)) {
						value, err := json.Marshal(fields[field])
						if err != nil {
							t.Fatal(err)
						}
						pair := fmt.Sprintf("%s = %s", field, value)
						if layout == "dotted" {
							fmt.Fprintf(&fixture, "%q.%s # field comment\n", key, pair)
						} else {
							pairs = append(pairs, pair)
						}
					}
					if layout == "inline" {
						fmt.Fprintf(&fixture, "%q = { %s } # field comment\n", key, strings.Join(pairs, ", "))
					}
				}
				fixture.WriteString("'grove' = { custom = '# keep [brackets]' } # keep sibling\n")
			}
			put(t, path, fixture.String())
			build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{}) }
			plan, err := build()
			if err != nil || len(plan.Findings) > 0 {
				t.Fatal(plan.Findings, err)
			}
			token, err := plan.Fingerprint(tree)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, token := range []string{"# field comment", "'grove' = { custom = '# keep [brackets]' } # keep sibling"} {
				if strings.Count(string(got), token) != strings.Count(fixture.String(), token) {
					t.Fatalf("lost %q in %s", token, got)
				}
			}
			if !bytes.Contains(got, []byte(p.Marketplace)) || bytes.Contains(got, []byte("gzglite-0-0-7")) {
				t.Fatal(string(got))
			}
		})
	}
}

func TestManagedInstructionsConfigure(t *testing.T) {
	tree, target, payload := fixture(t)
	const original = "# Orchard\r\n\r\nLocal rules"
	const link = "[GZ Go Lite instructions](AGENTS-gzglite.MD)"
	agents := filepath.Join(tree.Root, "AGENTS.md")
	fragment := filepath.Join(tree.Root, "AGENTS-gzglite.MD")
	put(t, agents, original)
	build := func() (change.Plan, error) {
		return Configure(tree, target, payload, Selection{Hosts: []string{"codex"}})
	}
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	token, err := plan.Fingerprint(tree)
	if err != nil {
		t.Fatal(err)
	}
	assertContents(t, agents, original)
	if _, err := os.Stat(fragment); !os.IsNotExist(err) {
		t.Fatal("preview changed fragment path", err)
	}
	if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
		t.Fatal(err)
	}
	assertContents(t, agents, original+"\r\n\r\n"+link+"\r\n")
	incoming, err := fs.ReadFile(payload.Files, "managed/AGENTS-gzglite.MD")
	if err != nil {
		t.Fatal(err)
	}
	assertContents(t, fragment, string(incoming))
	plan, err = build()
	if err != nil || len(plan.Changes)+len(plan.Findings) != 0 {
		t.Fatal(plan, err)
	}
}

func TestManagedInstructionsFreshen(t *testing.T) {
	const path = "AGENTS-gzglite.MD"
	for _, tc := range []struct{ name, local string }{
		{name: "missing"},
		{name: "current", local: "current"},
		{name: "no managed history", local: "local notes"},
		{name: "unsafe directory", local: "directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, target, payload := earlier(t)
			fragment := filepath.Join(tree.Root, path)
			agents := filepath.Join(tree.Root, "AGENTS.md")
			put(t, agents, "Orchard rules\n")
			incoming, _ := fs.ReadFile(payload.Files, "managed/"+path)
			switch tc.local {
			case "current":
				put(t, fragment, string(incoming))
			case "directory":
				if err := os.Mkdir(fragment, 0755); err != nil {
					t.Fatal(err)
				}
			case "local notes":
				put(t, fragment, tc.local)
			}
			build := func() (change.Plan, error) { return Freshen(tree, target, payload, Selection{}) }
			plan, err := build()
			if err != nil {
				t.Fatal(err)
			}
			if tc.local == "directory" || tc.local == "local notes" {
				if len(plan.Changes) != 0 || !strings.Contains(strings.Join(plan.Findings, "\n"), path) {
					t.Fatal(plan)
				}
				assertContents(t, agents, "Orchard rules\n")
				if tc.local == "local notes" {
					assertContents(t, fragment, tc.local)
				}
				return
			}
			for _, c := range plan.Changes {
				if tc.local == "current" && c.Path == path {
					t.Fatal("already current fragment was scheduled for replacement")
				}
			}
			token, err := plan.Fingerprint(tree)
			if err != nil {
				t.Fatal(err)
			}
			for _, changed := range []string{agents, fragment} {
				put(t, changed, "changed after preview")
				if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err == nil {
					t.Fatalf("accepted stale %s", changed)
				}
				switch {
				case changed == agents:
					put(t, changed, "Orchard rules\n")
				case tc.local == "current":
					put(t, changed, string(incoming))
				default:
					if err := os.Remove(changed); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
				t.Fatal(err)
			}
			assertContents(t, fragment, string(incoming))
			assertContents(t, agents, "Orchard rules\n\n[GZ Go Lite instructions](AGENTS-gzglite.MD)\n")
		})
	}
}

func assertContents(t *testing.T, file, want string) {
	t.Helper()
	got, err := os.ReadFile(file)
	if err != nil || string(got) != want {
		t.Fatalf("%s = %q, want %q (%v)", file, got, want, err)
	}
}

func TestManagedInstructionsLinkOutsideMarkdownExamples(t *testing.T) {
	const link = "[GZ Go Lite instructions](AGENTS-gzglite.MD)"
	for _, tc := range []struct{ name, content, tail string }{
		{"fenced example", "```md\n" + link + "\n```\n", "\n" + link + "\n"},
		{"indented example", "    " + link + "\n", "\n" + link + "\n"},
		{"fence ending at EOF", "~~~~md\n" + link, "\n~~~~\n\n" + link + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, target, payload := fixture(t)
			agents := filepath.Join(tree.Root, "AGENTS.md")
			put(t, agents, tc.content)
			build := func() (change.Plan, error) {
				return Configure(tree, target, payload, Selection{Hosts: []string{"codex"}})
			}
			plan, err := build()
			if err != nil {
				t.Fatal(err)
			}
			token, err := plan.Fingerprint(tree)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
				t.Fatal(err)
			}
			assertContents(t, agents, tc.content+tc.tail)
			plan, err = build()
			if err != nil || len(plan.Changes)+len(plan.Findings) != 0 {
				t.Fatal("active link should be idempotent", err)
			}
		})
	}
}
