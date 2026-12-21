package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCatalogReleaseCommands(t *testing.T) {
	for _, tc := range []struct {
		args string
		want int
	}{
		{"catalog check --root ../..", 0},
		{"catalog check --root ..", 1},
		{"catalog check --project .", 2},
		{"release check", 2},
		{"release check --project ../..", 1},
		{"release check --published --project ..", 2},
	} {
		var out, diag bytes.Buffer
		if got := Run(t.Context(), strings.Fields(tc.args), &out, &diag); got != tc.want || got != 2 && out.Len() == 0 {
			t.Errorf("%s => %d %s %s", tc.args, got, out.String(), diag.String())
		}
	}
}
