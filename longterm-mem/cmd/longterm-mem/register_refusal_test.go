package main

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/longterm-mem/internal/runtimes"
)

// The words of a request refused before any runtime was touched, with the flags that put it right. The register
// goldens hold them end to end; these hold each one alone.
func TestRefusalWords_AreTheWordsOfEachRefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		refusal runtimes.Refusal
		want    string
	}{
		"no target":                      {runtimes.Refusal{Kind: runtimes.TargetRequired}, "--target is required"},
		"a target that names no runtime": {runtimes.Refusal{Kind: runtimes.UnknownTarget, Target: "bogus"}, `unknown --target "bogus" (want claude)`},
		"no state directory":             {runtimes.Refusal{Kind: runtimes.StateDirUnresolved}, "could not resolve the install-state directory; set HOME or pass --state-dir"},
		"no binary":                      {runtimes.Refusal{Kind: runtimes.BinaryUnresolved}, "could not resolve the longterm-mem binary path; set HOME or pass --binary"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := refusalWords(tc.refusal); got != tc.want {
				t.Errorf("refusalWords = %q, want %q", got, tc.want)
			}
		})
	}
}
