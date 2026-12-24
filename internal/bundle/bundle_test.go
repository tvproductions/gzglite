package bundle

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPinnedPayload(t *testing.T) {
	payload, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	want := []Component{
		{Name: "superpowers", Repository: "https://github.com/obra/superpowers", Release: "v7.1.0", Revision: "522986dabe61efd8bee711a6ffe30df679cf6195", Status: "released; selected independently of deferred Backplane", EnabledByDefault: true},
		{Name: "superpowers-backplane", Repository: "https://github.com/tvproductions/superpowers-backplane", Release: "v0.4.0", Revision: "0963ecd460cce3219bbb7100bab9c068025871b6", Status: "released; deferred, adoption and host acceptance incomplete"},
		{Name: "gz-skills", Repository: "https://github.com/tvproductions/gz-skills", Release: "v0.17.0", Revision: "c0ea24b8c21627cdbe87d011f99d03a4a42ce698", Status: "released", EnabledByDefault: true},
	}
	if !reflect.DeepEqual(payload.Components, want) {
		t.Fatalf("components = %+v, want %+v", payload.Components, want)
	}

	const historySHA = "5cc7308b920e658a61a11e2e4e43055daee5cc3a7117033b124655120b2cdc52"
	if got := fmt.Sprintf("%x", sha256.Sum256(payload.History)); got != historySHA || payload.HistorySHA256 != historySHA {
		t.Fatalf("history SHA-256 = %s (reported %s), want %s", got, payload.HistorySHA256, historySHA)
	}
	for path, expected := range map[string]string{
		"schemas/release-history.schema.json": "6f7ae9d7847bd27454a8867894726493ed3f47c38a29a66ce7776f6cb58da353",
		"schemas/skill-lock.schema.json":      "7b9ff01ade521b23abfa856ffff4c92bd167274064f691fb75c733c6a561b32f",
	} {
		data, err := fs.ReadFile(payload.Files, path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != expected {
			t.Fatalf("%s SHA-256 = %s, want %s", path, got, expected)
		}
	}

	generated, err := ManifestBytes()
	if err != nil {
		t.Fatal(err)
	}
	checkGenerated(t, ManifestPath, generated)
	var manifest struct {
		PayloadSHA256 string `json:"payload_sha256"`
		Files         []struct {
			Path   string `json:"path"`
			SHA256 string `json:"sha256"`
		} `json:"files"`
	}
	if err := json.Unmarshal(generated, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.PayloadSHA256 != payload.Digest || len(payload.Digest) != 64 {
		t.Fatalf("manifest identity = %q, embedded identity = %q", manifest.PayloadSHA256, payload.Digest)
	}
	wantPaths := []string{"bundle.json", "managed/AGENTS-gzglite.MD", "managed/README.md", "release_history.json", "schemas/release-history.schema.json", "schemas/skill-lock.schema.json"}
	var paths []string
	for _, file := range manifest.Files {
		paths = append(paths, file.Path)
		data, err := fs.ReadFile(payload.Files, file.Path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != file.SHA256 {
			t.Fatalf("%s manifest digest = %s, want %s", file.Path, file.SHA256, got)
		}
	}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("manifest paths = %v, want %v", paths, wantPaths)
	}
}

func TestNativeCatalogs(t *testing.T) {
	files, err := CatalogFiles()
	if err != nil {
		t.Fatal(err)
	}
	for path, field := range map[string]string{
		".agents/plugins/marketplace.json": "ref",
		".claude-plugin/marketplace.json":  "sha",
	} {
		data := files[path]
		checkGenerated(t, path, data)
		var catalog struct {
			Name    string `json:"name"`
			Plugins []struct {
				Name   string          `json:"name"`
				Source json.RawMessage `json:"source"`
			} `json:"plugins"`
		}
		if err := json.Unmarshal(data, &catalog); err != nil {
			t.Fatal(err)
		}
		if catalog.Name != "gzglite-"+strings.ReplaceAll(bundleVersion(t), ".", "-") || len(catalog.Plugins) != 4 {
			t.Fatalf("%s marketplace = %q; plugins = %v", path, catalog.Name, catalog.Plugins)
		}
		revisions := map[string]string{
			"superpowers":           "522986dabe61efd8bee711a6ffe30df679cf6195",
			"superpowers-backplane": "0963ecd460cce3219bbb7100bab9c068025871b6",
			"gz-skills":             "c0ea24b8c21627cdbe87d011f99d03a4a42ce698",
		}
		for _, plugin := range catalog.Plugins {
			if plugin.Name == "gzglite" {
				var local string
				if field == "ref" {
					var source map[string]string
					if err := json.Unmarshal(plugin.Source, &source); err != nil {
						t.Fatal(err)
					}
					if source["source"] != "local" {
						t.Fatalf("%s local source = %v", path, source)
					}
					local = source["path"]
				} else if err := json.Unmarshal(plugin.Source, &local); err != nil {
					t.Fatal(err)
				}
				if local != "./plugins/gzglite" {
					t.Fatalf("%s gzglite source path = %q", path, local)
				}
				continue
			}
			var source map[string]string
			if err := json.Unmarshal(plugin.Source, &source); err != nil {
				t.Fatal(err)
			}
			if want := revisions[plugin.Name]; want == "" || source[field] != want || source["source"] != "url" {
				t.Fatalf("%s %s source = %v, want %s %s", path, plugin.Name, source, field, want)
			}
			delete(revisions, plugin.Name)
		}
		if len(revisions) != 0 {
			t.Fatalf("%s omitted plugins %v", path, revisions)
		}
	}
	for _, host := range []string{".codex-plugin", ".claude-plugin"} {
		path := "plugins/gzglite/" + host + "/plugin.json"
		data := files[path]
		checkGenerated(t, path, data)
		var descriptor struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			Skills  string `json:"skills"`
		}
		if err := json.Unmarshal(data, &descriptor); err != nil {
			t.Fatal(err)
		}
		if descriptor.Name != "gzglite" || descriptor.Version != bundleVersion(t) {
			t.Fatalf("%s descriptor = %+v", path, descriptor)
		}
		skillDir := descriptor.Skills
		if host == ".claude-plugin" && skillDir == "" {
			skillDir = "./skills/"
		}
		if _, err := os.Stat(filepath.Join("..", "..", "plugins", "gzglite", skillDir, "gzgl-update", "SKILL.md")); err != nil {
			t.Fatal(err)
		}
	}
}

func checkGenerated(t *testing.T, path string, data []byte) {
	t.Helper()
	actual, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, data) {
		t.Fatalf("%s differs from generated bytes", path)
	}
}

