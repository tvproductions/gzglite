package cli_test

import (
	"bytes"
	"testing"

	"github.com/tvproductions/gzglite/internal/cli"
)

func TestUsageAndVersion(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "missing command"},
		{name: "unknown command", args: []string{"unknown"}},
		{name: "unexpected version argument", args: []string{"version", "--unknown"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := cli.Run(t.Context(), tc.args, &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("invalid invocation: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}

	t.Run("plain development version", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := cli.Run(t.Context(), []string{"version"}, &stdout, &stderr)
		if code != 0 || stdout.String() != "(devel)\n" || stderr.Len() != 0 {
			t.Fatalf("version: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})
}
