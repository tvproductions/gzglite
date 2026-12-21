// Package worktree resolves the boundaries of a selected Git worktree.
package worktree

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Tree identifies a checkout and its per-worktree Git administrative directory.
type Tree struct {
	Root   string
	GitDir string
}

// Open resolves an explicitly selected Git worktree root.
func Open(ctx context.Context, root string) (Tree, error) {
	if root == "" {
		return Tree{}, fmt.Errorf("project path is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return Tree{}, fmt.Errorf("resolve project path %q: %w", root, err)
	}
	selected, err := os.Stat(absolute)
	if err != nil {
		return Tree{}, fmt.Errorf("inspect project path %q: %w", absolute, err)
	}

	env := gitEnvironment()
	top, err := gitPath(ctx, absolute, env, "--show-toplevel")
	if err != nil {
		return Tree{}, err
	}
	topInfo, err := os.Stat(top)
	if err != nil {
		return Tree{}, fmt.Errorf("inspect Git worktree root %q: %w", top, err)
	}
	if !os.SameFile(selected, topInfo) {
		return Tree{}, fmt.Errorf("project path %q must be the Git worktree root %q", absolute, top)
	}

	gitDir, err := gitPath(ctx, absolute, env, "--absolute-git-dir")
	if err != nil {
		return Tree{}, err
	}
	return Tree{Root: top, GitDir: gitDir}, nil
}

func gitEnvironment() []string {
	inherited := os.Environ()
	env := make([]string, 0, len(inherited))
	for _, entry := range inherited {
		name, _, _ := strings.Cut(entry, "=")
		// Git environment overrides can redirect repository discovery and
		// configuration away from the explicitly selected directory.
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			env = append(env, entry)
		}
	}
	return env
}

func gitPath(ctx context.Context, dir string, env []string, option string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", option)
	cmd.Dir = dir
	cmd.Env = env
	output, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) != 0 {
			return "", fmt.Errorf("git rev-parse %s in %q: %w: %s", option, dir, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("git rev-parse %s in %q: %w", option, dir, err)
	}

	// Query one path at a time and preserve any whitespace within the path.
	path := filepath.FromSlash(strings.TrimSuffix(string(output), "\n"))
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("git rev-parse %s in %q returned a non-absolute path %q", option, dir, path)
	}
	return filepath.Clean(path), nil
}

// CheckOwnership rejects a worktree with a GZKit ownership marker.
func CheckOwnership(tree Tree) error {
	_, err := os.Lstat(filepath.Join(tree.Root, ".gzkit"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("conflicting project ownership at .gzkit")
}
