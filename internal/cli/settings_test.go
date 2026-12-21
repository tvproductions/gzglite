package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tvproductions/gzglite/internal/cli"
)

func TestSettingsCommand(t *testing.T) {
	project := filepath.Join(t.TempDir(), "invented café")
	if out, err := exec.Command("git", "init", "-q", project).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	for _, tc := range []struct {
		name, status string
		args         []string
		code         int
	}{
		{"missing action", "", nil, 2},
		{"unknown action", "", []string{"remove", "--project", project}, 2},
		{"missing root", "", []string{"inspect"}, 2},
		{"unusable root", "", []string{"inspect", "--project", filepath.Join(project, "missing")}, 2},
		{"missing profile", "", []string{"select", "--project", project}, 2},
		{"unknown profile", "", []string{"select", "--project", project, "--profile", "fast"}, 2},
		{"profile on inspect", "", []string{"inspect", "--project", project, "--profile", "lite"}, 2},
		{"duplicate project", "", []string{"inspect", "--project", project, "--project", project}, 2},
		{"wrong flag spelling", "", []string{"inspect", "-project", project}, 2},
		{"select before initialization", "", []string{"select", "--project", project, "--profile", "lite"}, 1},
		{"inspect", "absent", []string{"inspect", "--project", project}, 0},
		{"initialize", "created", []string{"initialize", "--project=" + project}, 0},
		{"select", "updated", []string{"select", "--profile", "heavy", "--project", project}, 0},
		{"downgrade", "", []string{"select", "--project", project, "--profile", "lite"}, 1},
		{"inspect after select", "present", []string{"inspect", "--project", project}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := cli.Run(t.Context(), append([]string{"project-settings"}, tc.args...), &stdout, &stderr)
			if code != tc.code {
				t.Fatalf("exit %d, want %d, stdout %q, stderr %q", code, tc.code, stdout.String(), stderr.String())
			}
			if code != 0 {
				if stdout.Len() != 0 || stderr.Len() == 0 {
					t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
				}
				return
			}
			var result struct{ Status, Settings string }
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result.Status != tc.status || result.Settings != ".gz-skills/settings.json" || stderr.Len() != 0 {
				t.Fatalf("stdout %q, stderr %q, err %v", stdout.String(), stderr.String(), err)
			}
		})
	}
	p := filepath.Join(project, ".gz-skills", "settings.json")
	if err := os.WriteFile(p, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"inspect", "initialize"} {
		var stdout, stderr bytes.Buffer
		code := cli.Run(t.Context(), []string{"project-settings", action, "--project", project}, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("%s malformed settings: exit %d, stdout %q, stderr %q", action, code, stdout.String(), stderr.String())
		}
	}
}
