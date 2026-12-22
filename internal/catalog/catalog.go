// Package catalog checks the first-party publisher catalog against the compiled bundle.
package catalog

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
)

type Finding struct {
	Check    string `json:"check"`
	Artifact string `json:"artifact"`
	Message  string `json:"message"`
}

const plugin = "plugins/gzglite"
const skills = plugin + "/skills"

// Check uses the fixed first-release inventory. Upstream routers and reference
// files remain in their pinned plugins. Only gzgl-update is authored here.
func Check(root string) ([]Finding, error) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	files, err := bundle.CatalogFiles()
	if err != nil {
		return nil, err
	}
	version, err := bundle.Version()
	if err != nil {
		return nil, err
	}
	out := []Finding{}
	add := func(check, file, message string) { out = append(out, Finding{check, file, message}) }
	read := func(file string) []byte {
		for p := file; p != "."; p = path.Dir(p) {
			info, err := dir.Lstat(p)
			if err != nil || info.Mode()&fs.ModeSymlink != 0 || p == file && !info.Mode().IsRegular() {
				return nil
			}
		}
		data, _ := dir.ReadFile(file)
		return data
	}
	for file, want := range files {
		data := read(file)
		if !bytes.Equal(data, want) {
			add("pin-version", file, "regenerate this catalog or descriptor from the pinned release bundle")
		}
		// Resolve the published source under the checkout. Claude discovers
		// skills/ implicitly. Codex declares its directory in the descriptor.
		var doc struct {
			Skills  string `json:"skills"`
			Plugins []struct {
				Name   string
				Source json.RawMessage
			}
		}
		valid := json.Unmarshal(data, &doc) == nil
		if path.Base(file) == "marketplace.json" {
			var source string
			for _, entry := range doc.Plugins {
				if entry.Name != "gzglite" {
					continue
				}
				if strings.HasPrefix(file, ".agents/") {
					var local struct{ Source, Path string }
					if json.Unmarshal(entry.Source, &local) == nil && local.Source == "local" {
						source = local.Path
					}
				} else {
					_ = json.Unmarshal(entry.Source, &source)
				}
			}
			valid = valid && source == "./"+plugin
		} else {
			if strings.Contains(file, "/.claude-plugin/") && doc.Skills == "" {
				doc.Skills = "./skills/"
			}
			valid = valid && doc.Skills == "./skills/" && path.Join(path.Dir(path.Dir(file)), doc.Skills) == skills
		}
		if !valid {
			add("native-skill-tree", file, "both host sources and descriptors must select "+skills)
		}
	}
	const update = skills + "/gzgl-update/"
	const skill = update + "SKILL.md"
	const agent = update + "agents/openai.yaml"
	seen := map[string]bool{}
	err = fs.WalkDir(dir.FS(), skills, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			add("inventory", file, "cannot inspect authored skills")
			return nil
		}
		if d.IsDir() {
			if file != skills && file != path.Dir(skill) && file != path.Dir(agent) {
				add("inventory", file, "unexpected skill directory")
			}
			return nil
		}
		if file != skill && file != agent {
			add("inventory", file, "unexpected authored file")
		}
		if d.Name() == "SKILL.md" {
			for _, line := range strings.Split(string(read(file)), "\n") {
				if value, ok := strings.CutPrefix(line, "name:"); ok {
					name := strings.Trim(strings.TrimSpace(value), "'\"")
					if seen[name] {
						add("duplicate-name", file, "repeated skill name "+name)
					}
					seen[name] = true
					break
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	body := string(read(skill))
	header, guide, ok := strings.Cut(body, "\n---\n")
	description, valid := strings.CutPrefix(header, "---\nname: gzgl-update\ndescription: ")
	if !ok || !valid || strings.Contains(description, "\n") || strings.TrimSpace(description) == "" {
		add("invocation", skill, "expected gzgl-update with a description and default Claude invocation")
	}
	for _, ref := range []string{"[GZ Go Lite releases](https://github.com/tvproductions/gzglite/releases)", "`go install github.com/tvproductions/gzglite/cmd/gzglite@v" + version + "`", "gzglite status", "gzglite configure", "gzglite freshen", "gzglite migrate", "gzglite verify"} {
		if !strings.Contains(guide, ref) {
			add("reference", skill, "missing update guidance for "+ref)
		}
	}
	const metadata = `interface:
  display_name: "Update GZ Go Lite"
  short_description: "Review and apply an approved GZ Go Lite release update"
`
	if string(read(agent)) != metadata {
		add("invocation", agent, "expected the reviewed Codex interface with default invocation")
	}
	slices.SortFunc(out, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Artifact, b.Artifact), cmp.Compare(a.Check, b.Check), cmp.Compare(a.Message, b.Message))
	})
	return out, nil
}
