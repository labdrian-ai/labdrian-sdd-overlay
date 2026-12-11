package settings

import "testing"

func TestRetiredSyncTriggerLeftSaysWhetherAnOlderEntryIsThere(t *testing.T) {
	for name, c := range map[string]struct {
		doc  Document
		want bool
	}{
		"the entry of this binary":       {documentWithSessionEnd(t, false, oldSyncEntry(currentBinary)), true},
		"the entry of the former binary": {documentWithSessionEnd(t, false, oldSyncEntry(formerBinary)), true},
		"the entry of another binary":    {documentWithSessionEnd(t, false, oldSyncEntry("/elsewhere/bin/trysm")), false},
		"entries that are not the sync":  {documentWithSessionEnd(t, false, notOursSessionEnd()[0], notOursSessionEnd()[1]), false},
		"no SessionEnd list":             {Empty(), false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := RetiredSyncTriggerLeft(c.doc.Root(), currentBinary); got != c.want {
				t.Errorf("RetiredSyncTriggerLeft = %v, want %v", got, c.want)
			}
		})
	}
}

// What a fresh install writes holds no entry of the retired sync trigger, so the check is silent on it.
func TestAFreshInstallHoldsNoRetiredSyncTrigger(t *testing.T) {
	doc := Empty()
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	if RetiredSyncTriggerLeft(doc.Root(), currentBinary) {
		t.Errorf("RetiredSyncTriggerLeft = true for a fresh install:\n%s", commandsIn(t, doc))
	}
}
