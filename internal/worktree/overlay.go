package worktree

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ClaudeOverlay is eligible for checkout-only edits while it remains private.
const ClaudeOverlay = ".claude/settings.local.json"

// PrivateOverlayEvidence requires a positive ignored, untracked listing. Git
// excludes tracked paths even when an ignore rule would otherwise match.
func (tree Tree) PrivateOverlayEvidence(ctx context.Context) (string, error) {
	dir, err := tree.ProfileDirectory("claude")
	if err != nil {
		return "", err
	}
	target, err := os.Lstat(filepath.Join(tree.Root, ClaudeOverlay))
	if err != nil || !target.Mode().IsRegular() {
		return "", fmt.Errorf("invalid %s", ClaudeOverlay)
	}
	for _, name := range []string{"settings.json", "settings.local.json", "plugins/known_marketplaces.json", "plugins/installed_plugins.json"} {
		entry, e := os.Stat(filepath.Join(dir, name))
		if e != nil && !os.IsNotExist(e) || entry != nil && os.SameFile(entry, target) {
			return "", fmt.Errorf("unsafe Claude settings alias")
		}
	}
	out, err := tree.listFiles(ctx, "--others", "--ignored", "--exclude-standard", "--", ClaudeOverlay)
	if err != nil || !bytes.Equal(out, []byte(ClaudeOverlay+"\x00")) {
		return "", fmt.Errorf("%s must be ignored and untracked", ClaudeOverlay)
	}
	// A force-add followed by removal from the index restores the same
	// bytes and eligibility. Bind the review to the observed Git inputs too.
	evidence := sha256.New()
	for _, file := range []string{filepath.Join(tree.GitDir, "index"), filepath.Join(tree.Root, ".gitignore"), filepath.Join(tree.Root, ".claude", ".gitignore"), filepath.Join(tree.GitDir, "info", "exclude")} {
		info, e := os.Stat(file)
		if os.IsNotExist(e) {
			fmt.Fprintln(evidence, "missing")
			continue
		}
		if e != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("cannot inspect local Git eligibility")
		}
		fmt.Fprintln(evidence, info.Size(), info.ModTime().UnixNano())
	}
	return fmt.Sprintf("%x", evidence.Sum(nil)), nil
}

// ProfileDirectory rejects a profile that aliases the worktree settings,
// including a yet-to-be-created file in the same directory.
func (tree Tree) ProfileDirectory(host string) (string, error) {
	path := "." + host
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot resolve %s profile", host)
	}
	env := "CODEX_HOME"
	if host == "claude" {
		env = "CLAUDE_CONFIG_DIR"
	}
	dir := os.Getenv(env)
	if dir == "" {
		dir = filepath.Join(home, path)
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("cannot resolve %s profile", host)
	}
	projectDir := filepath.Join(tree.Root, path)
	profile, err := os.Stat(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("cannot inspect %s profile", host)
	}
	target, err := os.Stat(projectDir)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if strings.EqualFold(dir, projectDir) || profile != nil && target != nil && os.SameFile(profile, target) {
		return "", fmt.Errorf("%s profile aliases project settings", host)
	}

	return dir, nil
}
