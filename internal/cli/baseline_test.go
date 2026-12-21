package cli_test

import (
	"bytes"
	"encoding/json"
	"github.com/tvproductions/gzglite/internal/cli"
	"os/exec"
	"testing"
)

func TestBaselineVerifyDispatch(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"baseline", "diff", "--project", dir}, {"verify", "--project", dir}, {"baseline"}, {"verify", "--root", dir}} {
		var out, diag bytes.Buffer
		code := cli.Run(t.Context(), args, &out, &diag)
		if len(args) > 2 && args[len(args)-2] == "--project" {
			if code != 1 || !json.Valid(out.Bytes()) {
				t.Fatalf("%v: %d %s %s", args, code, &out, &diag)
			}
		} else if code != 2 || diag.Len() == 0 {
			t.Fatalf("%v: %d %s", args, code, &diag)
		}
	}
}
