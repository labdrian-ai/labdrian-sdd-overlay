package plugingen_test

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// What is committed is what the generator writes.
func TestTheCommittedPluginIsUpToDate(t *testing.T) {
	if err := plugingen.Check(overlaytest.RepoRoot(t)); err != nil {
		t.Error(err)
	}
}
