package cli_test

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/cli"
)

func TestPortabilityCommand(t *testing.T) {
	root := filepath.Join(t.TempDir(), "invented café")
	git := func(input string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("", "init", "-q", root)
	blob := git("a\r\n", "-C", root, "hash-object", "-w", "--stdin")
	git("", "-C", root, "update-index", "--add", "--cacheinfo", "100644,"+blob+",lib/a.go", "--cacheinfo", "100644,"+blob+",library/b.go")

	for _, tc := range []struct {
		name string
		args []string
		want []string
		code int
	}{
		{"clean", []string{"--root", root, "--path", "elsewhere"}, []string{}, 0},
		{"scope", []string{"--root", root, "--path", "lib"}, []string{"lib/a.go"}, 1},
		{"repeat scope", []string{"--path", "library", "--root=" + root, "--path=lib"}, []string{"lib/a.go", "library/b.go"}, 1},
		{"missing root", nil, nil, 2},
		{"unusable root", []string{"--root", filepath.Join(root, "missing")}, nil, 2},
		{"duplicate root", []string{"--root", root, "--root", root}, nil, 2},
		{"outside scope", []string{"--root", root, "--path", "../outside"}, nil, 2},
		{"absolute scope", []string{"--root", root, "--path", root}, nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			code := cli.Run(t.Context(), append([]string{"portability"}, tc.args...), &out, &diag)
			if code != tc.code {
				t.Fatalf("exit %d, want %d, stdout %q, stderr %q", code, tc.code, out.String(), diag.String())
			}
			if code == 2 {
				if out.Len() != 0 || diag.Len() == 0 {
					t.Fatalf("stdout %q, stderr %q", out.String(), diag.String())
				}
				return
			}
			var findings []struct{ Check, Artifact, Message string }
			if err := json.Unmarshal(out.Bytes(), &findings); err != nil || findings == nil || diag.Len() != 0 {
				t.Fatalf("stdout %q, stderr %q, err %v", out.String(), diag.String(), err)
			}
			got := make([]string, 0, len(findings))
			for _, finding := range findings {
				if finding.Check != "line-endings" || finding.Message == "" {
					t.Fatalf("unexpected finding: %+v", finding)
				}
				got = append(got, finding.Artifact)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("findings %q, want %q", got, tc.want)
			}
		})
	}
	missing := git("unavailable invented object", "-C", root, "hash-object", "--stdin")
	git("", "-C", root, "update-index", "--info-only", "--add", "--cacheinfo", "100644,"+missing+",unavailable.go")
	var out, diag bytes.Buffer
	code := cli.Run(t.Context(), []string{"portability", "--root", root}, &out, &diag)
	if code != 2 || out.Len() != 0 || !strings.Contains(diag.String(), "unavailable.go") {
		t.Fatalf("missing indexed blob: exit %d, stdout %q, stderr %q", code, out.String(), diag.String())
	}
}
