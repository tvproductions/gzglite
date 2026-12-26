package bundle

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
)

// The archive builder supplies these values from the exact annotated tag.
var archiveVersion, archiveCommit string

// Release identifies an executable or an exact adoption target.
type Release struct {
	Version       string `json:"version"`
	Repository    string `json:"repository"`
	Commit        string `json:"commit,omitempty"`
	PayloadSHA256 string `json:"payload_sha256"`
}

// BuildIdentity reports the build and embedded payload without contacting Git.
func BuildIdentity() (Release, error) {
	moduleVersion := "(devel)"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		moduleVersion = info.Main.Version
	}
	return buildIdentity(moduleVersion, archiveVersion, archiveCommit)
}

func buildIdentity(moduleVersion, injectedVersion, injectedCommit string) (Release, error) {
	d, err := readDefinition()
	if err != nil {
		return Release{}, err
	}
	payload, err := Embedded()
	if err != nil {
		return Release{}, err
	}
	release := Release{
		Version: strings.TrimPrefix(moduleVersion, "v"), Repository: d.Repository, PayloadSHA256: payload.Digest,
	}
	if injectedVersion != "" || injectedCommit != "" {
		version := strings.TrimPrefix(injectedVersion, "v")
		if version != d.Version || !fullCommit(injectedCommit) {
			return Release{}, fmt.Errorf("invalid archive version or commit for payload version %s", d.Version)
		}
		release.Version = version
		release.Commit = injectedCommit
	}
	return release, nil
}

// ResolveRelease validates the target for a forward adoption preview or apply.
// Tagged source installs are checked against the canonical publisher tag.
func ResolveRelease(ctx context.Context, suppliedRef string) (Release, error) {
	build, err := BuildIdentity()
	if err != nil {
		return Release{}, err
	}
	return resolveRelease(ctx, build, suppliedRef, build.Repository)
}

func resolveRelease(ctx context.Context, build Release, suppliedRef, repository string) (Release, error) {
	if build.Version == "(devel)" {
		return Release{}, fmt.Errorf("development build cannot target forward adoption; install the exact release")
	}
	d, err := readDefinition()
	if err != nil {
		return Release{}, err
	}
	if build.Version != d.Version {
		return Release{}, fmt.Errorf("version %q does not match the embedded release %s", build.Version, d.Version)
	}
	if suppliedRef != "" && !fullCommit(suppliedRef) {
		return Release{}, fmt.Errorf("--release-ref requires a full Git commit SHA")
	}
	if build.Commit != "" {
		if suppliedRef != "" && suppliedRef != build.Commit {
			return Release{}, fmt.Errorf("--release-ref does not match archive commit %s", build.Commit)
		}
		return build, nil
	}
	if suppliedRef == "" {
		return Release{}, fmt.Errorf("tagged source build requires --release-ref FULL_SHA")
	}

	dir, err := os.MkdirTemp("", "gzglite-release-*")
	if err != nil {
		return Release{}, err
	}
	defer os.RemoveAll(dir)
	commit, err := fetchTag(ctx, dir, repository, "v"+build.Version)
	if err != nil {
		return Release{}, err
	}
	if commit != suppliedRef {
		return Release{}, fmt.Errorf("canonical release tag %s resolves to %s, supplied %s", "v"+build.Version, commit, suppliedRef)
	}
	committed, err := gitOutput(ctx, dir, gitEnvironment(), "cat-file", "blob", commit+":"+ManifestPath)
	if err != nil {
		return Release{}, fmt.Errorf("read canonical payload manifest at %s: %w", commit, err)
	}
	expected, err := ManifestBytes()
	if err != nil {
		return Release{}, err
	}
	if !bytes.Equal(committed, expected) {
		return Release{}, fmt.Errorf("canonical payload manifest at %s differs from the embedded payload", commit)
	}
	build.Commit = commit
	return build, nil
}

func fetchTag(ctx context.Context, dir, repository, tag string) (string, error) {
	env := gitEnvironment()
	if _, err := gitOutput(ctx, dir, env, "init", "--bare", "--quiet", "--template="); err != nil {
		return "", err
	}
	ref := "refs/tags/" + tag
	if _, err := gitOutput(ctx, dir, env, "fetch", "--quiet", "--depth=1", "--no-tags", "--", repository, ref+":"+ref); err != nil {
		return "", fmt.Errorf("fetch canonical release tag %s: %w", tag, err)
	}
	if _, err := gitOutput(ctx, dir, env, "rev-parse", "--verify", ref+"^{tag}"); err != nil {
		return "", fmt.Errorf("canonical release %s requires an annotated tag: %w", tag, err)
	}
	peeled, err := gitOutput(ctx, dir, env, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(peeled))
	return commit, nil
}

func fullCommit(value string) bool {
	return len(value) == 40 && strings.IndexFunc(value, func(r rune) bool {
		return !strings.ContainsRune("0123456789abcdef", r)
	}) == -1
}

func gitEnvironment() []string {
	var env []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			env = append(env, entry)
		}
	}
	// Query the canonical URL in scratch Git without inheriting Git
	// redirection, URL rewrites, repository selection, or interactive prompts.
	return append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
}

func gitOutput(ctx context.Context, dir string, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) != 0 {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}
