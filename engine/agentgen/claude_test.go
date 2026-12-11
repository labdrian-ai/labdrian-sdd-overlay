package agentgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The body ClaudeInstructions reads out of the Claude file of every role is the body the role projects from its source
// roles/<name>/body.md.
func TestClaudeInstructionsIsTheBodyOfTheClaudeFileOfEveryRole(t *testing.T) {
	artifacts, err := Artifacts(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, a := range artifacts {
		files[a.Path] = a.Content
	}
	type projected struct {
		name string
		body func(source string) (string, error)
	}
	var all []projected
	for _, r := range roles {
		all = append(all, projected{r.name, r.body})
	}
	for _, r := range all {
		t.Run(r.name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("..", "..", "roles", r.name, "body.md"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := r.body(string(source))
			if err != nil {
				t.Fatal(err)
			}
			got, err := ClaudeInstructions([]byte(files["agents/"+r.name+".md"]))
			if err != nil || got != want {
				t.Errorf("ClaudeInstructions = %q, %v; want %q", got, err, want)
			}
		})
	}
}

// A file the generator did not write is refused, and the error says what is not its shape.
func TestClaudeInstructionsRefusesAFileTheGeneratorDidNotWrite(t *testing.T) {
	const keys = "name: reviewer\ndescription: d\nmodel: sonnet\ntools: Read, Grep, Glob\n"
	for _, c := range []struct{ name, file, want string }{
		{"an empty file", "", "opening"},
		{"no opening fence", keys + "---\n\nbody\n", "opening"},
		{"no closing fence", "---\n" + keys + "\nbody\n", "tools"},
		{"a missing key", "---\nname: reviewer\ndescription: d\ntools: Read\n---\n\nbody\n", "model"},
		{"keys out of order", "---\ndescription: d\nname: reviewer\nmodel: sonnet\ntools: Read\n---\n\nbody\n", "name"},
		{"a fifth key that is not skills", "---\n" + keys + "thinking: high\n---\n\nbody\n", "closing"},
		{"skills before tools", "---\nname: builder\ndescription: d\nmodel: sonnet\nskills: [test-first]\ntools: Read\n---\n\nbody\n", "tools"},
		{"a sixth key after skills", "---\n" + keys + "skills: [test-first]\nthinking: high\n---\n\nbody\n", "closing"},
		{"no blank line after the fence", "---\n" + keys + "---\nbody\n", "blank"},
		{"a comment line before name", "---\n# x\n" + keys + "---\n\nbody\n", "name"},
		{"a key line before name", "---\nfoo: bar\n" + keys + "---\n\nbody\n", "name"},
		{"a comment line between two keys", "---\nname: reviewer\n# c\ndescription: d\nmodel: sonnet\ntools: Read\n---\n\nbody\n", "description"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := ClaudeInstructions([]byte(c.file))
			if err == nil || !strings.Contains(err.Error(), c.want) || got != "" {
				t.Errorf("ClaudeInstructions = %q, %v; want an error naming %q", got, err, c.want)
			}
		})
	}
}

// The skills line a role may carry after its tools is part of the shape the generator writes, and the body
// after it is read back as it is.
func TestClaudeInstructionsReadsTheBodyAfterASkillsLine(t *testing.T) {
	file := "---\nname: builder\ndescription: d\nmodel: sonnet\ntools: Read\nskills: [test-first]\n---\n\nbody\n"
	if got, err := ClaudeInstructions([]byte(file)); err != nil || got != "body\n" {
		t.Errorf("ClaudeInstructions = %q, %v; want %q", got, err, "body\n")
	}
}
