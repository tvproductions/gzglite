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
	"github.com/tvproductions/gzglite/internal/worktree"
)

func TestReleaseRejectsUnqualifiedOrMismatchedAssets(t *testing.T) {
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	tag := "v" + version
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
	write("CHANGELOG.md", []byte("## "+version+" - 2026-12-22\n- Test candidate\n"))
	git("add", ".")
	git("commit", "-qm", "candidate")
	git("tag", "-a", tag, "-m", "candidate")
	payload, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: version, Tag: tag, TagObject: git("rev-parse", tag), Commit: git("rev-parse", "HEAD"), GoPatch: "1.27.5", PayloadSHA256: payload.Digest, HistorySHA256: payload.HistorySHA256}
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
	if err := os.Mkdir(filepath.Join(root, "dist", "evidence"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"darwin/arm64", "linux/amd64", "windows/amd64"} {
		name := "gzglite_" + version + "_" + strings.ReplaceAll(target, "/", "_") + ".tar.gz"
		if target == "windows/amd64" {
			name = "gzglite_" + version + "_windows_amd64.zip"
		}
		data := []byte("example-" + target)
		put(name, data)
		sha := fmt.Sprintf("%x", sha256.Sum256(data))
		sums += sha + "  " + name + "\n"
		m.Assets = append(m.Assets, Asset{name, target, sha})
		for _, kind := range []string{"installed", "adopter", "codex", "claude"} {
			osName, arch, _ := strings.Cut(target, "/")
			env := Environment{OS: osName, Arch: arch, OSRelease: "example 1.2", Shell: "bash", ShellVersion: "5.1"}
			if osName == "windows" {
				env.Shell = "pwsh"
			}
			if kind == "installed" || kind == "adopter" {
				env.Runner = map[string]string{"darwin": "macos-15", "linux": "ubuntu-24.04", "windows": "windows-2025"}[osName]
			} else {
				env.Host = kind
				env.HostVersion = "example 1.2"
			}
			evidence := osName + "-" + kind + ".txt"
			record := []byte("invented fixture " + evidence)
			write("dist/evidence/"+evidence, record)
			rows = append(rows, Observation{Target: target, SHA256: sha, Kind: kind, Environment: env, Evidence: evidence, EvidenceSHA256: fmt.Sprintf("%x", sha256.Sum256(record)), TagObject: m.TagObject, Result: "pass", Identity: build})
		}
	}
	archiveSums := sums
	put("release-manifest.json", encode(m))
	put("release-notes.md", []byte("Example"))
	for _, name := range []string{"release-manifest.json", "release-notes.md"} {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(public[name]), name)
	}
	put("SHA256SUMS", []byte(sums))
	write("dist/qualification.json", encode(rows))
	var calls int
	reader := func(_ context.Context, path string) ([]byte, error) {
		calls++
		switch path {
		case "https://api.github.com/repos/tvproductions/gzglite/git/ref/tags/" + tag:
			return encode(map[string]any{"object": map[string]string{"type": "tag", "sha": m.TagObject}}), nil
		case "https://api.github.com/repos/tvproductions/gzglite/releases/tags/" + tag:
			var assets []map[string]string
			for name := range public {
				assets = append(assets, map[string]string{"name": name})
			}
			return encode(map[string]any{"tag_name": m.Tag, "assets": assets}), nil
		}
		for name, data := range public {
			if path == "https://github.com/tvproductions/gzglite/releases/download/"+tag+"/"+name {
				return data, nil
			}
		}
		t.Fatalf("unexpected public request %q", path)
		return nil, nil
	}
	expect := func(want string) {
		t.Helper()
		calls = 0
		report, err := check(t.Context(), root, build, reader)
		if want != "" && want != "published" && want != "public tag" && calls != 0 {
			t.Fatalf("blocked local candidate made %d calls", calls)
		}
		if want == "" && calls != 8 {
			t.Fatalf("expected eight public reads, got %d", calls)
		}
		if report.Published != (want == "") {
			t.Errorf("published = %t on %q", report.Published, want)
		}
		if err != nil || want == "" && len(report.Findings) > 0 || want != "" && !strings.Contains(string(encode(report.Findings)), want) {
			t.Fatalf("want %q got %+v %v", want, report, err)
		}
	}
	var hosted []Observation
	for _, row := range rows {
		if row.Kind == "installed" || row.Kind == "adopter" {
			hosted = append(hosted, row)
		}
	}
	write("dist/qualification.json", encode(hosted))
	expect("")
	write("dist/qualification.json", encode(rows))
	expect("")
	public["SHA256SUMS"] = []byte("incorrect")
	expect("published")
	public["SHA256SUMS"] = []byte(sums)
	m.TagObject = strings.Repeat("3", 40)
	expect("public tag")
	m.TagObject = git("rev-parse", tag)
	original := rows[1]
	rows[1].Environment.Runner = "ubuntu-24.04"
	write("dist/qualification.json", encode(rows))
	expect("darwin/arm64 adopter")
	rows[1].Environment = original.Environment
	rows[1].Result = "fail"
	write("dist/qualification.json", encode(rows))
	expect("darwin/arm64 adopter")
	rows[1] = original
	write("dist/qualification.json", encode(rows))
	write("dist/evidence/"+original.Evidence, []byte("changed"))
	expect("darwin/arm64 adopter")
	if err := os.Remove(filepath.Join(root, "dist", "evidence", original.Evidence)); err != nil {
		t.Fatal(err)
	}
	expect("darwin/arm64 adopter")
	write("dist/evidence/"+original.Evidence, []byte("invented fixture "+original.Evidence))
	rows[1].SHA256 = rows[4].SHA256
	write("dist/qualification.json", encode(rows))
	expect("darwin/arm64 adopter")
	rows[1] = original
	write("dist/qualification.json", encode(hosted[:5]))
	expect("qualification")
	duplicates := append([]Observation{hosted[0]}, hosted[:5]...)
	write("dist/qualification.json", encode(duplicates))
	expect("windows/amd64 adopter")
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
	git("tag", "-f", "-a", tag, "-m", "replacement")
	m.TagObject = git("rev-parse", tag)
	put("release-manifest.json", encode(m))
	sums = archiveSums
	for _, name := range []string{"release-manifest.json", "release-notes.md"} {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(public[name]), name)
	}
	put("SHA256SUMS", []byte(sums))
	expect("qualification")
	git("tag", "-f", tag)
	expect("tag")
}