func TestSourceReleaseRef(t *testing.T) {
	release, err := buildIdentity("v"+bundleVersion(t), "", "")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := ManifestBytes()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		reference   string
		badManifest bool
		lightweight bool
		want        string
	}{
		{name: "annotated matching tag", reference: "tagged"},
		{name: "missing ref", want: "requires --release-ref"},
		{name: "short ref", reference: "abc", want: "full Git commit"},
		{name: "wrong commit", reference: strings.Repeat("a", 40), want: "resolves to"},
		{name: "wrong manifest", reference: "tagged", badManifest: true, want: "payload manifest"},
		{name: "lightweight tag", reference: "tagged", lightweight: true, want: "annotated tag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository := t.TempDir()
			ref := tc.reference
			var commit string
			if ref == "tagged" || len(ref) == 40 {
				data := manifest
				if tc.badManifest {
					data = bytes.Replace(manifest, []byte("managed/README.md"), []byte("managed/changed.md"), 1)
				}
				commit = tagFixture(t, repository, data, tc.lightweight)
				if ref == "tagged" {
					ref = commit
				}
			}
			got, err := resolveRelease(t.Context(), release, ref, repository)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("resolution = %+v, %v, want error containing %q", got, err, tc.want)
				}
				return
			}
			want := Release{Version: bundleVersion(t), Repository: "https://github.com/tvproductions/gzglite", Commit: commit, PayloadSHA256: release.PayloadSHA256}
			if err != nil || got != want {
				t.Fatalf("resolution = %+v, %v, want %+v", got, err, want)
			}
		})
	}

	t.Run("development build", func(t *testing.T) {
		got, err := ResolveRelease(t.Context(), strings.Repeat("a", 40))
		if err == nil || !strings.Contains(err.Error(), "development build") {
			t.Fatalf("resolution = %+v, %v, want refusal of unversioned build", got, err)
		}
	})

	t.Run("archive build", func(t *testing.T) {
		commit := strings.Repeat("a", 40)
		archive, err := buildIdentity("(devel)", "v"+bundleVersion(t), commit)
		if err != nil {
			t.Fatal(err)
		}
		got, err := resolveRelease(t.Context(), archive, "", t.TempDir())
		if err != nil || got.Commit != commit || got.Version != bundleVersion(t) || got.PayloadSHA256 != release.PayloadSHA256 {
			t.Fatalf("archive resolution = %+v, %v", got, err)
		}
		if got, err := resolveRelease(t.Context(), archive, strings.Repeat("b", 40), t.TempDir()); err == nil {
			t.Fatalf("conflicting archive ref accepted: %+v", got)
		}
	})
}

func tagFixture(t *testing.T, repository string, manifest []byte, lightweight bool) string {
	t.Helper()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = repository
		cmd.Env = gitEnvironment()
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--template=")
	git("config", "user.name", "Fixture Author")
	git("config", "user.email", "fixture@example.invalid")
	path := filepath.Join(repository, filepath.FromSlash(ManifestPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "--", ManifestPath)
	git("commit", "-qm", "Invented release payload")
	if lightweight {
		git("tag", "v"+bundleVersion(t))
	} else {
		git("tag", "-a", "v"+bundleVersion(t), "-m", "Invented release")
	}
	return git("rev-parse", "HEAD")
}

func bundleVersion(t *testing.T) string {
	t.Helper()
	version, err := Version()
	if err != nil {
		t.Fatal(err)
	}
	return version
}
