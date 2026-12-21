package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ListIndex returns NUL-delimited index stage records.
func (tree Tree) ListIndex(ctx context.Context) ([]byte, error) {
	return tree.listFiles(ctx, "--stage")
}

// Untracked lists unignored files using a private index.
func (tree Tree) Untracked(ctx context.Context) ([]byte, error) {
	return tree.listFiles(ctx, "--others", "--exclude-standard")
}

func (tree Tree) listFiles(ctx context.Context, options ...string) ([]byte, error) {
	common, err := tree.ReadGit(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	commonDir := filepath.FromSlash(strings.TrimSuffix(string(common), "\n"))
	if !filepath.IsAbs(commonDir) {
		return nil, fmt.Errorf("Git returned a non-absolute common directory %q", commonDir)
	}

	// Even ls-files freshens a split index's shared file. Give Git a private
	// copy of the per-worktree index files and retain read access to objects
	// in the common directory, which sparse index expansion may need.
	snapshot, err := os.MkdirTemp("", "gzglite-index-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(snapshot)
	if err := os.WriteFile(filepath.Join(snapshot, "HEAD"), []byte("ref: refs/heads/gzglite-index\n"), 0600); err != nil {
		return nil, err
	}

	names, err := os.ReadDir(tree.GitDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range names {
		name := entry.Name()
		if name != "index" && name != "config.worktree" && !strings.HasPrefix(name, "sharedindex.") {
			continue
		}
		source := filepath.Join(tree.GitDir, name)
		data, err := os.ReadFile(source)
		if os.IsNotExist(err) && strings.HasPrefix(name, "sharedindex.") {
			// A concurrent Git writer may have pruned an inactive file.
			// Git will reject the snapshot if its index requires that file.
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(snapshot, name), data, 0600); err != nil {
			return nil, err
		}
	}
	return tree.readGit(ctx, snapshot, commonDir, append([]string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false", "ls-files", "--full-name", "-z"}, options...)...)
}
