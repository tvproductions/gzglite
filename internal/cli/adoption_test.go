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
	"github.com/tvproductions/gzglite/internal/worktree"
)

func TestConfigureRouting(t *testing.T) {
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
		return bundle.Release{Version: "0.1.0", Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, err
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
				return bundle.Release{Version: "0.1.0", Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, e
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
		return bundle.Release{Version: "0.1.0", Commit: strings.Repeat("b", 40), Repository: "https://github.com/tvproductions/gzglite", PayloadSHA256: p.Digest}, err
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
		return bundle.Release{Version: "0.1.0", Commit: strings.Repeat("a", 40), Repository: old.Repository, PayloadSHA256: p.Digest}, nil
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
	if preview.From != old.Version || preview.To != "0.1.0" || preview.Operation != "freshen" || preview.Fingerprint == "" {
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
