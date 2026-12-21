package portability_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/portability"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func TestIndexedCRLFAndScope(t *testing.T) {
	root := t.TempDir()
	testGit(t, root, "", "init", "-q")
	testGit(t, root, "", "config", "core.autocrlf", "false")
	for name, data := range map[string]string{
		"go.work.sum":        "example\r\n",
		"lib/crlf ñ.go":      "a\r\nb\r\n",
		"lib/clean.md":       "a\nb\n",
		"lib/binary.go":      "a\x00b\r\n",
		"lib/data.yml":       "a\rb\r\n",
		"lib/extra.txt":      "a\r\n",
		"lib/upper.GO":       "a\r\n",
		"library/mixed.toml": "a\r\nb\n",
	} {
		writeFixture(t, root, name, data)
	}
	testGit(t, root, "", "add", "--", ".")
	testGit(t, root, "", "-c", "user.email=fixture@example.invalid", "-c", "user.name=Fixture", "commit", "-qm", "invented fixtures")
	commit := strings.TrimSpace(testGit(t, root, "", "rev-parse", "HEAD"))
	link := strings.TrimSpace(testGit(t, root, "target\r\n", "hash-object", "-w", "--stdin"))
	testGit(t, root, "", "update-index", "--add", "--cacheinfo", "120000,"+link+",lib/link.md")
	testGit(t, root, "", "update-index", "--add", "--cacheinfo", "160000,"+commit+",lib/module.go")
	writeFixture(t, root, "lib/crlf ñ.go", "only LF on disk\n")
	writeFixture(t, root, "lib/clean.md", "only CRLF on disk\r\n")
	writeFixture(t, root, "lib/untracked.go", "untracked\r\n")
	tree, err := worktree.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(tree.GitDir, "index")
	originalIndex, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		paths []string
		want  []string
	}{
		{"whole project", nil, []string{"go.work.sum", "lib/crlf ñ.go", "library/mixed.toml"}},
		{"directory boundary", []string{"lib"}, []string{"lib/crlf ñ.go"}},
		{"union", []string{"library", "lib", "lib"}, []string{"lib/crlf ñ.go", "library/mixed.toml"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := portability.Check(t.Context(), tree, tc.paths)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, finding := range findings {
				if finding.Check != "line-endings" || finding.Message == "" {
					t.Fatalf("unexpected finding: %+v", finding)
				}
				got = append(got, finding.Artifact)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("findings %q, want %q", got, tc.want)
			}
		})
	}
	after, err := os.ReadFile(index)
	if err != nil || !bytes.Equal(after, originalIndex) {
		t.Fatalf("index changed or became unreadable: %v", err)
	}
	for name, want := range map[string]string{
		"lib/crlf ñ.go":    "only LF on disk\n",
		"lib/clean.md":     "only CRLF on disk\r\n",
		"lib/untracked.go": "untracked\r\n",
	} {
		after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil || string(after) != want {
			t.Fatalf("worktree %q changed or became unreadable: %q, %v", name, after, err)
		}
	}
}

func TestPortabilityRejectsUnresolvedIndex(t *testing.T) {
	root := t.TempDir()
	testGit(t, root, "", "init", "-q")
	blob := strings.TrimSpace(testGit(t, root, "example\r\n", "hash-object", "-w", "--stdin"))
	testGit(t, root, "100644 "+blob+" 2\tconflict.go\n100644 "+blob+" 3\tconflict.go\n", "update-index", "--index-info")
	tree, err := worktree.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if findings, err := portability.Check(t.Context(), tree, nil); err == nil || !strings.Contains(err.Error(), "conflict.go") || findings != nil {
		t.Fatalf("unresolved index returned findings %+v and error %v", findings, err)
	}
}

func testGit(t *testing.T, root, input string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return string(out)
}

func writeFixture(t *testing.T, root, name, data string) {
	t.Helper()
	filename := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}
