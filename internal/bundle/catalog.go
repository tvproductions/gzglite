package bundle

type catalogPlugin struct {
	Name        string            `json:"name"`
	Source      any               `json:"source"`
	Policy      map[string]string `json:"policy,omitempty"`
	Category    string            `json:"category,omitempty"`
	Description string            `json:"description,omitempty"`
}

type catalog struct {
	Name        string            `json:"name"`
	Interface   map[string]string `json:"interface,omitempty"`
	Owner       map[string]string `json:"owner,omitempty"`
	Description string            `json:"description,omitempty"`
	Plugins     []catalogPlugin   `json:"plugins"`
}

type pluginDescriptor struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Author      map[string]string `json:"author"`
	Homepage    string            `json:"homepage"`
	Repository  string            `json:"repository"`
	Skills      string            `json:"skills,omitempty"`
	Interface   map[string]any    `json:"interface,omitempty"`
}

// CatalogFiles renders publisher-relative native catalogs and plugin descriptors.
func CatalogFiles() (map[string][]byte, error) {
	d, err := readDefinition()
	if err != nil {
		return nil, err
	}
	const displayName = "GZ Go Lite"
	const category = "Developer Tools"
	sourcePath := "./plugins/" + d.Name
	policy := map[string]string{"installation": "AVAILABLE", "authentication": "ON_USE"}
	codex := catalog{
		Name: d.marketplace(), Interface: map[string]string{"displayName": displayName + " development stack"},
		Plugins: []catalogPlugin{{
			Name: d.Name, Source: map[string]string{"source": "local", "path": sourcePath},
			Policy: policy, Category: category,
		}},
	}
	claude := catalog{
		Name: d.marketplace(), Owner: map[string]string{"name": d.Owner},
		Description: "Pinned Go Lite development stack.",
		Plugins:     []catalogPlugin{{Name: d.Name, Source: sourcePath, Description: d.Description}},
	}
	for _, c := range d.Components {
		url := c.Repository + ".git"
		codex.Plugins = append(codex.Plugins, catalogPlugin{
			Name: c.Name, Source: map[string]string{"source": "url", "url": url, "ref": c.Revision},
			Policy: policy, Category: category,
		})
		claude.Plugins = append(claude.Plugins, catalogPlugin{
			Name: c.Name, Source: map[string]string{"source": "url", "url": url, "sha": c.Revision},
			Description: c.Status,
		})
	}
	claudePlugin := pluginDescriptor{
		Name: d.Name, Version: d.Version, Description: d.Description,
		Author:   map[string]string{"name": d.Owner, "url": "https://github.com/" + d.Owner},
		Homepage: d.Repository, Repository: d.Repository,
	}
	codexPlugin := claudePlugin
	codexPlugin.Skills = "./skills/"
	codexPlugin.Interface = map[string]any{
		"displayName": displayName, "shortDescription": d.Description,
		"longDescription": "Preview changes to your GZ Go Lite adoption and apply the reviewed fingerprint.",
		"developerName":   d.Owner, "category": category, "capabilities": []string{"Interactive"},
	}
	pluginPath := "plugins/" + d.Name
	files := make(map[string][]byte)
	for path, document := range map[string]any{
		".agents/plugins/marketplace.json":         codex,
		".claude-plugin/marketplace.json":          claude,
		pluginPath + "/.codex-plugin/plugin.json":  codexPlugin,
		pluginPath + "/.claude-plugin/plugin.json": claudePlugin,
	} {
		files[path], err = marshalDocument(document)
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}
