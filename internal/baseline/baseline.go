// Package baseline assesses a checkout and runs explicitly requested Go checks.
package baseline

import (
	"bytes"
	"context"
	"fmt"
	"go/version"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/tvproductions/gzglite/internal/adoption"
	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/worktree"
)

// Check records one declaration, observation, or executed command.
type Check struct {
	Name    string   `json:"check"`
	State   string   `json:"state"`
	Message string   `json:"message,omitempty"`
	Paths   []string `json:"paths,omitempty"`
}

// Report lists the static observations followed by any requested Go checks.
type Report struct {
	SchemaVersion int     `json:"schema_version"`
	GoVersion     string  `json:"go_version,omitempty"`
	Checks        []Check `json:"checks"`
}

func (r *Report) add(name, state, message string, paths ...string) {
	r.Checks = append(r.Checks, Check{name, state, message, paths})
}

func (r Report) HasFindings() bool {
	for _, c := range r.Checks {
		switch c.State {
		case "gap", "blocked", "failed":
			return true
		}
	}
	return false
}

func supported(v string) bool {
	return version.IsValid(v) && version.Lang(v) == "go1.27" && version.Compare(v, "go1.27.5") >= 0
}

const metadataLimit = 4 << 20

func metadata(root *os.Root, name string) (string, error) {
	fi, e := root.Lstat(name)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s must be a regular file", name)
	}
	f, e := root.Open(name)
	if e != nil {
		return "", e
	}
	defer f.Close()
	const limit = metadataLimit
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > limit {
		return "", fmt.Errorf("%s exceeds metadata size limit", name)
	}
	return string(b), e
}

func moduleVersion(data string) (string, bool) {
	f, err := modfile.Parse("go.mod", []byte(data), nil)
	if err != nil || f.Module == nil || f.Go == nil {
		return "", false
	}
	v := "go" + f.Go.Version
	return v, supported(v)
}

func normalized(data string) bool {
	for line := range strings.SplitSeq(data, "\n") {
		f := strings.Fields(line)
		if len(f) > 1 && !strings.HasPrefix(f[0], "#") && (slices.Contains(f[1:], "text") || slices.Contains(f[1:], "text=auto")) {
			return true
		}
	}
	return false
}

type inputs struct {
	sources     []string
	authored    bool
	layoutOK    bool
	formatBlock string
}

func inspect(ctx context.Context, tr worktree.Tree, verify bool) (Report, inputs, error) {
	r := Report{SchemaVersion: 1}
	var in inputs
	root, e := os.OpenRoot(tr.Root)
	if e != nil {
		return r, in, e
	}
	defer root.Close()
	data, e := metadata(root, "go.mod")
	if e != nil {
		return r, in, e
	}
	v, ok := moduleVersion(data)
	in.layoutOK = ok
	if ok {
		r.add("module", "matched", v, "go.mod")
	} else {
		r.add("module", "gap", "require a root module declaring Go 1.27.5 or a later 1.27 patch", "go.mod")
	}
	target, e := bundle.BuildIdentity()
	if e != nil {
		return r, in, e
	}
	s, e := adoption.BoundedStatus(tr, target, metadataLimit)
	if e != nil {
		return r, in, e
	}
	attrs, e := metadata(root, ".gitattributes")
	if e != nil {
		return r, in, e
	}
	var layouts, workflows []string
	e = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e := ctx.Err(); e != nil {
			return e
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() == "go.work" || (d.Name() == "go.mod" && p != "go.mod") {
			layouts = append(layouts, p)
		}
		if d.Type().IsRegular() && path.Dir(p) == ".github/workflows" && (path.Ext(p) == ".yml" || path.Ext(p) == ".yaml") {
			workflows = append(workflows, p)
		}
		return nil
	})
	if e != nil {
		return r, in, e
	}
	slices.Sort(layouts)
	if len(layouts) > 0 {
		in.layoutOK = false
		r.add("layout", "gap", "workspace or nested module requires project-owned verification", layouts...)
	} else {
		r.add("layout", "matched", "no workspace or nested module found")
	}
	if normalized(attrs) {
		r.add("normalization", "matched", "root policy declares text normalization", ".gitattributes")
	} else if !verify {
		r.add("normalization", "gap", "recommend a root .gitattributes text normalization policy", ".gitattributes")
	}
	state := "gap"
	if s.State == "adopted" {
		state = "matched"
	} else if verify && s.State == "unadopted" {
		state = "not_applicable"
	}
	r.add("managed-artifacts", state, s.State, s.Findings...)
	if len(workflows) > 0 {
		r.add("ci-configuration", "matched", "workflow files present", workflows...)
	} else if !verify {
		r.add("ci-configuration", "gap", "no GitHub Actions workflow files found")
	}
	r.add("ci-result", "requires_execution", "no CI run observed")
	r.add("native-discovery", "requires_execution", "no native host discovery observed")
	if !verify {
		r.add("go-checks", "requires_execution", "run gzglite verify")
		return r, in, nil
	}
	index, e := tr.ListIndex(ctx)
	if e != nil {
		return r, in, e
	}
	for rec := range bytes.SplitSeq(index, []byte{0}) {
		if len(rec) == 0 {
			continue
		}
		header, p, ok := strings.Cut(string(rec), "\t")
		fields := strings.Fields(header)
		if !ok || len(fields) != 3 {
			return r, in, fmt.Errorf("invalid Git index record")
		}
		if strings.HasSuffix(p, ".go") && (fields[0] == "100644" || fields[0] == "100755") {
			if fields[2] != "0" {
				return r, in, fmt.Errorf("unmerged Go source %q", p)
			}
			in.authored = in.authored || !strings.HasPrefix(p, "vendor/")
			info, err := root.Lstat(filepath.FromSlash(p))
			if err != nil || !info.Mode().IsRegular() {
				in.formatBlock = fmt.Sprintf("tracked Go source %q is not a readable regular file", p)
				continue
			}
			in.sources = append(in.sources, "./"+p)
		}
	}
	return r, in, nil
}

