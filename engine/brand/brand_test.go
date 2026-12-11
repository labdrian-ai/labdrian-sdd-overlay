package brand_test

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

func TestAVariableIsReadUnderTheProductPrefixAlone(t *testing.T) {
	for _, c := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"unset", map[string]string{}, ""},
		{"set", map[string]string{"TRYSM_OVERLAY_DIR": "/x"}, "/x"},
		{"the former prefix is not read", map[string]string{"LABDRIAN_OVERLAY_DIR": "/x"}, ""},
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
