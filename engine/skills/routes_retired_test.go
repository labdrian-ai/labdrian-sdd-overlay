package skills

import (
	"reflect"
	"strings"
	"testing"
)

// The mcp route and the guard of the rows under longterm-mem/ are gone (remove-longterm-mem-1): mcp
// is a third column nobody knows, so its row takes the skill route under that name, and a row under
// longterm-mem/ is read like any other.

func TestResolveRoutesReadsMcpAndALongtermMemRowLikeAnyOther(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  ManifestRow
		want ResolvedRoute
	}{
		{"mcp is a third column nobody knows", ManifestRow{"x/y.md", "custom", "mcp"},
			ResolvedRoute{"x/y.md", "mcp", "x/y.md", "/o/skills/x/y.md", "/h/.claude/skills/x/y.md"}},
		{"a longterm-mem row with no route is a skill row", ManifestRow{"longterm-mem/foo.go", "custom", ""},
			ResolvedRoute{"longterm-mem/foo.go", "skill", "skills/longterm-mem/foo.go", "/o/skills/longterm-mem/foo.go", "/h/.claude/skills/longterm-mem/foo.go"}},
		{"a longterm-mem row with a route nobody knows keeps its name", ManifestRow{"longterm-mem/foo.go", "custom", "bogus"},
			ResolvedRoute{"longterm-mem/foo.go", "bogus", "longterm-mem/foo.go", "/o/skills/longterm-mem/foo.go", "/h/.claude/skills/longterm-mem/foo.go"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveRoutes([]ManifestRow{tc.row}, false, testOverlay, destinations("claude"))
			if err != nil || !reflect.DeepEqual(got, []ResolvedRoute{tc.want}) {
				t.Errorf("ResolveRoutes = %+v, %v, want %+v", got, err, tc.want)
			}
		})
	}
}

// The on-disk check reads the same rows the same way: an mcp row and a row under longterm-mem/ with
// any third column go to skills/, and a row of one column is skipped like any other.
func TestDeployableManifestPathsReadsMcpAndALongtermMemRowLikeAnyOther(t *testing.T) {
	const manifest = "x/y.md custom mcp\nlongterm-mem/foo.go custom\nlongterm-mem/bar.go custom bogus\nlongterm-mem/only-one-field\n"
	got, err := DeployableManifestPaths(strings.NewReader(manifest))
	want := map[string]struct{}{"x/y.md": {}, "longterm-mem/foo.go": {}, "longterm-mem/bar.go": {}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("DeployableManifestPaths = %v, %v, want %v", got, err, want)
	}
}
