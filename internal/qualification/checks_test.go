package qualification

import (
	"crypto/sha256"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func (f fixture) applicationTest() string {
	t := f.T
	marker := filepath.Join(t.TempDir(), "ran")
	t.Setenv("PROBE_MARKER", marker)
	test, e := format.Source([]byte(`package orchard
import("os";"testing")
func TestOrchard(t *testing.T){
 if err:=os.WriteFile(os.Getenv("PROBE_MARKER"),[]byte("ran"),0600);err!=nil{t.Fatal(err)}
 if Apples!=3{t.Fatal(Apples)}
}`))
	if e != nil {
		t.Fatal(e)
	}
	f.put("fruit_test.go", string(test))
	return marker
}

func checkGo(t *testing.T) {
	f := project(t)
	marker := f.applicationTest()
	f.put("cmd/pick/main.go", "package main\n\nfunc main() {}\n")
	f.put(".github/workflows/test.yml", "name: orchard\n")
	f.git("add", ".")
	before := f.git("status", "--porcelain")
	report := f.run(1, "baseline", "diff", "--project", ".")
	for _, s := range []string{`"ci-configuration","state":"matched"`, `"ci-result","state":"requires_execution"`, `"native-discovery","state":"requires_execution"`} {
		if !strings.Contains(report, s) {
			t.Fatal(report)
		}
	}
	if _, e := os.Stat(marker); !os.IsNotExist(e) || before != f.git("status", "--porcelain") {
		t.Fatal("assessment executed or wrote")
	}
	f.run(0, "verify", "--project", ".")
	if b, e := os.ReadFile(marker); e != nil || string(b) != "ran" {
		t.Fatal(e)
	}
	f.put("fruit.go", "package orchard\nconst Apples=4\n")
	report = f.run(1, "verify", "--project", ".")
	for _, s := range []string{`"gofmt","state":"failed"`, `"test","state":"failed"`} {
		if !strings.Contains(report, s) {
			t.Fatal(report)
		}
	}
	f.run(0, "portability", "--root", ".")
	index := f.git("show", ":fruit.go")
	checkout := strings.ReplaceAll(index, "\n", "\r\n")
	f.put("fruit.go", checkout)
	if checkout == index || strings.Contains(index, "\r") {
		t.Fatal("expected LF index")
	}
	f.run(0, "portability", "--root", ".")
	if f.read("fruit.go") != checkout || f.git("show", ":fruit.go") != index {
		t.Fatal("checkout-only CRLF changed")
	}
	f.git("-c", "core.autocrlf=false", "add", "fruit.go")
	f.run(1, "portability", "--root", ".")
	f.run(2, "portability", "--root", ".", "--path", "../")
	if f.read("fruit.go") != checkout {
		t.Fatal("changed input")
	}
}

func checkSettings(t *testing.T) {
	f := project(t)
	f.run(0, "project-settings", "initialize", "--project", ".")
	for range 2 {
		f.run(0, "project-settings", "select", "--project", ".", "--profile", "lite")
	}
	f.run(2, "project-settings", "select", "--project", ".", "--profile", "invalid")
	f.put(".gz-skills/settings.json", "{}")
	f.run(2, "project-settings", "inspect", "--project", ".")
}

func checkVendor(t *testing.T) {
	f := project(t)
	src := project(t)
	src.put("skills/orchard/SKILL.md", "---\nname: orchard\nmetadata:\n  govzero-version: 1.0.0\n---\n")
	src.git("add", ".")
	src.git("-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture")
	args := []string{"vendor", "install", "--source", src.root, "--project", ".", "--all"}
	f.interruptVendor(src, false)
	f.apply(args...)
	src.put("skills/orchard/new.md", "new")
	src.git("add", ".")
	src.git("-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "-qm", "update")
	f.interruptVendor(src, true)
	f.run(0, "vendor", "status", "--lock", "gz-skills.lock.json")
	if !strings.Contains(f.read("gz-skills.lock.json"), strings.TrimSpace(src.git("rev-parse", "HEAD^"))) {
		t.Fatal("wrong source")
	}
	path := ".agents/skills/orchard/SKILL.md"
	f.put(path, "local")
	f.run(1, "vendor", "status", "--lock", "gz-skills.lock.json")
	f.run(1, "vendor", "update", "--lock", "gz-skills.lock.json", "--source", src.root)
	if f.read(path) != "local" {
		t.Fatal("lost edit")
	}
}

func (f fixture) switchSource() {
	f.interruptSwitch()
	args := []string{"freshen", "--project", ".", "--skill-source", "vendor", "--skill", "gzs-project-setup"}
	f.apply(args...)
	f.adopted()
	for _, dir := range []string{".agents", ".claude"} {
		if f.read(dir+"/skills/gzs-project-setup/SKILL.md") == "" {
			f.Fatal("empty skill")
		}
	}
	f.run(0, "vendor", "status", "--lock", "gz-skills.lock.json")
	f.run(1, "freshen", "--project", ".", "--skill-source", "native")
	f.run(0, "freshen", "--project", ".")
}

// Include both the staged tree and actual checkout bytes. A module without
// dependencies must also remain free of an untracked go.sum.
func (f fixture) snapshot(stage string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "index %s", f.git("write-tree"))
	for name := range strings.SplitSeq(f.git("ls-files", "-z"), "\x00") {
		if name != "" {
			fmt.Fprintf(&b, "%s %x\n", name, sha256.Sum256([]byte(f.read(name))))
		}
	}
	if _, err := os.Lstat(filepath.Join(f.root, "go.sum")); !os.IsNotExist(err) {
		f.Fatal("unexpected go.sum", err)
	}
	b.WriteString("go.sum absent")
	f.Logf("%s\n%s", stage, b.String())
	return b.String()
}

func (f fixture) verifyConsumer() {
	marker := f.applicationTest()
	f.put(".github/workflows/test.yml", "name: orchard\non: push\njobs:\n  test:\n    runs-on: ubuntu-24.04\n    steps:\n      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1\n      - run: go test -count=1 ./...\n")
	f.git("add", ".")
	before := f.snapshot("before verify")
	report := f.run(0, "verify", "--project", ".")
	for _, want := range []string{`"managed-artifacts","state":"matched"`, `"ci-configuration","state":"matched"`, `"ci-result","state":"requires_execution"`, `"test","state":"passed"`, `"build","state":"passed"`} {
		if !strings.Contains(report, want) {
			f.Fatal(report)
		}
	}
	if b, e := os.ReadFile(marker); e != nil || string(b) != "ran" {
		f.Fatal("application test did not execute", e)
	}
	if f.snapshot("after verify") != before {
		f.Fatal("verify changed consumer")
	}
	if os.Getenv("GZGLITE_FIXTURE_CI") != "1" {
		f.Log("offline rehearsal, no fixture CI observation")
		return
	}
	run, attempt := os.Getenv("GITHUB_RUN_ID"), os.Getenv("GITHUB_RUN_ATTEMPT")
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("GITHUB_EVENT_NAME") != "workflow_dispatch" || run == "" || attempt == "" {
		f.Fatal("missing candidate run identity")
	}
	if err := os.Remove(marker); err != nil {
		f.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-mod=readonly", "-count=1", "-v", "./...")
	cmd.Dir = f.root
	log, err := cmd.CombinedOutput()
	f.Logf("fixture CI %s/actions/runs/%s/attempts/%s runner=%s sha=%s tree=%s command=%s exit=%d\n%s", os.Getenv("GITHUB_REPOSITORY"), run, attempt, os.Getenv("MATRIX_RUNNER"), os.Getenv("GITHUB_SHA"), strings.TrimSpace(f.git("write-tree")), cmd, cmd.ProcessState.ExitCode(), log)
	if err != nil {
		f.Fatal(err)
	}
	if b, e := os.ReadFile(marker); e != nil || string(b) != "ran" || f.snapshot("after fixture CI") != before {
		f.Fatal("fixture CI failed to execute cleanly", e)
	}
}

func verifyGate(t *testing.T) {
	f := project(t)
	f.git("rm", "-f", "fruit.go")
	f.git("-c", "user.name=Orchard", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgSign=false", "commit", "-qm", "configuration-only bootstrap")
	check := func(code int, state, detail string) {
		t.Helper()
		before := f.git("status", "--porcelain")
		out := f.run(code, "verify", "--project", ".")
		if !strings.Contains(out, `"check":"test","state":"`+state+`"`) || !strings.Contains(out, detail) ||
			f.git("status", "--porcelain") != before {
			t.Fatal(out)
		}
	}
	writeTest := func(src string) {
		t.Helper()
		body, err := format.Source([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		f.put("fruit_test.go", string(body))
	}
	check(0, "not_applicable", "")
	f.put("fruit.go", "package orchard\n\nconst Apples = 3\n")
	f.git("add", "fruit.go")
	check(1, "failed", "[no test files]")
	f.git("-c", "user.name=Orchard", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgSign=false", "commit", "-qm", "first authored Go source")
	check(1, "failed", "[no test files]")
	const pass = "package orchard\nimport \"testing\"\nfunc TestOrchard(t *testing.T) {}\n"
	writeTest(pass)
	check(0, "passed", "")
	writeTest(pass + "func TestBroken(t *testing.T) { t.Fatal(\"broken fixture\") }\n")
	check(1, "failed", "broken fixture")
	if err := os.Remove(filepath.Join(f.root, "fruit_test.go")); err != nil {
		t.Fatal(err)
	}
	check(1, "failed", "[no test files]")
	writeTest(`package orchard
import "testing"
func TestOrchard(t *testing.T) {
	t.Run("branch", func(t *testing.T) { t.Skip("skipped fixture") })
}
`)
	check(1, "failed", "skipped fixture")
	writeTest(`package orchard
import ("flag"; "os"; "testing")
func TestOrchard(t *testing.T) {}
func TestMain(m *testing.M) {
	flag.Parse()
	if err := flag.Set("test.run", "^$"); err != nil { panic(err) }
	os.Exit(m.Run())
}
`)
	check(1, "failed", "no tests to run")
}
