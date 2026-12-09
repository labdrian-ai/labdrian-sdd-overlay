package main

// The mixed repository of edd-rename-2, at the command line: the engine writes edd/review-results/ and still reads the
// legacy odd/review-results/. The tests make the records with the verbs, then leave the files of the feature in the
// folder a case needs, so that nothing here depends on the folder the verbs write to.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles"
)

// legacyResults is the legacy folder of the results of a feature of the world.
func (w *reviewWorld) legacyResults(feature string) string {
	return filepath.Join(w.root, "odd", "review-results", feature)
}

// storeIn leaves every file of the feature in the folder ("edd" or "odd") and in none of the other, whichever folder the
// verbs wrote it to.
func (w *reviewWorld) storeIn(feature, folder string) {
	w.t.Helper()
	dest := filepath.Join(w.root, folder, "review-results", feature)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		w.t.Fatalf("setup: %v", err)
	}
	for _, other := range []string{"edd", "odd"} {
		src := filepath.Join(w.root, other, "review-results", feature)
		entries, err := os.ReadDir(src)
		if errors.Is(err, fs.ErrNotExist) || other == folder {
			continue
		}
		if err != nil {
			w.t.Fatalf("setup: %v", err)
		}
		for _, e := range entries {
			if err := os.Rename(filepath.Join(src, e.Name()), filepath.Join(dest, e.Name())); err != nil {
				w.t.Fatalf("setup: %v", err)
			}
		}
		if err := os.Remove(src); err != nil {
			w.t.Fatalf("setup: %v", err)
		}
		// The folders above it go too when nothing else is in them, so the tree keeps no trace of the folder it left.
		_ = os.Remove(filepath.Dir(src))
		_ = os.Remove(filepath.Dir(filepath.Dir(src)))
	}
}

// inFolder is the ref of a stored record, as it is when the verbs name it, spelled under the folder.
func inFolder(ref, folder string) string {
	_, name, _ := strings.Cut(ref, "review-results/")
	return folder + "/review-results/" + name
}

// A repository that keeps its results only in odd/review-results/ is a repository that keeps reviews: its stored result
// clears the head, as it did before the folder had another name.
func TestCheckClearsAHeadWhoseStoredResultsAreOnlyInTheLegacyFolder(t *testing.T) {
	w := newCheckedWorld(t)
	w.recordClean()
	w.sweepAll()
	w.storeIn("own-rdd", "odd")
	if _, err := os.Stat(filepath.Join(w.root, "edd")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("setup: edd is there (%v), want a tree with only odd/review-results", err)
	}

	stdout, stderr, exits := w.run("", "check", "--feature", "own-rdd")

	if !strings.Contains(stdout, `"outcome": "clear"`) || stderr != "" || !equalInts(exits, []int{0}) {
		t.Errorf("stdout = %q, stderr = %q, exits = %v; want a clear outcome, nothing on stderr and [0]", stdout, stderr, exits)
	}
	// The result is named where it is, so a person who follows the path finds the file.
	if !strings.Contains(stdout, `"odd/review-results/own-rdd/`+w.head[:12]+`-1.json"`) || strings.Contains(stdout, "edd/review-results") {
		t.Errorf("stdout = %q, want the result named under odd/review-results and nothing under edd", stdout)
	}
}

