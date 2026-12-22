// Package markdown identifies lines outside Markdown code blocks and comments.
package markdown

import "strings"

// Blocks tracks fences and HTML comments across lines.
type Blocks struct {
	fence   string
	comment bool
}

// Line returns visible text after accounting for code blocks and comments.
func (b *Blocks) Line(line string) string {
	line = strings.TrimRight(line, " \t\r")
	left := strings.TrimLeft(line, " ")
	indented := len(line)-len(left) > 3 || strings.HasPrefix(left, "\t")
	if b.fence != "" {
		if rest, ok := strings.CutPrefix(left, b.fence); !indented && ok &&
			strings.TrimSpace(strings.TrimLeft(rest, b.fence[:1])) == "" {
			b.fence = ""
		}
		return ""
	}
	if !b.comment {
		if indented {
			return ""
		}
		if strings.HasPrefix(left, "```") || strings.HasPrefix(left, "~~~") {
			length := len(left) - len(strings.TrimLeft(left, left[:1]))
			b.fence = left[:length]
			return ""
		}
	}
	var visible strings.Builder
	for {
		if b.comment {
			_, rest, closed := strings.Cut(left, "-->")
			if !closed {
				return strings.TrimSpace(visible.String())
			}
			b.comment = false
			left = rest
		}
		before, rest, opened := strings.Cut(left, "<!--")
		visible.WriteString(before)
		if !opened {
			return strings.TrimSpace(visible.String())
		}
		b.comment = true
		left = rest
	}
}

// Closing gives the delimiter needed to append visible text after an open block.
func (b Blocks) Closing() string {
	if b.comment {
		return "-->"
	}
	return b.fence
}
