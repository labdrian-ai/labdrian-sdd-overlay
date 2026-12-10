package main

// In a plugin install Claude Code names the product's agents <plugin>:<agent>, so the hooks that judge an
// Agent call by its agent see "trysm:builder" where an installed copy says "builder". The two are the same
// role. An agent of another plugin with the same name, such as playbook:builder, is not ours.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

func TestBuilderGuardJudgesThePluginsBuilderAsTheBuilder(t *testing.T) {
	root := bgRepo(t)
	ours := brand.Name + ":builder"

	decodeGuardDenial(t, bgRun(bgCall(t, root, ours, "just build it")))
	assertGuardSilent(t, "a unit of the spec", bgRun(bgCall(t, root, ours, "Spec: docs/playbook/works/f/spec.md, U1")))
	for _, other := range []string{"playbook:builder", brand.Name + ":reviewer", brand.Name + ":" + brand.Name + ":builder"} {
		assertGuardSilent(t, other, bgRun(bgCall(t, root, other, "just build it")))
	}
}

func TestGateTaskGivesThePluginsAgentTheContractOfItsRoleAndKeepsItsName(t *testing.T) {
	const prompt = "## Skills to load before work\n\nDo it."
	ours := brand.Name + ":sdd-apply"

	answer := gateTaskAnswer(t, buildAgentInput(ours, "d", prompt, false), contractContentForE2E)

	if !strings.Contains(answer, absoluteContractPath) {
		t.Errorf("the contract was not injected:\n%s", answer)
	}
	if !strings.Contains(answer, `"subagent_type":"`+ours+`"`) {
		t.Errorf("the call no longer names the agent it was launched with:\n%s", answer)
	}
	foreign := gateTaskAnswer(t, buildAgentInput("playbook:sdd-apply", "d", prompt, false), contractContentForE2E)
	if strings.Contains(foreign, absoluteContractPath) {
		t.Errorf("another plugin's agent got our contract:\n%s", foreign)
	}
}

// The prefix alone names no agent, so it is not read as the call that names none.
func TestThePluginPrefixAloneIsNotARole(t *testing.T) {
	if got := agentRole(brand.Name + ":"); got != brand.Name+":" {
		t.Errorf("agentRole(%q) = %q, want it unchanged", brand.Name+":", got)
	}
}

// A hook of the plugin judges only the plugin's own agents (trysm-launch-48): a bare name is an agent of
// the user's, because Claude Code does not resolve it to a plugin's.
func TestThePluginsBuilderGuardLeavesTheUsersOwnBuilderAlone(t *testing.T) {
	root := bgRepo(t)

	assertGuardSilent(t, "a builder of the user's", bgRun(bgCall(t, root, "builder", "just build it"), "--plugin"))
	decodeGuardDenial(t, bgRun(bgCall(t, root, brand.Name+":builder", "just build it"), "--plugin"))
	decodeGuardDenial(t, bgRun(bgCall(t, root, "builder", "just build it")))
}

func TestThePluginsGateTaskLeavesTheUsersOwnAgentAlone(t *testing.T) {
	const prompt = "## Skills to load before work\n\nDo it."
	run := func(agent string) string {
		var stdout, stderr bytes.Buffer
		gateTaskCore([]string{"--plugin", "--contract-file", "/virtual/contract.md", "--contract-path", absoluteContractPath},
			strings.NewReader(buildAgentInput(agent, "d", prompt, false)), &stdout, &stderr,
			inMemoryFiles(map[string]string{"/virtual/contract.md": contractContentForE2E}), nil)
		return stdout.String()
	}

	if got := run("sdd-apply"); got != "{}\n" {
		t.Errorf("an agent of the user's was rewritten: %q", got)
	}
	if got := run(brand.Name + ":sdd-apply"); !strings.Contains(got, absoluteContractPath) {
		t.Errorf("the plugin's own agent got no contract: %q", got)
	}
}

// The memory instructions of a bound workflow are not the plugin's agents' alone: a hook of the plugin still
// gives them to every sub-agent, while the contracts stay with its own.
func TestThePluginsGateTaskStillGivesTheUsersAgentTheMemoryInstructions(t *testing.T) {
	const block = "## Memory instructions"
	var stdout, stderr bytes.Buffer
	gateTaskCore([]string{"--plugin", "--contract-file", "/virtual/contract.md", "--contract-path", absoluteContractPath},
		strings.NewReader(buildAgentInput("sdd-apply", "d", "## Skills to load before work\n\nDo it.", false)), &stdout, &stderr,
		inMemoryFiles(map[string]string{"/virtual/contract.md": contractContentForE2E}), func(string) string { return block })

	if got := stdout.String(); !strings.Contains(got, block) || strings.Contains(got, absoluteContractPath) {
		t.Errorf("gate-task answered %q, want the memory instructions and no contract", got)
	}
}
