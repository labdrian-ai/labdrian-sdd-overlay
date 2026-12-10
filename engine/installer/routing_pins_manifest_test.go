package installer_test

// The routing pins of manifests that are not ordinary: one written the way a hand edit leaves it
// and one that is not there. What the script reads from them, and what it does when the engine
// refuses a manifest, are held here as the ordinary manifest is (routing_pins_test.go has the
// world).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// pinQuirkyManifest is a manifest written the way a hand edit leaves one: tabs between the
// columns, blanks before and after a row, a comment that starts after a tab, lines that end in
// a carriage return, a trailing word that is not a column, and a last line with no line end.
const pinQuirkyManifest = "\t# a comment after a tab\n" +
	"tabbed/SKILL.md\tmanaged\n" +
	"padded/SKILL.md managed   \n" +
	"   indented/SKILL.md\tmanaged\tagent\n" +
	"crlf/SKILL.md managed\r\n" +
	"crlf-agent.md custom agent\r\n" +
	"\r\n" +
	"   \t \n" +
	"noted/SKILL.md managed # not a column\n" +
	"last/SKILL.md managed"

var pinQuirkyFiles = map[string]string{
	"skills/tabbed/SKILL.md":   "# tabbed\n",
	"skills/padded/SKILL.md":   "# padded\n",
	"agents/indented/SKILL.md": "# indented agent\n",
	"skills/crlf/SKILL.md":     "# crlf\n",
	"agents/crlf-agent.md":     "# crlf agent\n",
	"skills/noted/SKILL.md":    "# noted\n",
	"skills/last/SKILL.md":     "# last\n",
}

// The quirks the pins keep, and why they are kept and not fixed:
//
//   - A line that ends in a carriage return (a manifest with Windows line ends) keeps it on its
//     last column, so "crlf/SKILL.md managed\r" is a row tagged "managed\r", which is not
//     "managed". Apply, status and sync-check still handle the row (they read every row and need
//     only its path), but capture, restore, the backup and the digest read the managed rows, and
//     the row is not one of them: capture SKIPS it SILENTLY, with no line for it and no warning.
//     That is what the script did (awk's $2 == "managed" is false for "managed\r"), the engine
//     keeps it on purpose (skills.ReadManifestRows), and fixing it changes what a command prints
//     and copies for such a manifest, which is a decision of the owner, not of this move. The
//     live file the test writes for the row is there to show that capture leaves it alone.
//   - A comment that starts after a column is a column ("noted/SKILL.md managed # not a column"
//     is a row with the route "#", which no one knows, so the skill route), and a row with no
//     tag, or a last line with no line end, is read as any other.
func TestRoutingPins_ManifestReadingKeepsItsQuirks(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
	w := newPinWorld(t, pinQuirkyManifest, pinQuirkyFiles)
	pin(t, "quirks/status", pinRunText(w.run("status", "--target", "claude")))
	pin(t, "quirks/apply", pinRunText(w.run("apply", "--target", "claude")))
	pin(t, "quirks/files", w.tree(w.home))
	overlaytest.WriteFile(w.t, w.home, ".claude/skills/tabbed/SKILL.md", "# tabbed live\n")
	// The row of this file is tagged "managed\r": capture does not copy it (see above).
	overlaytest.WriteFile(w.t, w.home, ".claude/skills/crlf/SKILL.md", "# crlf live\n")
	pin(t, "quirks/capture", pinRunText(w.run("capture", "--target", "claude")))
	pin(t, "quirks/capture-upstream", w.branchFiles("upstream"))
}

// A manifest the engine refuses stops a command of the script before it acts on any row: the engine
// answers for the whole manifest or not at all (the owner's decision of 2026-10-15).
func TestAManifestTheEngineRefusesStopsACommandBeforeItActs(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads a file whatever its mode says")
	}
	w := deployed(t)
	// A second apply that overwrites a file leaves a backup for restore to read.
	w.commitOnMain("main: change a source", map[string]string{"skills/skill-a/SKILL.md": "# skill-a v2\n"})
	if run := w.run("apply", "--target", "claude"); run.Exit != 0 {
		t.Fatalf("apply: %s", pinRunText(run))
	}
	overlaytest.WriteFile(w.t, w.home, ".claude/skills/skill-a/SKILL.md", "# skill-a edited\n")
	manifest := filepath.Join(w.overlay, "overlay.manifest")
	// git cannot read the file either, and apply refuses a tree it takes for changed.
	w.git("update-index", "--assume-unchanged", "overlay.manifest")
	if err := os.Chmod(manifest, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(manifest, 0o644) })
	live := filepath.Join(w.home, ".claude")
	before := w.tree(live)
	upstream := w.branchFiles("upstream")
	for _, command := range []string{"status", "sync-check", "apply", "restore", "capture"} {
		run := w.run(command, "--target", "claude")
		if run.Exit == 0 || !strings.Contains(run.Stderr, "error: manifest routes: reading manifest") {
			t.Errorf("%s: %s, want it to stop at the refusal of the engine", command, pinRunText(run))
		}
	}
	if after := w.tree(live); after != before {
		t.Errorf("the live files changed:\n%s\nwant\n%s", after, before)
	}
	// capture commits what it copied to 'upstream': a refusal leaves that branch as it was.
	if after := w.branchFiles("upstream"); after != upstream {
		t.Errorf("the upstream branch changed:\n%s\nwant\n%s", after, upstream)
	}
}

// pinStdoutText is a run as a pin records it when its words on stderr are the words of whatever
// reads the manifest: how it ended and what it said on stdout.
func pinStdoutText(r pinRun) string {
	return fmt.Sprintf("exit %d\n--- stdout\n%s", r.Exit, pinText(r.Stdout))
}

// A manifest that is not there is read as one with no row: the commands act on nothing, end as
// they would for an empty manifest, and say on stderr that the manifest is missing. The pins hold
// what they print on stdout and how they end; the words on stderr were grep's, and are now the
// engine's, so they are only held to name the manifest.
func TestRoutingPins_AManifestThatIsNotThereHasNoRow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
	w := newPinWorld(t, "skill-a/SKILL.md   managed\n", map[string]string{"skills/skill-a/SKILL.md": "# skill-a\n"})
	// Capture reads the manifest of 'upstream', which it checks out, so the manifest goes from both.
	w.git("checkout", "-q", "upstream")
	w.git("rm", "-q", "overlay.manifest")
	w.git("commit", "-q", "-m", "upstream: no manifest")
	w.git("checkout", "-q", "main")
	w.git("merge", "-q", "--ff-only", "upstream")
	if err := os.MkdirAll(filepath.Join(w.home, ".claude", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"status", "--target", "claude"},
		{"sync-check", "--target", "claude"},
		{"apply", "--target", "claude"},
		{"capture", "--target", "claude"},
	} {
		run := w.run(args...)
		pin(t, "no-manifest/"+args[0], pinStdoutText(run))
		if !strings.Contains(run.Stderr, "overlay.manifest") {
			t.Errorf("%s said nothing of the missing manifest on stderr: %q", args[0], run.Stderr)
		}
	}
	pin(t, "no-manifest/files", w.tree(w.home))
}
