// Package settings manages the project-owned work-progression setting.
package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const path = ".gz-skills/settings.json"

// ErrInvalidSettings indicates an unsupported settings file.
var ErrInvalidSettings = errors.New("invalid settings")

type Report struct {
	Settings string  `json:"settings"`
	Status   string  `json:"status"`
	Profile  *string `json:"profile"`
}

type document struct {
	Version int     `json:"schema_version"`
	Profile *string `json:"profile"`
}

// Inspect observes settings without acquiring the writer lock.
func Inspect(tree worktree.Tree) (Report, error) {
	report, _, err := load(tree)
	return report, err
}

// Initialize exclusively publishes absent settings with the profile unset.
func Initialize(ctx context.Context, tree worktree.Tree) (Report, error) {
	return write(ctx, tree, nil)
}

// Select records the project's mode without activating Backplane.
func Select(ctx context.Context, tree worktree.Tree, profile string) (Report, error) {
	if profile != "lite" && profile != "heavy" {
		return Report{}, fmt.Errorf("select requires a lite or heavy profile")
	}
	return write(ctx, tree, &profile)
}

func load(tree worktree.Tree) (Report, change.Image, error) {
	report := Report{Settings: path}
	if err := worktree.CheckOwnership(tree); err != nil {
		return report, change.Image{}, err
	}
	image, err := change.Capture(tree, path)
	if err != nil {
		return report, image, err
	}
	switch image.Kind {
	case "absent":
		report.Status = "absent"
	case "file":
		profile, err := decode(image.Data)
		if err != nil {
			return report, image, fmt.Errorf("%s: %w: %v", path, ErrInvalidSettings, err)
		}
		report.Status, report.Profile = "present", profile
	default:
		return report, image, fmt.Errorf("%s must be a regular file", path)
	}
	return report, image, nil
}

func decode(data []byte) (*string, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("expected UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	fields := make(map[string]json.RawMessage, 2)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok || (key != "schema_version" && key != "profile") {
			return nil, fmt.Errorf("unexpected settings field")
		}
		if _, seen := fields[key]; seen {
			return nil, fmt.Errorf("duplicate %s field", key)
		}
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, err
		}
		fields[key] = raw
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') {
		return nil, fmt.Errorf("expected end of settings object")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after settings object")
	}
	if string(fields["schema_version"]) != "1" {
		return nil, fmt.Errorf("schema_version must be integer 1")
	}
	var profile *string
	if err := json.Unmarshal(fields["profile"], &profile); err != nil || (profile != nil && *profile != "lite" && *profile != "heavy") {
		return nil, fmt.Errorf("profile must be null, lite, or heavy")
	}
	return profile, nil
}

func write(ctx context.Context, tree worktree.Tree, selected *string) (Report, error) {
	var report Report
	engine := change.Engine{Tree: tree}
	result, err := engine.WriteSingle(ctx, func() (change.Change, error) {
		current, before, err := load(tree)
		if err != nil {
			return change.Change{}, err
		}
		report = current
		if selected != nil {
			if current.Status == "absent" {
				return change.Change{}, fmt.Errorf("settings are absent; initialize the project first")
			}
			if current.Profile != nil && *current.Profile == "heavy" && *selected == "lite" {
				return change.Change{}, fmt.Errorf("heavy-to-lite reversal is unsupported")
			}
		}
		if current.Status == "present" && (selected == nil || (current.Profile != nil && *current.Profile == *selected)) {
			return change.New(path, "unchanged", "preserve existing settings", before, before), nil
		}
		data, err := json.MarshalIndent(document{Version: 1, Profile: selected}, "", "  ")
		if err != nil {
			return change.Change{}, err
		}
		data = append(data, '\n')
		report.Profile = selected
		if current.Status == "absent" {
			report.Status = "created"
			return change.New(path, "create", "initialize project settings", before, change.File(data, 0644)), nil
		}
		report.Status = "updated"
		return change.New(path, "replace", "record selected project profile", before, change.File(data, before.Mode)), nil
	})
	if err != nil {
		switch result.Status {
		case "published":
			report.Status = result.Status
			return report, err
		case "publication_uncertain":
			return Report{Settings: path, Status: result.Status}, err
		default:
			return Report{}, err
		}
	}
	return report, nil
}
