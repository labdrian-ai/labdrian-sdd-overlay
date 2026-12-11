package main

// 'runtime' has no longterm-mem component any more (remove-longterm-mem-1), and --state-dir, the flag
// that only it read, went with it. Each is refused as any unknown value or flag is, before an adapter is
// built. What an installation made before keeps is the migration's (retire_longterm_mem_test.go).

import (
	"strings"
	"testing"
)

func TestRuntimeRefusesTheRetiredComponentAndItsStateDirFlag(t *testing.T) {
	const component = "error: unknown --component \"longterm-mem\" (expected \"runtime-parity\" or \"owner-rules\")\n"
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"status of the component", []string{"runtime", "status", "--component", "longterm-mem"}, component},
		{"update of the component", []string{"runtime", "update", "--component", "longterm-mem"}, component},
		{"the state directory", []string{"runtime", "status", "--state-dir", "/s"}, "error: unknown flag \"--state-dir\"\n"},
		{"the state directory with no value", []string{"runtime", "status", "--state-dir"}, "error: unknown flag \"--state-dir\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newCapturedProcess()
			d := testDeps()
			d.getenv = environmentOf(map[string]string{"HOME": t.TempDir()})

			run(p.process, d, tc.args)

			if !strings.HasPrefix(p.err.String(), tc.want) {
				t.Errorf("stderr began %q, want %q", firstLines(p.err.String(), 1), tc.want)
			}
			if p.out.String() != "" || !equalInts(p.exits, []int{1}) {
				t.Errorf("stdout %q, exit calls %v; want no result and exit 1", p.out.String(), p.exits)
			}
		})
	}
}

func TestTheUsageOfRuntimeNamesNoRetiredComponentAndNoStateDirFlag(t *testing.T) {
	section := docSection(t, captureUsage(t), "  engine runtime <action>", "  engine runtime capabilities")
	for _, stale := range []string{"longterm-mem", "--state-dir", "registration.json"} {
		if strings.Contains(section, stale) {
			t.Errorf("the usage of runtime still says %q", stale)
		}
	}
	if want := "--component runtime-parity|owner-rules"; !strings.Contains(section, want) {
		t.Errorf("the usage of runtime does not say %q", want)
	}
}
