// Package release verifies an exact annotated publisher candidate, read-only.
package release

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/catalog"
	"github.com/tvproductions/gzglite/internal/worktree"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

const (
	module     = "github.com/tvproductions/gzglite"
	repository = "https://" + module
	api        = "https://api.github.com/repos/tvproductions/gzglite"
	patch      = "1.27.5"
)

type Asset struct {
	Filename string `json:"filename"`
	Target   string `json:"target"`
	SHA256   string `json:"sha256"`
}

type Manifest struct {
	Version       string  `json:"version"`
	Tag           string  `json:"tag"`
	TagObject     string  `json:"tag_object"`
	Commit        string  `json:"commit"`
	GoPatch       string  `json:"go_patch"`
	PayloadSHA256 string  `json:"payload_sha256"`
	HistorySHA256 string  `json:"history_sha256"`
	Assets        []Asset `json:"assets"`
}

// Observation points to the maintainer's retained evidence for one matrix cell.
type Observation struct {
	Target         string         `json:"target"`
	SHA256         string         `json:"sha256"`
	Kind           string         `json:"kind"`
	Environment    Environment    `json:"environment"`
	TagObject      string         `json:"tag_object"`
	EvidenceSHA256 string         `json:"evidence_sha256"`
	Evidence       string         `json:"evidence"`
	Result         string         `json:"result"`
	Identity       bundle.Release `json:"identity"`
}

// Environment records the observed platform separately from the archive target.
// Native sessions can use another machine on the same OS and architecture.
type Environment struct {
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	OSRelease    string `json:"os_release"`
	Shell        string `json:"shell"`
	ShellVersion string `json:"shell_version"`
	Runner       string `json:"runner,omitempty"`
	Host         string `json:"host,omitempty"`
	HostVersion  string `json:"host_version,omitempty"`
}

func (e Environment) matches(target, kind string) bool {
	runner := map[string]string{"darwin/arm64": "macos-15", "linux/amd64": "ubuntu-24.04", "windows/amd64": "windows-2025"}[target]
	shell := "bash"
	if target == "windows/amd64" {
		shell = "pwsh"
	}
	if runner == "" || e.OS+"/"+e.Arch != target || e.Shell != shell || strings.TrimSpace(e.OSRelease) == "" || strings.TrimSpace(e.ShellVersion) == "" {
		return false
	}
	switch kind {
	case "installed", "adopter":
		return e.Runner == runner && e.Host == "" && e.HostVersion == ""
	case "codex", "claude":
		return (e.Runner == "" || e.Runner == runner) && e.Host == kind && strings.TrimSpace(e.HostVersion) != ""
	}
	return false
}

