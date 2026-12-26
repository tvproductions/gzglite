package vendor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type State string

const Clear State = "clear"

type Discovery map[string]State

func pluginLayer(surface string, data []byte, enabled map[string]bool) error {
	var doc map[string]any
	group := "plugins"
	if surface == "agents" {
		if err := toml.Unmarshal(data, &doc); err != nil {
			return err
		}
	} else {
		group = "enabledPlugins"
		if uniqueJSON(json.NewDecoder(bytes.NewReader(data))) != nil || json.Unmarshal(data, &doc) != nil || doc == nil {
			return fmt.Errorf("invalid Claude settings")
		}
	}
	v, ok := doc[group]
	if !ok {
		return nil
	}
	plugins, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("invalid %s", group)
	}
	for k, v := range plugins {
		name, _, _ := strings.Cut(k, "@")
		if name != "gz-skills" {
			continue
		}
		if surface == "agents" {
			settings, _ := v.(map[string]any)
			v = settings["enabled"]
		}
		on, ok := v.(bool)
		if !ok {
			return fmt.Errorf("ambiguous enablement of %s", k)
		}
		enabled[k] = on
	}
	return nil
}

// Observe checks effective qualified identities. A combined adoption plan can
// substitute the exact project image it will publish, leaving other layers intact.
func Observe(tree worktree.Tree, surface string, projected *change.Image) (State, error) {
	return observe(tree, surface, projected, map[string]change.Identity{}, "")
}

// ObserveNative requires the selected marketplace to be the only effective
// gz-skills source after project settings and local overrides are applied.
func ObserveNative(tree worktree.Tree, surface string, projected change.Image, marketplace string) (State, error) {
	return observe(tree, surface, &projected, map[string]change.Identity{}, "gz-skills@"+marketplace)
}

func observe(tree worktree.Tree, surface string, projected *change.Image, inputs map[string]change.Identity, expected string) (State, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	env, path := "CODEX_HOME", ".codex/config.toml"
	if surface == "claude" {
		env, path = "CLAUDE_CONFIG_DIR", ".claude/settings.json"
	} else if surface != "agents" {
		return "", fmt.Errorf("unsupported surface %q", surface)
	}
	user := filepath.Join(home, path)
	if dir := os.Getenv(env); dir != "" {
		user = filepath.Join(dir, filepath.Base(path))
	}
	enabled := map[string]bool{}
	profile, err := change.ReadProfile(user)
	if err != nil {
		return "", err
	}
	if profile.Kind == "file" {
		if e := pluginLayer(surface, profile.Data, enabled); e != nil {
			return "", fmt.Errorf("invalid inherited %s settings", surface)
		}
	}
	paths := []string{path}
	if surface == "claude" {
		paths = append(paths, ".claude/settings.local.json")
	}
	for _, p := range paths {
		img, e := change.CaptureFile(tree, p, 16<<20)
		if e != nil {
			return "", e
		}
		inputs[p] = img.Identity()
		if p == path && projected != nil {
			img = *projected
		}
		if img.Kind == "absent" {
			continue
		}
		if e := pluginLayer(surface, img.Data, enabled); e != nil {
			return "", fmt.Errorf("%s: %w", p, e)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(enabled)) {
		if enabled[k] && k != expected {
			return State("active " + k), nil
		}
	}
	if expected != "" && !enabled[expected] {
		return State("inactive " + expected), nil
	}
	return Clear, nil
}
