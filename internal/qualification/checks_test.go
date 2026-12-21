package qualification

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkGo(t *testing.T) {
	f := project(t)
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
	f.put("fruit.go", "package orchard\r\n")
	f.git("-c", "core.autocrlf=false", "add", "fruit.go")
	f.run(1, "portability", "--root", ".")
	f.run(2, "portability", "--root", ".", "--path", "../")
	if f.read("fruit.go") != "package orchard\r\n" {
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
	f.apply(args...)
	f.run(0, "vendor", "status", "--lock", "gz-skills.lock.json")
	if !strings.Contains(f.read("gz-skills.lock.json"), strings.TrimSpace(src.git("rev-parse", "HEAD"))) {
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
