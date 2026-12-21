package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

// TestTaggedModule serves just the private candidate from a file proxy.
// Dependencies are downloaded normally and authenticated by Go.
func TestTaggedModule(t *testing.T) {
	if os.Getenv("GZGLITE_TEST_MODULE") != "1" {
		t.Skip("requires isolated tagged checkout on Linux or macOS")
	}
	t.Chdir("../..")
	m, e := candidate("v" + version)
	if e != nil {
		t.Fatal(e)
	}
	const path = "github.com/tvproductions/gzglite"
	root := t.TempDir()
	base := filepath.Join(root, "proxy", path, "@v")
	if e = os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	stamp, e := git("show", "-s", "--format=%cI", m.Commit)
	if e != nil {
		t.Fatal(e)
	}
	for name, data := range map[string][]byte{
		"list":          []byte(m.Tag + "\n"),
		m.Tag + ".mod":  read(t, "go.mod"),
		m.Tag + ".info": []byte(`{"Version":"` + m.Tag + `","Time":"` + stamp + `"}`),
	} {
		if e = os.WriteFile(filepath.Join(base, name), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	file, e := os.Create(filepath.Join(base, m.Tag+".zip"))
	if e != nil {
		t.Fatal(e)
	}
	if e = zip.CreateFromVCS(file, module.Version{Path: path, Version: m.Tag}, ".", m.Commit, ""); e != nil {
		t.Fatal(e)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	t.Chdir(root)
	t.Setenv("GOPROXY", "file://"+filepath.Join(root, "proxy")+",https://proxy.golang.org")
	t.Setenv("GONOSUMDB", path)
	t.Setenv("GOPATH", filepath.Join(root, "go"))
	t.Setenv("GOMODCACHE", filepath.Join(root, "mod"))
	t.Setenv("GOBIN", filepath.Join(root, "bin"))
	t.Setenv("GOFLAGS", "-modcacherw")
	out, e := exec.Command("go", "install", path+"/cmd/gzglite@"+m.Tag).CombinedOutput()
	if e != nil {
		t.Fatal(e, string(out))
	}
	b, e := exec.Command(filepath.Join(root, "bin", "gzglite"), "version", "--json").Output()
	var id bundle.Release
	if e != nil || json.Unmarshal(b, &id) != nil || id != (bundle.Release{Version: m.Version, Repository: "https://" + path, PayloadSHA256: m.PayloadSHA256}) {
		t.Fatal(e, string(b))
	}
	t.Log(string(b))
}
