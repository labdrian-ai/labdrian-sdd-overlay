package settings

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// The engine binary was renamed (trysm-launch-32), so a settings.json an earlier install wrote names the
// former path. These two paths are what such a machine has.
const (
	currentBinary = "/home/someone/.claude/bin/" + brand.EngineBinaryName
	formerBinary  = "/home/someone/.claude/bin/" + brand.LegacyEngineBinaryName
)

// installedByTheFormerName is the document an install under the former binary name left, beside one
// entry that is not ours.
func installedByTheFormerName(t *testing.T) Document {
	t.Helper()
	doc, err := Parse([]byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge(formerBinary); err != nil {
		t.Fatal(err)
	}
	return doc
}

func commandsIn(t *testing.T, doc Document) string {
	t.Helper()
	data, err := doc.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMergeReplacesTheEntriesOfTheFormerBinaryName(t *testing.T) {
	doc := installedByTheFormerName(t)

	changed, err := doc.Merge(currentBinary)
	if err != nil || !changed {
		t.Fatalf("Merge = %v, %v, want a change", changed, err)
	}

	text := commandsIn(t, doc)
	if strings.Contains(text, formerBinary) {
		t.Errorf("an entry still runs the former binary:\n%s", text)
	}
	if !strings.Contains(text, "say done") {
		t.Errorf("a foreign entry was removed:\n%s", text)
	}
	fresh, err := Parse([]byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fresh.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	if want := commandsIn(t, fresh); text != want {
		t.Errorf("an upgraded file differs from a fresh install:\n%s\nwant:\n%s", text, want)
	}
	if again, err := doc.Merge(currentBinary); err != nil || again {
		t.Errorf("a second Merge = %v, %v, want no change", again, err)
	}
}

func TestRemoveTakesOutTheEntriesOfTheFormerBinaryName(t *testing.T) {
	doc := installedByTheFormerName(t)

	changed, err := doc.Remove(currentBinary)
	if err != nil || !changed {
		t.Fatalf("Remove = %v, %v, want a change", changed, err)
	}

	text := commandsIn(t, doc)
	if strings.Contains(text, formerBinary) {
		t.Errorf("an entry still runs the former binary:\n%s", text)
	}
	if !strings.Contains(text, "say done") {
		t.Errorf("a foreign entry was removed:\n%s", text)
	}
}

// Only the binary under its current name has a former one: a caller that names another path gets
// nothing taken from beside it.
func TestAnotherBinaryHasNoFormerName(t *testing.T) {
	doc := installedByTheFormerName(t)

	if _, err := doc.Remove("/home/someone/.claude/bin/other"); err != nil {
		t.Fatal(err)
	}

	if text := commandsIn(t, doc); !strings.Contains(text, formerBinary) {
		t.Errorf("entries of another binary were removed:\n%s", text)
	}
}

// The former path is the path as it was written, with the name changed: an install given a path that is
// not in its shortest form wrote it so.
func TestTheFormerPathKeepsTheSpellingOfTheHookCommand(t *testing.T) {
	const dir = "/home/someone//.claude/./bin/"
	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge(dir + brand.LegacyEngineBinaryName); err != nil {
		t.Fatal(err)
	}

	if _, err := doc.Merge(dir + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}

	if text := commandsIn(t, doc); strings.Contains(text, brand.LegacyEngineBinaryName) {
		t.Errorf("an entry still runs the former binary:\n%s", text)
	}
}
