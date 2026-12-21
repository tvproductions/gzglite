package baseline

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/format"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func project(t *testing.T) (worktree.Tree, string) {
	t.Helper()
	dir := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	t.Setenv("PROBE_MARKER", marker)
	for name, body := range map[string]string{"go.mod": "module example.invalid/probe\n\ngo 1.27.5\n", "main.go": "package main\n\nfunc main() {}\n", "probe_test.go": `package main

import (
 "os"
 "testing"
)

func TestProbe(t *testing.T) {
 if err := os.WriteFile(os.Getenv("PROBE_MARKER"), []byte("ran"), 0600); err != nil { t.Fatal(err) }
 if os.Getenv("PROBE_FAIL") == "yes" { t.Fatal("fixture failure") }
}
`, ".github/workflows/go.yml": "name: fixture\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"git", "init", "-q"}, {"git", "add", "."}} {
		c := exec.Command(args[0], args[1:]...)
		c.Dir = dir
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
	tr, e := worktree.Open(t.Context(), dir)
	if e != nil {
		t.Fatal(e)
	}
	return tr, marker
}

func expect(t *testing.T, r Report, name, state string) {
	t.Helper()
	for _, c := range r.Checks {
		if c.Name == name && c.State == state {
			return
		}
	}
	t.Fatalf("missing %s %s: %+v", name, state, r)
}

func TestBaselineReportsWithoutRunningCode(t *testing.T) {
	tr, marker := project(t)
	before := snapshot(t, tr.Root)
	r, e := Diff(t.Context(), tr)
	if !maps.Equal(before, snapshot(t, tr.Root)) {
		t.Fatal("diff changed checkout or Git bytes")
	}
	if e != nil {
		t.Fatal(e)
	}
	expect(t, r, "module", "matched")
	expect(t, r, "normalization", "gap")
	expect(t, r, "ci-configuration", "matched")
	expect(t, r, "ci-result", "requires_execution")
	if _, e := os.Stat(marker); !os.IsNotExist(e) {
		t.Fatal("unexpected execution", e)
	}
}

