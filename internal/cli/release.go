package cli

import (
	"context"
	"io"

	"github.com/tvproductions/gzglite/internal/release"
)

func runRelease(ctx context.Context, root string, published bool, out, diag io.Writer) int {
	report, err := release.Check(ctx, root, published)
	return writeCheck(out, diag, report, len(report.Findings), err)
}
