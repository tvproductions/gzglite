package worktree_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/worktree"
)

func TestExactLinkedWorktree(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	primary := filepath.Join(dir, "Indigo Forge")
	linked := filepath.Join(dir, "Auréole Annex")
	bare := filepath.Join(dir, "Sable Archive.git")
	git(t, dir, "init", "--template=", primary)
	git(t, primary, "-c", "user.name=Rin Example", "-c", "user.email=rin@example.invalid",
		"commit", "--allow-empty", "--no-gpg-sign", "-m", "Start Indigo Forge")
	git(t, primary, "worktree", "add", "--detach", linked, "HEAD")
	git(t, dir, "init", "--template=", "--bare", bare)

	nested := filepath.Join(linked, "Saffron Maps")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	mainTree, err := worktree.Open(t.Context(), primary)
	if err != nil {
		t.Fatal(err)
	}
	if mainTree.Root != primary || mainTree.GitDir != filepath.Join(primary, ".git") {
		t.Fatalf("primary worktree: %+v", mainTree)
	}

	t.Run("linked ignores ambient Git overrides", func(t *testing.T) {
		t.Setenv("GIT_DIR", mainTree.GitDir)
		t.Setenv("GIT_WORK_TREE", mainTree.Root)
		t.Setenv("GIT_COMMON_DIR", mainTree.GitDir)
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "core.bare")
		t.Setenv("GIT_CONFIG_VALUE_0", "true")

		tree, err := worktree.Open(t.Context(), linked)
		if err != nil {
			t.Fatal(err)
		}
		if tree.Root != linked || tree.GitDir == mainTree.GitDir {
			t.Fatalf("linked worktree: %+v, primary: %+v", tree, mainTree)
		}
		link, err := os.ReadFile(filepath.Join(linked, ".git"))
		if err != nil {
			t.Fatal(err)
		}
		gitDir, ok := strings.CutPrefix(strings.TrimSuffix(string(link), "\n"), "gitdir: ")
		if !ok || tree.GitDir != filepath.Clean(filepath.FromSlash(gitDir)) {
			t.Fatalf("linked Git directory = %q, linked .git file = %q", tree.GitDir, link)
		}
	})

	for _, tc := range []struct {
		name string
		root string
	}{
		{name: "nested directory", root: nested},
		{name: "bare repository", root: bare},
		{name: "empty project path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tree, err := worktree.Open(t.Context(), tc.root); err == nil {
				t.Fatalf("Open(%q) accepted %+v", tc.root, tree)
			}
		})
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}
