package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tvproductions/gzglite/internal/release"
)

type member struct {
	name string
	data []byte
}

func notices(version string) ([]member, error) {
	files := []member{}
	goLicense := filepath.Join(runtime.GOROOT(), "LICENSE")
	if _, err := os.Stat(goLicense); os.IsNotExist(err) && filepath.Base(runtime.GOROOT()) == "libexec" {
		goLicense = filepath.Join(filepath.Dir(runtime.GOROOT()), "LICENSE")
	}
	const lite = "docs/reference/gzlite/v0.14.1/"
	for _, src := range []struct{ name, path string }{
		{"README.md", "cmd/gzgl-release/README.md"},
		{"GZ-Lite-LICENSE", lite + "LICENSE"}, {"GZ-Lite-NOTICE", lite + "NOTICE"},
		{"Go-LICENSE", goLicense},
		{"go-toml-LICENSE", "cmd/gzgl-release/go-toml-LICENSE"},
		{"x-mod-LICENSE", "cmd/gzgl-release/x-mod-LICENSE"},
	} {
		data, e := os.ReadFile(src.path)
		if e != nil {
			return nil, e
		}
		if src.name == "README.md" {
			data = bytes.ReplaceAll(data, []byte("{{VERSION}}"), []byte(version))
		}
		files = append(files, member{src.name, data})
	}
	return files, nil
}

func archive(windows bool, bin []byte, docs []member) ([]byte, error) {
	var buf bytes.Buffer
	if windows {
		z := zip.NewWriter(&buf)
		for _, f := range append(docs, member{"gzglite.exe", bin}) {
			w, e := z.Create(f.name)
			if e != nil {
				return nil, e
			}
			if _, e = w.Write(f.data); e != nil {
				return nil, e
			}
		}
		if e := z.Close(); e != nil {
			return nil, e
		}
		return buf.Bytes(), nil
	}
	g := gzip.NewWriter(&buf)
	tr := tar.NewWriter(g)
	for _, f := range append(docs, member{"gzglite", bin}) {
		h := tar.Header{Name: f.name, Mode: 0644, Size: int64(len(f.data))}
		if f.name == "gzglite" {
			h.Mode = 0755
		}
		if e := tr.WriteHeader(&h); e != nil {
			return nil, e
		}
		if _, e := tr.Write(f.data); e != nil {
			return nil, e
		}
	}
	if e := tr.Close(); e != nil {
		return nil, e
	}
	if e := g.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

func writeAssets(out string, m release.Manifest, build func(string) ([]byte, error)) error {
	docs, e := notices(m.Version)
	if e != nil {
		return e
	}
	notes, e := os.ReadFile("cmd/gzgl-release/release-notes.md")
	if e != nil {
		return e
	}
	notes = bytes.ReplaceAll(notes, []byte("{{VERSION}}"), []byte(m.Version))
	if e = os.Mkdir(out, 0755); e != nil {
		return e
	}
	var sums strings.Builder
	save := func(name string, b []byte) (string, error) {
		hash := fmt.Sprintf("%x", sha256.Sum256(b))
		fmt.Fprintf(&sums, "%s  %s\n", hash, name)
		return hash, os.WriteFile(filepath.Join(out, name), b, 0644)
	}
	for _, target := range []string{"darwin/arm64", "linux/amd64", "windows/amd64"} {
		bin, e := build(target)
		if e != nil {
			return e
		}
		win := target == "windows/amd64"
		data, e := archive(win, bin, docs)
		if e != nil {
			return e
		}
		ext := ".tar.gz"
		if win {
			ext = ".zip"
		}
		name := "gzglite_" + m.Version + "_" + strings.ReplaceAll(target, "/", "_") + ext
		hash, e := save(name, data)
		if e != nil {
			return e
		}
		m.Assets = append(m.Assets, release.Asset{Filename: name, Target: target, SHA256: hash})
	}
	b, e := json.MarshalIndent(m, "", "  ")
	if e != nil {
		return e
	}
	if _, e = save("release-manifest.json", append(b, '\n')); e != nil {
		return e
	}
	if _, e = save("release-notes.md", notes); e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(out, "SHA256SUMS"), []byte(sums.String()), 0644)
}
