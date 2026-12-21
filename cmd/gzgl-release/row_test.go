package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/release"
)

// TestCandidateRow runs only in a dispatched candidate job. No host records
// are created here. A test failure leaves the row incomplete.
func TestCandidateRow(t *testing.T) {
	dir := os.Getenv("GZGLITE_CANDIDATE")
	if dir == "" {
		t.Skip("requires workflow artifacts")
	}
	t.Chdir("../..")
	env := release.Environment{OS: runtime.GOOS, Arch: runtime.GOARCH, OSRelease: os.Getenv("OBSERVED_OS"), Shell: os.Getenv("OBSERVED_SHELL"), ShellVersion: os.Getenv("OBSERVED_VERSION"), Runner: os.Getenv("MATRIX_RUNNER")}
	target := env.OS + "/" + env.Arch
	runner := map[string]string{"windows/amd64": "windows-2025", "darwin/arm64": "macos-15", "linux/amd64": "ubuntu-24.04"}[target]
	shell := "bash"
	if runtime.GOOS == "windows" {
		shell = "pwsh"
	}
	if runner == "" || env.Runner != runner || env.Shell != shell || env.OSRelease == "" || env.ShellVersion == "" || os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Fatal(env)
	}
	m, e := candidate("v" + version)
	if e != nil {
		t.Fatal(e)
	}
	if m.Commit != os.Getenv("GITHUB_SHA") {
		t.Fatal("wrong checkout")
	}
	a, binary := verifyArchives(t, dir, m, false)
	exe := filepath.Join(t.TempDir(), "gzglite")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if e = os.WriteFile(exe, []byte(binary), 0755); e != nil {
		t.Fatal(e)
	}
	b, e := exec.Command(exe, "version", "--json").Output()
	var id bundle.Release
	if e != nil || json.Unmarshal(b, &id) != nil || id != (bundle.Release{Version: m.Version, Repository: "https://github.com/tvproductions/gzglite", Commit: m.Commit, PayloadSHA256: m.PayloadSHA256}) || !strings.Contains(string(b), `"go_version":"go`+patch+`"`) {
		t.Fatal(string(b), e)
	}
	t.Setenv("GZGLITE_TEST_BINARY", exe)
	t.Setenv("GZGLITE_PINNED_FETCH", "1")
	out := filepath.Join(filepath.Dir(dir), "observations")
	if e = os.Mkdir(out, 0700); e != nil {
		t.Fatal(e)
	}
	var rows []release.Observation
	for _, kind := range []string{"installed", "adopter"} {
		pattern := "^TestInstalledCLI$"
		if kind == "adopter" {
			pattern = "^TestInstalledAdopterScenarios$"
		}
		cmd := exec.Command("go", "test", "-count=1", "-mod=readonly", "-v", "-run", pattern, "./internal/qualification")
		log, e := cmd.CombinedOutput()
		if e != nil || !strings.Contains(string(log), "--- PASS: "+strings.Trim(pattern, "^$")+" (") || strings.Contains(string(log), "--- SKIP:") {
			t.Fatal(string(log), e)
		}
		if kind == "adopter" {
			if os.Getenv("GZGLITE_FIXTURE_CI") != "1" || !strings.Contains(string(log), "fixture CI "+os.Getenv("GITHUB_REPOSITORY")+"/actions/runs/"+os.Getenv("GITHUB_RUN_ID")+"/attempts/"+os.Getenv("GITHUB_RUN_ATTEMPT")+" ") {
				t.Fatal("missing configured consumer CI observation")
			}
			// Deterministic fault injection stays in package tests, outside the executable.
			tests, e := exec.Command("go", "test", "-count=1", "-mod=readonly", "-v", "./internal/change", "./internal/adoption", "./internal/settings", "./internal/baseline").CombinedOutput()
			if e != nil {
				t.Fatal(string(tests), e)
			}
			log = append(log, tests...)
		}
		name := runner + "-" + kind + ".log"
		if e = os.WriteFile(filepath.Join(out, name), log, 0600); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, release.Observation{Target: a.Target, SHA256: a.SHA256, TagObject: m.TagObject, Kind: kind, Environment: env, Evidence: name, EvidenceSHA256: fmt.Sprintf("%x", sha256.Sum256(log)), Result: "pass", Identity: id})
	}
	data, e := json.MarshalIndent(rows, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, runner+".json"), data, 0600); e != nil {
		t.Fatal(e)
	}
}
