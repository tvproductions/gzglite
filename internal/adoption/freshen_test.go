package adoption

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func earlier(t *testing.T) (worktree.Tree, bundle.Release, bundle.Payload) {
	t.Helper()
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
		return Configure(tree, old, prior, Selection{Hosts: []string{"claude", "codex"}})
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
	put(t, path, strings.Replace(string(b), strings.Repeat("7", 40), "local", 1))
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
	overlay := `{"enabledPlugins":{"gzglite@gzglite-0-1-0":false}}`
	put(t, local, overlay)
	plan, err := Freshen(tree, r, p, Selection{})
	if err != nil || !strings.Contains(strings.Join(plan.Findings, " "), "conflicting local enabledPlugins.gzglite@gzglite-0-1-0") {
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
