// Package portability checks the selected Git index for line-ending problems.
package portability

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tvproductions/gzglite/internal/worktree"
)

// Finding identifies a portability issue in a repository-relative artifact.
type Finding struct {
	Check    string `json:"check"`
	Artifact string `json:"artifact"`
	Message  string `json:"message"`
}

// Check reports line-ending findings in the Git index. Paths are literal
// repository-relative directory scopes. An empty list selects the whole index.
func Check(ctx context.Context, tree worktree.Tree, paths []string) ([]Finding, error) {
	scopes := make([]string, 0, len(paths))
	for _, dir := range paths {
		if !filepath.IsLocal(dir) || strings.ContainsRune(dir, 0) {
			return nil, fmt.Errorf("portability path %q must be a repository-relative directory", dir)
		}
		scopes = append(scopes, filepath.ToSlash(filepath.Clean(dir)))
	}

	listing, err := tree.ListIndex(ctx)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]string)
	seen := make(map[string]bool)
	for record := range bytes.SplitSeq(listing, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		meta, artifact, ok := strings.Cut(string(record), "\t")
		fields := strings.Fields(meta)
		if !ok || artifact == "" || len(fields) != 3 {
			return nil, fmt.Errorf("invalid Git index entry %q", record)
		}
		if fields[2] != "0" || seen[artifact] {
			return nil, fmt.Errorf("unresolved or ambiguous Git index entry %q", artifact)
		}
		seen[artifact] = true
		if (fields[0] == "100644" || fields[0] == "100755") && supported(artifact) && inScope(artifact, scopes) {
			entries[artifact] = fields[1]
		}
	}

	findings := make([]Finding, 0)
	for _, artifact := range slices.Sorted(maps.Keys(entries)) {
		oid := entries[artifact]
		kind, err := tree.ReadGit(ctx, "cat-file", "-t", oid)
		if err != nil {
			return nil, fmt.Errorf("inspect indexed artifact %q: %w", artifact, err)
		}
		if objectType := strings.TrimSuffix(string(kind), "\n"); objectType != "blob" {
			return nil, fmt.Errorf("indexed regular file %q refers to a %q object; expected a blob", artifact, objectType)
		}
		blob, err := tree.ReadGit(ctx, "cat-file", "blob", oid)
		if err != nil {
			return nil, fmt.Errorf("read indexed artifact %q: %w", artifact, err)
		}
		message := lineEndingMessage(blob)
		if message == "" {
			continue
		}
		if !utf8.ValidString(artifact) {
			return nil, fmt.Errorf("indexed artifact path %q cannot be represented as UTF-8 JSON", artifact)
		}
		findings = append(findings, Finding{Check: "line-endings", Artifact: artifact, Message: message})
	}
	return findings, nil
}

func supported(artifact string) bool {
	switch path.Base(artifact) {
	case "go.mod", "go.sum", "go.work", "go.work.sum", ".gitattributes", ".gitignore":
		return true
	}
	switch path.Ext(artifact) {
	case ".go", ".md", ".json", ".toml", ".yaml", ".yml", ".sh", ".ps1":
		return true
	}
	return false
}

func inScope(artifact string, scopes []string) bool {
	if len(scopes) == 0 {
		return true
	}
	for _, dir := range scopes {
		if dir == "." || strings.HasPrefix(artifact, dir+"/") {
			return true
		}
	}
	return false
}

func lineEndingMessage(blob []byte) string {
	var crlf, lf, printable, nonprintable int
	for i, b := range blob {
		switch {
		case b == 0 || (b == '\r' && (i+1 == len(blob) || blob[i+1] != '\n')):
			return ""
		case b == '\n':
			if i > 0 && blob[i-1] == '\r' {
				crlf++
			} else {
				lf++
			}
		case b == '\r', b == 0x1a && i+1 == len(blob):
			// Git's text scan ignores CR in CRLF and a terminal DOS EOF.
		case b == 0x7f, b < ' ' && b != '\b' && b != '\t' && b != '\f' && b != 0x1b:
			nonprintable++
		default:
			printable++
		}
	}
	// Match Git's index line-ending classification for control-heavy data.
	if crlf == 0 || printable/128 < nonprintable {
		return ""
	}
	if lf > 0 {
		return "Indexed content has mixed CRLF and LF line endings."
	}
	return "Indexed content has CRLF line endings."
}