func TestReleaseRejectsWrongEnvironment(t *testing.T) {
	good := Environment{OS: "windows", Arch: "amd64", OSRelease: "2025", Shell: "pwsh", ShellVersion: "7.5", Runner: "windows-2025"}
	for _, edit := range []func(*Environment){
		func(e *Environment) { e.OS = "linux" }, func(e *Environment) { e.Arch = "arm64" },
		func(e *Environment) { e.OSRelease = "" }, func(e *Environment) { e.Shell = "bash" },
		func(e *Environment) { e.ShellVersion = "" }, func(e *Environment) { e.Runner = "ubuntu-24.04" },
	} {
		bad := good
		edit(&bad)
		if bad.matches("windows/amd64", "installed") {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestReleaseEvidenceStaysInPrivateDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dist", "evidence"), 0755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	record := []byte("example")
	for _, file := range []string{"dist/outside", "dist/evidence/inside", "dist/evidence/empty"} {
		data := record
		if file == "dist/evidence/empty" {
			data = []byte(" ")
		}
		if err := dir.WriteFile(file, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	row := Observation{EvidenceSHA256: fmt.Sprintf("%x", sha256.Sum256(record))}
	for _, name := range []string{"../outside", "..\\outside", "inside", "empty"} {
		row.Evidence = name
		if name == "empty" {
			row.EvidenceSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(" ")))
		}
		if row.retained(dir) != (name == "inside") {
			t.Errorf("wrong result for %s", name)
		}
	}
	if err := dir.Symlink("inside", "dist/evidence/link"); err == nil {
		row.Evidence = "link"
		row.EvidenceSHA256 = fmt.Sprintf("%x", sha256.Sum256(record))
		if row.retained(dir) {
			t.Error("accepted evidence symlink")
		}
	}
}

func TestCandidateTaggedChangelog(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"dated", "## 0.2.0 - 2026-12-22\n\n- Verify installed Go tests.\n", true},
		{"crlf", "## 0.2.0 - 2026-12-22\r\n\r\n- Verify installed Go tests.\r\n", true},
		{"missing", "", false},
		{"undated", "## 0.2.0\n- New verifier\n", false},
		{"wrong version", "## 0.1.0 - 2026-12-22\n- New verifier\n", false},
		{"invalid date", "## 0.2.0 - 2026-02-29\n- New verifier\n", false},
		{"duplicate", "## 0.2.0 - 2026-12-22\nFirst\n## 0.2.0 - 2026-12-23\nSecond\n", false},
		{"fenced", "```markdown\n## 0.2.0 - 2026-12-22\n- Example\n```\n", false},
		{"commented out", "<!--\n## 0.2.0 - 2026-12-22\n- Future notes\n-->\n", false},
		{"comment only", "## 0.2.0 - 2026-12-22\n<!-- TODO -->\n", false},
		{"separate section", "## 0.2.0 - 2026-12-22\n\n# Older releases\nOther text\n", false},
		{"empty release", "## 0.2.0 - 2026-12-22\n\n### Added\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkChangelog([]byte(tc.text), "0.2.0"); (err == nil) != tc.valid {
				t.Fatalf("changelog guard returned %v", err)
			}
		})
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Example", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false"}, args...)...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	git("init", "-q")
	git("commit", "--allow-empty", "-qm", "candidate with missing changelog")
	git("-c", "tag.gpgSign=false", "tag", "-a", "v0.2.0", "-m", "fixture")
	tree, err := worktree.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte("## 0.2.0 - 2026-12-22\n- Owned test gate\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := CheckTaggedChangelog(t.Context(), tree, "0.2.0"); err == nil {
		t.Fatal("a worktree changelog rescued the candidate tag")
	}
	if err := CheckTaggedChangelog(t.Context(), tree, "0.1.0"); err != nil {
		t.Fatal("historical version predates the required entry", err)
	}
}