// Evidence is a single private filename. Never follow links or interpret
// evidence text as a command or URL.
func (r Observation) retained(dir *os.Root) bool {
	if !filepath.IsLocal(r.Evidence) || strings.ContainsAny(r.Evidence, "/\\:") {
		return false
	}
	for _, path := range []string{"dist", "dist/evidence"} {
		info, err := dir.Lstat(path)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	path := "dist/evidence/" + r.Evidence
	info, err := dir.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 128<<20 {
		return false
	}
	data, err := dir.ReadFile(path)
	return err == nil && len(bytes.TrimSpace(data)) != 0 && r.EvidenceSHA256 == fmt.Sprintf("%x", sha256.Sum256(data))
}

type Report struct {
	Published bool     `json:"published"`
	Findings  []string `json:"findings"`
}

type publicReader func(context.Context, string) ([]byte, error)

func Check(ctx context.Context, root string, published bool) (Report, error) {
	build, err := bundle.BuildIdentity()
	if err != nil {
		return Report{}, err
	}
	var read publicReader
	if published {
		read = download
	}
	return check(ctx, root, build, read)
}

func check(ctx context.Context, root string, build bundle.Release, read publicReader) (Report, error) {
	tree, err := worktree.Open(ctx, root)
	if err != nil {
		return Report{}, err
	}
	report := Report{Findings: []string{}}
	add := func(msg string) { report.Findings = append(report.Findings, msg) }
	git := func(args ...string) string {
		data, err := tree.ReadGit(ctx, args...)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(data))
	}
	origin := strings.TrimSuffix(git("config", "--get-all", "remote.origin.url"), ".git")
	if origin != repository && origin != "git@github.com:tvproductions/gzglite" {
		add("publisher origin must identify " + repository)
	}
	version, err := bundle.Version()
	if err != nil {
		return report, err
	}
	tag := "v" + version
	commit := git("rev-parse", "--verify", "HEAD")
	ref := "refs/tags/" + tag
	object := git("rev-parse", "--verify", ref+"^{tag}")
	if len(commit) != 40 || len(object) != 40 || !strings.HasPrefix(git("cat-file", "tag", ref), "object "+commit+"\ntype commit\ntag "+tag+"\n") {
		add("expected annotated tag " + tag + " directly targeting HEAD")
	} else if err := CheckTaggedChangelog(ctx, tree, version); err != nil {
		add(err.Error())
	}
	mod, err := modfile.Parse("go.mod", []byte(git("show", "HEAD:go.mod")), nil)
	if err != nil || mod.Module == nil || mod.Module.Mod.Path != module || mod.Go == nil || mod.Go.Version != patch {
		add("publisher go.mod must declare " + module + " and Go " + patch)
	}
	payload, err := bundle.Embedded()
	if err != nil {
		return Report{}, err
	}
	expected := bundle.Release{Repository: repository, Version: version, Commit: commit, PayloadSHA256: payload.Digest}
	if build != expected || runtime.Version() != "go"+patch {
		add("build identity mismatch: run the extracted candidate for " + tag + " at HEAD with Go " + patch)
	}
	manifest, err := bundle.ManifestBytes()
	if err != nil {
		return Report{}, err
	}
	blobMatches := func(file string, data []byte) bool {
		blob, err := tree.ReadGit(ctx, "cat-file", "blob", "HEAD:"+file)
		return err == nil && bytes.Equal(data, blob)
	}
	if !blobMatches(bundle.ManifestPath, manifest) {
		add("tagged payload manifest differs from the embedded bundle")
	}
	tracked := []string{
		".agents/plugins/marketplace.json", ".claude-plugin/marketplace.json",
		"plugins/gzglite/.claude-plugin/plugin.json", "plugins/gzglite/.codex-plugin/plugin.json",
		"plugins/gzglite/skills/gzgl-update/SKILL.md", "plugins/gzglite/skills/gzgl-update/agents/openai.yaml",
		bundle.ManifestPath, "go.mod",
	}
	err = fs.WalkDir(payload.Files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(payload.Files, path)
		if err != nil {
			return err
		}
		tracked = append(tracked, "internal/bundle/payload/"+path)
		if !blobMatches("internal/bundle/payload/"+path, data) {
			add("tagged payload mismatch: " + path)
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	findings, err := catalog.Check(tree.Root)
	if err != nil {
		return Report{}, err
	}
	for _, f := range findings {
		add(f.Artifact + ": " + f.Message)
	}
	paths := []string{".agents/plugins/marketplace.json", ".claude-plugin/marketplace.json", "plugins/gzglite", "internal/bundle/payload", bundle.ManifestPath, "go.mod"}
	listed := git(append([]string{"ls-tree", "-r", "--name-only", "HEAD", "--"}, paths...)...)
	slices.Sort(tracked)
	if listed != strings.Join(tracked, "\n") {
		add("tagged catalog and payload inventory differs from the expected release")
	}
	if status, err := tree.ReadGit(ctx, append([]string{"status", "--porcelain", "--untracked-files=all", "--"}, paths...)...); err != nil || len(status) != 0 {
		add("publisher catalog, payload and go.mod must match the tag")
	}
	return checkDist(ctx, tree.Root, report, expected, object, payload.HistorySHA256, read)
}

// CheckTaggedChangelog reads the committed changelog after the caller has
// verified that the annotated release tag targets HEAD directly.
func CheckTaggedChangelog(ctx context.Context, tree worktree.Tree, version string) error {
	// The published v0.1.0 tag predates the dated changelog gate.
	if semver.Compare("v"+version, "v0.2.0") < 0 {
		return nil
	}
	data, err := tree.ReadGit(ctx, "cat-file", "blob", "HEAD:CHANGELOG.md")
	if err != nil {
		return fmt.Errorf("tagged v%s requires CHANGELOG.md: %w", version, err)
	}
	return checkChangelog(data, version)
}

func checkChangelog(data []byte, version string) error {
	var fence string
	var current, content bool
	count := 0
	for raw := range strings.SplitSeq(string(data), "\n") {
		line := strings.TrimRight(raw, " \t\r")
		fenced := strings.TrimLeft(line, " ")
		if fence != "" {
			if rest, ok := strings.CutPrefix(fenced, fence); len(line)-len(fenced) <= 3 && ok && strings.TrimSpace(strings.TrimLeft(rest, fence[:1])) == "" {
				fence = ""
			}
			continue
		}
		if len(line)-len(fenced) <= 3 {
			if strings.HasPrefix(fenced, "```") || strings.HasPrefix(fenced, "~~~") {
				length := len(fenced) - len(strings.TrimLeft(fenced, fenced[:1]))
				fence = fenced[:length]
				continue
			}
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			fields := strings.Fields(heading)
			current = len(fields) > 0 && fields[0] == version
			if !current {
				continue
			}
			count++
			if len(fields) != 3 || fields[1] != "-" {
				return fmt.Errorf("CHANGELOG.md entry for %s must be dated YYYY-MM-DD", version)
			}
			if _, err := time.Parse(time.DateOnly, fields[2]); err != nil {
				return fmt.Errorf("CHANGELOG.md entry for %s has an invalid date", version)
			}
		} else if current && line != "" && !strings.HasPrefix(line, "#") {
			content = true
		}
	}
	if count != 1 || !content {
		return fmt.Errorf("CHANGELOG.md must contain one dated release entry with content for %s", version)
	}
	return nil
}

func checkDist(ctx context.Context, root string, report Report, expected bundle.Release, object, history string, read publicReader) (Report, error) {
	add := func(msg string) { report.Findings = append(report.Findings, msg) }
	dir, err := os.OpenRoot(root)
	if err != nil {
		return Report{}, err
	}
	defer dir.Close()
	files := map[string][]byte{}
	load := func(name string) []byte {
		file := "dist/" + name
		info, err := dir.Lstat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 128<<20 {
			return nil
		}
		data, err := dir.ReadFile(file)
		if err != nil {
			return nil
		}
		if name != "qualification.json" {
			files[name] = data
		}
		return data
	}
	var m Manifest
	if !decode(load("release-manifest.json"), &m) {
		add("missing or invalid dist/release-manifest.json")
		return report, nil
	}
	if m.Commit != expected.Commit || m.Tag != "v"+expected.Version || m.TagObject != object || m.Version != expected.Version ||
		m.GoPatch != patch || m.PayloadSHA256 != expected.PayloadSHA256 || m.HistorySHA256 != history {
		add("release manifest does not match the annotated tag, Go patch or embedded history and payload")
	}
	if len(load("release-notes.md")) == 0 {
		add("missing dist/release-notes.md")
	}
	targets := []string{"darwin/arm64", "linux/amd64", "windows/amd64"}
	if len(m.Assets) != len(targets) {
		add("expected three candidate archives")
	}
	var sums strings.Builder
	var want []Asset
	for _, target := range targets {
		suffix := ".tar.gz"
		if target == "windows/amd64" {
			suffix = ".zip"
		}
		name := "gzglite_" + expected.Version + "_" + strings.ReplaceAll(target, "/", "_") + suffix
		data := load(name)
		asset := Asset{name, target, fmt.Sprintf("%x", sha256.Sum256(data))}
		if len(data) == 0 || !slices.Contains(m.Assets, asset) {
			add("missing or mismatched archive: " + name)
		}
		want = append(want, asset)
		fmt.Fprintf(&sums, "%s  %s\n", asset.SHA256, name)
	}
	for _, name := range []string{"release-manifest.json", "release-notes.md"} {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(files[name]), name)
	}
	if string(load("SHA256SUMS")) != sums.String() {
		add("dist/SHA256SUMS differs from the candidate files")
	}
	requiredKinds := []string{"installed", "adopter"}
	var rows []Observation
	validRows := decode(load("qualification.json"), &rows)
	// Earlier candidate records may also contain private native discovery rows.
	rows = slices.DeleteFunc(rows, func(r Observation) bool {
		return r.Kind == "codex" || r.Kind == "claude"
	})
	if !validRows || len(rows) != len(requiredKinds)*len(targets) {
		add("dist/qualification.json must contain six required qualification observations")
	}
	for _, a := range want {
		for _, kind := range requiredKinds {
			if !slices.ContainsFunc(rows, func(r Observation) bool {
				return r.Target == a.Target && r.SHA256 == a.SHA256 && r.Kind == kind && r.Result == "pass" &&
					r.Identity == expected && r.TagObject == object && r.Environment.matches(a.Target, kind) && r.retained(dir)
			}) {
				add("missing passing qualification for " + a.Target + " " + kind)
			}
		}
	}
	if read != nil && len(report.Findings) == 0 {
		if err := verifyPublic(ctx, read, "v"+expected.Version, object, files); err != nil {
			add("published verification: " + err.Error())
		} else {
			report.Published = true
		}
	}
	return report, nil
}

func decode(data []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}

func verifyPublic(ctx context.Context, read publicReader, tag, object string, files map[string][]byte) error {
	var ref struct{ Object struct{ Type, SHA string } }
	data, err := read(ctx, api+"/git/ref/tags/"+tag)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, &ref) != nil || ref.Object.Type != "tag" || ref.Object.SHA != object {
		return fmt.Errorf("public tag object differs from the qualified tag")
	}
	var rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool
		Prerelease bool
		Assets     []struct{ Name string }
	}
	data, err = read(ctx, api+"/releases/tags/"+tag)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, &rel) != nil || rel.Tag != tag || rel.Draft || rel.Prerelease || len(rel.Assets) != len(files) {
		return fmt.Errorf("expected final GitHub release %s with all candidate assets", tag)
	}
	for _, a := range rel.Assets {
		if _, ok := files[a.Name]; !ok {
			return fmt.Errorf("unexpected or duplicate asset %q", a.Name)
		}
		data, err := read(ctx, repository+"/releases/download/"+tag+"/"+a.Name)
		if err != nil {
			return err
		}
		if !bytes.Equal(data, files[a.Name]) {
			return fmt.Errorf("asset mismatch: %s", a.Name)
		}
		delete(files, a.Name)
	}
	return nil
}

func download(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || req.URL.Scheme != "https" || req.URL.Host != "release-assets.githubusercontent.com" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot download %s", path)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", path, res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 128<<20+1))
	if err != nil || len(data) > 128<<20 {
		return nil, fmt.Errorf("cannot read %s", path)
	}
	return data, nil
}
