package installer_test

// `apply`, `status` and `sync-check` over a sandbox overlay repository whose manifest has agent rows:
// where an agent and a skill land in each runtime's directories, that status and sync-check report
// the agent file, that an unrelated skill deploys byte for byte, and that the entry-contract bundle
// propagates and reports integrity drift. Integration tests: they skip under -short. The sandbox is
// in overlay_sandbox_test.go.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// TestApply_AgentsLandInNativeAgentDirs asserts that after overlay apply:
// - agents/GADU.md lands at $HOME/.claude/agents/GADU.md (not .claude/skills)
// - skills/test-skill/SKILL.md lands in the Claude skills dir
// - no skill file is in .claude/agents except GADU.md (AC-3)
func TestApply_AgentsLandInNativeAgentDirs(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	overlay := overlaytest.Script(t)
	home := t.TempDir()
	_, env := setupSandboxOverlay(t, home)

	out := runApplyAll(t, overlay, env)

	agentDest := filepath.Join(home, ".claude", "agents", "GADU.md")
	if _, err := os.Stat(agentDest); err != nil {
		t.Errorf("agent file not found at %s: %v\napply output:\n%s", agentDest, err, out)
	}

	skillDests := []string{
		filepath.Join(home, ".claude", "skills", "test-skill", "SKILL.md"),
	}
	for _, p := range skillDests {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("skill not deployed at %s: %v", p, err)
		}
	}

	// No skill file should be in .claude/agents (only GADU.md)
	agentsDir := filepath.Join(home, ".claude", "agents")
	entries, err := os.ReadDir(agentsDir)
	if err != nil {
		t.Fatalf("readdir %s: %v", agentsDir, err)
	}
	for _, e := range entries {
		if e.Name() != "GADU.md" {
			t.Errorf("unexpected file in .claude/agents: %s", e.Name())
		}
	}
}

// TestApply_LeavesTheDeployedFileOfARowThatLeftTheOverlay pins what `apply` does with a file it
// deployed once and whose manifest row is gone, the case of the agents that slice 5 of the role
// agents retired (agents/sdd-*.md and GADU.md): nothing. `apply` copies the
// rows the manifest has and has no step that removes a file, so the file stays where the earlier
// deploy put it, byte for byte, in the agents directory of Claude Code;
// and a file the overlay never deployed (the review-*, jd-* and gentle-ai-* agents of gentle-ai) is
// as it was.
//
// This is a CHARACTERIZATION test: it passed on the base, and a step of `apply` that removed a
// deployed file whose row is gone would fail it.
func TestApply_LeavesTheDeployedFileOfARowThatLeftTheOverlay(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	const (
		withTheRetired = "test-skill/SKILL.md   managed\n" +
			"builder.md   custom   agent\n" +
			"retired.md   custom   agent\n"
		withoutIt = "test-skill/SKILL.md   managed\n" +
			"builder.md   custom   agent\n"
		builder = "---\nname: builder\n---\n# an agent that stays\n"
		retired = "---\nname: retired\n---\n# an agent that leaves the overlay\n"
		foreign = "# an agent of gentle-ai, which the overlay never deployed\n"
	)
	overlay := overlaytest.Script(t)
	home := t.TempDir()
	dir, env := overlaytest.NewOverlay(t, home, map[string]string{
		"overlay.manifest":           withTheRetired,
		"skills/test-skill/SKILL.md": "# overlay skill\n",
		"agents/builder.md":          builder,
		"agents/retired.md":          retired,
	})
	claudeAgents := filepath.Join(home, ".claude", "agents")
	overlaytest.WriteFile(t, claudeAgents, "review-risk.md", foreign)

	apply := func(target string) {
		t.Helper()
		if out, err := overlaytest.Combined(t, overlay, env, "", "apply", "--target", target); err != nil {
			t.Fatalf("overlay apply --target %s: %v\noutput:\n%s", target, err, out)
		}
	}
	apply("claude")
	assertOnlyEntries(t, claudeAgents, "builder.md", "retired.md", "review-risk.md")

	// The row and the file leave the overlay together, on main, as the retirement commits them.
	overlaytest.WriteFile(t, dir, "overlay.manifest", withoutIt)
	for _, gone := range []string{"agents/retired.md"} {
		if err := os.Remove(filepath.Join(dir, gone)); err != nil {
			t.Fatalf("remove %s: %v", gone, err)
		}
	}
	overlaytest.Git(t, dir, env, "add", "-A")
	overlaytest.Git(t, dir, env, "commit", "-m", "retire the agent")

	apply("claude")
	for path, want := range map[string]string{
		filepath.Join(claudeAgents, "retired.md"):     retired,
		filepath.Join(claudeAgents, "builder.md"):     builder,
		filepath.Join(claudeAgents, "review-risk.md"): foreign,
	} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want it as the deploy left it: %q", path, got, err, want)
		}
	}
	assertOnlyEntries(t, claudeAgents, "builder.md", "retired.md", "review-risk.md")
}

