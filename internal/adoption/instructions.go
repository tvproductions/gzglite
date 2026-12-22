package adoption

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/markdown"
	"github.com/tvproductions/gzglite/internal/worktree"
)

const (
	InstructionsPath = "AGENTS-gzglite.MD"
	agentsPath       = "AGENTS.md"
	instructionsLink = "[GZ Go Lite instructions](" + InstructionsPath + ")"
)

func instructionsLinkState(data []byte) (found bool, closing string) {
	var blocks markdown.Blocks
	for line := range strings.SplitSeq(string(data), "\n") {
		if blocks.Line(line) == instructionsLink {
			found = true
		}
	}
	return found, blocks.Closing()
}

func planInstructions(tree worktree.Tree, p *change.Plan, incoming []byte, prior Managed) (Managed, error) {
	fragment, err := change.Capture(tree, InstructionsPath)
	if err != nil {
		return Managed{}, err
	}
	p.Inputs[InstructionsPath] = fragment.Identity()
	result := change.File(incoming, 0644)
	if fragment.Kind == "file" {
		result = change.File(incoming, fragment.Mode)
		if !bytes.Equal(fragment.Data, incoming) && fragment.Identity().SHA256 != prior.SHA256 {
			return Managed{}, fmt.Errorf("%s: local content differs from the incoming fragment and has no matching installed baseline", InstructionsPath)
		}
	} else if fragment.Kind != "absent" {
		return Managed{}, fmt.Errorf("%s must be a regular file", InstructionsPath)
	}

	agents, err := change.Capture(tree, agentsPath)
	if err != nil {
		return Managed{}, err
	}
	if agents.Kind != "file" && agents.Kind != "absent" {
		return Managed{}, fmt.Errorf("%s must be a regular file", agentsPath)
	}
	p.Inputs[agentsPath] = agents.Identity()

	if fragment.Kind == "absent" {
		edit := change.New(InstructionsPath, "create", "install managed Go Lite instructions", fragment, result)
		edit.Diff = string(incoming)
		p.Changes = append(p.Changes, edit)
	} else if !bytes.Equal(fragment.Data, incoming) {
		edit := change.New(InstructionsPath, "update", "replace clean managed Go Lite instructions", fragment, result)
		edit.Diff = string(incoming)
		p.Changes = append(p.Changes, edit)
	}
	if linked, closing := instructionsLinkState(agents.Data); !linked {
		eol := "\n"
		if bytes.Contains(agents.Data, []byte("\r\n")) {
			eol = "\r\n"
		}
		data := bytes.Clone(agents.Data)
		if len(data) > 0 {
			if !bytes.HasSuffix(data, []byte("\n")) {
				data = append(data, eol...)
			}
			if closing != "" {
				data = append(data, closing+eol...)
			}
			if !bytes.HasSuffix(data, []byte(eol+eol)) {
				data = append(data, eol...)
			}
		}
		data = append(data, instructionsLink+eol...)
		action := "update"
		mode := agents.Mode
		if agents.Kind == "absent" {
			mode, action = 0644, "create"
		}
		edit := change.New(agentsPath, action, "link the Go Lite instruction fragment", agents, change.File(data, mode))
		edit.Diff = instructionsLink
		p.Changes = append(p.Changes, edit)
	}
	return Managed{Path: InstructionsPath, SHA256: result.Identity().SHA256}, nil
}
