package brand_test

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

func TestAVariableIsReadUnderBothPrefixes(t *testing.T) {
	for _, c := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"neither", map[string]string{}, ""},
		{"the new name", map[string]string{"TRYSM_OVERLAY_DIR": "/x"}, "/x"},
		{"the old name", map[string]string{"LABDRIAN_OVERLAY_DIR": "/x"}, "/x"},
		{"both: the new name wins", map[string]string{"TRYSM_OVERLAY_DIR": "/new", "LABDRIAN_OVERLAY_DIR": "/old"}, "/new"},
		{"an empty new name leaves the old one", map[string]string{"TRYSM_OVERLAY_DIR": "", "LABDRIAN_OVERLAY_DIR": "/old"}, "/old"},
		{"a value is as set", map[string]string{"TRYSM_OVERLAY_DIR": "  relative  "}, "  relative  "},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := brand.Env(func(name string) string { return c.env[name] }, brand.OverlayDirVariable)
			if got != c.want {
				t.Errorf("Env with %v = %q, want %q", c.env, got, c.want)
			}
		})
	}
}
