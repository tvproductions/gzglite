package adoption

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type settingsLayer struct {
	name    string
	image   change.Image
	plugins map[string]bool
	markets map[string]any
}

type layers struct {
	root                 string
	user, project, local settingsLayer
	registry             registrations
}

func pluginGroups(host string) (string, string) {
	if host == "codex" {
		return "plugins", "marketplaces"
	}
	return "enabledPlugins", "extraKnownMarketplaces"
}

func parseLayer(host, name string, img change.Image) (settingsLayer, error) {
	s := settingsLayer{name: name, image: img, plugins: map[string]bool{}}
	if img.Kind == "absent" {
		return s, nil
	}
	doc, err := parseNative(host, img.Data)
	if err != nil || img.Kind != "file" || doc == nil {
		return s, fmt.Errorf("invalid %s %s settings", name, host)
	}
	plugins, markets := pluginGroups(host)
	for _, group := range []string{plugins, markets} {
		raw, ok := doc[group]
		if !ok {
			continue
		}
		table, ok := raw.(map[string]any)
		if !ok {
			return s, fmt.Errorf("invalid %s %s group", name, group)
		}
		if group == markets {
			s.markets = table
			continue
		}
		for id, v := range table {
			plugin, market, _ := strings.Cut(id, "@")
			if plugin != "gzglite" {
				continue
			}
			if market == "" || strings.Contains(market, "@") {
				return s, fmt.Errorf("ambiguous %s plugin identity", name)
			}
			if host == "codex" {
				entry, _ := v.(map[string]any)
				v = entry["enabled"]
			}
			on, ok := v.(bool)
			if !ok {
				return s, fmt.Errorf("invalid %s update plugin activation", name)
			}
			s.plugins[id] = on
		}
	}
	return s, nil
}

func readLayers(tree worktree.Tree, host string, p *change.Plan, read func(string) (change.Image, error)) (layers, error) {
	l := layers{root: tree.Root}
	path := hostPaths[host]
	home, err := os.UserHomeDir()
	if err != nil {
		return l, fmt.Errorf("cannot resolve %s profile", host)
	}
	env := "CODEX_HOME"
	if host == "claude" {
		env = "CLAUDE_CONFIG_DIR"
	}
	dir := os.Getenv(env)
	if dir == "" {
		dir = filepath.Join(home, filepath.Dir(path))
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return l, fmt.Errorf("cannot resolve %s profile", host)
	}
	projectDir := filepath.Join(tree.Root, filepath.Dir(path))
	profile, err := os.Stat(dir)
	if err != nil && !os.IsNotExist(err) {
		return l, fmt.Errorf("cannot inspect %s profile", host)
	}
	target, err := os.Stat(projectDir)
	if err != nil && !os.IsNotExist(err) {
		return l, err
	}
	if strings.EqualFold(dir, projectDir) || profile != nil && target != nil && os.SameFile(profile, target) {
		return l, fmt.Errorf("%s profile aliases project settings", host)
	}
	project, err := read(path)
	if err != nil {
		return l, err
	}
	l.project, err = parseLayer(host, "project", project)
	if err != nil {
		return l, err
	}
	if host == "claude" {
		local, err := read(localSettings)
		if err != nil {
			return l, err
		}
		l.local, err = parseLayer(host, "local", local)
		if err != nil {
			return l, err
		}
	}
	profileRead := func(rel string) (change.Image, error) {
		file := filepath.Join(dir, rel)
		img := change.Absent()
		info, e := os.Lstat(file)
		if e == nil {
			if !info.Mode().IsRegular() {
				return img, fmt.Errorf("unsafe %s profile input", host)
			}
			for _, name := range []string{path, localSettings} {
				target, e := os.Stat(filepath.Join(tree.Root, name))
				if e == nil && os.SameFile(info, target) {
					return img, fmt.Errorf("%s profile aliases project settings", host)
				}
			}
			handle, e := os.Open(file)
			if e != nil {
				return img, fmt.Errorf("cannot open %s profile input", host)
			}
			defer handle.Close()
			const limit = 16 << 20
			data, e := io.ReadAll(io.LimitReader(handle, limit+1))
			if e != nil || len(data) > limit {
				return img, fmt.Errorf("cannot read %s profile input", host)
			}
			img = change.File(data, info.Mode())
		} else if !os.IsNotExist(e) {
			return img, fmt.Errorf("cannot inspect %s profile input", host)
		}
		identity := img.Identity()
		p.Options["profile:"+rel] = fmt.Sprintf("%x", sha256.Sum256([]byte(file+"\x00"+identity.Kind+"\x00"+identity.SHA256)))
		return img, nil
	}
	user, err := profileRead(filepath.Base(path))
	if err != nil {
		return l, err
	}
	l.user, err = parseLayer(host, "user", user)
	if err != nil {
		return l, err
	}
	if host == "claude" {
		for _, name := range []string{"known_marketplaces", "installed_plugins"} {
			img, err := profileRead("plugins/" + name + ".json")
			if err != nil {
				return l, err
			}
			if img.Kind == "absent" {
				continue
			}
			if err := l.registry.read(name, img.Data); err != nil {
				return l, fmt.Errorf("invalid Claude %s registry", name)
			}
		}
	}
	return l, nil
}

// Read only publisher evidence. Installation locations and other profile data stay private.
type registrations struct {
	known     map[string]any
	installed map[string]any
}

func (reg *registrations) read(name string, data []byte) error {
	doc, err := parseNative("claude", data)
	if err != nil || doc == nil {
		return fmt.Errorf("invalid registry")
	}
	if name == "known_marketplaces" {
		reg.known = doc
		return nil
	}
	if doc["version"] != json.Number("2") {
		return fmt.Errorf("unknown installation schema")
	}
	entries, ok := doc["plugins"].(map[string]any)
	if !ok {
		return fmt.Errorf("invalid plugin records")
	}
	reg.installed = entries
	return nil
}

func (reg registrations) verify(market string, r bundle.Release, pinned bool, root string) error {
	conflict := fmt.Errorf("incomplete or conflicting Claude registration for %s", market)
	known, exists := reg.known[market]
	if exists {
		record, _ := known.(map[string]any)
		source, _ := record["source"].(map[string]any)
		if source["source"] != "git" || source["url"] != r.Repository+".git" {
			return conflict
		}
		if ref, ok := source["ref"]; ok && ref != r.Commit {
			return conflict
		}
	}
	raw, installed := reg.installed["gzglite@"+market]
	matched := false
	if installed {
		rows, ok := raw.([]any)
		if !ok || len(rows) == 0 {
			return conflict
		}
		for _, row := range rows {
			entry, _ := row.(map[string]any)
			switch entry["scope"] {
			case "user":
			case "local", "project":
				project, _ := entry["projectPath"].(string)
				if !filepath.IsAbs(project) {
					return conflict
				}
				if filepath.Clean(project) != filepath.Clean(root) {
					continue
				}
			default:
				return conflict
			}
			if entry["gitCommitSha"] != r.Commit {
				return conflict
			}
			matched = true
		}
	}
	if exists != matched || !pinned && !matched {
		return conflict
	}
	return nil
}
