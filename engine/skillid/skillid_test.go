package skillid_test

// skillid: the one form of a skill id and of the characters of a word that holds one.

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skillid"
)

func TestWordCharIsTheCharactersOfASkillIDUppercaseAndUnderscore(t *testing.T) {
	for b, want := range map[byte]bool{
		'_': true, '-': true, '0': true, '9': true, 'a': true, 'z': true, 'A': true, 'Z': true,
		' ': false, '.': false, '/': false, '`': false, 0x80: false,
	} {
		if got := skillid.WordChar(b); got != want {
			t.Errorf("WordChar(%q) = %v, want %v", b, got, want)
		}
	}
}
