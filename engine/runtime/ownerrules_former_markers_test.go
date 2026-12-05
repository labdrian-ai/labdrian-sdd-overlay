package runtime_test

// The owner rules block an earlier install wrote lies between markers under the product's former
// name. It is the same block (trysm-launch-21): install and update move it between the new markers,
// status calls it stale and uninstall removes it. Every byte outside the blocks stays as it was.

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	engineRuntime "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
)

func formerBlock(body, eol string) string {
	return brand.LegacyOwnerRulesOpen + eol + body + eol + brand.LegacyOwnerRulesClose
}

func currentBlock(body, eol string) string {
	return brand.OwnerRulesOpen + eol + body + eol + brand.OwnerRulesClose
}

func TestOwnerRulesBlock_TheBlockUnderTheFormerMarkersMovesInPlace(t *testing.T) {
	block := engineRuntime.OwnerRulesBlock
	for name, tc := range map[string]struct{ content, want string }{
		"between the owner's lines": {
			content: "# Mine\n\n" + formerBlock("old rules", "\n") + "\n\nafter\n",
			want:    "# Mine\n\n" + currentBlock("rules", "\n") + "\n\nafter\n",
		},
		"holding the same rules": {
			content: formerBlock("rules", "\n") + "\n",
			want:    currentBlock("rules", "\n") + "\n",
		},
		"in a CRLF file with no last newline": {
			content: "a\r\n\r\n" + formerBlock("old", "\r\n"),
			want:    "a\r\n\r\n" + currentBlock("rules", "\r\n"),
		},
		"beside a block under the new markers": {
			content: "a\n\n" + currentBlock("newer", "\n") + "\n\nb\n\n" + formerBlock("old", "\n") + "\n",
			want:    "a\n\n" + currentBlock("rules", "\n") + "\n\nb\n",
		},
		"before a block under the new markers": {
			content: formerBlock("old", "\n") + "\nb\n\n" + currentBlock("newer", "\n") + "\n",
			want:    "b\n\n" + currentBlock("rules", "\n") + "\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			state, stateErr := block.State(tc.content, "rules")
			got, change, err := block.Apply(tc.content, "rules")
			again, secondChange, secondErr := block.Apply(got, "rules")

			if state != engineRuntime.BlockStale || stateErr != nil {
				t.Errorf("State before = %v, %v, want stale", state, stateErr)
			}
			if err != nil || change != engineRuntime.BlockReplaced || got != tc.want {
				t.Errorf("Apply = %q, %v, %v, want %q replaced", got, change, err, tc.want)
			}
			if again != got || secondChange != engineRuntime.BlockUnchanged || secondErr != nil {
				t.Errorf("Apply again = %q, %v, %v, want it unchanged", again, secondChange, secondErr)
			}
		})
	}
}

func TestOwnerRulesBlock_RemoveTakesTheBlockUnderEitherName(t *testing.T) {
	block := engineRuntime.OwnerRulesBlock
	for name, tc := range map[string]struct{ content, want string }{
		"the former one, appended": {content: "a\n\n" + formerBlock("old", "\n") + "\n", want: "a\n"},
		"both":                     {content: "a\n\n" + currentBlock("new", "\n") + "\n\n" + formerBlock("old", "\n") + "\n", want: "a\n"},
		"both, the former first":   {content: formerBlock("old", "\n") + "\na\n\n" + currentBlock("new", "\n") + "\n", want: "a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got, removed, err := block.Remove(tc.content)

			if err != nil || !removed || got != tc.want {
				t.Errorf("Remove = %q, %v, %v, want %q removed", got, removed, err, tc.want)
			}
		})
	}
}

func TestOwnerRulesBlock_FormerMarkersThatAreNotOnePairStopEveryWrite(t *testing.T) {
	block := engineRuntime.OwnerRulesBlock
	for name, content := range map[string]string{
		"a former open line alone": brand.LegacyOwnerRulesOpen + "\nx\n",
		"two former blocks":        formerBlock("a", "\n") + "\n" + formerBlock("b", "\n") + "\n",
		"blocks that cross": brand.OwnerRulesOpen + "\n" + brand.LegacyOwnerRulesOpen + "\n" +
			brand.OwnerRulesClose + "\n" + brand.LegacyOwnerRulesClose + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			applied, _, applyErr := block.Apply(content, "rules")
			removed, _, removeErr := block.Remove(content)
			_, stateErr := block.State(content, "rules")

			if applyErr == nil || removeErr == nil || stateErr == nil || applied != content || removed != content {
				t.Fatalf("Apply = %v, Remove = %v, State = %v, want all refused and the content as it was", applyErr, removeErr, stateErr)
			}
			if !strings.Contains(applyErr.Error(), "markers") {
				t.Errorf("Apply = %v, want it to name the markers", applyErr)
			}
		})
	}
}
