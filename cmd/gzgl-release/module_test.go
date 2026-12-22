package main

import (
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

const modulePath = "github.com/tvproductions/gzglite"

// TestTaggedModule serves just the private candidate from a file proxy.
// Dependencies are downloaded normally and authenticated by Go.
func TestTaggedModule(t *testing.T) {
	if os.Getenv("GZGLITE_TEST_MODULE") != "1" {
		t.Skip("requires isolated tagged checkout on Linux or macOS")
	}
	t.Chdir("../..")
	version, e := bundle.Version()
	if e != nil {
		t.Fatal(e)
	}
	m, e := candidate("v" + version)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	base := filepath.Join(root, "proxy", modulePath, "@v")
	if e = os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	stamp, e := git("show", "-s", "--format=%cI", m.Commit)
	if e != nil {
		t.Fatal(e)
	}
	for name, data := range map[string][]byte{
		"list":          []byte(m.Tag + "\n"),
		m.Tag + ".mod":  read(t, "go.mod"),
		m.Tag + ".info": []byte(`{"Version":"` + m.Tag + `","Time":"` + stamp + `"}`),
	} {
		if e = os.WriteFile(filepath.Join(base, name), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	file, e := os.Create(filepath.Join(base, m.Tag+".zip"))
	if e != nil {
		t.Fatal(e)
	}
	if e = zip.CreateFromVCS(file, module.Version{Path: modulePath, Version: m.Tag}, ".", m.Commit, ""); e != nil {
		t.Fatal(e)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	// Only dependencies from the checked-out go.mod and go.sum enter this
	// cache before the versioned install. Do not consult the public candidate.
	for _, args := range [][]string{{"mod", "download"}, {"mod", "verify"}} {
		cmd := exec.Command("go", args...)
		cmd.Env = append(moduleEnvironment(root), "GOPROXY=https://proxy.golang.org")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(string(b), err)
		}
	}
	t.Chdir(root)
	out, e := installCandidate(root, filepath.Join(root, "proxy"), m.Tag)
	if e != nil {
		t.Fatal(e, string(out))
	}
	b, e := exec.Command(filepath.Join(root, "bin", "gzglite"), "version", "--json").Output()
	var id bundle.Release
	if e != nil || json.Unmarshal(b, &id) != nil || id != (bundle.Release{Version: m.Version, Repository: "https://" + modulePath, PayloadSHA256: m.PayloadSHA256}) {
		t.Fatal(e, string(b))
	}
	t.Log(string(b))
	// A successful previous install in the parent must not mask a missing proxy.
	t.Setenv("GOMODCACHE", filepath.Join(root, "mod"))
	t.Setenv("GOBIN", filepath.Join(root, "bin"))
	t.Run("without-candidate", TestMissingCandidateFailsLocally)
}

func moduleEnvironment(root string) []string {
	return append(os.Environ(), "GOENV=off", "GOFLAGS=-modcacherw", "GOWORK=off", "GOTOOLCHAIN=local",
		"GOPRIVATE=", "GONOPROXY=none", "GONOSUMDB=none", "GOSUMDB=sum.golang.org", "GOVCS=*:off",
		"GOPATH="+filepath.Join(root, "go"), "GOMODCACHE="+filepath.Join(root, "mod"), "GOBIN="+filepath.Join(root, "bin"))
}

func installCandidate(root, proxy, tag string) ([]byte, error) {
	filePath := filepath.ToSlash(proxy)
	if filepath.VolumeName(proxy) != "" {
		filePath = "/" + filePath
	}
	local := url.URL{Scheme: "file", Path: filePath}
	cmd := exec.Command("go", "install", modulePath+"/cmd/gzglite@"+tag)
	cmd.Env = append(moduleEnvironment(root), "GOPROXY="+local.String(), "GONOSUMDB="+modulePath)
	return cmd.CombinedOutput()
}

func TestMissingCandidateFailsLocally(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	env := filepath.Join(root, "goenv")
	if err := os.WriteFile(env, []byte("GOPROXY=direct\nGOPRIVATE=*\nGONOPROXY=*\nGOFLAGS=-invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", env)
	t.Setenv("GOPRIVATE", "*")
	t.Setenv("GONOPROXY", "*")
	t.Setenv("GOVCS", "*:off")
	t.Setenv("GOPROXY", "direct")
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing")
	out, err := installCandidate(root, missing, "v"+version)
	if err == nil || !strings.Contains(string(out), "missing") || !strings.Contains(string(out), "v"+version+".info") {
		t.Fatalf("expected local proxy miss: %s %v", out, err)
	}
}
