package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/release"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestCandidateArchiveNamesAndContents(t *testing.T) {
	t.Chdir("../..")
	out := filepath.Join(t.TempDir(), "dist")
	m := release.Manifest{Tag: "v0.2.7", Version: "0.2.7", Commit: "fixture", TagObject: "fixture-tag"}
	if e := writeAssets(out, m, func(target string) ([]byte, error) { return []byte(target), nil }); e != nil {
		t.Fatal(e)
	}
	verifyArchives(t, out, m, true)
	repeat := filepath.Join(t.TempDir(), "dist")
	if e := writeAssets(repeat, m, func(target string) ([]byte, error) { return []byte(target), nil }); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(read(t, filepath.Join(out, "SHA256SUMS")), read(t, filepath.Join(repeat, "SHA256SUMS"))) {
		t.Fatal("unstable output")
	}
}

func verifyArchives(t *testing.T, out string, m release.Manifest, fixture bool) (release.Asset, string) {
	var row release.Asset
	var binary string
	var got release.Manifest
	if e := json.Unmarshal(read(t, filepath.Join(out, "release-manifest.json")), &got); e != nil {
		t.Fatal(e)
	}
	prefix := "gzglite_" + m.Version + "_"
	names := []string{prefix + "darwin_arm64.tar.gz", prefix + "linux_amd64.tar.gz", prefix + "windows_amd64.zip"}
	if got.TagObject != m.TagObject || got.Commit != m.Commit || len(got.Assets) != 3 || got.Version != m.Version || got.Tag != m.Tag || got.PayloadSHA256 != m.PayloadSHA256 || got.HistorySHA256 != m.HistorySHA256 || got.GoPatch != m.GoPatch {
		t.Fatal(got)
	}
	docs, e := notices(m.Version)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.HasPrefix(read(t, filepath.Join(out, "release-notes.md")), []byte("# GZ Go Lite "+m.Version+"\n")) || !bytes.HasPrefix(docs[0].data, []byte("# Install GZ Go Lite "+m.Version+"\n")) {
		t.Fatal("release notes differ")
	}
	var sums string
	for i, n := range append(names, "release-manifest.json", "release-notes.md") {
		b := read(t, filepath.Join(out, n))
		hash := fmt.Sprintf("%x", sha256.Sum256(b))
		sums += hash + "  " + n + "\n"
		if i >= 3 {
			continue
		}
		target := []string{"darwin/arm64", "linux/amd64", "windows/amd64"}[i]
		if got.Assets[i] != (release.Asset{Filename: n, Target: target, SHA256: hash}) {
			t.Fatal(got)
		}
		exe := "gzglite"
		if i == 2 {
			exe += ".exe"
		}
		members := archiveMembers(t, b, exe)
		for _, doc := range docs {
			if members[doc.name] != string(doc.data) {
				t.Fatalf("%s: %s differs", n, doc.name)
			}
		}
		if target == runtime.GOOS+"/"+runtime.GOARCH {
			row = got.Assets[i]
			binary = members[exe]
		}
		if fixture && members[exe] != target || members[exe] == "" || len(members) != 7 {
			t.Fatal(n, len(members))
		}
		for _, file := range []string{"README.md", "GZ-Lite-LICENSE", "GZ-Lite-NOTICE", "go-toml-LICENSE", "x-mod-LICENSE", "Go-LICENSE"} {
			if members[file] == "" {
				t.Fatal(file)
			}
		}
	}
	if !slices.Equal(read(t, filepath.Join(out, "SHA256SUMS")), []byte(sums)) {
		t.Fatal(sums)
	}
	return row, binary
}

func TestCandidateRequiresCleanDirectAnnotatedTag(t *testing.T) {
	if runtime.Version() != "go"+patch {
		t.Skip("requires publisher patch")
	}
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		if strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			t.Setenv(key, "")
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Chdir(t.TempDir())
	run := func(args ...string) {
		if _, e := git(append([]string{"-c", "user.name=Example", "-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false"}, args...)...); e != nil {
			t.Fatal(e)
		}
	}
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	tag := "v" + version
	run("init", "-q")
	run("commit", "--allow-empty", "-qm", "one")
	run("tag", tag)
	if _, e := candidate(tag); e == nil || !strings.Contains(e.Error(), "annotated") {
		t.Fatal(e)
	}
	run("tag", "-fa", tag, "-m", "test")
	run("commit", "--allow-empty", "-qm", "two")
	if _, e := candidate(tag); e == nil || !strings.Contains(e.Error(), "directly") {
		t.Fatal(e)
	}
	if e := os.WriteFile("dirty", nil, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := candidate(tag); e == nil || !strings.Contains(e.Error(), "clean") {
		t.Fatal(e)
	}
}

func TestReleaseBuildDefaults(t *testing.T) {
	t.Setenv("GOAMD64", "v4")
	t.Setenv("GOARM64", "v8.5")
	t.Setenv("GOEXPERIMENT", "invalid")
	for _, tc := range []struct{ system, arch, key, want string }{{"darwin", "arm64", "GOARM64", "v8.0"}, {"linux", "amd64", "GOAMD64", "v1"}, {"windows", "amd64", "GOAMD64", "v1"}} {
		cmd := exec.Command("go", "env", tc.key, "GOEXPERIMENT", "CGO_ENABLED")
		cmd.Env = buildEnvironment(tc.system, tc.arch)
		out, err := cmd.CombinedOutput()
		if err != nil || strings.ReplaceAll(string(out), "\r", "") != tc.want+"\n\n0\n" {
			t.Fatalf("%s: %q %v", tc.system, out, err)
		}
	}
}

func archiveMembers(t *testing.T, b []byte, exe string) map[string]string {
	t.Helper()
	members := map[string]string{}
	add := func(name string, r io.Reader) {
		data, e := io.ReadAll(r)
		if e != nil || len(data) == 0 || members[name] != "" {
			t.Fatal(name, e)
		}
		members[name] = string(data)
	}
	if exe == "gzglite.exe" {
		z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			t.Fatal(e)
		}
		for _, f := range z.File {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			add(f.Name, r)
			r.Close()
		}
	} else {
		g, e := gzip.NewReader(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		tr := tar.NewReader(g)
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			if e != nil || h.Name == exe && h.Mode != 0755 {
				t.Fatal(h, e)
			}
			add(h.Name, tr)
		}
		g.Close()
	}
	return members
}
