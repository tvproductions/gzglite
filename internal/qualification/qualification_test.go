// Package qualification drives extracted candidates in disposable repositories.
package qualification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

type fixture struct {
	*testing.T
	root, exe string
}

func project(t *testing.T) fixture {
	t.Helper()
	exe := os.Getenv("GZGLITE_TEST_BINARY")
	if exe == "" {
		t.Skip("requires extracted candidate")
	}
	if !filepath.IsAbs(exe) {
		t.Fatal("candidate path must be absolute")
	}
	for _, key := range []string{"CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(key, t.TempDir())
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
	root := filepath.Join(t.TempDir(), "Orchard 梨")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	f := fixture{t, root, exe}
	f.git("init", "-q")
	f.put("go.mod", "module example.invalid/orchard\n\ngo 1.27.5\n")
	f.put("fruit.go", "package orchard\n\nconst Apples = 3\n")
	f.git("add", ".")
	return f
}

func (f fixture) git(args ...string) string {
	f.Helper()
	c := exec.Command("git", args...)
	c.Dir = f.root
	b, e := c.CombinedOutput()
	if e != nil {
		f.Fatal(e, string(b))
	}
	return string(b)
}

func (f fixture) put(name, data string) {
	p := filepath.Join(f.root, name)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		f.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(data), 0644); e != nil {
		f.Fatal(e)
	}
}

func (f fixture) read(name string) string {
	f.Helper()
	b, e := os.ReadFile(filepath.Join(f.root, name))
	if e != nil {
		f.Fatal(e)
	}
	return string(b)
}

func (f fixture) run(want int, args ...string) string {
	f.Helper()
	c := exec.Command(f.exe, args...)
	c.Dir = f.root
	var diag bytes.Buffer
	c.Stderr = &diag
	b, e := c.Output()
	if c.ProcessState == nil || c.ProcessState.ExitCode() != want {
		f.Fatalf("%v want %d: %v %s %s", args, want, e, b, diag.String())
	}
	f.Logf("%v exit %d %s %s", args, want, b, diag.String())
	return string(b)
}

func (f fixture) review(args ...string) string {
	f.Helper()
	b := f.run(0, args...)
	var p change.Result
	if b != f.run(0, args...) || json.Unmarshal([]byte(b), &p) != nil || p.Fingerprint == "" {
		f.Fatal("unstable or missing review", b)
	}
	return p.Fingerprint
}

func (f fixture) apply(args ...string) {
	f.Helper()
	token := f.review(args...)
	f.run(0, append(args, "--apply", "--fingerprint", token)...)
}

func (f fixture) adopted() {
	f.Helper()
	if !strings.Contains(f.run(0, "status", "--project", "."), `"state":"adopted"`) {
		f.Fatal("not adopted")
	}
	lock := f.read(adoption.LockPath)
	p, e := bundle.Embedded()
	if e != nil {
		f.Fatal(e)
	}
	for _, c := range p.Components {
		if !strings.Contains(lock, c.Revision) {
			f.Fatal(c.Name)
		}
	}
	incoming, err := fs.ReadFile(p.Files, "managed/"+adoption.InstructionsPath)
	if err != nil || f.read(adoption.InstructionsPath) != string(incoming) ||
		!strings.Contains(f.read("AGENTS.md"), "](AGENTS-gzglite.MD)") {
		f.Fatal("managed instructions missing or different", err)
	}
}

func TestInstalledCLI(t *testing.T) {
	f := project(t)
	var id bundle.Release
	p, e := bundle.Embedded()
	if e != nil {
		t.Fatal(e)
	}
	version, e := bundle.Version()
	if e != nil || json.Unmarshal([]byte(f.run(0, "version", "--json")), &id) != nil || id.Version != version || len(id.Commit) != 40 || id.PayloadSHA256 != p.Digest || strings.TrimSpace(f.run(0, "version")) != id.Version {
		t.Fatal(id, e)
	}
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	f.run(0, "catalog", "check", "--root", root)
	f.run(2, "configure", "--project", ".")
}

