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
			for _, v := range m {
				if e := visit(v); e != nil {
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
		for _, key := range slices.Sorted(maps.Keys(groups[g])) {
			value := groups[g][key]
			if host == "claude" {
				var err error
				data, err = addJSON(data, []string{g, key}, value)
				if err != nil {
					return nil, err
				}
				continue
			}
			table, _ := parsed[g].(map[string]any)
			if old, ok := table[key]; ok {
				current, _ := old.(map[string]any)
				fields, ok := value.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("invalid baseline for %s.%s", g, key)
				}
				for k, v := range fields {
					if !reflect.DeepEqual(current[k], v) {
						return nil, fmt.Errorf("conflicting native key %s.%s.%s", g, key, k)
					}
				}
				continue
			}
			var addition strings.Builder
			fmt.Fprintf(&addition, "\n[%s.%s]\n", g, strconv.Quote(key))
			fields, err := toml.Marshal(value)
			if err != nil {
				return nil, err
			}
			addition.Write(fields)
			data = append(slices.Clone(data), addition.String()...)
		}
	}
	if host == "codex" {
		parsed = nil
		if err := toml.Unmarshal(data, &parsed); err != nil {
			return nil, err
		}
	} else if err := validateJSON(data); err != nil {
		return nil, err
	}
	return data, nil
}
