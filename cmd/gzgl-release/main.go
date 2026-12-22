// Command gzgl-release is run from the publisher module root.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"context"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/catalog"
	"github.com/tvproductions/gzglite/internal/release"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const patch = "1.27.5"

func main() {
	version, err := bundle.Version()
	check(err)
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "generate" {
		check(generate(true))
		return
	}
	flags := flag.NewFlagSet("package", flag.ExitOnError)
	tag := flags.String("tag", "", "annotated tag")
	out := flags.String("out", "", "new distribution directory")
	if len(os.Args) > 1 && os.Args[1] == "package" {
		flags.Parse(os.Args[2:])
		if flags.NArg() == 0 && *tag == "v"+version && *out != "" {
			check(pack(*tag, *out))
			return
		}
	}
	fmt.Fprintln(os.Stderr, "usage: gzgl-release version | generate | package --tag v"+version+" --out DIR")
	os.Exit(2)
}
func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(write bool) error {
	files, e := bundle.CatalogFiles()
	if e != nil {
		return e
	}
	files[bundle.ManifestPath], e = bundle.ManifestBytes()
	if e != nil {
		return e
	}
	for path, data := range files {
		if write {
			if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
				return e
			}
			if e = os.WriteFile(path, data, 0644); e != nil {
				return e
			}
		} else if b, e := os.ReadFile(path); e != nil || !bytes.Equal(data, b) {
			return fmt.Errorf("regenerate %s", path)
		}
	}
	findings, e := catalog.Check(".")
	if e != nil {
		return e
	}
	if len(findings) > 0 {
		return fmt.Errorf("catalog: %v", findings)
	}
	return nil
}

func git(args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Stderr = os.Stderr
	b, e := c.Output()
	return strings.TrimSpace(string(b)), e
}

func candidate(tag string) (release.Manifest, error) {
	var m release.Manifest
	version, err := bundle.Version()
	if err != nil {
		return m, err
	}
	if runtime.Version() != "go"+patch || os.Getenv("GOTOOLCHAIN") != "local" || os.Getenv("GOWORK") != "off" {
		return m, errors.New("require Go " + patch + ", GOTOOLCHAIN=local and GOWORK=off")
	}
	status, e := git("status", "--porcelain", "--untracked-files=all", "--ignored")
	if e != nil || status != "" {
		return m, errors.New("require a clean publisher checkout including ignored files")
	}
	head, e := git("rev-parse", "HEAD")
	if e != nil {
		return m, e
	}
	obj, e := git("rev-parse", "--verify", "refs/tags/"+tag+"^{tag}")
	if e != nil {
		return m, fmt.Errorf("require annotated release tag: %w", e)
	}
	body, e := git("cat-file", "tag", obj)
	if e != nil || tag != "v"+version || !strings.HasPrefix(body, "object "+head+"\ntype commit\ntag "+tag+"\n") {
		return m, errors.New("annotated release tag must point directly to HEAD")
	}
	ctx := context.Background()
	tree, err := worktree.Open(ctx, ".")
	if err != nil {
		return m, err
	}
	if err := release.CheckTaggedChangelog(ctx, tree, version); err != nil {
		return m, err
	}
	if e = generate(false); e != nil {
		return m, e
	}
	p, e := bundle.Embedded()
	if e != nil {
		return m, e
	}
	if p.Marketplace != "gzglite-"+strings.ReplaceAll(version, ".", "-") {
		return m, errors.New("bundle mismatch")
	}
	return release.Manifest{Version: version, Tag: tag, TagObject: obj, Commit: head, GoPatch: patch, PayloadSHA256: p.Digest, HistorySHA256: p.HistorySHA256}, nil
}

func pack(tag, out string) error {
	m, e := candidate(tag)
	if e != nil {
		return e
	}
	scratch, e := os.MkdirTemp("", "gzgl-release-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(scratch)
	const prefix = "-X github.com/tvproductions/gzglite/internal/bundle.archive"
	flags := prefix + "Version=" + m.Version + " " + prefix + "Commit=" + m.Commit
	return writeAssets(out, m, func(target string) ([]byte, error) {
		system, arch, _ := strings.Cut(target, "/")
		path := filepath.Join(scratch, system)
		cmd := exec.Command("go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-ldflags", flags, "-o", path, "./cmd/gzglite")
		cmd.Env = buildEnvironment(system, arch)
		cmd.Stderr = os.Stderr
		if e := cmd.Run(); e != nil {
			return nil, e
		}
		return os.ReadFile(path)
	})
}

func buildEnvironment(system, arch string) []string {
	return append(os.Environ(), "GOOS="+system, "GOARCH="+arch, "CGO_ENABLED=0", "GOFLAGS=", "GOENV=off",
		"GOAMD64=v1", "GOARM64=v8.0", "GOEXPERIMENT=")
}
