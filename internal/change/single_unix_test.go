//go:build darwin || linux

package change

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteSingleReportsPublishedFileAfterSyncFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replace bool
	}{
		{name: "exclusive creation"},
		{name: "replacement", replace: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := fixture(t)
			const relative = "settings/config.json"
			parent := filepath.Join(e.Tree.Root, "settings")
			file := filepath.Join(e.Tree.Root, relative)
			check(t, os.Mkdir(parent, 0755))
			if tc.replace {
				check(t, os.WriteFile(file, []byte("previous"), 0644))
			}
			expected := File([]byte("new and complete"), 0644)
			syncFailure := errors.New("invented directory sync failure")
			result, err := e.writeSingle(t.Context(), func() (Change, error) {
				return New(relative, "write", "invented settings fixture", capture(t, e, relative), expected), nil
			}, func(dir string) error {
				if dir != parent {
					t.Fatalf("unexpected directory to sync: %q", dir)
				}
				got := capture(t, e, relative)
				if got.Identity() != expected.Identity() {
					t.Fatalf("sync called before complete publication: %+v", got)
				}
				return syncFailure
			})
			if !errors.Is(err, syncFailure) || result.Status != "published" {
				t.Fatalf("write result %q with %v, want verified publication alongside sync failure", result.Status, err)
			}
			check(t, e.verify(relative, expected.Identity(), true))
			info, err := os.Stat(file)
			check(t, err)
			retry, err := e.WriteSingle(t.Context(), func() (Change, error) {
				return New(relative, "write", "invented retry", capture(t, e, relative), expected), nil
			})
			check(t, err)
			retryInfo, err := os.Stat(file)
			check(t, err)
			if retry.Status != "unchanged" || !os.SameFile(info, retryInfo) {
				t.Fatalf("retry rewrote known good bytes: %q", retry.Status)
			}
			if _, err := os.Lstat(e.location()); !os.IsNotExist(err) {
				t.Fatalf("settings unexpectedly created a recovery journal: %v", err)
			}
		})
	}
}

func TestWriteSingleParentSyncFailureCleansOnlyOwnEmptyParent(t *testing.T) {
	for _, mode := range []string{"empty", "populated", "replaced"} {
		t.Run(mode, func(t *testing.T) {
			e := fixture(t)
			const relative = "settings/config.json"
			parent := filepath.Join(e.Tree.Root, "settings")
			file := filepath.Join(e.Tree.Root, relative)
			syncFailure := errors.New("invented mkdir sync failure")
			result, err := e.writeSingle(t.Context(), func() (Change, error) {
				return New(relative, "create", "invented settings fixture", Absent(), File([]byte("settings"), 0644)), nil
			}, func(dir string) error {
				if dir != parent {
					t.Fatalf("unexpected directory to sync: %q", dir)
				}
				info, err := os.Stat(parent)
				if err != nil || !info.IsDir() {
					t.Fatalf("sync called before mkdir: %v, %v", info, err)
				}
				switch mode {
				case "populated":
					check(t, os.WriteFile(filepath.Join(parent, "third-party"), []byte("keep"), 0644))
				case "replaced":
					check(t, os.Rename(parent, parent+"-moved"))
					check(t, os.Mkdir(parent, 0755))
				}
				return syncFailure
			})
			if result.Status != "blocked" || !errors.Is(err, syncFailure) {
				t.Fatalf("mkdir sync failure result %q, %v", result.Status, err)
			}
			if _, err := os.Stat(file); !os.IsNotExist(err) {
				t.Fatalf("settings unexpectedly appeared: %v", err)
			}
			switch mode {
			case "empty":
				if _, err := os.Stat(parent); !os.IsNotExist(err) {
					t.Fatalf("failed initialization left its own empty parent: %v", err)
				}
			case "populated":
				data, err := os.ReadFile(filepath.Join(parent, "third-party"))
				check(t, err)
				if string(data) != "keep" {
					t.Fatalf("third-party file changed: %q", data)
				}
			case "replaced":
				_, err := os.Stat(parent)
				check(t, err)
				_, err = os.Stat(parent + "-moved")
				check(t, err)
			}
		})
	}
}

func TestWriteSinglePostPublicationObservationFailure(t *testing.T) {
	e := fixture(t)
	const relative = "a"
	file := filepath.Join(e.Tree.Root, relative)
	syncFailure := errors.New("invented directory sync failure")
	result, err := e.writeSingle(t.Context(), func() (Change, error) {
		return New(relative, "replace", "invented settings fixture", capture(t, e, relative), File([]byte("new"), 0644)), nil
	}, func(string) error {
		check(t, os.WriteFile(file, []byte("third-party"), 0644))
		return syncFailure
	})
	if result.Status != "publication_uncertain" || !errors.Is(err, syncFailure) {
		t.Fatalf("result %q, %v after a conflicting observation", result.Status, err)
	}
	if got := string(capture(t, e, relative).Data); got != "third-party" {
		t.Fatalf("third-party bytes changed: %q", got)
	}
}

func TestWriteSinglePreservesParentBehindRedirectedAncestor(t *testing.T) {
	e := fixture(t)
	ancestor := filepath.Join(e.Tree.Root, "container")
	check(t, os.Mkdir(ancestor, 0755))
	moved := filepath.Join(t.TempDir(), "moved")
	syncFailure := errors.New("invented mkdir sync failure")
	result, err := e.writeSingle(t.Context(), func() (Change, error) {
		return New("container/settings/config.json", "create", "invented settings fixture", Absent(), File([]byte("settings"), 0644)), nil
	}, func(string) error {
		check(t, os.Rename(ancestor, moved))
		check(t, os.Symlink(moved, ancestor))
		return syncFailure
	})
	if result.Status != "blocked" || !errors.Is(err, syncFailure) {
		t.Fatalf("redirected ancestor result %q, %v", result.Status, err)
	}
	if _, err := os.Stat(filepath.Join(moved, "settings")); err != nil {
		t.Fatalf("cleanup crossed a redirected ancestor: %v", err)
	}
}