// The verdict of a result of the legacy folder is stored in edd, and the handoff names each file where it is: the
// result under odd, the verdict under edd. A second verdict of a result whose verdict is in the legacy folder is
// refused naming the legacy file.
func TestVerifyOfALegacyResultNamesEachFileWhereItIs(t *testing.T) {
	w := newReviewWorld(t)
	_, stored := w.recordBlocker(w.base, w.head)
	w.storeIn("own-rdd", "odd")

	stdout, stderr, exits := w.run(verdictOn("not-reproduced"), "verify", "--feature", "own-rdd", "--stored", stored)

	if !equalInts(exits, []int{0}) {
		t.Fatalf("verify: exit calls = %v, stderr = %q; want [0]", exits, stderr)
	}
	verdict := strings.TrimSuffix(stored, ".json") + ".verifier.json"
	refs := map[string]string{}
	for _, e := range decodeSkeleton(t, stdout).Evidence {
		refs[e.Kind] = e.Ref
	}
	if got, want := refs[review.EvidenceResult], "odd/review-results/own-rdd/"+stored; got != want {
		t.Errorf("review-result ref = %q, want %q", got, want)
	}
	if got, want := refs[review.EvidenceVerifier], "edd/review-results/own-rdd/"+verdict; got != want {
		t.Errorf("verifier-report ref = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(w.results("own-rdd"), verdict)); err != nil {
		t.Errorf("the verdict is not in edd: %v", err)
	}

	w.storeIn("own-rdd", "odd")
	_, stderr, exits = w.run(verdictOn("not-reproduced"), "verify", "--feature", "own-rdd", "--stored", stored)

	if equalInts(exits, []int{0}) || !strings.Contains(stderr, "odd/review-results/own-rdd/"+verdict) || strings.Contains(stderr, "edd/review-results/own-rdd/"+verdict) {
		t.Errorf("a second verdict: exits = %v, stderr = %q; want a refusal naming odd/review-results/own-rdd/%s only", exits, stderr, verdict)
	}
}

// A stored result of the legacy folder that does not hold is refused with the path of the file that is there.
func TestCheckRefusesALegacyResultThatDoesNotHoldNamingItsOwnPath(t *testing.T) {
	w := newCheckedWorld(t)
	_, name := w.recordClean()
	w.sweepAll()
	w.storeIn("own-rdd", "odd")
	if err := os.WriteFile(filepath.Join(w.legacyResults("own-rdd"), name), []byte(`{"version": 1}`), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	stdout, stderr, exits := w.run("", "check", "--feature", "own-rdd")

	if stdout != "" || !equalInts(exits, []int{1}) || !strings.Contains(stderr, "odd/review-results/own-rdd/"+name) || strings.Contains(stderr, "edd/review-results/own-rdd/"+name) {
		t.Errorf("stdout = %q, stderr = %q, exits = %v; want exit 1 and the refusal naming odd/review-results/own-rdd/%s only", stdout, stderr, exits, name)
	}
}

// The next record of a feature that has results only in the legacy folder is written to edd, numbered after the legacy
// ones, so it never takes a number a legacy result holds; and it is read together with them.
func TestRecordOfAFeatureWithLegacyResultsOnlyLandsInEddWithTheNextNumber(t *testing.T) {
	w := newCheckedWorld(t)
	_, first := w.recordClean()
	w.storeIn("own-rdd", "odd")
	b := w.bind()

	_, stderr, exits := w.run(reply(t, b, nil), "record", "--feature", "own-rdd", "--base", w.base, "--head", w.head, "--rows", "default")

	if !equalInts(exits, []int{0}) {
		t.Fatalf("record: exit calls = %v, stderr = %q; want [0]", exits, stderr)
	}
	second := w.head[:12] + "-2.json"
	if got := listNames(t, w.results("own-rdd")); strings.Join(got, ",") != second {
		t.Errorf("edd/review-results/own-rdd holds %q, want only %s", got, second)
	}
	if got := listNames(t, w.legacyResults("own-rdd")); strings.Join(got, ",") != first {
		t.Errorf("odd/review-results/own-rdd holds %q, want only %s, untouched", got, first)
	}
	if !strings.Contains(stderr, "edd/review-results/own-rdd/"+second) {
		t.Errorf("stderr = %q, want it to name edd/review-results/own-rdd/%s", stderr, second)
	}
}

// A record that cannot be stored in a feature that has results only in the legacy folder names the file it tried to
// write, which is in edd: the legacy folder holds the earlier records, and a refusal that named it would send a person to
// a file that is not in question.
func TestRecordThatFailsToStoreInAFeatureWithLegacyResultsOnlyNamesTheEddFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes where a mode forbids it")
	}
	w := newCheckedWorld(t)
	_, first := w.recordClean()
	w.storeIn("own-rdd", "odd")
	// An edd that cannot be written into: the store lists both folders, finds nothing to refuse, and fails to make
	// edd/review-results.
	if err := os.Mkdir(filepath.Join(w.root, "edd"), 0o555); err != nil {
		t.Fatalf("setup: %v", err)
	}
	b := w.bind()

	_, stderr, exits := w.run(reply(t, b, nil), "record", "--feature", "own-rdd", "--base", w.base, "--head", w.head, "--rows", "default")

	second := w.head[:12] + "-2.json"
	if equalInts(exits, []int{0}) || !strings.Contains(stderr, "store edd/review-results/own-rdd/"+second) || strings.Contains(stderr, "odd/review-results/own-rdd/") {
		t.Errorf("exits = %v, stderr = %q; want a failure that names edd/review-results/own-rdd/%s and nothing under odd (the legacy record is %s)", exits, stderr, second, first)
	}
}

