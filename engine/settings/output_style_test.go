package settings_test

import (
	"encoding/json"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// The top-level "outputStyle" key (T27, L57's ownership rules): the product owns it only while it
// holds exactly "trysm", or "labdrian", the name an older install wrote. Any other value belongs to
// the owner or to another tool.

func outputStyleOf(doc settings.Document) (interface{}, bool) {
	v, ok := doc.Root()["outputStyle"]
	return v, ok
}

func TestMergeTwiceKeepsTheOutputStyleKeyAndChangesNothing(t *testing.T) {
	doc := settings.Empty()
	mustMerge(t, &doc)
	first := mustBytes(t, doc)
	if mustMerge(t, &doc) {
		t.Error("the second Merge reported a change")
	}
	if got := mustBytes(t, doc); got != first {
		t.Errorf("the second Merge changed the bytes:\n%s\nwant\n%s", got, first)
	}
}

func TestMergeKeepsForeignKeysNextToTheOutputStyleKey(t *testing.T) {
	doc := mustParse(t, `{"model":"opus","env":{"A":"1"},"theme":"dark"}`)
	mustMerge(t, &doc)
	root := doc.Root()
	for key, want := range map[string]string{"model": `"opus"`, "env": `{"A":"1"}`, "theme": `"dark"`} {
		got, _ := json.Marshal(root[key])
		if string(got) != want {
			t.Errorf("%s = %s, want %s", key, got, want)
		}
	}
}

func TestMergeLeavesAForeignOutputStyleValueUntouched(t *testing.T) {
	for _, value := range []string{`"Gentleman"`, `""`, `null`, `7`, `{"name":"x"}`} {
		doc := mustParse(t, `{"outputStyle":`+value+`}`)
		mustMerge(t, &doc)
		got, _ := json.Marshal(doc.Root()["outputStyle"])
		if string(got) != value {
			t.Errorf("outputStyle = %s, want the foreign value %s kept", got, value)
		}
	}
}

func TestRemoveTakesOutTheOutputStyleKeyOnlyWhenOwned(t *testing.T) {
	for _, value := range []string{"trysm", "labdrian"} {
		owned := mustParse(t, `{"outputStyle":"`+value+`","model":"opus"}`)
		if changed, err := owned.Remove(documentBinary); err != nil || !changed {
			t.Fatalf("Remove(%s) = %v, %v; want a change", value, changed, err)
		}
		if _, ok := outputStyleOf(owned); ok {
			t.Errorf("the owned outputStyle key %q is still there", value)
		}
		if owned.Root()["model"] != "opus" {
			t.Error("a foreign key was lost")
		}
	}

	for _, value := range []string{`"Gentleman"`, `""`, `null`, `7`} {
		foreign := mustParse(t, `{"outputStyle":`+value+`}`)
		if changed, _ := foreign.Remove(documentBinary); changed {
			t.Errorf("Remove reported a change for the foreign outputStyle value %s", value)
		}
		got, _ := json.Marshal(foreign.Root()["outputStyle"])
		if string(got) != value {
			t.Errorf("outputStyle = %s, want the foreign value %s kept", got, value)
		}
	}
}

func TestOutputStyleState(t *testing.T) {
	for text, want := range map[string]settings.OutputStyleState{
		`{}`:                          settings.OutputStyleMissing,
		`{"outputStyle":"trysm"}`:     settings.OutputStyleOwned,
		`{"outputStyle":"labdrian"}`:  settings.OutputStyleOwned,
		`{"outputStyle":""}`:          settings.OutputStyleConflict,
		`{"outputStyle":"Gentleman"}`: settings.OutputStyleConflict,
		`{"outputStyle":null}`:        settings.OutputStyleConflict,
		`{"outputStyle":7}`:           settings.OutputStyleConflict,
	} {
		if got := settings.OutputStyle(mustParse(t, text).Root()); got != want {
			t.Errorf("OutputStyle(%s) = %v, want %v", text, got, want)
		}
	}
}

func TestOutputStyleValueJSONNamesTheValueAsItIsWritten(t *testing.T) {
	for text, want := range map[string]string{
		`{}`:                           ``,
		`{"outputStyle":"Gentleman"}`:  `"Gentleman"`,
		`{"outputStyle":"a<b>&c"}`:     `"a<b>&c"`,
		`{"outputStyle":{"name":"x"}}`: `{"name":"x"}`,
	} {
		if got := settings.OutputStyleValueJSON(mustParse(t, text).Root()); got != want {
			t.Errorf("OutputStyleValueJSON(%s) = %q, want %q", text, got, want)
		}
	}
}

func TestForeignOutputStyleNoticeSaysTheKeyWasLeftAlone(t *testing.T) {
	const want = `/h/.claude/settings.json holds "outputStyle": "Gentleman"; it was left as it is, so the trysm output style was not enabled (set it to "trysm" or remove the key, then run install-hooks again)`
	if got := settings.ForeignOutputStyleNotice("/h/.claude/settings.json", `"Gentleman"`); got != want {
		t.Errorf("notice = %q, want %q", got, want)
	}
}

func TestMigrateOutputStyleChangesOnlyTheFormerNameOfADeployedStyle(t *testing.T) {
	for _, tc := range []struct {
		text     string
		deployed bool
		want     bool
		after    string
	}{
		{`{"outputStyle":"labdrian"}`, true, true, `"trysm"`},
		{`{"outputStyle":"labdrian"}`, false, false, `"labdrian"`},
		{`{"outputStyle":"trysm"}`, true, false, `"trysm"`},
		{`{"outputStyle":"Gentleman"}`, true, false, `"Gentleman"`},
		{`{"outputStyle":""}`, true, false, `""`},
		{`{"outputStyle":null}`, true, false, `null`},
		{`{"outputStyle":7}`, true, false, `7`},
		{`{}`, true, false, ``},
	} {
		doc := mustParse(t, tc.text)
		if got := doc.MigrateOutputStyle(tc.deployed); got != tc.want {
			t.Errorf("MigrateOutputStyle(%s, deployed %v) = %v, want %v", tc.text, tc.deployed, got, tc.want)
		}
		if got := settings.OutputStyleValueJSON(doc.Root()); got != tc.after {
			t.Errorf("after MigrateOutputStyle(%s, deployed %v) the key is %q, want %q", tc.text, tc.deployed, got, tc.after)
		}
	}
	null := mustParse(t, `null`)
	if null.MigrateOutputStyle(true) {
		t.Error("MigrateOutputStyle reported a change for a null document")
	}
}

func TestOutputStyleHoldsFormerNameOnlyForTheExactFormerValue(t *testing.T) {
	for text, want := range map[string]bool{
		`{"outputStyle":"labdrian"}`: true,
		`{"outputStyle":"trysm"}`:    false,
		`{"outputStyle":"Labdrian"}`: false,
		`{"outputStyle":null}`:       false,
		`{}`:                         false,
	} {
		if got := settings.OutputStyleHoldsFormerName(mustParse(t, text).Root()); got != want {
			t.Errorf("OutputStyleHoldsFormerName(%s) = %v, want %v", text, got, want)
		}
	}
}
