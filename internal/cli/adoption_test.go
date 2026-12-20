package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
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
