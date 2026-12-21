package settings_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/settings"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const settingsPath = ".gz-skills/settings.json"

func fixture(t *testing.T) worktree.Tree {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	tree, err := worktree.Open(t.Context(), root)
	check(t, err)
	return tree
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, path, data string) {
	t.Helper()
	check(t, os.MkdirAll(filepath.Dir(path), 0755))
	check(t, os.WriteFile(path, []byte(data), 0644))
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	check(t, err)
	return string(data)
}

func TestSettingsLifecycle(t *testing.T) {
	tree := fixture(t)
	ctx := t.Context()
	file := filepath.Join(tree.Root, settingsPath)

	report, err := settings.Inspect(tree)
	check(t, err)
	if report.Status != "absent" || report.Settings != settingsPath || report.Profile != nil {
		t.Fatalf("initial inspect: %+v", report)
	}
	if _, err := os.Lstat(filepath.Join(tree.GitDir, "gzglite.lock")); !os.IsNotExist(err) {
		t.Fatalf("inspect created or accessed lock: %v", err)
	}
	if _, err := settings.Select(ctx, tree, "lite"); err == nil {
		t.Fatal("selected profile before initialization")
	}
	if _, err := os.Lstat(filepath.Dir(file)); !os.IsNotExist(err) {
		t.Fatalf("settings parent appeared: %v", err)
	}

	report, err = settings.Initialize(ctx, tree)
	check(t, err)
	var decoded map[string]any
	check(t, json.Unmarshal([]byte(read(t, file)), &decoded))
	want := map[string]any{"schema_version": float64(1), "profile": nil}
	if report.Status != "created" || report.Profile != nil || !reflect.DeepEqual(decoded, want) {
		t.Fatalf("initialize: %+v, settings %v", report, decoded)
	}

	report, err = settings.Select(ctx, tree, "lite")
	check(t, err)
	if report.Status != "updated" || report.Profile == nil || *report.Profile != "lite" {
		t.Fatalf("select lite: %+v", report)
	}

	const formattedLite = "{ \"profile\" : \"lite\", \"schema_version\" : 1 }\n"
	put(t, file, formattedLite)
	report, err = settings.Initialize(ctx, tree)
	check(t, err)
	if report.Status != "present" || report.Profile == nil || *report.Profile != "lite" || read(t, file) != formattedLite {
		t.Fatalf("initialize existing settings: %+v", report)
	}
	report, err = settings.Select(ctx, tree, "lite")
	check(t, err)
	if report.Status != "present" || read(t, file) != formattedLite {
		t.Fatalf("same-profile select: %+v", report)
	}

	report, err = settings.Select(ctx, tree, "heavy")
	check(t, err)
	if report.Status != "updated" || report.Profile == nil || *report.Profile != "heavy" {
		t.Fatalf("select heavy: %+v", report)
	}
	heavy := read(t, file)
	if _, err := settings.Select(ctx, tree, "lite"); err == nil || read(t, file) != heavy {
		t.Fatal("heavy-to-lite reversal should fail with original bytes intact")
	}
	report, err = settings.Inspect(tree)
	check(t, err)
	if report.Status != "present" || report.Profile == nil || *report.Profile != "heavy" {
		t.Fatalf("inspect heavy: %+v", report)
	}

	for dir, want := range map[string][]string{tree.Root: {".git", ".gz-skills"}, filepath.Dir(file): {"settings.json"}} {
		entries, err := os.ReadDir(dir)
		check(t, err)
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		if !reflect.DeepEqual(names, want) {
			t.Fatalf("%s contains %v, want %v", dir, names, want)
		}
	}
}

