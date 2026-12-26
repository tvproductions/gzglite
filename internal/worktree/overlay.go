package worktree

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ClaudeOverlay is eligible for checkout-only edits while it remains private.
const ClaudeOverlay = ".claude/settings.local.json"

// CheckPrivateOverlay requires a positive ignored, untracked listing. Git
// excludes tracked paths even when an ignore rule would otherwise match.
func (tree Tree) CheckPrivateOverlay(ctx context.Context) error {
	if _, err := tree.ProfileDirectory("claude"); err != nil {
		return err
	}
	out, err := tree.listFiles(ctx, "--others", "--ignored", "--exclude-standard", "--", ClaudeOverlay)
	if err != nil || !bytes.Equal(out, []byte(ClaudeOverlay+"\x00")) {
		return fmt.Errorf("%s must be ignored and untracked", ClaudeOverlay)
	}
	return nil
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
