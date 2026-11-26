package skills

import (
	"bytes"
	"strings"
)

// FrontmatterFault says which fence of a SKILL.md or agent file is missing.
type FrontmatterFault int

const (
	// NoOpeningFence means the file does not start with a `---` line.
	NoOpeningFence FrontmatterFault = iota + 1
	// NoClosingFence means the file opens a frontmatter block and never closes it.
	NoClosingFence
)

func (f FrontmatterFault) String() string {
	switch f {
	case NoOpeningFence:
		return "file does not start with a `---` frontmatter fence"
	case NoClosingFence:
		return "file has no closing `---` frontmatter fence"
	}
	return "unknown frontmatter fault"
}

// splitFences cuts a file into the block between its two `---` lines and what follows. It is
// the one place that decides where a frontmatter is; SplitSkillFile reads it. fault is zero when both fences are there.
func splitFences(data []byte) (block, body string, fault FrontmatterFault) {
	data = bytes.TrimPrefix(data, utf8BOM)
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || !isFenceLine(lines[0]) {
		return "", "", NoOpeningFence
	}
	closeIdx := -1
	for i := 1; i < len(lines); i++ {
		if isFenceLine(lines[i]) {
			closeIdx = i
			break
		}
	}
	if closeIdx == -1 {
		return "", "", NoClosingFence
	}
	return strings.Join(lines[1:closeIdx], "\n"), strings.Join(lines[closeIdx+1:], "\n"), 0
}
