package capability

import (
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// declarations is the one table of what each runtime declares, listed in
// Targets() order. It is the only place a claim is written; edit it here.
//
// To upgrade a claim, change its status, name the tests that prove it, and
// add or update those tests in the same commit. Two guards keep the table
// honest: Validate refuses a supported or partial claim that names no test,
// and TestDeclaredEvidenceExists (CheckEvidence over capabilitytest.NewCatalog) refuses a reference
// to a test that does not exist. A claim is never upgraded on the strength of
// a runtime being known to work: only a named, existing test counts.
//
// Skills, added in Phase 8: the global tier is deployed by trysm apply (the overlay script),
// not by the engine, so the claim says so and says what that tier's tests are.
var declarations = []Declaration{
	{
		Target: TargetClaude,
		Claims: []Claim{
			supported(Installation,
				"Install, update, uninstall, and status of the overlay's lifecycle hook families in Claude Code settings.json, among them the Stop hook that asks for each thing the first commit with unfinished review steps misses, once per session and commit, and the builder guard on the Agent tool that denies a launch without a unit of a work spec (a speed bump), and the removal of the keys older installs wrote (\"agent\": \"foreman\", \"outputStyle\": \""+brand.OutputStyleName+"\" or \""+brand.LegacyOutputStyleName+"\"). Install and update report restart_required.",
				"cmd:TestUninstallHooksRemovesTheOutputStyleKeyOnlyWhenItIs"+brand.OutputStyleTitle,
				"runtime:TestClaudeInstallWritesLifecycleHooksAndReportsSupportedStatus",
				"runtime:TestClaudeInstallWritesTheBuilderGuard",
				"runtime:TestClaudeInstallWritesTheReviewStopHook",
				"runtime:TestClaudeStatusFailsWhenSettingsIsMalformed",
				"runtime:TestClaudeStatusIsPartialUntilInstallHooksIsRerunForTheBuilderGuard",
				"runtime:TestClaudeStatusIsPartialUntilInstallHooksIsRerunForTheReviewStopHook",
				"runtime:TestClaudeStatusIsPartialWhenTheBuilderGuardEntryDrifted",
				"runtime:TestClaudeStatusIsPartialWhenTheReviewStopHookEntryDrifted",
				"runtime:TestClaudeStatusRequiresFullLifecycleState",
				"runtime:TestClaudeUninstallRemovesOwnedHooksAndReturnsUnhealthyStatus",
				"runtime:TestClaudeUninstallRemovesTheBuilderGuardAndKeepsForeignAgentEntries",
				"runtime:TestClaudeUninstallRemovesTheOutputStyleKeyOnlyWhenItIs"+brand.OutputStyleTitle,
				"runtime:TestClaudeUninstallRemovesTheReviewStopHookAndKeepsForeignStopEntries",
				"runtime:TestClaudeUpdateRefreshesLifecycleAndKeepsSupportedStatus",
				"status:TestTheBuilderGuardNamesWhatIsMissingOrDriftedAndTheLimitOfAGuard",
				"status:TestTheReviewStopHookNamesWhatIsMissingOrDriftedAndAsksForARestart",
			),
			supported(Projection,
				"install-hooks installs the UserPromptSubmit hook (projection hook --event UserPromptSubmit) into Claude Code settings.json, and the hook builds the bound workflow's context on every prompt. An existing install reports partial until install-hooks is re-run, and Claude Code loads hook changes only after a restart. If the binding or workflow cannot be followed, the hook projects nothing and warns. Tests feed the hook JSON and read the settings file; a real session receiving the context is not part of them.",
				"cmd:TestPhase7Acceptance",
				"cmd:TestProjectionHookOutputShape",
				"cmd:TestProjectionHookProjectsEachOpenStatus",
				"cmd:TestSessionStartGivesTheInstructionsOfTheBoundWorkflow",
				"projection:TestProjectContextOfARunningWorkflowExactly",
				"runtime:TestClaudeInstallWritesTheProjectionHookFamily",
				"runtime:TestClaudeStatusIsPartialUntilInstallHooksIsRerunForTheProjectionFamily",
				"settings/settingsfile:TestInstall_AddsTheProjectionFamily",
				"status:TestTheProjectionHooksNameWhatIsMissingOrDriftedAndAskForARestart",
			),
			partial(Dispatch,
				"The engine never starts a session by design. A repository can be bound to a workflow (stored on disk, shared by every worktree), and the hook projects that workflow into a session on every prompt. Limits: a repository is bound only by an explicit workflow bind, the projection reaches a session at its next prompt and after a Claude Code restart that loads the installed hooks, and no test observes a real session being steered.",
				"cmd:TestPhase7Acceptance",
				"cmd:TestProjectionHookProjectsEachOpenStatus",
				"cmd:TestWorkflowBindBindsAnActiveWorkflow",
				"cmd:TestWorkflowBindingIsSharedAcrossWorktreesAndInvocations",
				"projection/fsstore:TestBindWritesTheBindingMarshalProduces",
				"runtime:TestClaudeInstallWritesTheProjectionHookFamily",
			),
			partial(Cancellation,
				"Pausing a bound workflow makes the PreToolUse gate deny Write, Edit, MultiEdit, and NotebookEdit at the next tool call, and the projected context tells the session it is paused; a closed workflow stops being projected and gated. install-hooks installs the gate. Limits: an in-flight tool call cannot be interrupted, Bash is never gated, the gate denies nothing when the binding or the workflow cannot be followed, hooks load after a Claude Code restart, and no test observes a real session being denied.",
				"cmd:TestInstalledEditMatcherListsExactlyTheGatedEditTools",
				"cmd:TestPhase7Acceptance",
				"cmd:TestPreToolUseAllowsEditsOnceTheWorkflowIsResumedOrWhileItRuns",
				"cmd:TestPreToolUseDeniesTheEditToolsOfAPausedWorkflow",
				"cmd:TestPreToolUseNeverDeniesOtherToolsOfAPausedWorkflow",
				"cmd:TestPreToolUseNeverUnbindsAClosedWorkflow",
				"projection:TestGateDeniesTheEditToolsOfAPausedWorkflow",
				"settings/settingsfile:TestInstall_AddsTheProjectionFamily",
			),
			supported(Persistence,
				"The workflow log and the session binding are files under the XDG state home, outside every worktree, written atomically, so both survive process restarts and a new process reads the state a previous one left. Session transcripts are not managed.",
				"cmd:TestPhase6Acceptance_Restart",
				"cmd:TestPhase7Acceptance",
				"cmd:TestWorkflowBindingIsSharedAcrossWorktreesAndInvocations",
				"projection/fsstore:TestAFreshStoreReadsWhatAnotherWrote",
			),
			supported(Restart,
				"A new process reads the binding and the workflow log from disk on every prompt, so a new session, in any worktree, gets the same context with no re-bind step; tested across separate processes. install-hooks installs the hook, and Claude Code loads hook changes only after a restart, so install and update report restart_required. Configuration reloads stay restart-gated, and a real session re-binding is not part of the tests.",
				"cmd:TestPhase7Acceptance",
				"cmd:TestProjectionHookOutputIsDeterministicAcrossCallsAndSessions",
				"cmd:TestProjectionHookOutputIsIdenticalAcrossProcesses",
				"cmd:TestProjectionHookSeesTheSameWorkflowFromEveryWorktree",
				"runtime:TestClaudeInstallWritesTheProjectionHookFamily",
			),
			partial(Authentication,
				"The presence prober reports whether Claude Code's credentials file exists, by stat only (runtime probe --target claude, and the observations a workflow records). It never reads the file and cannot prove the credentials are valid or that a session is authenticated. No lifecycle operation requires authentication.",
				"capability/presence:TestPresenceProberReportsEachFileSignalFromTheFixtureHome",
				"capability/presence:TestPresenceProberSourceOnlyStats",
				"cmd:TestPhase7Acceptance",
				"cmd:TestRuntimeProbeDefaultsToAllTargetsAndReportsPresenceOnly",
				"cmd:TestRuntimeProbeSourceOpensNoFile",
			),
			partial(MemoryEnforcement,
				"The PreToolUse gate denies a memory read of a source the plan excludes (Engram and memorycard reads, a procedural skill of the project lock), and all with no project; Engram and memorycard searches must name the plan's project. Not enforced: a skill file read through Bash, the project of a read by id. Writes are never blocked. install-hooks installs matchers no narrower than its tool-name patterns; hooks need a restart; no test observes a real session being denied.",
				"cmd:TestInstalledMatchersCoverEveryToolTheGateHasAnOpinionAbout",
				"cmd:TestPhase7Acceptance",
				"cmd:TestPreToolUseChecksNoGoalOfAnEngramSearchUnderScopeGoal",
				"cmd:TestPreToolUseChecksTheProjectOfAnEngramReadAgainstItsEngramName",
				"cmd:TestPreToolUseChecksTheProjectOfAnEngramSearch",
				"cmd:TestPreToolUseDeniesEveryQueryWhenThePlanHasNoProject",
				"cmd:TestPreToolUseDeniesTheReadsOfASourceThePlanExcludes",
				"cmd:TestPreToolUseGatesTheProceduralSkillsOfTheLock",
				"cmd:TestPreToolUseHookRunsAsASeparateProcess",
				"cmd:TestPreToolUseTreatsALongtermMemQueryAsNoMemoryRead",
				"projection:TestGateComparesTheQueryProjectWithThePlanProject",
				"projection:TestGateNeverTouchesAMemoryWrite",
				"projection:TestGateRecognizesTheMemoryReadsByTheirNamesAndNothingLooser",
				"settings/settingsfile:TestInstall_AddsTheProjectionFamily",
			),
			partial(Skills,
				"Project tier: skills install and adopt write .claude/skills, replacing only files they own by hash; project-register, revise, and retire manage agent-written skills; locks serialize writers. Global tier: skills add needs an approval record; "+brand.Name+" apply deploys global skills, not the engine, tested only on a fixture overlay and a sandbox home, never the real skills. Unused-skill detection is report-only and covers the project tier only. No test observes a session loading a skill.",
				"cmd:TestAdoptTakesOwnershipOfAnExistingInstallAndThenInstallLeavesItBe",
				"cmd:TestProjectRegisterTellsEachPathThenTheDigestAndTheRevision",
				"installer:TestApply_AgentsLandInNativeAgentDirs",
				"installer:TestUnrelatedSkillUnchanged",
				"skills/app:TestAddRegistersTheSkillInTheRegistryAndTheManifest",
				"skills/app:TestAddWritesNothingWhenItRefuses",
				"skills/app:TestAnInstallOverAHandEditedFileIsRefusedWithEveryReasonAndNothingIsWritten",
				"skills/app:TestInstallCopiesTheSkillIntoTheProjectAndRecordsIt",
				"skills:TestInstall_AnAbsentTargetIsCreatedAndRecorded",
				"skills:TestPlanAndExecuteProjectRetireRemovesTargetsAndLockEntry",
				"skills:TestPlanProjectRevise_HashMatchBumpsRevisionAndHash",
				"skills:TestProjectLockE2E_InstallsAndRegistrationsShareOneProjectWithoutLosingAnything",
				"skills:TestRegistryLockE2E_ConcurrentVerbsNeverLoseAnUpdate",
			),
		},
	},
}

func supported(c Capability, detail string, tests ...string) Claim {
	return Claim{Capability: c, Status: Supported, Tests: tests, Detail: detail}
}

func partial(c Capability, detail string, tests ...string) Claim {
	return Claim{Capability: c, Status: Partial, Tests: tests, Detail: detail}
}

// Declare returns the declaration for one target. The result is a copy:
// editing it never changes the table.
func Declare(target string) (Declaration, error) {
	for _, d := range declarations {
		if d.Target == target {
			return d.clone(), nil
		}
	}
	return Declaration{}, fmt.Errorf("unknown target %q (expected %s)", target, strings.Join(Targets(), ", "))
}

// All returns every declaration in Targets() order. The result is a copy:
// editing it never changes the table.
func All() []Declaration {
	out := make([]Declaration, len(declarations))
	for i, d := range declarations {
		out[i] = d.clone()
	}
	return out
}

// clone returns a deep copy of d in which every Tests slice is non-nil, so a
// consumer can range over it without a nil check and a report decoded from
// JSON compares equal to the declaration it was printed from.
func (d Declaration) clone() Declaration {
	out := d
	out.Claims = make([]Claim, len(d.Claims))
	for i, c := range d.Claims {
		c.Tests = append(make([]string, 0, len(c.Tests)), c.Tests...)
		out.Claims[i] = c
	}
	return out
}
