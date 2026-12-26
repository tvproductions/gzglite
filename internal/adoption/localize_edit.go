package adoption

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func (l layers) edit(tree worktree.Tree, host string, locked bundle.Release, want Groups, edits repairs, p *change.Plan) error {
	group, _ := pluginGroups(host)
	for _, local := range []bool{true, false} {
		layer, keys, path, audience := l.project, edits.shared, hostPaths[host], "shared project (affects teammates)"
		if local {
			layer, keys, path, audience = l.local, edits.local, localSettings, "this checkout"
		}
		if local && host != "claude" {
			continue
		}
		if layer.image.Kind == "absent" {
			continue
		}
		data := layer.image.Data
		expected, err := parseNative(host, data)
		if err != nil {
			return fmt.Errorf("invalid %s", path)
		}
		plugins, _ := expected[group].(map[string]any)
		var review []string
		for _, id := range slices.Sorted(maps.Keys(keys)) {
			before := "absent"
			if value, ok := layer.plugins[id]; ok {
				before = fmt.Sprint(value)
			}
			after := "false"
			switch {
			case local:
				delete(plugins, id)
				after = "inherit project"
				data, err = dropJSONEntry(data, group, id)
			case before == "absent":
				var disabled any = false
				if host == "codex" {
					disabled = map[string]any{"enabled": false}
				}
				plugins[id] = disabled
				if host == "codex" {
					data, err = patchCodexGroup(data, map[string]any{}, group, map[string]any{id: disabled})
				} else {
					data, err = addJSON(data, []string{group, id}, false)
				}
			default:
				if host == "codex" {
					plugins[id].(map[string]any)["enabled"] = false
				} else {
					plugins[id] = false
				}
				data, err = disablePlugin(host, data, id)
			}
			if err != nil {
				return fmt.Errorf("unsupported activation edit at %s for %q", path, id)
			}
			key := fmt.Sprintf("%s[%q]", group, id)
			if host == "codex" {
				key += ".enabled"
			}
			review = append(review, fmt.Sprintf("%s %s %s, %s activation, locked %s: %s %s -> %s", host, audience, path, keys[id], locked.Commit, key, before, after))
		}
		projected, err := parseNative(host, data)
		if err != nil || !reflect.DeepEqual(projected, expected) {
			return fmt.Errorf("unexpected change in %s", path)
		}
		if local {
			overlay, err := parseClaudeOverlay(data)
			if err != nil || overlay.check("", want) != nil {
				return fmt.Errorf("reconcile local plugin choices before repair")
			}
		} else {
			validated, err := patchNative(host, data, false, want)
			if err != nil || !bytes.Equal(validated, data) {
				return fmt.Errorf("reconcile project plugin configuration at %s", path)
			}
		}
		if len(keys) == 0 {
			continue
		}
		next := change.File(data, layer.image.Mode)
		c := change.New(path, "update", "repair update plugin activation", layer.image, next)
		c.Diff = strings.Join(review, "\n")
		p.Changes = append(p.Changes, c)
	}
	return nil
}

// Existing activations may be changed only at a direct boolean token.
func disablePlugin(host string, data []byte, id string) ([]byte, error) {
	if _, err := parseNative(host, data); err != nil {
		return nil, err
	}
	if host == "claude" {
		const group = "enabledPlugins"
		doc, offsets, _, err := objectMembers(data)
		if err != nil {
			return nil, err
		}
		entries, values, _, err := objectMembers(doc[group])
		if err != nil || string(entries[id]) != "true" {
			return nil, fmt.Errorf("expected one enabled key")
		}
		pos := offsets[group] + values[id]
		return bytes.Join([][]byte{data[:pos], []byte("false"), data[pos+4:]}, nil), nil
	}
	var parser unstable.Parser
	parser.Reset(data)
	selected := false
	for parser.NextExpression() {
		expr := parser.Expression()
		switch expr.Kind {
		case unstable.Table, unstable.ArrayTable:
			it := expr.Key()
			selected = expr.Kind == unstable.Table && it.Next() && string(it.Node().Data) == "plugins" && it.Next() && string(it.Node().Data) == id && it.IsLast()
		case unstable.KeyValue:
			it := expr.Key()
			if selected && it.Next() && it.IsLast() && string(it.Node().Data) == "enabled" {
				raw := expr.Value().Raw
				pos := int(raw.Offset)
				if raw.Length == 4 && string(data[pos:pos+4]) == "true" {
					return bytes.Join([][]byte{data[:pos], []byte("false"), data[pos+4:]}, nil), nil
				}
			}
		}
	}
	return nil, fmt.Errorf("expected a direct enabled assignment")
}
