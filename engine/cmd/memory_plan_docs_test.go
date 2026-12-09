package main

import (
	"bytes"
	"strings"
	"testing"
)

// The memory instructions no longer carry the procedural candidates line (procedural-memory U3):
// the reference and the usage text of `memory plan --instructions` describe the block the engine
// renders, so neither names the T1/T2 contract, and both still say that writes are not limited.
func TestMemoryPlanInstructionsDocsNameNoProceduralContract(t *testing.T) {
	section := normalizeDocText(docSection(t, readRepositoryFile(t, "docs/reference.md"), "    plan --instructions [--project <id> --workflow <id>]\n", "under scope none it says to read no memory."))
	var out bytes.Buffer
	usage(&out)
	help := normalizeDocText(out.String())
	for name, text := range map[string]string{"docs/reference.md": section, "usage": help} {
		if strings.Contains(text, "T1/T2") {
			t.Errorf("%s still names the T1/T2 procedural contract of the memory instructions", name)
		}
		if !strings.Contains(text, "that writes are not limited") {
			t.Errorf("%s no longer says that the memory instructions leave writes unlimited", name)
		}
	}
}
