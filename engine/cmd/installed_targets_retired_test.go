package main

// The 'installed-targets' verb is gone (remove-longterm-mem-1): it kept the record of the runtimes
// one shared binary was registered with, and that binary is gone. The record an older version wrote is
// moved by the migration verb (retire_longterm_mem_test.go), which names its files and nothing else
// of the verb. The refusal of the name is a row of dispatch_routes_test.go.

import (
	"strings"
	"testing"
)

func TestTheUsageAndTheReferenceNameNoInstalledTargetsVerb(t *testing.T) {
	for name, text := range map[string]string{
		"usage()":           captureUsage(t),
		"docs/reference.md": readRepositoryFile(t, "docs/reference.md"),
	} {
		for _, stale := range []string{"engine installed-targets", "overlay installed-targets"} {
			if strings.Contains(text, stale) {
				t.Errorf("%s still says %q", name, stale)
			}
		}
	}
}
