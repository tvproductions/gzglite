package baseline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tvproductions/gzglite/internal/worktree"
)

const ownedTestRequired = "tracked Go source requires a passing test in a project-owned package"

func listOwnedPackages(ctx context.Context, tr worktree.Tree, goTool string) (int, map[string]bool, error) {
	cmd := goCommand(ctx, tr.Root, goTool, "list", "-mod=readonly", "-json", "./...")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return 0, nil, fmt.Errorf("list Go packages: %w %s", err, bytes.TrimSpace(exit.Stderr))
		}
		return 0, nil, fmt.Errorf("list Go packages: %w", err)
	}
	root, err := filepath.EvalSymlinks(tr.Root)
	if err != nil {
		return 0, nil, err
	}
	owned := map[string]bool{}
	list := json.NewDecoder(bytes.NewReader(out))
	count := 0
	for {
		var pkg struct {
			Dir, ImportPath string
			Module          *struct{ Main bool }
		}
		err := list.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, nil, fmt.Errorf("decode Go package list: %w", err)
		}
		count++
		if pkg.Module == nil || !pkg.Module.Main {
			continue
		}
		dir, err := filepath.EvalSymlinks(pkg.Dir)
		if err != nil {
			return 0, nil, err
		}
		rel, err := filepath.Rel(root, dir)
		if err == nil && filepath.IsLocal(rel) {
			owned[pkg.ImportPath] = true
		}
	}
	return count, owned, nil
}

type testEvent struct {
	Action, Package, Test, Output string
}

func testOutcome(stream []byte, owned map[string]bool) (bool, error) {
	type testName struct{ pkg, test string }
	passed := map[testName]bool{}
	parents := map[testName]bool{}
	failed := false
	events := json.NewDecoder(bytes.NewReader(stream))
	for {
		var event testEvent
		err := events.Decode(&event)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return false, err
		}
		failed = failed || event.Action == "fail" || event.Action == "build-fail"
		if !owned[event.Package] || !strings.HasPrefix(event.Test, "Test") {
			continue
		}
		for name := event.Test; strings.Contains(name, "/"); {
			name = name[:strings.LastIndexByte(name, '/')]
			parents[testName{event.Package, name}] = true
		}
		if event.Action == "pass" {
			passed[testName{event.Package, event.Test}] = true
		}
	}
	if !failed {
		for name := range passed {
			if !parents[name] {
				return true, nil
			}
		}
	}
	return false, nil
}

func runTests(ctx context.Context, root, goTool string, required bool, owned map[string]bool) (string, string) {
	cmd := goCommand(ctx, root, goTool, "test", "-json", "-mod=readonly", "-count=1", "./...")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	events := json.NewDecoder(bytes.NewReader(stream))
	var log strings.Builder
	for events.More() {
		var event testEvent
		if err := events.Decode(&event); err != nil {
			log.Write(stream[events.InputOffset():])
			break
		}
		log.WriteString(event.Output)
	}
	message := strings.TrimSpace(log.String() + "\n" + stderr.String())
	if err != nil {
		var exit *exec.ExitError
		state := "blocked"
		if errors.As(err, &exit) && ctx.Err() == nil {
			state = "failed"
		}
		return state, strings.TrimSpace(err.Error() + "\n" + message)
	}
	passed, err := testOutcome(stream, owned)
	if err != nil {
		return "failed", strings.TrimSpace("decode Go test results: " + err.Error() + "\n" + message)
	}
	if required && !passed {
		return "failed", strings.TrimSpace(ownedTestRequired + "\n" + message)
	}
	return "passed", message
}