// assertOnlyEntries fails the test unless dir holds exactly the named entries.
func assertOnlyEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir %s: %v", dir, err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("%s holds %v, want exactly %v", dir, got, want)
	}
}

// TestStatus_ReportsAgentFile asserts that overlay status references the GADU
// agent row under agents/ not under skills/ (R-007, AC-4).
func TestStatus_ReportsAgentFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	overlay := overlaytest.Script(t)
	home := t.TempDir()
	_, env := setupSandboxOverlay(t, home)

	runApplyAll(t, overlay, env)

	out := runStatusAll(t, overlay, env)

	// GADU row must NOT be reported under a skills path
	if strings.Contains(out, ".claude/skills/GADU.md") ||
		strings.Contains(out, "skills/GADU.md") {
		t.Errorf("status incorrectly references GADU under skills path\noutput:\n%s", out)
	}
}

// TestSyncCheck_DetectsMissingAgentFile pins the L511 fix: when an agent file IS
// deployed, sync-check reports IN_SYNC (not OVERLAY_NOT_DEPLOYED). After removal
// it reports OVERLAY_NOT_DEPLOYED, then a reapply restores the file and sync-check
// reports IN_SYNC again. (R-007, AC-4, D2 L511 correctness-critical)
//
// The restoration half (below the "Remove agent file" section) is the AC-5
// regression test referenced by docs/e1-durability-probe.md ("simulated sync →
// reapply → both artifacts present + managed"): it proves cmd_apply restores a
// drifted/missing agent artifact and cmd_sync_check reports it IN_SYNC afterward.
// This is a CHARACTERIZATION test, not a RED→GREEN cycle: the restoration
// behavior already exists (bin/labdrian-overlay copies unconditionally whenever
// the destination is absent or differs from the source — see cmd_apply's deploy
// loop — consulting no "already applied" ledger), so it is expected to, and did,
// PASS on its first run.
func TestSyncCheck_DetectsMissingAgentFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	overlay := overlaytest.Script(t)
	home := t.TempDir()
	_, env := setupSandboxOverlay(t, home)

	// Deploy first
	runApplyAll(t, overlay, env)

	// Deployed agent row must report IN_SYNC — pins L511 fix
	outSync, err := overlaytest.Combined(t, overlay, env, "", "sync-check", "--target", "claude")
	if err != nil {
		t.Fatalf("overlay sync-check (after deploy): %v\noutput:\n%s", err, outSync)
	}
	// Check for per-file "OVERLAY_NOT_DEPLOYED: <path>" status lines only.
	// The VERDICT line always contains "OVERLAY_NOT_DEPLOYED=N" (with =), not ": ".
	if strings.Contains(outSync, "OVERLAY_NOT_DEPLOYED: ") {
		t.Errorf("L511 regression: sync-check reports OVERLAY_NOT_DEPLOYED for deployed agent file\noutput:\n%s", outSync)
	}
	if !strings.Contains(outSync, "IN_SYNC") {
		t.Errorf("expected IN_SYNC in sync-check output after deploy\noutput:\n%s", outSync)
	}

	// Remove agent file and re-check — must report OVERLAY_NOT_DEPLOYED
	if err := os.Remove(filepath.Join(home, ".claude", "agents", "GADU.md")); err != nil {
		t.Fatalf("remove GADU.md: %v", err)
	}

	outMissing, _ := overlaytest.Combined(t, overlay, env, "", "sync-check", "--target", "claude")
	if !strings.Contains(outMissing, "OVERLAY_NOT_DEPLOYED: ") {
		t.Errorf("sync-check should report OVERLAY_NOT_DEPLOYED after agent file removed\noutput:\n%s", outMissing)
	}

	// Restoration half (AC-5): reapply must restore the missing agent file, and
	// sync-check must report IN_SYNC again afterward.
	runApplyAll(t, overlay, env)

	agentDest := filepath.Join(home, ".claude", "agents", "GADU.md")
	if _, err := os.Stat(agentDest); err != nil {
		t.Errorf("agent file not restored at %s after reapply: %v", agentDest, err)
	}

	outRestored, err := overlaytest.Combined(t, overlay, env, "", "sync-check", "--target", "claude")
	if err != nil {
		t.Fatalf("overlay sync-check (after reapply): %v\noutput:\n%s", err, outRestored)
	}
	if strings.Contains(outRestored, "OVERLAY_NOT_DEPLOYED: ") {
		t.Errorf("agent file still reported OVERLAY_NOT_DEPLOYED after reapply\noutput:\n%s", outRestored)
	}
	if !strings.Contains(outRestored, "IN_SYNC") {
		t.Errorf("expected IN_SYNC in sync-check output after reapply\noutput:\n%s", outRestored)
	}
}

