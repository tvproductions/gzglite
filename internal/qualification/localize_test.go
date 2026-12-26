package qualification

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
)

// Replay a published adoption with independently identified executables.
// Passing the control twice checks the pre-feature command boundary.
func TestInstalledLocalize(t *testing.T) {
	baseline := os.Getenv("GZGLITE_LOCALIZE_BASELINE")
	if baseline == "" {
		t.Skip("requires the verified v0.2.1 control")
	}
	candidate := os.Getenv("GZGLITE_TEST_BINARY")
	if !filepath.IsAbs(baseline) || !filepath.IsAbs(candidate) {
		t.Fatal("set both absolute executable paths")
	}
	for _, host := range []string{"codex", "claude"} {
		t.Run(host, func(t *testing.T) {
			f := project(t)
			previous := f
			previous.exe = baseline
			identity := func(cli fixture) bundle.Release {
				var r bundle.Release
				if err := json.Unmarshal([]byte(cli.run(0, "version", "--json")), &r); err != nil {
					t.Fatal(err)
				}
				return r
			}
			published := identity(previous)
			if published.Version != "0.2.1" || published.Commit != "76a93efeb5cc72e9b4d4a078dda68ce88e933c7b" || published.PayloadSHA256 != "830596e1f8f28f2a64f55794583116eae197448be82bad665fc40045dec3d166" {
				t.Fatal("unexpected published control", published)
			}
			previous.apply("configure", "--project", ".", "--host", host)
			files := map[string]string{}
			for _, path := range []string{adoption.LockPath, adoption.ReadmePath, adoption.InstructionsPath, "AGENTS.md"} {
				files[path] = f.read(path)
			}
			lock, err := adoption.DecodeLock([]byte(files[adoption.LockPath]))
			if err != nil || lock.Release != published {
				t.Fatalf("baseline lock: %v", err)
			}
			args := []string{"localize", "--project", ".", "--host", host}
			if baseline == candidate {
				previous.run(2, args...)
				t.Log("published adoption accepts configure and rejects localize")
				return
			}
			running := identity(f)
			if running.Commit == published.Commit || running.PayloadSHA256 == published.PayloadSHA256 || len(running.Commit) != 40 {
				t.Fatal("expected distinct implementation", running)
			}
			t.Logf("implementation %s payload %s", running.Commit, running.PayloadSHA256)
			const old = "gzglite@gzglite-0-2-0"
			const sha = "8828fdfe1cfe23c4ee7ca70c232a5c628a843c14"
			url := published.Repository + ".git"
			user, path := filepath.Join(os.Getenv("CODEX_HOME"), "config.toml"), ".codex/config.toml"
			profile := fmt.Sprintf("[plugins.'%s']\nenabled=true\n[marketplaces.gzglite-0-2-0]\nsource_type='git'\nsource='%s'\nref='%s'\n", old, url, sha)
			if host == "claude" {
				user, path = filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"), ".claude/settings.json"
				profile = fmt.Sprintf(`{"enabledPlugins":{"%s":true},"extraKnownMarketplaces":{"gzglite-0-2-0":{"autoUpdate":false,"source":{"source":"git","url":"%s","ref":"%s"}}}}`, old, url, sha)
			}
			if err := os.WriteFile(user, []byte(profile), 0600); err != nil {
				t.Fatal(err)
			}
			before := f.read(path)
			check := func(want string) {
				t.Helper()
				for file, original := range files {
					if f.read(file) != original {
						t.Fatal("changed adoption baseline", file)
					}
				}
				raw, err := os.ReadFile(user)
				if err != nil || string(raw) != profile || f.read(path) != want {
					t.Fatal("unexpected settings change", err)
				}
			}
			fingerprint := f.review(args...)
			changed := before + "\n"
			f.put(path, changed)
			f.run(1, append(args, "--apply", "--fingerprint", fingerprint)...)
			check(changed)
			var result change.Result
			if err := json.Unmarshal([]byte(f.run(0, args...)), &result); err != nil || len(result.Changes) != 1 || result.Changes[0].Path != path || !strings.Contains(result.Changes[0].Diff, old) {
				t.Fatalf("unexpected preview %v", err)
			}
			f.run(0, append(args, "--apply", "--fingerprint", result.Fingerprint)...)
			expected := changed
			if host == "claude" {
				// Use the adopted settings as the byte baseline. Only one added
				// boolean is allowed. Whitespace and number spelling must survive.
				start := strings.Index(changed, `"enabledPlugins"`)
				if start < 0 {
					t.Fatal("missing Claude group")
				}
				close := strings.IndexByte(changed[start:], '}') + start
				expected = changed[:close] + `,"` + old + `":false` + changed[close:]
			} else {
				expected += "\n[plugins.\"" + old + "\"]\nenabled = false\n"
			}
			check(expected)
			if err := json.Unmarshal([]byte(f.run(0, args...)), &result); err != nil || len(result.Changes) != 0 || result.Fingerprint == "" {
				t.Fatal("nonempty repeat", err)
			}
			if !strings.Contains(f.run(0, "status", "--project", "."), `"state":"adopted"`) {
				t.Fatal("adoption drift")
			}
			check(expected)
		})
	}
}
