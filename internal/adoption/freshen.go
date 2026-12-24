package adoption

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func Freshen(tree worktree.Tree, target bundle.Release, payload bundle.Payload, s Selection) (change.Plan, error) {
	plan, err := installNative(tree, target, payload, s, "freshen", nil)
	if err != nil || len(plan.Findings) > 0 || plan.From == plan.To {
		return plan, err
	}
	oldCatalog := "gzglite-" + strings.ReplaceAll(plan.From, ".", "-")
	err = observeMarkdown(tree, &plan, "", nil, func(data []byte) string {
		if bytes.Contains(data, []byte(oldCatalog)) {
			return "review retired catalog " + oldCatalog
		}
		return ""
	})
	return plan, err
}

func checkFreshenOverlay(read func(string) (change.Image, error), retired string, want Groups) error {
	const local = ".claude/settings.local.json"
	img, err := read(local)
	if err != nil {
		return err
	}
	switch img.Kind {
	case "absent":
		return nil
	case "file":
		overlay, err := parseClaudeOverlay(img.Data)
		if err == nil {
			err = overlay.check(retired, want)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", local, err)
		}
		return nil
	default:
		return fmt.Errorf("unsafe %s", local)
	}
}

// Claude's project-scoped marketplace add can omit the explicit update policy.
// DecodeLock has already verified the complete baseline against the release.
func missingClaudePolicy(actual, recorded any) bool {
	base, ok := recorded.(map[string]any)
	return ok && len(base) == 2 && base["autoUpdate"] == false &&
		reflect.DeepEqual(actual, map[string]any{"source": base["source"]})
}

// Reconcile owned keys against the lock and report any scoped policy repair.
// A key already at target (including an absent retired key) needs no edit.
func reconcileNative(host string, current change.Image, base, want Groups) ([]byte, string, error) {
	if len(base) == 0 {
		return current.Data, "", nil
	}
	doc := map[string]any{}
	if current.Kind != "absent" {
		var err error
		doc, err = parseNative(host, current.Data)
		if err != nil {
			return nil, "", err
		}
	}
	catalogs, plugins := "marketplaces", "plugins"
	if host == "claude" {
		catalogs, plugins = "extraKnownMarketplaces", "enabledPlugins"
	}
	entries, _ := doc[plugins].(map[string]any)
	for _, key := range slices.Sorted(maps.Keys(entries)) {
		_, source, _ := strings.Cut(key, "@")
		if base[catalogs][source] == nil || want[catalogs][source] != nil || base[plugins][key] != nil {
			continue
		}
		active := entries[key]
		if host == "codex" {
			table, _ := active.(map[string]any)
			active = table["enabled"]
		}
		if active != false {
			return nil, "", fmt.Errorf("project plugin %s.%s uses retiring catalog", plugins, key)
		}
	}
	drop := map[string]map[string]bool{}
	repair := ""
	for _, group := range slices.Sorted(maps.Keys(base)) {
		entries, _ := doc[group].(map[string]any)
		for _, key := range slices.Sorted(maps.Keys(base[group])) {
			actual, present := entries[key]
			target, needed := want[group][key]
			if host == "codex" && needed && present {
				// Configure owns the named fields of a Codex table. Keep project
				// attributes when those fields already satisfy the target.
				_, err := missingCodexKeys(doc, group, map[string]any{key: target})
				if err == nil {
					continue
				}
			}
			if present == needed && reflect.DeepEqual(actual, target) {
				continue
			}
			recorded := base[group][key]
			omitted := host == "claude" && group == catalogs && missingClaudePolicy(actual, recorded)
			if omitted && needed && reflect.DeepEqual(recorded, target) {
				data, err := addJSON(current.Data, []string{group, key, "autoUpdate"}, false)
				if err != nil {
					return nil, "", err
				}
				current.Data = data
				// removeNativeKeys verifies the whole document after any plugin edits.
				entries[key] = recorded
				repair = fmt.Sprintf("Restore missing %s.%s.autoUpdate = false", group, key)
				continue
			}
			// A retiring catalog can also have this exact source-only shape.
			unchanged := present && reflect.DeepEqual(actual, recorded)
			if !unchanged && (needed || !omitted) {
				return nil, "", fmt.Errorf("conflicting native key %s.%s", group, key)
			}
			if drop[group] == nil {
				drop[group] = map[string]bool{}
			}
			drop[group][key] = true
			delete(entries, key)
		}
	}
	if len(drop) == 0 {
		return current.Data, repair, nil
	}
	data, err := removeNativeKeys(host, current.Data, doc, drop)
	return data, repair, err
}
