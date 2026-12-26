package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func TestConfigureRouting(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	bare := t.TempDir()
	if err := exec.Command("git", "init", "--bare", "-q", bare).Run(); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "sub")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	for _, path := range []string{bare, nested} {
		if code := Run(t.Context(), []string{"configure", "--host", "codex", "--project", path}, &out, &diag); code != 2 {
			t.Fatal(code, diag.String())
		}
	}
	count := 0
	resolve := func(ctx context.Context, ref string) (bundle.Release, error) {
		count++
		if ref != "chosen" {
			t.Fatal(ref)
		}
		p, err := bundle.Embedded()
		return bundle.Release{Version: adoptionVersion(t), Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, err
	}
	code := run(t.Context(), []string{"configure", "--host", "codex", "--project", root, "--release-ref", "chosen"}, &out, &diag, resolve)
	if code != 0 || count != 1 || !strings.Contains(out.String(), "fingerprint") {
		t.Fatal(code, count, out.String(), diag.String())
	}
	run(t.Context(), []string{"configure", "--project", root, "--recover"}, &out, &diag, resolve)
	if count != 1 {
		t.Fatal("recovery resolved target")
	}
}

func TestCodexProjectTableTopology(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	for _, tc := range []struct {
		name, config string
		blocked      bool
	}{
		{"array", "[[plugins]]\nname='other'\n", true},
		{"inline", "'plugins' = { 'other@local' = { enabled = true } } # preserve\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, ".codex", "config.toml")
			if err := os.Mkdir(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.config), 0644); err != nil {
				t.Fatal(err)
			}
			resolve := func(context.Context, string) (bundle.Release, error) {
				p, e := bundle.Embedded()
				return bundle.Release{Version: adoptionVersion(t), Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, e
			}
			args := []string{"configure", "--host", "codex", "--project", root}
			var out, diag bytes.Buffer
			code := run(t.Context(), args, &out, &diag, resolve)
			var preview struct{ Fingerprint string }
			if err := json.Unmarshal(out.Bytes(), &preview); err != nil {
				t.Fatal(err)
			}
			if tc.blocked {
				if code != 1 || preview.Fingerprint != "" {
					t.Fatalf("approved array: %s", out.String())
				}
				return
			}
			if code != 0 || preview.Fingerprint == "" {
				t.Fatal(diag.String())
			}
			out.Reset()
			if code = run(t.Context(), append(args, "--apply", "--fingerprint", preview.Fingerprint), &out, &diag, resolve); code != 0 {
				t.Fatal(diag.String())
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(data, []byte("'other@local' = { enabled = true } } # preserve")) {
				t.Fatal(string(data), err)
			}
			out.Reset()
			if code = Run(t.Context(), []string{"status", "--project", root}, &out, &diag); code != 0 || !strings.Contains(out.String(), `"state":"adopted"`) {
				t.Fatal(out.String(), diag.String())
			}
		})
	}
}

func TestMigrateRouting(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".skills-first"), 0755); err != nil {
		t.Fatal(err)
	}
	record := `{"schema_version":1,"starter":{"repository":"https://github.com/tvproductions/skills-first-starter.git","version":"0.3.2","revision":"88928b2c6c663e37f739c80376dae42b5d8e5b4e"},"components":[]}`
	if err := os.WriteFile(filepath.Join(root, ".skills-first", "bundle.lock.json"), []byte(record), 0644); err != nil {
		t.Fatal(err)
	}
	resolve := func(context.Context, string) (bundle.Release, error) {
		p, err := bundle.Embedded()
		return bundle.Release{Version: adoptionVersion(t), Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, err
	}
	args := []string{"migrate", "--project", root}
	var out, diag bytes.Buffer
	if code := run(t.Context(), args, &out, &diag, resolve); code != 0 {
		t.Fatal(code, diag.String())
	}
	var preview struct{ Fingerprint, Operation string }
	if err := json.Unmarshal(out.Bytes(), &preview); err != nil || preview.Operation != "migrate" || preview.Fingerprint == "" {
		t.Fatal(out.String(), err)
	}
	out.Reset()
	if code := run(t.Context(), append(args, "--apply", "--fingerprint", preview.Fingerprint), &out, &diag, resolve); code != 0 {
		t.Fatal(code, diag.String())
	}
}

