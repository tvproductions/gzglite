package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
)

func TestCatalogRejectsDuplicateAndDifferentTrees(t *testing.T) {
	root := t.TempDir()
	files, err := bundle.CatalogFiles()
	if err != nil {
		t.Fatal(err)
	}
	write := func(path string, data []byte) {
		p := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for path, data := range files {
		write(path, data)
	}
	const skill = "plugins/gzglite/skills/gzgl-update/"
	for _, name := range []string{"SKILL.md", "agents/openai.yaml"} {
		data, err := os.ReadFile("../../" + skill + name)
		if err != nil {
			t.Fatal(err)
		}
		write(skill+name, data)
	}
	if got, err := Check(root); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	const desc = "plugins/gzglite/.codex-plugin/plugin.json"
	const market = ".claude-plugin/marketplace.json"
	const dup = "plugins/gzglite/skills/other/SKILL.md"
	write(desc, bytes.ReplaceAll(files[desc], []byte("./skills/"), []byte("../other/")))
	write(market, bytes.Replace(files[market], []byte("522986d"), []byte("122986d"), 1))
	write(dup, []byte("---\nname: gzgl-update\n---\n"))
	write(skill+"agents/openai.yaml", []byte("policy: {}"))
	got, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Check(root)
	if err != nil || !slices.Equal(got, again) {
		t.Fatal(again, err)
	}
	for check, path := range map[string]string{"native-skill-tree": desc, "pin-version": market, "duplicate-name": dup, "invocation": skill + "agents/openai.yaml"} {
		if !slices.ContainsFunc(got, func(f Finding) bool { return f.Check == check && f.Artifact == path }) {
			t.Errorf("missing %s in %v", check, got)
		}
	}
}
