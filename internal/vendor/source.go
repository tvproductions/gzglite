// Package vendor reviews and applies immutable project skill snapshots.
package vendor

import (
	"context"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const repository = "https://github.com/tvproductions/gz-skills.git"

type Source struct{ Directory, Revision string }
type Snapshot struct {
	Repository string  `json:"repository"`
	Revision   string  `json:"revision"`
	Skills     []Skill `json:"skills"`
}

type Skill struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	SHA256      string `json:"sha256"`
	image       change.Image
}

func (s Snapshot) Names() []string {
	var names []string
	for _, v := range s.Skills {
		names = append(names, v.Name)
	}
	return names
}

func fetch(ctx context.Context, dir, rev string) error {
	var env []string
	for _, v := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(v), "GIT_") {
			env = append(env, v)
		}
	}
	for _, args := range [][]string{{"init", "--bare", "--quiet", "--template="}, {"fetch", "--depth=1", "--no-tags", "--no-recurse-submodules", "--", repository, rev}} {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		cmd.Env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=https")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git %s gz-skills %s: %w", args[0], rev, err)
		}
	}
	return nil
}

func Resolve(ctx context.Context, source Source, pinned string) (Snapshot, error) {
	s := Snapshot{Repository: repository, Revision: source.Revision}
	var tree worktree.Tree
	local := source.Directory != ""
	if local {
		w, err := worktree.Open(ctx, source.Directory)
		if err != nil {
			return Snapshot{}, err
		}
		tree = w
		head, err := tree.ReadGit(ctx, "rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return Snapshot{}, err
		}
		if s.Revision != "" && s.Revision != strings.TrimSpace(string(head)) {
			return Snapshot{}, fmt.Errorf("source HEAD differs from requested revision")
		}
		s.Revision = strings.TrimSpace(string(head))
		root, err := tree.ReadGit(ctx, "rev-parse", "--verify", s.Revision+"^{tree}")
		if err != nil {
			return Snapshot{}, err
		}
		// A content identity is portable across clones and reveals no checkout URL.
		s.Repository = "local-git:tree:" + strings.TrimSpace(string(root))
	} else if s.Revision == "" {
		s.Revision = pinned
	}
	if !revision.MatchString(s.Revision) {
		return Snapshot{}, fmt.Errorf("expected full lowercase commit SHA")
	}
	if !local {
		dir, err := os.MkdirTemp("", "gzglite-source-*")
		if err != nil {
			return Snapshot{}, err
		}
		defer os.RemoveAll(dir)
		if err = fetch(ctx, dir, s.Revision); err != nil {
			return Snapshot{}, err
		}
		tree = worktree.Tree{Root: dir, GitDir: dir}
		head, err := tree.ReadGit(ctx, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
		if err != nil || strings.TrimSpace(string(head)) != s.Revision {
			return Snapshot{}, fmt.Errorf("fetched revision mismatch")
		}
	}
	images, err := readTrees(ctx, tree, s.Revision, local)
	if err != nil {
		return Snapshot{}, err
	}
	for _, n := range slices.Sorted(maps.Keys(images)) {
		img := images[n]
		doc, ok := img.Children["SKILL.md"]
		if !ok {
			continue
		}
		fields := metadata(string(doc.Data))
		v := fields["govzero-version"]
		if !validName(n) || fields["name"] != n || !version.MatchString(v) {
			return Snapshot{}, fmt.Errorf("invalid skill metadata in %s", n)
		}
		s.Skills = append(s.Skills, Skill{n, v, fields["description"], digestTree(img), img})
	}
	if len(s.Skills) == 0 {
		return Snapshot{}, fmt.Errorf("no skills in source")
	}
	return s, nil
}

// Compare raw tracked bytes and the private index to HEAD without running
// checkout filters, diff drivers, hooks or lazy object fetches.
func readTrees(ctx context.Context, w worktree.Tree, rev string, local bool) (map[string]change.Image, error) {
	raw, err := w.ReadGit(ctx, "ls-tree", "-rz", rev)
	if err != nil {
		return nil, err
	}
	var index strings.Builder
	images := map[string]change.Image{}
	for record := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		header, path, _ := strings.Cut(record, "\t")
		f := strings.Fields(header)
		if len(f) != 3 || f[1] != "blob" || (f[0] != "100644" && f[0] != "100755") || !fs.ValidPath(path) || strings.ContainsAny(path, "\\:") || !utf8.ValidString(path) {
			return nil, fmt.Errorf("unsupported source entry %q", path)
		}
		fmt.Fprintf(&index, "%s %s 0\t%s\x00", f[0], f[2], path)
		mode := fs.FileMode(0644)
		if f[0] == "100755" {
			mode = 0755
		}
		var data []byte
		if local {
			img, e := change.CaptureFile(w, path, 1<<31)
			if e != nil {
				return nil, e
			}
			data = img.Data
			h := sha1.New()
			fmt.Fprintf(h, "blob %d\x00", len(data))
			h.Write(data)
			if img.Kind != "file" || fmt.Sprintf("%x", h.Sum(nil)) != f[2] || runtime.GOOS != "windows" && img.Mode&0100 != mode&0100 {
				return nil, fmt.Errorf("dirty source %s", path)
			}
		}
		parts := strings.Split(path, "/")
		if len(parts) < 3 || parts[0] != "skills" || slices.ContainsFunc(parts, transient) {
			continue
		}
		if !local {
			data, err = w.ReadGit(ctx, "cat-file", "blob", f[2])
			if err != nil {
				return nil, err
			}
		}
		children := images
		for _, part := range parts[1 : len(parts)-1] {
			if _, ok := children[part]; !ok {
				children[part] = change.Directory(0755, map[string]change.Image{})
			}
			children = children[part].Children
		}
		children[parts[len(parts)-1]] = change.File(data, mode)
	}
	if local {
		staged, e := w.ListIndex(ctx)
		if e != nil {
			return nil, e
		}
		others, e := w.Untracked(ctx)
		if e != nil {
			return nil, e
		}
		if string(staged) != index.String() || len(others) > 0 {
			return nil, fmt.Errorf("source has staged or untracked changes")
		}
	}
	return images, nil
}

// HasSkillMetadata recognizes the versioned headers of copied skills even
// after the project lock is gone. It does not establish ownership.
func HasSkillMetadata(data []byte) bool {
	fields := metadata(string(data))
	return validName(fields["name"]) && version.MatchString(fields["govzero-version"])
}

func metadata(doc string) map[string]string {
	fields := map[string]string{}
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	if lines[0] != "---" {
		return nil
	}
	meta := false
	for _, line := range lines[1:] {
		if line == "---" {
			return fields
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if strings.TrimSpace(key) == key {
			meta = key == "metadata"
			if key != "name" && key != "description" {
				continue
			}
		} else if !meta || strings.TrimSpace(key) != "govzero-version" {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := fields[key]; exists {
			return nil
		}
		fields[key] = strings.Trim(strings.TrimSpace(value), "'\x22")
	}
	return nil
}
