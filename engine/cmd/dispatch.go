package main

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/execrunner"
)

// run routes a command line to its subcommand. args are the arguments after the program's name:
// the subcommand, then its own. A command line that names none, or one that is not known, is a
// usage error. Every exit is followed by a return, because a test hands in an exit that ends
// nothing.
func run(p process, d deps, args []string) {
	if len(args) < 1 {
		usage(p.stderr)
		p.exit(1)
		return
	}
	rest := args[1:]
	switch args[0] {
	case "propagate":
		runPropagate(p, rest)
	case "gate-task":
		runGateTask(p, d, rest)
	case "merge-settings":
		runMergeSettings(p, rest)
	case "uninstall-hooks":
		runUninstallHooks(p, rest)
	case "plugin-enabled":
		runPluginEnabled(p, rest)
	case "retire-output-style":
		runRetireOutputStyle(p, rest)
	case "retire-longterm-mem":
		runRetireLongtermMem(p, d, rest)
	case "status":
		runStatus(p, d, rest)
	case "runtime":
		runRuntime(p, d, rest)
	case "gadu-generate":
		runAgentgenGenerate(p, d, rest)
	case "plugin-generate":
		runPluginGenerate(p, d, rest)
	case "plugin-release":
		runPluginRelease(p, d, rest)
	case "skills":
		runSkills(p, d, rest)
	case "manifest":
		runManifest(p, rest)
	case "registry":
		runRegistry(p, d, rest)
	case "installed-targets":
		runInstalledTargets(p, rest)
	case "sync-trigger":
		runSyncTrigger(p, d, rest)
	case "review-receipt":
		runReviewReceipt(p, d, rest)
	case "roles":
		runRoles(p, d, rest)
	case "review":
		runReview(p, d, rest)
	case "memory":
		runMemory(p, d, rest)
	case "workflow":
		runWorkflow(p, d, rest)
	case "projection":
		runProjection(p, d, rest)
	case migrateHomeCommand:
		runMigrateHome(p, d, rest)
	case "codegraph-prompt-hook":
		runCodegraphPromptHook(p, execrunner.New().WithMaxOutput(codegraphHookMaxOutput), rest)
	default:
		fmt.Fprintf(p.stderr, "error: unknown subcommand %q\n", args[0])
		usage(p.stderr)
		p.exit(1)
	}
}