// A name that both folders hold is read when the two files are the same bytes, and the head it binds is refused when
// they differ, until a person removes one: the file of one folder never overrides a different one of the other.
func TestCheckReadsACopyInBothFoldersAndRefusesTwoFilesThatDiffer(t *testing.T) {
	w := newCheckedWorld(t)
	_, name := w.recordClean()
	w.sweepAll()
	w.storeIn("own-rdd", "edd")
	stored, err := os.ReadFile(filepath.Join(w.results("own-rdd"), name))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	legacy := filepath.Join(w.legacyResults("own-rdd"), name)
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(legacy, stored, 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	stdout, stderr, exits := w.run("", "check", "--feature", "own-rdd")

	if !strings.Contains(stdout, `"outcome": "clear"`) || stderr != "" || !equalInts(exits, []int{0}) {
		t.Errorf("a copy: stdout = %q, stderr = %q, exits = %v; want a clear outcome and [0]", stdout, stderr, exits)
	}

	if err := os.WriteFile(legacy, append(stored, '\n'), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	stdout, stderr, exits = w.run("", "check", "--feature", "own-rdd")

	if stdout != "" || !equalInts(exits, []int{1}) || !strings.Contains(stderr, "different bytes") ||
		!strings.Contains(stderr, "odd/review-results/own-rdd/"+name) || !strings.Contains(stderr, "edd/review-results/own-rdd/"+name) {
		t.Errorf("two files that differ: stdout = %q, stderr = %q, exits = %v; want exit 1, nothing on stdout and both paths named", stdout, stderr, exits)
	}
}

// `roles append` takes the ref of a stored record under either folder, whichever folder holds the file: the ref names a
// feature and a file, and the store finds the file.
func TestRolesAppendTakesARefUnderEitherFolderWhicheverFolderHoldsTheFile(t *testing.T) {
	for _, skeleton := range []struct {
		name string
		make func(w *reviewWorld) roles.RoleHandoff
	}{
		{"a result", (*reviewWorld).recordedSkeleton},
		{"a result and its verdict", (*reviewWorld).verifiedSkeleton},
	} {
		for _, tc := range []struct{ ref, file string }{{"edd", "edd"}, {"odd", "edd"}, {"edd", "odd"}, {"odd", "odd"}} {
			t.Run(skeleton.name+" named under "+tc.ref+", stored in "+tc.file, func(t *testing.T) {
				rolesTestStateHome(t)
				w := newReviewWorld(t)
				check := reviewEvidenceCheck(w.rolesDeps())
				record := skeleton.make(w)
				w.storeIn("own-rdd", tc.file)
				for i := range record.Evidence {
					if e := record.Evidence[i]; e.Kind == review.EvidenceResult || e.Kind == review.EvidenceVerifier {
						record.Evidence[i].Ref = inFolder(e.Ref, tc.ref)
					}
				}
				prev := reviewerChain(t, check, "chain-1")

				r := runRolesChecked(check, rolesAppendArgs("chain-1"), rolesRecordJSON(t, fillSkeleton(record, "chain-1", prev)))

				if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, "roles append: stored record at") {
					t.Errorf("code = %d, stdout = %q, stderr = %q; want the record stored", r.code, r.stdout, r.stderr)
				}
			})
		}
	}
}