func TestVerifyRunsGoAndReportsFailures(t *testing.T) {
	tr, marker := project(t)
	t.Setenv("GOWORK", filepath.Join(tr.Root, "bogus"))
	t.Setenv("GOTOOLCHAIN", "auto")
	r, e := Verify(t.Context(), tr)
	if e != nil {
		t.Fatal(e)
	}
	expect(t, r, "gofmt", "failed")
	expect(t, r, "test", "passed")
	if !supported(r.GoVersion) {
		t.Fatalf("unexpected Go version %s", r.GoVersion)
	}
	var order []string
	for _, check := range r.Checks[len(r.Checks)-6:] {
		order = append(order, check.Name)
	}
	if strings.Join(order, ",") != "gofmt,tidy,mod-verify,vet,test,build" {
		t.Fatalf("order %v", order)
	}
	for _, name := range []string{"tidy", "mod-verify", "vet", "build"} {
		expect(t, r, name, "passed")
	}
	if _, e = os.Stat(marker); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PROBE_FAIL", "yes")
	r, e = Verify(t.Context(), tr)
	if e != nil {
		t.Fatal(e)
	}
	expect(t, r, "test", "failed")
	if err := os.WriteFile(filepath.Join(tr.Root, "go.work"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	r, e = Verify(t.Context(), tr)
	if e != nil {
		t.Fatal(e)
	}
	expect(t, r, "test", "blocked")
}

func TestVerifyToolchainAndNestedModule(t *testing.T) {
	tr, marker := project(t)
	bin := t.TempDir()
	tool := filepath.Join(bin, "fixture-go")
	if runtime.GOOS == "windows" {
		tool += ".exe"
	}
	r, err := verifyWithGo(t.Context(), tr, tool)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r, "toolchain", "blocked")
	expect(t, r, "test", "blocked")
	src := filepath.Join(bin, "main.go")
	if err = os.WriteFile(src, []byte("package main\nfunc main() { println(\"go1.27.4\") }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", tool, src)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	r, err = verifyWithGo(t.Context(), tr, tool)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r, "toolchain", "blocked")
	if r.GoVersion != "go1.27.4" {
		t.Fatal(r)
	}
	if err = os.Mkdir(filepath.Join(tr.Root, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(tr.Root, "nested", "go.mod"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	r, err = Verify(t.Context(), tr)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r, "layout", "gap")
	expect(t, r, "test", "blocked")
	if _, err = os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("unexpected execution", err)
	}
}

func snapshot(t *testing.T, dir string) map[string][32]byte {
	t.Helper()
	files := make(map[string][32]byte)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(p)
		if err == nil {
			files[p] = sha256.Sum256(b)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestVerifyAdoptedModule(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	tr, _ := project(t)
	p := filepath.Join(tr.Root, "probe_test.go")
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	src, err = format.Source(src)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(p, src, 0644); err != nil {
		t.Fatal(err)
	}
	payload, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	release := bundle.Release{Version: "0.1.0", Repository: "https://github.com/tvproductions/gzglite", Commit: strings.Repeat("a", 40), PayloadSHA256: payload.Digest}
	build := func() (change.Plan, error) {
		return adoption.Configure(tr, release, payload, adoption.Selection{Hosts: []string{"codex"}})
	}
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	preview, err := plan.Preview(tr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (change.Engine{Tree: tr}).Apply(t.Context(), preview.Fingerprint, build); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, tr.Root)
	r, err := Verify(t.Context(), tr)
	if err != nil || r.HasFindings() {
		t.Fatalf("%+v %v", r, err)
	}
	expect(t, r, "managed-artifacts", "matched")
	if !maps.Equal(before, snapshot(t, tr.Root)) {
		t.Fatal("verification changed checkout or Git bytes")
	}
	if err = os.WriteFile(filepath.Join(tr.Root, adoption.ReadmePath), bytes.Repeat([]byte("drift"), 3), 0644); err != nil {
		t.Fatal(err)
	}
	r, err = Verify(t.Context(), tr)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r, "managed-artifacts", "gap")
	name := filepath.Join(tr.Root, adoption.ReadmePath)
	if err = os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(name, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err = Diff(t.Context(), tr); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("managed directory: %v", err)
	}
	journal := filepath.Join(tr.GitDir, "gzglite-journal.json")
	if err = os.WriteFile(journal, bytes.Repeat([]byte(" "), metadataLimit+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Diff(t.Context(), tr); err == nil || !strings.Contains(err.Error(), "size limit") {
		t.Fatalf("oversized journal: %v", err)
	}

}

func TestVerifyPreservesActualExecution(t *testing.T) {
	for _, persist := range []bool{false, true} {
		t.Run(fmt.Sprint("persisted-", persist), func(t *testing.T) {
			tr, marker := project(t)
			flags := "-run=^$ -skip=. -list=. -exec=missing-tool -modfile=absent.mod -overlay=absent.json -n"
			if persist {
				file := filepath.Join(t.TempDir(), "env")
				if err := os.WriteFile(file, []byte("GOFLAGS="+flags+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("GOENV", file)
				flags = ""
			}
			t.Setenv("GOFLAGS", flags)
			r, err := Verify(t.Context(), tr)
			if err != nil {
				t.Fatal(err)
			}
			expect(t, r, "test", "passed")
			if _, err := os.Stat(marker); err != nil {
				t.Fatal("skipped adopter test", err)
			}
		})
	}
}

func TestBaselineModuleGrammar(t *testing.T) {
	for _, tc := range []struct {
		module string
		valid  bool
	}{
		{"module (\nexample.invalid/p\n)\ngo 1.27.5\n", true},
		{"module example.invalid/p\nmodule example.invalid/q\ngo 1.27.5\n", false},
		{"module example.invalid/p\ngo 1.27.5\ngo 1.27.6\n", false},
	} {
		if _, ok := moduleVersion(tc.module); ok != tc.valid {
			t.Errorf("module %q valid = %t", tc.module, ok)
		}
	}
}

func TestBaselineRefusesOversizedAndDirectoryArtifacts(t *testing.T) {
	for _, asDir := range []bool{true, false} {
		tr, _ := project(t)
		p := filepath.Join(tr.Root, adoption.LockPath)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if asDir {
			if err := os.Mkdir(p, 0755); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(p, bytes.Repeat([]byte(" "), 5<<20), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := Diff(t.Context(), tr)
		if err == nil || (!strings.Contains(err.Error(), "regular file") && !strings.Contains(err.Error(), "size limit")) {
			t.Errorf("expected bounded file error, got %v", err)
		}
	}
}

func TestVerifyLibraryPackages(t *testing.T) {
	tr, _ := project(t)
	if err := os.Mkdir(filepath.Join(tr.Root, "fruit"), 0755); err != nil {
		t.Fatal(err)
	}
	for path, src := range map[string]string{"main.go": "package orchard\n", "probe_test.go": "package orchard\n", "fruit/fruit.go": "package fruit\n"} {
		if err := os.WriteFile(filepath.Join(tr.Root, path), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Verify(t.Context(), tr)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r, "build", "passed")
}
