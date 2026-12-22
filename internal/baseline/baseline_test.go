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
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	release := bundle.Release{Version: version, Repository: "https://github.com/tvproductions/gzglite", Commit: strings.Repeat("a", 40), PayloadSHA256: payload.Digest}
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

func TestVerifyOwnedTestGate(t *testing.T) {
	tr, _ := project(t)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = tr.Root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	put := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(tr.Root, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	remove := func(name string) {
		t.Helper()
		if err := os.Remove(filepath.Join(tr.Root, name)); err != nil {
			t.Fatal(err)
		}
	}
	check := func(t *testing.T, state, diagnostic string) {
		t.Helper()
		before := snapshot(t, tr.Root)
		r, err := Verify(t.Context(), tr)
		if err != nil {
			t.Fatal(err)
		}
		expect(t, r, "test", state)
		if r.HasFindings() != (state == "failed") {
			t.Fatalf("unexpected findings: %+v", r)
		}
		for _, c := range r.Checks {
			if c.Name == "test" && !strings.Contains(c.Message, diagnostic) {
				t.Errorf("expected %q in %q", diagnostic, c.Message)
			}
		}
		if !maps.Equal(before, snapshot(t, tr.Root)) {
			t.Fatal("verify changed checkout or Git bytes")
		}
	}
	git("rm", "-f", "main.go", "probe_test.go")
	// Keep Git's detached maintenance from racing the byte snapshot in this fixture.
	git("-c", "maintenance.auto=false", "-c", "gc.auto=0", "-c", "user.name=Example",
		"-c", "user.email=test@example.invalid", "-c", "commit.gpgSign=false", "commit", "-qm", "bootstrap")
	t.Run("bootstrap", func(t *testing.T) { check(t, "not_applicable", "") })
	put("orchard_test.go", `package orchard
import ("os"; "testing")
func TestBroken(t *testing.T) { t.Fatal("fixture failure with zero process exit") }
func TestMain(m *testing.M) { m.Run(); os.Exit(0) }
`)
	t.Run("bootstrap with a failing untracked test", func(t *testing.T) {
		check(t, "failed", "fixture failure with zero process exit")
	})
	remove("orchard_test.go")
	put("orchard.go", "package orchard\n")
	git("add", "orchard.go")
	t.Run("staged", func(t *testing.T) { check(t, "failed", "no test files") })
	const passing = "package orchard\n\nimport \"testing\"\n\nfunc TestOrchard(t *testing.T) {}\n"
	put("orchard_test.go", passing)
	t.Run("owned", func(t *testing.T) { check(t, "passed", "TestOrchard") })
	put("orchard_test.go", passing+"\nfunc TestBroken(t *testing.T) { t.Fatal(\"broken\") }\n")
	t.Run("mixed", func(t *testing.T) { check(t, "failed", "broken") })
	remove("orchard_test.go")
	t.Run("removed", func(t *testing.T) { check(t, "failed", "no test files") })
	put("orchard_test.go", `package orchard
import "testing"
func TestOrchard(t *testing.T) {
	t.Run("fruit", func(t *testing.T) { t.Skip("skipped") })
}
`)
	t.Run("skipped", func(t *testing.T) { check(t, "failed", "skipped") })
	put("orchard_test.go", `package orchard
import ("flag"; "os"; "testing")
func TestOrchard(t *testing.T) {}
func TestMain(m *testing.M) {
	flag.Parse()
	if err := flag.Set("test.run", "^$"); err != nil { panic(err) }
	os.Exit(m.Run())
}
`)
	t.Run("zero selected", func(t *testing.T) { check(t, "failed", "no tests to run") })
	remove("orchard_test.go")
	put("orchard.go", "//go:build orchard_fixture_disabled\n\npackage orchard\n")
	t.Run("excluded source", func(t *testing.T) { check(t, "failed", "") })
	t.Run("dependency tests are outside the project", func(t *testing.T) {
		dependency := t.TempDir()
		for name, contents := range map[string]string{
			"go.mod":        "module example.invalid/fruit\n\ngo 1.27.5\n",
			"fruit.go":      "package fruit\n",
			"fruit_test.go": "package fruit\n\nimport \"testing\"\n\nfunc TestFruit(t *testing.T) {}\n",
		} {
			if err := os.WriteFile(filepath.Join(dependency, name), []byte(contents), 0644); err != nil {
				t.Fatal(err)
			}
		}
		put("go.mod", fmt.Sprintf("module example.invalid/probe\n\ngo 1.27.5\n\nrequire example.invalid/fruit v0.0.0\n\nreplace example.invalid/fruit => %q\n", filepath.ToSlash(dependency)))
		put("orchard.go", "package orchard\n\nimport _ \"example.invalid/fruit\"\n")
		check(t, "failed", "no test files")
	})

}

func TestOwnedTestOutcome(t *testing.T) {
	const pass = `{"Action":"pass","Package":"orchard","Test":"TestOrchard"}`
	const parent = `{"Action":"pass","Package":"orchard","Test":"TestParent"}`
	const skippedChild = `{"Action":"skip","Package":"orchard","Test":"TestParent/skipped"}`
	for _, tc := range []struct {
		name, stream  string
		pass, invalid bool
	}{
		{name: "package only", stream: `{"Action":"pass","Package":"orchard"}`},
		{name: "test", stream: pass, pass: true},
		{name: "skip", stream: `{"Action":"skip","Package":"orchard","Test":"TestOrchard"}{"Action":"pass","Package":"orchard"}`},
		{name: "fail after pass", stream: pass + `{"Action":"fail","Package":"orchard","Test":"TestBroken"}`},
		{name: "outside module", stream: `{"Action":"pass","Package":"outside","Test":"TestOrchard"}`},
		{name: "truncated", stream: pass + "{", invalid: true},
		{name: "all children skipped", stream: skippedChild + parent},
		{name: "passing child", stream: skippedChild + `{"Action":"pass","Package":"orchard","Test":"TestParent/passed"}` + parent, pass: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := testOutcome([]byte(tc.stream), map[string]bool{"orchard": true})
			if (result.passed && !result.failed) != tc.pass || (err != nil) != tc.invalid {
				t.Fatalf("passed = %v, failed = %v, err = %v", result.passed, result.failed, err)
			}
		})
	}
}
