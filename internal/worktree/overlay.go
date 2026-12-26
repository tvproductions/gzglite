package worktree

import (
	"bytes"
	"context"
	"fmt"
)

const ClaudeOverlay = ".claude/settings.local.json"

// CheckPrivateOverlay requires a positive ignored, untracked listing. Git
// excludes tracked paths even when an ignore rule would otherwise match.
func (tree Tree) CheckPrivateOverlay(ctx context.Context) error {
	out, err := tree.listFiles(ctx, "--others", "--ignored", "--exclude-standard", "--", ClaudeOverlay)
	if err != nil || !bytes.Equal(out, []byte(ClaudeOverlay+"\x00")) {
		return fmt.Errorf("%s must be ignored and untracked", ClaudeOverlay)
	}
	return nil
}
