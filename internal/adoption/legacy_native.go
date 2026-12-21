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
	"github.com/pelletier/go-toml/v2/unstable"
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
	return removeNativeKeys(host, data, expected, keys)
}

func removeNativeKeys(host string, data []byte, expected map[string]any, keys map[string]map[string]bool) ([]byte, error) {
	var err error
	if host == "claude" {
		for _, g := range slices.Sorted(maps.Keys(keys)) {
			for _, k := range slices.Sorted(maps.Keys(keys[g])) {
				data, err = dropJSONEntry(data, g, k)
				if err != nil {
					return nil, err
				}
			}
		}
	} else {
		data, err = removeInlineCodexKeys(data, keys)
		if err != nil {
			return nil, err
		}
		data, err = removeCodexExpressions(data, keys)
		if err != nil {
			return nil, err
		}
	}
	got, err := parseNative(host, data)
	if err != nil {
		return nil, err
	}
	if host == "codex" {
		for _, g := range slices.Sorted(maps.Keys(keys)) {
			if t, ok := expected[g].(map[string]any); ok && len(t) == 0 && got[g] == nil {
				delete(expected, g)
			}
		}
	}
	if !reflect.DeepEqual(got, expected) {
		return nil, fmt.Errorf("%s settings require scoped reconciliation", host)
	}
	return data, nil
}

// Resolve headers and dotted assignments against the current table before
// removing their source ranges. Keep all bytes outside the owned expressions.
func removeCodexExpressions(data []byte, keys map[string]map[string]bool) ([]byte, error) {
	var parser unstable.Parser
	parser.KeepComments = true
	parser.Reset(data)
	var out bytes.Buffer
	var table []string
	copied := 0
	for parser.NextExpression() {
		expr := parser.Expression()
		if expr.Kind == unstable.Comment {
			continue
		}
		header := expr.Kind == unstable.Table || expr.Kind == unstable.ArrayTable
		path := slices.Clone(table)
		if header {
			path = nil
		}
		var first, last unstable.Range
		for it := expr.Key(); it.Next(); {
			if first.Length == 0 {
				first = it.Node().Raw
			}
			last = it.Node().Raw
			path = append(path, string(it.Node().Data))
		}
		if header {
			table = path
		}
		if len(path) < 2 || !keys[path[0]][path[1]] {
			continue
		}
		start, end := int(expr.Raw.Offset), int(expr.Raw.Offset+expr.Raw.Length)
		if header {
			// Header nodes expose key ranges. The enclosing brackets lie
			// directly outside the key with optional horizontal whitespace.
			start = int(first.Offset)
			for start > 0 && (data[start-1] == ' ' || data[start-1] == '\t') {
				start--
			}
			end = int(last.Offset + last.Length)
			for end < len(data) && (data[end] == ' ' || data[end] == '\t') {
				end++
			}
			brackets := 1
			if expr.Kind == unstable.ArrayTable {
				brackets = 2
			}
			start -= brackets
			end += brackets
		}
		out.Write(data[copied:start])
		if !header {
			writeCodexComments(&out, expr.Value())
		}
		copied = end
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	out.Write(data[copied:])
	return out.Bytes(), nil
}

// Nested inline-table comments lie inside their assignment's source range.
// End each retained comment before the rest of the document resumes.
func writeCodexComments(out *bytes.Buffer, node *unstable.Node) {
	if node.Kind == unstable.Comment {
		out.Write(node.Data)
		out.WriteByte('\n')
	}
	for it := node.Children(); it.Next(); {
		writeCodexComments(out, it.Node())
	}
}

// Remove selected members of root inline tables using their assignment ranges.
// Keep adjacent siblings and verify the entire postimage in removeNativeKeys.
func removeInlineCodexKeys(data []byte, keys map[string]map[string]bool) ([]byte, error) {
	var parser unstable.Parser
	parser.Reset(data)
	type span struct{ start, end int }
	var removals []span
	for parser.NextExpression() {
		expr := parser.Expression()
		if expr.Kind != unstable.KeyValue {
			break
		}
		group := expr.Key()
		if !group.Next() || !group.IsLast() || expr.Value().Kind != unstable.InlineTable {
			continue
		}
		owned := keys[string(group.Node().Data)]
		for it := expr.Value().Children(); it.Next(); {
			child := it.Node()
			if child.Kind != unstable.KeyValue {
				continue
			}
			k := child.Key()
			if !k.Next() || !k.IsLast() || !owned[string(k.Node().Data)] {
				continue
			}
			start, end := int(child.Raw.Offset), int(child.Raw.Offset+child.Raw.Length)
			if bytes.Contains(data[start:end], []byte("#")) {
				return nil, fmt.Errorf("cannot safely retire commented inline entry %s", k.Node().Data)
			}
			for end < len(data) && (data[end] == ' ' || data[end] == '\t' || data[end] == '\r' || data[end] == '\n') {
				end++
			}
			if end >= len(data) || data[end] != ',' && data[end] != '}' {
				return nil, fmt.Errorf("cannot safely retire inline entry %s", k.Node().Data)
			}
			removals = append(removals, span{start, end})
		}
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	for _, r := range slices.Backward(removals) {
		if data[r.end] == ',' {
			r.end++
		} else {
			prev := bytes.TrimRight(data[:r.start], " \t\r\n")
			if len(prev) > 0 && prev[len(prev)-1] == ',' {
				r.start = len(prev) - 1
			}
		}
		data = bytes.Join([][]byte{data[:r.start], data[r.end:]}, nil)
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

func (overlay claudeOverlay) check(retired string, want Groups) error {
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
				if (retired != "" && source == retired || names[name]) && value != false {
					return fmt.Errorf("duplicate local plugin %s", key)
				}
			}
		}
	}
	return nil
}
