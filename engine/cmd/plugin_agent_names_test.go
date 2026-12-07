package main

// In a plugin install Claude Code names the product's agents <plugin>:<agent>, so the hooks that judge an
// Agent call by its agent see "trysm:builder" where an installed copy says "builder". The two are the same
// role. An agent of another plugin with the same name, such as playbook:builder, is not ours.

import (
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
