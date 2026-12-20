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
			for _, field := range slices.Sorted(maps.Keys(table)) {
				if field != "source" && field != "autoUpdate" {
					return nil, fmt.Errorf("unowned legacy catalog field %s.%s", m.market, field)
				}
			}
			if auto, exists := table["autoUpdate"]; exists && auto != false {
				return nil, fmt.Errorf("conflicting legacy catalog %s.autoUpdate", m.market)
			}
			if len(nested) != 3 || nested["source"] != "git" {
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

type claudeOverlay map[string]map[string]any

func parseClaudeOverlay(data []byte) (claudeOverlay, error) {
	doc, e := parseNative("claude", data)
	if e != nil {
		return nil, e
	}
	if doc == nil {
		return nil, fmt.Errorf("expected settings object")
	}
	overlay := claudeOverlay{}
	for _, group := range []string{"enabledPlugins", "extraKnownMarketplaces"} {
		raw, exists := doc[group]
		if !exists {
			continue
		}
		entries, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid local settings group %s", group)
		}
		overlay[group] = entries
	}
	return overlay, nil
}

func (o claudeOverlay) legacyEvidence(m migration) (bool, error) {
	if raw, ok := o["extraKnownMarketplaces"][m.market]; ok {
		entry, _ := raw.(map[string]any)
		source, _ := entry["source"].(map[string]any)
		url, _ := source["url"].(string)
		ref, _ := source["ref"].(string)
		if source["source"] != "git" || strings.TrimSuffix(url, ".git") != strings.TrimSuffix(m.origin, ".git") || !strings.EqualFold(ref, m.revision) {
			return false, fmt.Errorf("conflicting local legacy marketplace %s", m.market)
		}
		return true, nil
	}
	for identity, active := range o["enabledPlugins"] {
		if strings.HasSuffix(identity, "@"+m.market) && active != false {
			return true, nil
		}
	}
	return false, nil
}

func (m migration) checkClaudeOverlay(overlay claudeOverlay, want Groups) error {
	names := map[string]bool{}
	for identity := range want["enabledPlugins"] {
		name, _, _ := strings.Cut(identity, "@")
		names[name] = true
	}
	for _, group := range []string{"enabledPlugins", "extraKnownMarketplaces"} {
		entries := overlay[group]
		for _, key := range slices.Sorted(maps.Keys(entries)) {
			value := entries[key]
			if expected, owned := want[group][key]; owned {
				if !reflect.DeepEqual(expected, value) {
					return fmt.Errorf("conflicting local %s.%s", group, key)
				}
				continue
			}
			if group == "enabledPlugins" {
				name, source, _ := strings.Cut(key, "@")
				if (source == m.market || names[name]) && value != false {
					return fmt.Errorf("duplicate local plugin %s", key)
				}
			}
		}
	}
	return nil
}
