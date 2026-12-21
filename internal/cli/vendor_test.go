package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tvproductions/gzglite/internal/change"
)

func TestVendorRouting(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(key, home)
	}
	src, root := t.TempDir(), t.TempDir()
	for _, dir := range []string{src, root} {
		if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(src, "skills/example")
	if e := os.MkdirAll(path, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(path, "SKILL.md"), []byte("---\nname: example\nmetadata:\n  govzero-version: 1.0.0\n---\n"), 0644); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture"}} {
		if e := exec.Command("git", append([]string{"-C", src}, args...)...).Run(); e != nil {
			t.Fatal(e)
		}
	}
	run := func(want int, args ...string) []byte {
		t.Helper()
		var out, diag bytes.Buffer
		if code := Run(t.Context(), append([]string{"vendor"}, args...), &out, &diag); code != want || want == 0 && !json.Valid(out.Bytes()) {
			t.Fatalf("%v: %d %s %s", args, code, out.String(), diag.String())
		}
		return out.Bytes()
	}
	run(0, "list", "--source", src)
	run(2, "install", "--source", src, "--project", root)
	run(2, "install", "--source", src, "--project", root, "--all", "--recover")
	var p change.Result
	if e := json.Unmarshal(run(0, "install", "--source", src, "--project", root, "example"), &p); e != nil {
		t.Fatal(e)
	}
	run(0, "install", "--source", src, "--project", root, "--apply", "--fingerprint", p.Fingerprint, "example")
	lock := filepath.Join(root, "gz-skills.lock.json")
	run(0, "status", "--lock", lock)
	run(0, "update", "--lock", lock, "--source", src)
	run(0, "propagate", root, "--source", src)
	run(2, "update", "--lock", filepath.Join(root, "wrong"), "--recover")
	t.Chdir(filepath.Dir(root))
	rel := filepath.FromSlash("./" + filepath.Base(root) + "/gz-skills.lock.json")
	run(0, "status", "--lock", rel)
	run(0, "update", "--lock", rel, "--source", src)
	run(1, "update", "--lock", rel, "--recover")
	run(2, "status", "--lock", filepath.Join(filepath.Base(root), "skills", "gz-skills.lock.json"))
}
