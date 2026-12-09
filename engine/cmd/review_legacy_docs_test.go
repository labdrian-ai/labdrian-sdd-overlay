package main

// The rules of a mixed repository (edd-rename-2) as the engine usage and docs/reference.md say them: each sentence is
// pinned, so dropping a legacy rule from the text fails here (trysm-launch-25).

import (
	"bytes"
	"strings"
	"testing"
)

// flatText is text with every run of white space made one space, so a sentence wrapped over lines is found whole.
func flatText(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func TestTheDocsSayTheLegacyReadsOfTheReviewResults(t *testing.T) {
	var out bytes.Buffer
	usage(&out)
	engineUsage := flatText(out.String())
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))

	for _, tc := range []struct{ where, text, want string }{
		{"engine usage (record)", engineUsage, "The engine still reads the legacy odd/review-results/ and writes nothing there: the records of a feature are the union of the names of both folders (so <n> counts both), and a name in both folders is read only when the two files hold the same bytes."},
		{"engine usage (record, a name taken meanwhile)", engineUsage, "A name the legacy folder takes while a record is being written (an installation from before the rename does not know edd) fails the verb, naming both files, and the head stays refused until a person removes one."},
		{"docs/reference.md (record, a name taken meanwhile)", reference, "A name the legacy folder takes while a record is being written (an installation from before the rename does not know edd) fails the verb, naming both files, and the head stays refused until a person removes one."},
		{"engine usage (verify)", engineUsage, "edd/review-results/<feature>/<head12>-<n>.verifier.json (also for the verdict of a result of the legacy folder)"},
		{"engine usage (check)", engineUsage, "(and the legacy odd/review-results/<feature>/, whose names are read with it; a name in both folders is read only when the two files hold the same bytes, and refuses the head otherwise)"},
		{"engine usage (sweep T3)", engineUsage, "the records under edd/review-results/ and the legacy odd/review-results/."},
		{"engine usage (stop hook)", engineUsage, "tree that keeps features (edd/review-results, or the legacy odd/review-results; the features are those of both)"},
		{"engine usage (roles append, result)", engineUsage, "edd/review-results/<feature>/<head12>-<n>.json (or the same under the legacy odd/review-results/, which the store also reads)"},
		{"engine usage (roles append, exemption)", engineUsage, "edd/review-results/<feature>/<head12>-<n>.exempt.json (or under the legacy odd/review-results/)"},
		{"engine usage (capture --feature)", engineUsage, "--feature persists them to edd/review-receipts/<feature>/ instead (a receipt the legacy odd/review-receipts/<feature>/ already holds is left there)"},
		{"docs/reference.md (record)", reference, "The engine still reads the legacy odd/review-results/ and writes nothing there: the records of a feature are the union of the names of both folders (so <n> counts both), and a name in both folders is read only when the two files hold the same bytes."},
		{"docs/reference.md (verify)", reference, "edd/review-results/<feature>/<head12>-<n>.verifier.json (also for the verdict of a result of the legacy folder)"},
		{"docs/reference.md (check)", reference, "It reads edd/review-results/<feature>/ and the legacy odd/review-results/<feature>/ together: a name in both folders is read only when the two files hold the same bytes, and the head it binds is refused otherwise."},
		{"docs/reference.md (sweep T3)", reference, "but for the records under edd/review-results/ and the legacy odd/review-results/."},
		{"docs/reference.md (stop hook)", reference, "working tree that keeps features (edd/review-results, or the legacy odd/review-results; the features are those of both)"},
		{"docs/reference.md (roles append)", reference, "the ref of a stored record may start with edd/review-results/ or the legacy odd/review-results/, and the store finds the file in either folder"},
	} {
		if !strings.Contains(tc.text, tc.want) {
			t.Errorf("%s lacks %q", tc.where, tc.want)
		}
	}
}
