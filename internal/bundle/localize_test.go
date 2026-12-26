package bundle

import (
	"github.com/tvproductions/gzglite/internal/testfixture"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalizeCatalog(t *testing.T) {
	h := testfixture.Catalog(t)
	for version, commit := range h.Commits {
		for _, host := range []string{"codex", "claude"} {
			r, p, err := lookupCatalog(t.Context(), host, version, h.Dir)
			if err != nil || r.Commit != commit || r.Version != version || r.Repository != testfixture.Publisher || p.Digest == "" || p.Digest != r.PayloadSHA256 || p.Marketplace != "gzglite-"+strings.ReplaceAll(version, ".", "-") || len(p.Components) != 1 || p.Components[0].Name != "gz-skills" {
				t.Fatalf("%s %s: %+v %v", host, version, r, err)
			}
		}
	}
	for _, version := range []string{"0.2", "v0.2.0", "0.2.0+meta", "0.2.0-rc.1", "0.2.7"} {
		if _, _, err := lookupCatalog(t.Context(), "claude", version, h.Dir); err == nil {
			t.Error(version)
		}
	}
	const path = ".claude-plugin/marketplace.json"
	for _, tc := range []struct{ file, was, now string }{
		{path, "gzglite-0-3-0", "wrong"}, {path, "./plugins/gzglite", "./plugins/other"},
		{path, `}]}`, `},{"name":"gzglite","source":"./plugins/gzglite"}]}`},
		{ManifestPath, "payload_sha256", "digest"}, {"internal/bundle/payload/bundle.json", "gz-skills", "other"},
	} {
		h.Git(t, "checkout", "-q", "--detach", h.Commits["0.3.0"])
		data, err := os.ReadFile(filepath.Join(h.Dir, tc.file))
		if err != nil {
			t.Fatal(err)
		}
		h.Write(t, tc.file, strings.Replace(string(data), tc.was, tc.now, 1))
		h.Git(t, "commit", "-qam", "mutated catalog")
		h.Git(t, "tag", "-f", "-a", "v0.3.0", "-m", "mutated")
		if _, _, err := lookupCatalog(t.Context(), "claude", "0.3.0", h.Dir); err == nil {
			t.Errorf("accepted %s mutation", tc.was)
		}
	}
	h.Git(t, "tag", "-f", "v0.3.0", h.Commits["0.3.0"])
	if _, _, err := lookupCatalog(t.Context(), "codex", "0.3.0", h.Dir); err == nil {
		t.Fatal("accepted lightweight tag")
	}
}