func TestInstalledAdopterScenarios(t *testing.T) {
	t.Run("fresh", func(t *testing.T) {
		f := project(t)
		args := []string{"configure", "--project", ".", "--host", "codex", "--host", "claude"}
		token := f.review(args...)
		f.put(".codex/config.toml", "[marketplaces.orchard]\nsource = 'example'\n")
		f.run(1, append(args, "--apply", "--fingerprint", token)...)
		if _, err := os.Stat(filepath.Join(f.root, ".gzglite")); !os.IsNotExist(err) {
			t.Fatal("stale approval wrote files")
		}
		f.apply(args...)
		f.adopted()
		if !strings.Contains(f.read(".codex/config.toml"), "marketplaces.orchard") {
			t.Fatal("catalog lost")
		}
		f.verifyConsumer()
		if os.Getenv("GZGLITE_PINNED_FETCH") == "1" {
			f.switchSource()
		}
	})
	for _, tc := range []struct{ name, repo, field, revision string }{
		{"untagged", "skills-first-starter", `"version":"0.3.2"`, "88928b2c6c663e37f739c80376dae42b5d8e5b4e"},
		{"tagged", "gz-skills-first-starter", `"release":"v0.6.0"`, "c0a6945b2170e1cf5bee3e80738916f5b62d13a5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := project(t)
			path := ".skills-first/bundle.lock.json"
			record := fmt.Sprintf(`{"schema_version":1,"starter":{%s,"repository":"https://github.com/tvproductions/%s.git","revision":"%s"},"components":[]}`, tc.field, tc.repo, tc.revision)
			f.put(path, strings.ReplaceAll(record, tc.revision, strings.Repeat("e", 40)))
			f.run(1, "migrate", "--project", ".")
			f.put(path, record)
			f.put("AGENTS.md", "local instructions")
			f.apply("migrate", "--project", ".", "--host", "codex")
			if !strings.Contains(f.read(adoption.LockPath), tc.revision) || !strings.HasPrefix(f.read("AGENTS.md"), "local instructions\n\n") {
				t.Fatal("migration lost provenance or edits")
			}
			f.adopted()
		})
	}
	t.Run("freshen", func(t *testing.T) {
		f := project(t)
		tr, e := worktree.Open(t.Context(), f.root)
		if e != nil {
			t.Fatal(e)
		}
		p, e := bundle.Embedded()
		if e != nil {
			t.Fatal(e)
		}
		p.Digest = strings.Repeat("9", 64)
		p.Marketplace = "gzglite-0-0-8"
		readme, e := fs.ReadFile(p.Files, "managed/README.md")
		if e != nil {
			t.Fatal(e)
		}
		p.Files = fstest.MapFS{
			"managed/README.md":         {Data: readme},
			"managed/AGENTS-gzglite.MD": {Data: []byte("prior managed instructions\n")},
		}
		old := bundle.Release{Version: "0.0.8", Commit: strings.Repeat("8", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}
		build := func() (change.Plan, error) {
			return adoption.Configure(tr, old, p, adoption.Selection{Hosts: []string{"codex"}})
		}
		plan, e := build()
		if e != nil {
			t.Fatal(e)
		}
		token, e := plan.Fingerprint(tr)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = (change.Engine{Tree: tr}).Apply(t.Context(), token, build); e != nil {
			t.Fatal(e)
		}
		f.put(adoption.ReadmePath, "local notes")
		f.apply("freshen", "--project", ".")
		f.adopted()
		var again change.Result
		if json.Unmarshal([]byte(f.run(0, "freshen", "--project", ".")), &again) != nil || len(again.Changes) > 0 {
			t.Fatal(again)
		}
	})
	t.Run("verifier-gate", verifyGate)
	t.Run("published-upgrade", verifyPublishedUpgrade)
	t.Run("Go", checkGo)
	t.Run("settings", checkSettings)
	t.Run("vendor", checkVendor)
}

func verifyPublishedUpgrade(t *testing.T) {
	f := project(t)
	old := os.Getenv("GZGLITE_TEST_PREVIOUS_BINARY")
	digest := os.Getenv("GZGLITE_TEST_PREVIOUS_SHA256")
	if !filepath.IsAbs(old) || len(digest) != 64 || strings.Trim(digest, "0123456789abcdef") != "" {
		t.Fatal("provide the checksummed absolute v0.1.0 executable and archive digest")
	}
	previous := f
	previous.exe = old
	var id bundle.Release
	if err := json.Unmarshal([]byte(previous.run(0, "version", "--json")), &id); err != nil ||
		id.Version != "0.1.0" || id.Commit != "4b5f0fe5bbdd0342e852db61c776fe78b065dedd" ||
		id.PayloadSHA256 != "efd77e962cd095d41d9b9db6df1f62c5eb49875fa075956000f76a12c8c4daf5" {
		t.Fatal("unexpected predecessor identity", id, err)
	}
	t.Logf("published predecessor %s at %s archive sha256 %s", id.Version, id.Commit, digest)
	f.put("AGENTS.md", "# Orchard\n\nKeep local guidance.\n")
	f.put(".codex/config.toml", "[orchard]\nsetting = true # keep local setting\n")
	previous.apply("configure", "--project", ".", "--host", "codex")
	args := []string{"freshen", "--project", "."}
	f.put(adoption.InstructionsPath, "unrecorded local fragment\n")
	if got := f.run(1, args...); !strings.Contains(got, adoption.InstructionsPath) {
		t.Fatal("missing fragment conflict", got)
	}
	if f.read(adoption.InstructionsPath) != "unrecorded local fragment\n" {
		t.Fatal("conflict overwrote the fragment")
	}
	if err := os.Remove(filepath.Join(f.root, adoption.InstructionsPath)); err != nil {
		t.Fatal(err)
	}
	token := f.review(args...)
	if _, err := os.Stat(filepath.Join(f.root, adoption.InstructionsPath)); !os.IsNotExist(err) {
		t.Fatal("preview wrote managed instructions", err)
	}
	f.put("AGENTS.md", "# Orchard\n\nNew local guidance.\n")
	f.run(1, append(args, "--apply", "--fingerprint", token)...)
	f.apply(args...)
	f.adopted()
	if !strings.HasPrefix(f.read("AGENTS.md"), "# Orchard\n\nNew local guidance.\n") ||
		!strings.Contains(f.read(".codex/config.toml"), "setting = true # keep local setting") {
		t.Fatal("freshen changed adopter guidance or host settings")
	}
	f.put(adoption.InstructionsPath, "edited managed fragment\n")
	if got := f.run(1, args...); !strings.Contains(got, adoption.InstructionsPath) ||
		f.read(adoption.InstructionsPath) != "edited managed fragment\n" {
		t.Fatal("freshen did not preserve the edited managed fragment", got)
	}
}