// TestUnrelatedSkillUnchanged verifies that an unrelated skill deploys byte-identically
// to the skills destination (D2 backward-compat invariant).
func TestUnrelatedSkillUnchanged(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	overlay := overlaytest.Script(t)
	home := t.TempDir()
	overlayDir, env := setupSandboxOverlay(t, home)

	runApplyAll(t, overlay, env)

	srcContent, err := os.ReadFile(filepath.Join(overlayDir, "skills", "test-skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("read source skill: %v", err)
	}

	dests := []string{
		filepath.Join(home, ".claude", "skills", "test-skill", "SKILL.md"),
	}
	for _, p := range dests {
		got, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("read deployed skill at %s: %v", p, err)
			continue
		}
		if string(got) != string(srcContent) {
			t.Errorf("deployed skill content differs from source at %s", p)
		}
	}
}

func TestEntryContractBundlePropagatesAndReportsIntegrityDrift(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	overlay := overlaytest.Script(t)
	home := t.TempDir()
	overlayDir, env := setupSandboxOverlay(t, home)

	runApplyAll(t, overlay, env)

	assets := []string{
		"inception-pipeline/SKILL.md",
		"_shared/pre-sdd-contracts.md",
		"_shared/entry-contract.schema.json",
		"_shared/actuals-record.schema.json",
	}
	targetRoots := []string{
		filepath.Join(home, ".claude", "skills"),
	}
	for _, rel := range assets {
		want, err := os.ReadFile(filepath.Join(overlayDir, "skills", rel))
		if err != nil {
			t.Fatalf("read source asset %s: %v", rel, err)
		}
		for _, targetRoot := range targetRoots {
			got, err := os.ReadFile(filepath.Join(targetRoot, rel))
			if err != nil {
				t.Errorf("read deployed asset %s under %s: %v", rel, targetRoot, err)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("deployed asset %s differs under %s", rel, targetRoot)
			}
		}
	}

	missingRel := "_shared/entry-contract.schema.json"
	driftedRel := "_shared/pre-sdd-contracts.md"
	claudeRoot := filepath.Join(home, ".claude", "skills")
	if err := os.Remove(filepath.Join(claudeRoot, missingRel)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claudeRoot, driftedRel), []byte("drifted\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	statusOut, err := overlaytest.Combined(t, overlay, env, "", "status", "--target", "claude")
	if err != nil {
		t.Fatalf("overlay status: %v\noutput:\n%s", err, statusOut)
	}
	if !strings.Contains(statusOut, "MISSING in target: "+missingRel) {
		t.Errorf("status did not report missing shared asset\noutput:\n%s", statusOut)
	}
	if !strings.Contains(statusOut, "DIFFERS  : "+driftedRel) {
		t.Errorf("status did not report drifted shared asset\noutput:\n%s", statusOut)
	}

	syncOut, err := overlaytest.Combined(t, overlay, env, "", "sync-check", "--target", "claude")
	if err != nil {
		t.Fatalf("overlay sync-check: %v\noutput:\n%s", err, syncOut)
	}
	if !strings.Contains(syncOut, "OVERLAY_NOT_DEPLOYED: skills/"+missingRel) {
		t.Errorf("sync-check did not report %s as not deployed\noutput:\n%s", missingRel, syncOut)
	}
	if !strings.Contains(syncOut, "UPSTREAM_CHANGED: skills/"+driftedRel) {
		t.Errorf("sync-check did not report %s as drifted\noutput:\n%s", driftedRel, syncOut)
	}
}
