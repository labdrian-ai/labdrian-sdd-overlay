package main

import (
	"fmt"
	"strings"
)

// goldenDifference names the first line where got and want differ, or returns "". The golden tests of
// the other verbs compare their transcripts with it.
func goldenDifference(label, got, want string) string {
	if got == want {
		return ""
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			return fmt.Sprintf("%s differs from its golden file at line %d:\n got: %s\nwant: %s", label, i+1, g, w)
		}
	}
	return ""
}

func ensureNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