// Diff observes the checkout without invoking the adopter toolchain.
func Diff(ctx context.Context, tr worktree.Tree) (Report, error) {
	r, _, e := inspect(ctx, tr, false)
	return r, e
}

func goCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	c.Dir = dir
	// A nonempty whitespace value overrides GOENV defaults and parses as no flags.
	c.Env = append(c.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS= ")
	return c
}

func run(ctx context.Context, dir string, args ...string) (string, error) {
	b, e := goCommand(ctx, dir, args...).CombinedOutput()
	return strings.TrimSpace(string(b)), e
}

// buildDir keeps build products outside the checkout even with a project-local TMPDIR.
func buildDir(root string) (string, error) {
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return "", err
	}
	temp, err = filepath.Abs(temp)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	if rel, e := filepath.Rel(real, temp); e == nil && (rel == "." || filepath.IsLocal(rel)) {
		temp = filepath.Dir(real)
		if temp == real {
			return "", fmt.Errorf("no scratch directory outside checkout")
		}
	}
	return os.MkdirTemp(temp, "gzglite-build-")
}

// Verify runs the single-module checks with the local Go toolchain.
func Verify(ctx context.Context, tr worktree.Tree) (Report, error) {
	return verifyWithGo(ctx, tr, "go")
}

func verifyWithGo(ctx context.Context, tr worktree.Tree, goTool string) (Report, error) {
	r, in, e := inspect(ctx, tr, true)
	if e != nil {
		return r, e
	}
	reason := ""
	if !in.layoutOK {
		reason = "unsupported module declaration or layout"
	}
	if reason == "" {
		out, err := run(ctx, tr.Root, goTool, "env", "GOVERSION")
		if err != nil {
			reason = fmt.Sprintf("cannot observe Go version: %v %s", err, out)
		} else {
			r.GoVersion = out
			if !supported(out) {
				reason = "unsupported Go version " + out
			}
		}
	}
	if reason == "" {
		r.add("toolchain", "passed", r.GoVersion)
	} else {
		r.add("toolchain", "blocked", reason)
	}
	var packages int
	var owned map[string]bool
	var inventoryErr error
	if reason == "" {
		packages, owned, inventoryErr = listOwnedPackages(ctx, tr, goTool)
	}
	for _, cmd := range []struct {
		name string
		args []string
	}{
		{"gofmt", append([]string{"gofmt", "-l"}, in.sources...)},
		{"tidy", []string{goTool, "mod", "tidy", "-diff"}},
		{"mod-verify", []string{goTool, "mod", "verify"}},
		{"vet", []string{goTool, "vet", "-mod=readonly", "./..."}},
		{"test", nil},
		{"build", []string{goTool, "build", "-mod=readonly", "-o"}},
	} {
		if reason != "" {
			r.add(cmd.name, "blocked", reason)
			continue
		}
		switch cmd.name {
		case "vet", "test", "build":
			if inventoryErr != nil {
				r.add(cmd.name, "blocked", inventoryErr.Error())
				continue
			}
			if packages == 0 {
				if cmd.name == "test" && in.authored {
					r.add("test", "failed", ownedTestRequired+"; no packages matched")
				} else {
					r.add(cmd.name, "not_applicable", "no packages matched")
				}
				continue
			}
		}
		if cmd.name == "test" {
			state, output := runTests(ctx, tr.Root, goTool, in.authored, owned)
			r.add("test", state, output)
			continue
		}
		if cmd.name == "gofmt" && in.formatBlock != "" {
			r.add(cmd.name, "blocked", in.formatBlock)
			continue
		}
		if cmd.name == "gofmt" && len(in.sources) == 0 {
			r.add(cmd.name, "passed", "no tracked Go files")
			continue
		}
		if cmd.name == "build" {
			scratch, err := buildDir(tr.Root)
			if err != nil {
				r.add(cmd.name, "blocked", err.Error())
				continue
			}
			defer os.RemoveAll(scratch)
			cmd.args = append(cmd.args, scratch+string(filepath.Separator), "./...")
		}
		out, err := run(ctx, tr.Root, cmd.args...)
		if _, failed := err.(*exec.ExitError); cmd.name == "build" && failed && out == "go: no main packages to build" {
			// Go rejects directory output when the module contains only libraries.
			out, err = run(ctx, tr.Root, goTool, "build", "-mod=readonly", "-o", os.DevNull, "./...")
			out = strings.TrimSpace("library build (-o " + os.DevNull + ") " + out)
		}
		state := "passed"
		if err != nil {
			if _, ok := err.(*exec.ExitError); ok {
				state = "failed"
			} else {
				state = "blocked"
			}
			out = strings.TrimSpace(err.Error() + " " + out)
		} else if cmd.name == "gofmt" && out != "" {
			state = "failed"
		}
		r.add(cmd.name, state, out)
	}
	return r, nil
}
