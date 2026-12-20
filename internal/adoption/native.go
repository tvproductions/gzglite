package adoption

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/tvproductions/gzglite/internal/bundle"
)

var hostPaths = map[string]string{"codex": ".codex/config.toml", "claude": ".claude/settings.json"}

type Groups map[string]map[string]any

func nativeKeys(host string, r bundle.Release, p bundle.Payload) Groups {
	plugins := map[string]any{}
	enabled := map[string]bool{"gzglite": true}
	for _, c := range p.Components {
		enabled[c.Name] = c.EnabledByDefault
	}
	for name, on := range enabled {
		var value any = on
		if host == "codex" {
			value = map[string]any{"enabled": on}
		}
		plugins[name+"@"+p.Marketplace] = value
	}
	if host == "codex" {
		return Groups{"plugins": plugins, "marketplaces": {p.Marketplace: map[string]any{"source_type": "git", "source": r.Repository + ".git", "ref": r.Commit}}}
	}
	return Groups{"enabledPlugins": plugins, "extraKnownMarketplaces": {p.Marketplace: map[string]any{"autoUpdate": false, "source": map[string]any{"source": "git", "url": r.Repository + ".git", "ref": r.Commit}}}}
}

// objectMembers retains public byte offsets so insertions preserve existing JSON spelling.
func objectMembers(data []byte) (map[string]json.RawMessage, map[string]int, int, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return nil, nil, 0, fmt.Errorf("expected JSON object")
	}
	members := map[string]json.RawMessage{}
	offsets := map[string]int{}
	for d.More() {
		k, e := d.Token()
		if e != nil {
			return nil, nil, 0, e
		}
		key := k.(string)
		if _, ok := members[key]; ok {
			return nil, nil, 0, fmt.Errorf("duplicate JSON key %q", key)
		}
		var raw json.RawMessage
		if e = d.Decode(&raw); e != nil {
			return nil, nil, 0, e
		}
		members[key] = raw
		offsets[key] = int(d.InputOffset()) - len(raw)
	}
	end := int(d.InputOffset())
	_, e = d.Token()
	return members, offsets, end, e
}

func validateJSON(data []byte) error {
	if !json.Valid(data) {
		return fmt.Errorf("invalid JSON")
	}
	var visit func([]byte) error
	visit = func(value []byte) error {
		switch bytes.TrimSpace(value)[0] {
		case '{':
			m, _, _, e := objectMembers(value)
			if e != nil {
				return e
			}
			for _, k := range slices.Sorted(maps.Keys(m)) {
				if e := visit(m[k]); e != nil {
					return e
				}
			}
		case '[':
			var a []json.RawMessage
			if e := json.Unmarshal(value, &a); e != nil {
				return e
			}
			for _, v := range a {
				if e := visit(v); e != nil {
					return e
				}
			}
		}
		return nil
	}
	return visit(data)
}

func addJSON(data []byte, keys []string, value any) ([]byte, error) {
	members, offsets, end, err := objectMembers(data)
	if err != nil {
		return nil, err
	}
	key := keys[0]
	if old, ok := members[key]; ok {
		if len(keys) == 1 {
			var got any
			if err := json.Unmarshal(old, &got); err != nil {
				return nil, err
			}
			if !reflect.DeepEqual(got, value) {
				return nil, fmt.Errorf("conflicting native key %q", key)
			}
			return data, nil
		}
		sub, err := addJSON(old, keys[1:], value)
		if err != nil {
			return nil, err
		}
		start := offsets[key]
		return bytes.Join([][]byte{data[:start], sub, data[start+len(old):]}, nil), nil
	}
	for i := len(keys) - 1; i >= 1; i-- {
		value = map[string]any{keys[i]: value}
	}
	entry, err := json.Marshal(map[string]any{key: value})
	if err != nil {
		return nil, err
	}
	prefix := ""
	if len(members) > 0 {
		prefix = ","
	}
	return bytes.Join([][]byte{data[:end], []byte(prefix), entry[1 : len(entry)-1], data[end:]}, nil), nil
}

