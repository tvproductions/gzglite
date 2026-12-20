package adoption

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

func parseNative(host string, b []byte) (map[string]any, error) {
	var doc map[string]any
	if host == "codex" {
		err := toml.Unmarshal(b, &doc)
		return doc, err
	}
	if err := validateJSON(b); err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	err := d.Decode(&doc)
	return doc, err
}

// Remove only historical identities attributable to the recorded catalog.
// Reject changed sources and unknown attributes before dropping an entry.
func (m migration) stripNative(host string, data []byte) ([]byte, error) {
	group, plugins := "marketplaces", "plugins"

	if host == "claude" {
		group, plugins = "extraKnownMarketplaces", "enabledPlugins"
	}
	expected, err := parseNative(host, data)
	if err != nil {
		return nil, err
	}
	catalogs, _ := expected[group].(map[string]any)
	catalog, owned := catalogs[m.market]
	entries, _ := expected[plugins].(map[string]any)
	keys := map[string]map[string]bool{group: {}, plugins: {}}
	if owned {
		table, _ := catalog.(map[string]any)
		var source, ref any
		if host == "codex" {
			if len(table) != 3 || table["source_type"] != "git" {
				return nil, fmt.Errorf("conflicting legacy catalog %s", m.market)
			}
			source, ref = table["source"], table["ref"]
		} else {
			nested, _ := table["source"].(map[string]any)
			if len(table) > 2 || len(nested) != 3 || nested["source"] != "git" || table["autoUpdate"] != nil && table["autoUpdate"] != false {
				return nil, fmt.Errorf("conflicting legacy catalog %s", m.market)
			}
			source, ref = nested["url"], nested["ref"]
		}
		url, _ := source.(string)
		if strings.TrimSuffix(url, ".git") != strings.TrimSuffix(m.origin, ".git") || !strings.EqualFold(fmt.Sprint(ref), m.revision) {
			return nil, fmt.Errorf("conflicting legacy catalog identity %s", m.market)
		}
		keys[group][m.market] = true
		delete(catalogs, m.market)
	}
	for _, key := range slices.Sorted(maps.Keys(entries)) {
		name, cat, _ := strings.Cut(key, "@")
		if cat != m.market {
			continue
		}
		if !owned || !m.components[name] {
			return nil, fmt.Errorf("unattributed legacy plugin %s", key)
		}
		value := entries[key]
		if host == "codex" {
			table, _ := value.(map[string]any)
			if len(table) != 1 {
				return nil, fmt.Errorf("conflicting legacy plugin fields %s", key)
			}
			value = table["enabled"]
		}
		if _, ok := value.(bool); !ok {
			return nil, fmt.Errorf("invalid legacy plugin %s", key)
		}
		keys[plugins][key] = true
		delete(entries, key)
	}
	if !owned {
		return data, nil
	}
	if host == "claude" {
		for _, g := range []string{group, plugins} {
			for _, k := range slices.Sorted(maps.Keys(keys[g])) {
				data, err = dropJSONEntry(data, g, k)
				if err != nil {
					return nil, err
				}
			}
		}
	} else {
		var out bytes.Buffer
		drop := false
		for _, line := range bytes.SplitAfter(data, []byte("\n")) {
			trim := bytes.TrimSpace(line)
			if bytes.HasPrefix(trim, []byte("[")) {
				drop = false
				var header map[string]map[string]any
				if toml.Unmarshal(line, &header) == nil {
					for g, table := range header {
						for k := range table {
							if keys[g][k] {
								drop = true
							}
						}
					}
				}
			}
			if !drop || len(trim) == 0 || trim[0] == '#' {
				out.Write(line)
			} else if at := bytes.IndexByte(line, '#'); at >= 0 {
				// Canonical owned field values have no embedded hash character.
				out.Write(line[at:])
			}
		}
		data = out.Bytes()
	}
	got, err := parseNative(host, data)
	if err != nil {
		return nil, err
	}
	if host == "codex" {
		for _, g := range []string{group, plugins} {
			if t, ok := expected[g].(map[string]any); ok && len(t) == 0 && got[g] == nil {
				delete(expected, g)
			}
		}
	}
	if !reflect.DeepEqual(got, expected) {
		return nil, fmt.Errorf("legacy %s settings require scoped reconciliation", host)
	}
	return data, nil
}

func dropJSONEntry(data []byte, group, key string) ([]byte, error) {
	root, offset, _, err := objectMembers(data)
	if err != nil {
		return nil, err
	}
	sub := root[group]
	d := json.NewDecoder(bytes.NewReader(sub))
	if _, err = d.Token(); err != nil {
		return nil, err
	}
	first := true
	for d.More() {
		start := int(d.InputOffset())
		k, e := d.Token()
		if e != nil {
			return nil, e
		}
		var v json.RawMessage
		if e = d.Decode(&v); e != nil {
			return nil, e
		}
		if k == key {
			end := int(d.InputOffset())
			if first && d.More() {
				comma := bytes.IndexByte(sub[end:], ',')
				end += comma + 1
			}
			at := offset[group]
			return bytes.Join([][]byte{data[:at+start], data[at+end:]}, nil), nil
		}
		first = false
	}
	return nil, fmt.Errorf("missing legacy JSON key %s", key)
}