func TestSettingsRefusesUnsafeExistingState(t *testing.T) {
	for name, data := range map[string]string{
		"invalid JSON":           "{",
		"duplicate profile":      `{"schema_version":1,"profile":"lite","profile":null}`,
		"escaped duplicate":      `{"schema_version":1,"profile":null,"profi\u006ce":null}`,
		"duplicate version":      `{"schema_version":1,"profile":null,"schema_version":1}`,
		"unknown field":          `{"schema_version":1,"profile":null,"owner":"example"}`,
		"wrong case":             `{"Schema_Version":1,"profile":null}`,
		"missing field":          `{"schema_version":1}`,
		"numeric string version": `{"schema_version":"1","profile":null}`,
		"float version":          `{"schema_version":1.0,"profile":null}`,
		"exponent version":       `{"schema_version":1e0,"profile":null}`,
		"boolean version":        `{"schema_version":true,"profile":null}`,
		"unsupported version":    `{"schema_version":2,"profile":null}`,
		"invalid profile":        `{"schema_version":1,"profile":"other"}`,
		"profile type":           `{"schema_version":1,"profile":true}`,
		"trailing data":          `{"schema_version":1,"profile":null} {}`,
		"non-object":             `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			tree := fixture(t)
			file := filepath.Join(tree.Root, settingsPath)
			put(t, file, data)
			refuseSettings(t, tree)
			if read(t, file) != data {
				t.Fatal("invalid settings were rewritten")
			}
		})
	}
	for _, name := range []string{"settings link", "parent link", "gzkit marker", "parent file", "settings directory"} {
		t.Run(name, func(t *testing.T) {
			tree := fixture(t)
			target := t.TempDir()
			const original = `{"schema_version":1,"profile":null}`
			protected := filepath.Join(target, "settings.json")
			put(t, protected, original)
			file := filepath.Join(tree.Root, settingsPath)
			parent := filepath.Dir(file)
			var link string
			switch name {
			case "settings link":
				check(t, os.Mkdir(parent, 0755))
				link = file
				target = protected
			case "parent link":
				link = parent
			case "gzkit marker":
				put(t, file, original)
				protected = file
				check(t, os.Mkdir(filepath.Join(tree.Root, ".gzkit"), 0755))
			case "parent file":
				put(t, parent, original)
				protected = parent
			case "settings directory":
				protected = filepath.Join(file, "keep")
				put(t, protected, original)
			}
			if link != "" {
				if err := os.Symlink(target, link); err != nil {
					t.Skipf("symbolic links unavailable: %v", err)
				}
			}
			refuseSettings(t, tree)
			if read(t, protected) != original {
				t.Fatal("protected file was changed")
			}
			if link != "" {
				got, err := os.Readlink(link)
				check(t, err)
				if got != target {
					t.Fatalf("link target %q, want %q", got, target)
				}
			}
		})
	}
}

func refuseSettings(t *testing.T, tree worktree.Tree) {
	t.Helper()
	if _, err := settings.Inspect(tree); err == nil {
		t.Error("inspect accepted unsafe settings")
	}
	if _, err := settings.Initialize(t.Context(), tree); err == nil {
		t.Error("initialize accepted unsafe settings")
	}
	if _, err := settings.Select(t.Context(), tree, "heavy"); err == nil {
		t.Error("select accepted unsafe settings")
	}
}

type stopAfterJournal struct {
	context.Context
	path string
}

func (c stopAfterJournal) Err() error {
	if _, err := os.Stat(c.path); err == nil {
		return context.Canceled
	}
	return c.Context.Err()
}

func TestSettingsPendingRecovery(t *testing.T) {
	tree := fixture(t)
	file := filepath.Join(tree.Root, settingsPath)
	const original = `{"schema_version":1,"profile":"lite"}`
	put(t, file, original)
	engine := change.Engine{Tree: tree}
	plan := change.Plan{Operation: "freshen", Changes: []change.Change{
		change.New("new.txt", "create", "invented recovery fixture", change.Absent(), change.File([]byte("new"), 0644)),
	}}
	token, err := plan.Fingerprint(tree)
	check(t, err)
	journal := filepath.Join(tree.GitDir, "gzglite-journal.json")
	_, err = engine.Apply(stopAfterJournal{t.Context(), journal}, token, func() (change.Plan, error) { return plan, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected interrupted apply, got %v", err)
	}
	before := read(t, journal)
	report, err := settings.Inspect(tree)
	check(t, err)
	if report.Status != "present" || report.Profile == nil || *report.Profile != "lite" {
		t.Fatalf("read-only inspect with pending recovery: %+v", report)
	}
	for _, err := range []error{
		func() error { _, err := settings.Initialize(t.Context(), tree); return err }(),
		func() error { _, err := settings.Select(t.Context(), tree, "heavy"); return err }(),
	} {
		if err == nil || !strings.Contains(err.Error(), "recovery pending") {
			t.Errorf("writer should require pending recovery, got %v", err)
		}
	}
	if read(t, file) != original || read(t, journal) != before {
		t.Fatal("settings or recovery journal changed")
	}
}
