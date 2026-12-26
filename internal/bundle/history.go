package bundle

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"golang.org/x/mod/semver"
)

// LookupCatalog verifies a historical release against the embedded publisher.
// It returns only the metadata needed for activation, never installation files.
func LookupCatalog(ctx context.Context, host, version string) (Release, Payload, error) {
	d, err := readDefinition()
	if err != nil {
		return Release{}, Payload{}, err
	}
	return lookupCatalog(ctx, host, version, d.Repository)
}

func lookupCatalog(ctx context.Context, host, version, repository string) (Release, Payload, error) {
	var r Release
	var p Payload
	tag := "v" + version
	path := map[string]string{"claude": ".claude-plugin/marketplace.json", "codex": ".agents/plugins/marketplace.json"}[host]
	if path == "" || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" {
		return r, p, fmt.Errorf("invalid host or release version")
	}
	dir, err := os.MkdirTemp("", "gzglite-catalog-*")
	if err != nil {
		return r, p, err
	}
	defer os.RemoveAll(dir)
	commit, err := fetchTag(ctx, dir, repository, tag)
	if err != nil {
		return r, p, err
	}
	read := func(name string) ([]byte, error) {
		return gitOutput(ctx, dir, gitEnvironment(), "cat-file", "blob", commit+":"+name)
	}
	raw, err := read(ManifestPath)
	if err != nil {
		return r, p, err
	}
	var manifest payloadManifest
	if json.Unmarshal(raw, &manifest) != nil || manifest.SchemaVersion != 1 {
		return r, p, fmt.Errorf("invalid %s manifest", tag)
	}
	list, err := json.Marshal(manifest.Files)
	if err != nil || sha256Hex(list) != manifest.PayloadSHA256 {
		return r, p, fmt.Errorf("invalid %s manifest digest", tag)
	}
	data, err := read("internal/bundle/payload/bundle.json")
	if err != nil {
		return r, p, err
	}
	var def definition
	base, err := readDefinition()
	if err != nil {
		return r, p, err
	}
	if json.Unmarshal(data, &def) != nil || def.Version != version || def.Repository != base.Repository || def.Name != base.Name {
		return r, p, fmt.Errorf("wrong publisher or definition for %s", tag)
	}
	digest := ""
	for _, entry := range manifest.Files {
		if entry.Path == "bundle.json" {
			if digest != "" {
				return r, p, fmt.Errorf("duplicate bundle definition")
			}
			digest = entry.SHA256
		}
	}
	if digest != sha256Hex(data) {
		return r, p, fmt.Errorf("wrong bundle definition digest for %s", tag)
	}
	data, err = read(path)
	if err != nil {
		return r, p, err
	}
	var market catalog
	if json.Unmarshal(data, &market) != nil || market.Name != def.marketplace() {
		return r, p, fmt.Errorf("invalid %s catalog for %s", host, tag)
	}
	var source any = "./plugins/" + def.Name
	if host == "codex" {
		source = map[string]any{"source": "local", "path": source}
	}
	count := 0
	for _, plugin := range market.Plugins {
		if plugin.Name == def.Name {
			if !reflect.DeepEqual(plugin.Source, source) {
				return r, p, fmt.Errorf("unexpected %s plugin path", host)
			}
			count++
		}
	}
	if count != 1 {
		return r, p, fmt.Errorf("expected one %s update plugin", host)
	}
	r = Release{Version: version, Repository: def.Repository, Commit: commit, PayloadSHA256: manifest.PayloadSHA256}
	p = Payload{Components: def.Components, Marketplace: market.Name, Digest: manifest.PayloadSHA256}
	return r, p, nil
}
