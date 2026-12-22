// Package bundle supplies the embedded adoption data and Go Lite release identity.
package bundle

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"golang.org/x/mod/semver"
)

//go:embed payload
var assets embed.FS

// ManifestPath is the committed identity of the embedded adoption payload.
const ManifestPath = "internal/bundle/payload.manifest.json"

// Component describes one pinned, separately owned plugin.
type Component struct {
	Name             string `json:"name"`
	Repository       string `json:"repository"`
	Release          string `json:"release"`
	Revision         string `json:"revision"`
	Status           string `json:"status"`
	EnabledByDefault bool   `json:"enabled_by_default"`
}

// Payload contains the adoption files and their immutable identity.
type Payload struct {
	Components    []Component
	Marketplace   string
	Digest        string
	Files         fs.FS
	History       []byte
	HistorySHA256 string
}

type definition struct {
	Name        string      `json:"name"`
	Version     string      `json:"version"`
	Repository  string      `json:"repository"`
	Owner       string      `json:"owner"`
	Description string      `json:"description"`
	Components  []Component `json:"components"`
	History     struct {
		SHA256 string `json:"sha256"`
	} `json:"history"`
}

func (d definition) marketplace() string {
	return d.Name + "-" + strings.ReplaceAll(d.Version, ".", "-")
}

func readDefinition() (definition, error) {
	data, err := assets.ReadFile("payload/bundle.json")
	if err != nil {
		return definition{}, err
	}
	var d definition
	if err := json.Unmarshal(data, &d); err != nil {
		return definition{}, fmt.Errorf("decode embedded bundle definition: %w", err)
	}
	return d, nil
}

// Version returns the release version declared by the embedded bundle.
func Version() (string, error) {
	d, err := readDefinition()
	if err != nil {
		return "", err
	}
	tag := "v" + d.Version
	if semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" {
		return "", fmt.Errorf("invalid bundle release version %q", d.Version)
	}
	return d.Version, nil
}

// Embedded loads the pinned data from the executable.
func Embedded() (Payload, error) {
	d, err := readDefinition()
	if err != nil {
		return Payload{}, err
	}
	files, err := fs.Sub(assets, "payload")
	if err != nil {
		return Payload{}, err
	}
	history, err := fs.ReadFile(files, "release_history.json")
	if err != nil {
		return Payload{}, err
	}
	historyDigest := sha256Hex(history)
	if historyDigest != d.History.SHA256 {
		return Payload{}, fmt.Errorf("embedded release history SHA-256 = %s, want %s", historyDigest, d.History.SHA256)
	}
	manifest, err := manifestFor(files)
	if err != nil {
		return Payload{}, err
	}
	return Payload{
		Components: d.Components, Marketplace: d.marketplace(), Digest: manifest.PayloadSHA256,
		Files: files, History: history, HistorySHA256: historyDigest,
	}, nil
}

type manifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type payloadManifest struct {
	SchemaVersion int             `json:"schema_version"`
	Files         []manifestEntry `json:"files"`
	PayloadSHA256 string          `json:"payload_sha256"`
}

func manifestFor(files fs.FS) (payloadManifest, error) {
	var entries []manifestEntry
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		entries = append(entries, manifestEntry{Path: path, SHA256: sha256Hex(data)})
		return nil
	})
	if err != nil {
		return payloadManifest{}, err
	}
	slices.SortFunc(entries, func(a, b manifestEntry) int {
		return strings.Compare(a.Path, b.Path)
	})
	// The payload digest is the SHA-256 of the compact JSON file list.
	identity, err := json.Marshal(entries)
	if err != nil {
		return payloadManifest{}, err
	}
	return payloadManifest{SchemaVersion: 1, Files: entries, PayloadSHA256: sha256Hex(identity)}, nil
}

// ManifestBytes renders the committed manifest from the embedded files.
func ManifestBytes() ([]byte, error) {
	files, err := fs.Sub(assets, "payload")
	if err != nil {
		return nil, err
	}
	manifest, err := manifestFor(files)
	if err != nil {
		return nil, err
	}
	return marshalDocument(manifest)
}

func sha256Hex(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func marshalDocument(document any) ([]byte, error) {
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