func patchNative(host string, data []byte, absent bool, groups Groups) ([]byte, error) {
	var parsed map[string]any
	if host == "codex" {
		if err := toml.Unmarshal(data, &parsed); err != nil {
			return nil, err
		}
	} else {
		if absent {
			data = []byte("{}\n")
		}
		if err := validateJSON(data); err != nil {
			return nil, err
		}
	}
	if host == "claude" {
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		if err := d.Decode(&parsed); err != nil {
			return nil, err
		}
	}
	group := "plugins"
	if host == "claude" {
		group = "enabledPlugins"
	}
	names := map[string]bool{}
	for key := range groups[group] {
		name, _, _ := strings.Cut(key, "@")
		names[name] = true
	}
	current, _ := parsed[group].(map[string]any)
	for _, key := range slices.Sorted(maps.Keys(current)) {
		name, _, _ := strings.Cut(key, "@")
		if !names[name] || groups[group][key] != nil {
			continue
		}
		value := current[key]
		if host == "codex" {
			table, _ := value.(map[string]any)
			value = table["enabled"]
		}
		if enabled, ok := value.(bool); !ok || enabled {
			return nil, fmt.Errorf("duplicate plugin source %q requires reconciliation", key)
		}
	}
	for _, g := range slices.Sorted(maps.Keys(groups)) {
		if host == "codex" {
			var err error
			data, err = patchCodexGroup(data, parsed, g, groups[g])
			if err != nil {
				return nil, err
			}
			continue
		}
		for _, key := range slices.Sorted(maps.Keys(groups[g])) {
			var err error
			data, err = addJSON(data, []string{g, key}, groups[g][key])
			if err != nil {
				return nil, err
			}
		}
	}

	if host == "codex" {
		parsed = nil
		if err := toml.Unmarshal(data, &parsed); err != nil {
			return nil, err
		}
		for _, g := range slices.Sorted(maps.Keys(groups)) {
			missing, err := missingCodexKeys(parsed, g, groups[g])
			if err != nil {
				return nil, err
			}
			if len(missing) > 0 {
				return nil, fmt.Errorf("missing native key %s.%s after edit", g, missing[0])
			}
		}
	} else if err := validateJSON(data); err != nil {
		return nil, err
	}
	return data, nil
}

// missingCodexKeys checks the exact parent and each owned leaf. Unrelated keys
// in an existing table are outside adoption ownership.
func missingCodexKeys(parsed map[string]any, group string, want map[string]any) ([]string, error) {
	raw, present := parsed[group]
	table, ok := raw.(map[string]any)
	if present && !ok {
		return nil, fmt.Errorf("native %s must be a table", group)
	}
	var missing []string
	for _, key := range slices.Sorted(maps.Keys(want)) {
		fields, ok := want[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid baseline for %s.%s", group, key)
		}
		old, present := table[key]
		if !present {
			missing = append(missing, key)
			continue
		}
		current, _ := old.(map[string]any)
		for _, field := range slices.Sorted(maps.Keys(fields)) {
			if !reflect.DeepEqual(current[field], fields[field]) {
				return nil, fmt.Errorf("conflicting native key %s.%s.%s", group, key, field)
			}
		}
	}
	return missing, nil
}

func patchCodexGroup(data []byte, parsed map[string]any, group string, desired map[string]any) ([]byte, error) {
	missing, err := missingCodexKeys(parsed, group, desired)
	if err != nil || len(missing) == 0 {
		return data, err
	}
	var parser unstable.Parser
	parser.Reset(data)
	for parser.NextExpression() {
		expr := parser.Expression()
		// A top-level inline assignment can only occur before the first header.
		if expr.Kind == unstable.Table || expr.Kind == unstable.ArrayTable {
			break
		}
		if expr.Kind != unstable.KeyValue || expr.Value().Kind != unstable.InlineTable {
			continue
		}
		keys := expr.Key()
		if !keys.Next() || string(keys.Node().Data) != group || !keys.IsLast() {
			continue
		}
		var entries []string
		for _, key := range missing {
			var buf bytes.Buffer
			if err := toml.NewEncoder(&buf).SetTablesInline(true).Encode(map[string]any{key: desired[key]}); err != nil {
				return nil, err
			}
			entries = append(entries, strings.TrimSpace(buf.String()))
		}
		insert := strings.Join(entries, ", ")
		if expr.Value().Child().Valid() {
			insert += ", "
		}
		// The parser marks the opening brace of an inline table.
		at := int(expr.Value().Raw.Offset) + 1
		return bytes.Join([][]byte{data[:at], []byte(insert), data[at:]}, nil), nil
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	var addition strings.Builder
	for _, key := range missing {
		fmt.Fprintf(&addition, "\n[%s.%s]\n", group, strconv.Quote(key))
		fields, err := toml.Marshal(desired[key])
		if err != nil {
			return nil, err
		}
		addition.Write(fields)
	}
	return append(slices.Clone(data), addition.String()...), nil
}