func TestFreshenRouting(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	tree, err := worktree.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	old := bundle.Release{Version: "0.0.8", Commit: strings.Repeat("8", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: strings.Repeat("9", 64)}
	previous := p
	previous.Digest = old.PayloadSHA256
	previous.Marketplace = "gzglite-0-0-8"
	build := func() (change.Plan, error) {
		return adoption.Configure(tree, old, previous, adoption.Selection{Hosts: []string{"codex"}})
	}
	plan, err := build()
	if err != nil {
		t.Fatal(err)
	}
	token, err := plan.Fingerprint(tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); err != nil {
		t.Fatal(err)
	}
	resolve := func(context.Context, string) (bundle.Release, error) {
		return bundle.Release{Version: adoptionVersion(t), Commit: strings.Repeat("a", 40), Repository: old.Repository, PayloadSHA256: p.Digest}, nil
	}
	args := []string{"freshen", "--project", root}
	call := func(code int, extra ...string) change.Result {
		t.Helper()
		var out, diag bytes.Buffer
		if got := run(t.Context(), append(args, extra...), &out, &diag, resolve); got != code {
			t.Fatalf("exit %d: %s %s", got, out.String(), diag.String())
		}
		var r change.Result
		if out.Len() > 0 {
			if e := json.Unmarshal(out.Bytes(), &r); e != nil {
				t.Fatal(e)
			}
		}
		return r
	}
	preview := call(0)
	if preview.From != old.Version || preview.To != adoptionVersion(t) || preview.Operation != "freshen" || preview.Fingerprint == "" {
		t.Fatal(preview)
	}
	path := filepath.Join(root, adoption.ReadmePath)
	if err := os.WriteFile(path, []byte("local orchard instructions"), 0644); err != nil {
		t.Fatal(err)
	}
	call(1, "--apply", "--fingerprint", preview.Fingerprint)
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "local orchard instructions" {
		t.Fatal(string(b), e)
	}
	preview = call(0)
	result := call(0, "--apply", "--fingerprint", preview.Fingerprint)
	if result.Status != "completed" || len(result.Locations) == 0 {
		t.Fatal(result)
	}
	if again := call(0); len(again.Changes) != 0 {
		t.Fatal(again)
	}
}

func TestSkillSourceRouting(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(k, home)
	}
	root, src := t.TempDir(), t.TempDir()
	for _, dir := range []string{root, src} {
		if e := exec.Command("git", "init", "-q", dir).Run(); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"apple", "pear"} {
		path := filepath.Join(src, "skills", name)
		if e := os.MkdirAll(path, 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(path, "SKILL.md"), []byte("---\nname: "+name+"\nmetadata:\n  govzero-version: 1.0.0\n---\n"), 0644); e != nil {
			t.Fatal(e)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "-qm", "example"}} {
		if e := exec.Command("git", append([]string{"-C", src}, args...)...).Run(); e != nil {
			t.Fatal(e)
		}
	}
	resolve := func(context.Context, string) (bundle.Release, error) {
		p, e := bundle.Embedded()
		return bundle.Release{Version: adoptionVersion(t), Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, e
	}
	calls := 0
	skills := func(ctx context.Context, source vendor.Source, pin string) (vendor.Snapshot, error) {
		calls++
		if pin != "c0ea24b8c21627cdbe87d011f99d03a4a42ce698" || source != (vendor.Source{}) {
			t.Fatal(source, pin)
		}
		snapshot, e := vendor.Resolve(ctx, vendor.Source{Directory: src}, "")
		snapshot.Revision = pin
		return snapshot, e
	}
	invoke := func(code int, op string, args ...string) change.Result {
		t.Helper()
		var out, diag bytes.Buffer
		got := runAdoption(t.Context(), op, append([]string{"--project", root}, args...), &out, &diag, resolve, skills)
		var r change.Result
		if got != code || code == 0 && json.Unmarshal(out.Bytes(), &r) != nil {
			t.Fatalf("%d %v %s %s", got, args, out.String(), diag.String())
		}
		return r
	}
	invoke(2, "freshen", "--skill-source", "vendor")
	invoke(2, "freshen", "--skill-source", "vendor", "--all", "--skill", "apple")
	invoke(2, "freshen", "--skill", "apple")
	invoke(2, "freshen", "--recover", "--skill-source", "native")
	invoke(2, "migrate", "--skill-source", "vendor", "--all")
	args := []string{"--host", "codex", "--skill-source", "vendor", "--skill", "apple", "--skill", "pear"}
	preview := invoke(0, "configure", args...)
	invoke(1, "configure", "--host", "codex", "--skill-source", "vendor", "--all", "--apply", "--fingerprint", preview.Fingerprint)
	invoke(0, "configure", append(args, "--apply", "--fingerprint", preview.Fingerprint)...)
	if r := invoke(0, "freshen"); len(r.Changes) > 0 || calls != 3 {
		t.Fatal(r, calls)
	}
	invoke(1, "freshen", "--host", "codex", "--host", "claude", "--skill-source", "vendor", "--skill", "pear")
	args = []string{"--host", "codex", "--host", "claude", "--skill-source", "vendor", "--all"}
	preview = invoke(0, "freshen", args...)
	invoke(0, "freshen", append(args, "--apply", "--fingerprint", preview.Fingerprint)...)
	tree, e := worktree.Open(t.Context(), root)
	if e != nil {
		t.Fatal(e)
	}
	report, e := vendor.Status(tree, vendor.Lock)
	if e != nil || len(report.Skills) != 4 {
		t.Fatal(e, report)
	}
}

func adoptionVersion(t *testing.T) string {
	t.Helper()
	version, err := bundle.Version()
	if err != nil {
		t.Fatal(err)
	}
	return version
}

func TestLocalizeRouting(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	p, err := bundle.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	release := bundle.Release{Version: adoptionVersion(t), Repository: "https://github.com/tvproductions/gzglite", Commit: strings.Repeat("c", 40), PayloadSHA256: p.Digest}
	calls := 0
	resolve := func(ctx context.Context, ref string) (bundle.Release, error) {
		calls++
		if ref != "" && ref != release.Commit {
			t.Fatal("unexpected release ref")
		}
		return release, nil
	}
	invoke := func(want int, op string, flags ...string) change.Result {
		t.Helper()
		var out, diag bytes.Buffer
		args := append([]string{op, "--project", root, "--json"}, flags...)
		if got := run(t.Context(), args, &out, &diag, resolve); got != want {
			t.Fatalf("%v: got %d want %d %s %s", args, got, want, out.String(), diag.String())
		}
		var result change.Result
		if out.Len() > 0 && json.Unmarshal(out.Bytes(), &result) != nil {
			t.Fatalf("invalid JSON %s", out.String())
		}
		return result
	}
	for _, args := range [][]string{{}, {"--host", "other"}, {"--host", "codex", "--host", "claude"}, {"--host", "codex", "--host", "codex"}, {"--host", "codex", "--apply"}, {"--host", "claude", "--fingerprint", "x"}, {"--host", "codex", "--all"}, {"--skill-source", "vendor"}, {"--recover", "--host", "codex"}, {"--recover", "--release-ref", release.Commit}} {
		invoke(2, "localize", args...)
	}
	invoke(1, "localize", "--recover")
	if calls != 0 {
		t.Fatal("resolved publisher on invalid flags or recovery")
	}
	invoke(1, "localize", "--host", "codex")
	initial := invoke(0, "configure", "--host", "codex", "--host", "claude")
	invoke(0, "configure", "--host", "codex", "--host", "claude", "--apply", "--fingerprint", initial.Fingerprint)
	for _, host := range []string{"codex", "claude"} {
		review := invoke(0, "localize", "--host", host, "--release-ref", release.Commit)
		if review.Operation != "localize" || review.Fingerprint == "" || len(review.Changes) != 0 {
			t.Fatal(review.Status)
		}
		invoke(1, "localize", "--host", host, "--apply", "--fingerprint", "stale")
		invoke(0, "localize", "--host", host, "--apply", "--fingerprint", review.Fingerprint)
	}
}
