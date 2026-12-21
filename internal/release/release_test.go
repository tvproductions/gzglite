package release

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
)

func TestReleaseRejectsUnqualifiedOrMismatchedAssets(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(args, string(out), err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--template=")
	git("config", "user.name", "Example")
	git("config", "user.email", "example@example.invalid")
	git("remote", "add", "origin", "https://github.com/tvproductions/gzglite.git")
	for _, dir := range []string{"plugins", ".agents/plugins", ".claude-plugin", "internal/bundle/payload"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS("../../"+dir)); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path string, data []byte) {
		if err := os.WriteFile(filepath.Join(root, path), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	manifest, err := bundle.ManifestBytes()
	if err != nil {
		t.Fatal(err)
	}
	write(bundle.ManifestPath, manifest)
	write("go.mod", []byte("module github.com/tvproductions/gzglite\n\ngo 1.27.5\n"))
	git("add", ".")
	git("commit", "-qm", "candidate")
	git("tag", "-a", "v0.1.0", "-m", "candidate")
	payload, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: "0.1.0", Tag: "v0.1.0", TagObject: git("rev-parse", "v0.1.0"), Commit: git("rev-parse", "HEAD"), GoPatch: "1.27.5", PayloadSHA256: payload.Digest, HistorySHA256: payload.HistorySHA256}
	build := bundle.Release{Version: m.Version, Repository: "https://github.com/tvproductions/gzglite", Commit: m.Commit, PayloadSHA256: m.PayloadSHA256}
	if err := os.Mkdir(filepath.Join(root, "dist"), 0755); err != nil {
		t.Fatal(err)
	}
	public := map[string][]byte{}
	put := func(name string, data []byte) { write("dist/"+name, data); public[name] = data }
	encode := func(v any) []byte {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var sums string
	var rows []Observation
	for _, target := range []string{"darwin/arm64", "linux/amd64", "windows/amd64"} {
		name := "gzglite_0.1.0_" + strings.ReplaceAll(target, "/", "_") + ".tar.gz"
		if target == "windows/amd64" {
			name = "gzglite_0.1.0_windows_amd64.zip"
		}
		data := []byte("example-" + target)
		put(name, data)
		sha := fmt.Sprintf("%x", sha256.Sum256(data))
		sums += sha + "  " + name + "\n"
		m.Assets = append(m.Assets, Asset{name, target, sha})
		for _, kind := range []string{"installed", "adopter", "codex", "claude"} {
			rows = append(rows, Observation{Target: target, SHA256: sha, Kind: kind, Environment: "test 1", Evidence: "example/" + target + "/" + kind, Result: "pass", Identity: build})
		}
	}
	put("release-manifest.json", encode(m))
	put("release-notes.md", []byte("Example"))
	for _, name := range []string{"release-manifest.json", "release-notes.md"} {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(public[name]), name)
	}
	put("SHA256SUMS", []byte(sums))
	write("dist/qualification.json", encode(rows))
	reader := func(_ context.Context, path string) ([]byte, error) {
		switch path {
		case "/git/ref/tags/v0.1.0":
			return encode(map[string]any{"object": map[string]string{"type": "tag", "sha": m.TagObject}}), nil
		case "/releases/tags/v0.1.0":
			var assets []map[string]string
			for name := range public {
				assets = append(assets, map[string]string{"name": name})
			}
			return encode(map[string]any{"tag_name": m.Tag, "assets": assets}), nil
		}
		return public[filepath.Base(path)], nil
	}
	expect := func(want string) {
		t.Helper()
		report, err := check(t.Context(), root, build, reader)
		if report.Published != (want == "") {
			t.Errorf("published = %t on %q", report.Published, want)
		}
		if err != nil || want == "" && len(report.Findings) > 0 || want != "" && !strings.Contains(string(encode(report.Findings)), want) {
			t.Fatalf("want %q got %+v %v", want, report, err)
		}
	}
	expect("")
	public["SHA256SUMS"] = []byte("incorrect")
	expect("published")
	public["SHA256SUMS"] = []byte(sums)
	m.TagObject = strings.Repeat("3", 40)
	expect("public tag")
	m.TagObject = git("rev-parse", "v0.1.0")
	rows[3].SHA256 = rows[4].SHA256
	write("dist/qualification.json", encode(rows))
	expect("darwin/arm64 claude")
	rows[3].SHA256 = rows[0].SHA256
	write("dist/qualification.json", encode(rows[:11]))
	expect("qualification")
	write("dist/qualification.json", encode(rows))
	write("dist/"+m.Assets[0].Filename, []byte("other"))
	expect("archive")
	write("dist/"+m.Assets[0].Filename, public[m.Assets[0].Filename])
	m.Assets[0].Filename = "../unexpected"
	write("dist/release-manifest.json", encode(m))
	expect("archive")
	write("dist/release-manifest.json", public["release-manifest.json"])
	git("remote", "set-url", "origin", "https://example.invalid/gzglite.git")
	expect("publisher origin")
	git("remote", "set-url", "origin", build.Repository)
	build.Commit = strings.Repeat("1", 40)
	expect("build")
	build.Commit = m.Commit
	git("tag", "-f", "v0.1.0")
	expect("tag")
}
