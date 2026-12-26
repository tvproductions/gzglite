// Package testfixture provides an offline publisher for release and adoption tests.
package testfixture

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const Publisher = "https://github.com/tvproductions/gzglite"

type History struct {
	Dir     string
	Commits map[string]string
}

func (h History) Git(t *testing.T, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = h.Dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "GIT_") {
			command.Env = append(command.Env, kv)
		}
	}
	command.Env = append(command.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (h History) Write(t *testing.T, path, body string) {
	t.Helper()
	file := filepath.Join(h.Dir, path)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func Catalog(t *testing.T) History {
	t.Helper()
	h := History{t.TempDir(), map[string]string{}}
	h.Git(t, "init", "--quiet", "--template=")
	h.Git(t, "config", "user.name", "Fixture")
	h.Git(t, "config", "user.email", "fixture@example.invalid")
	h.Git(t, "config", "core.autocrlf", "false")
	type entry struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	}
	for i, version := range []string{"0.2.0", "0.2.1", "0.3.0"} {
		name := "gzglite-" + strings.ReplaceAll(version, ".", "-")
		def := fmt.Sprintf(`{"name":"gzglite","version":%q,"repository":%q,"components":[{"name":"gz-skills","repository":"https://example.invalid/skills","release":"v1.0.%d","revision":"%040x","enabled_by_default":true}]}`, version, Publisher, i+1, i+21)
		entries := []entry{{"bundle.json", fmt.Sprintf("%x", sha256.Sum256([]byte(def)))}}
		compact, err := json.Marshal(entries)
		if err != nil {
			t.Fatal(err)
		}
		h.Write(t, "internal/bundle/payload/bundle.json", def)
		h.Write(t, "internal/bundle/payload.manifest.json", fmt.Sprintf(`{"schema_version":1,"files":%s,"payload_sha256":"%x"}`, compact, sha256.Sum256(compact)))
		h.Write(t, ".agents/plugins/marketplace.json", fmt.Sprintf(`{"name":%q,"plugins":[{"name":"gzglite","source":{"source":"local","path":"./plugins/gzglite"}}]}`, name))
		h.Write(t, ".claude-plugin/marketplace.json", fmt.Sprintf(`{"name":%q,"plugins":[{"name":"gzglite","source":"./plugins/gzglite"}]}`, name))
		h.Git(t, "add", ".")
		h.Git(t, "commit", "-qm", version)
		h.Git(t, "tag", "-a", "v"+version, "-m", version)
		h.Commits[version] = h.Git(t, "rev-parse", "HEAD")
	}
	return h
}
