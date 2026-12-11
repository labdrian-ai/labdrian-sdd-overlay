package main

// The 'runtime <action>' subcommand: status, install, update and uninstall of the runtime adapters and of the owner-rules component.
// (capabilities and probe are runtime_capabilities.go and runtime_probe.go.)

import (
	"fmt"
	"io"
	"strings"

	runtimepkg "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
	runtimecore "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// runRuntime implements the 'runtime <action>' subcommand.
// Supported actions: status, install, update, uninstall.
func runRuntime(p process, d deps, args []string) {
	runRuntimeCore(d, args, p.stdout, p.stderr, p.exit)
}

// componentRuntimeParity and componentOwnerRules are the two values
// --component accepts (D4). componentRuntimeParity is the default and
// preserves every pre-existing --target-based behavior unchanged (10a.7).
const (
	componentRuntimeParity = "runtime-parity"
	componentOwnerRules    = "owner-rules"
)

// runRuntimeCore is the testable core for the 'runtime' subcommand.
func runRuntimeCore(d deps, args []string, stdout io.Writer, stderr io.Writer, exit func(int)) {
	// capabilities is declarative and read-only: it never constructs an
	// adapter, resolves a config root, or reads HOME, so it is dispatched
	// before the lifecycle flags are parsed and shares none of their
	// defaults (its --target defaults to all).
	if len(args) > 0 && args[0] == "capabilities" {
		runRuntimeCapabilities(args[1:], stdout, stderr, exit)
		return
	}
	// probe is read-only too: it stats the presence signals under the process's
	// home and PATH and shares none of the lifecycle flags or defaults.
	if len(args) > 0 && args[0] == "probe" {
		runRuntimeProbe(d, args[1:], stdout, stderr, exit)
		return
	}

	registry, err := newRuntimeRegistry(settingsfile.Installer{})
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		exit(1)
		return
	}

	opts, err := parseRuntimeArgs(args, registry)
	if err != nil {
		fmt.Fprintln(stderr, err)
		usage(stderr)
		exit(1)
		return
	}

	cfg := runtimeConfigFromEnv(d.env, d.homeDir)

	if opts.Component == componentOwnerRules {
		cfg.ConfigRoot = opts.ConfigRoot
		runOwnerRulesComponent(opts, cfg, stdout, stderr, exit)
		return
	}

	cfg.ConfigRoot = opts.ConfigRoot
	targets := registry.Expand(opts.Target)

	// Every adapter is built before the first one acts, so a target the registry cannot build
	// stops the command before anything has been done, never half way through `all`.
	adapters, err := buildRuntimeAdapters(registry, targets, cfg)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		exit(1)
		return
	}

	// Each target acts and is reported before the next one acts. What fails a run is
	// runtimecore.AggregateStatus's.
	results := make([]runtimecore.LifecycleResult, 0, len(adapters))
	for _, adapter := range adapters {
		result := runtimecore.Perform(adapter, opts.Action)
		fmt.Fprintln(stdout, result.String())
		results = append(results, result)
	}

	if runtimecore.AggregateStatus(opts.Action, results) {
		exit(1)
		return
	}
	exit(0)
}

// runOwnerRulesComponent runs the action of 'runtime --component owner-rules': the owner rules block of the Claude
// CLAUDE.md alone, which never opens settings.json. Only --target claude names a runtime that has
// one, so any other target, the default included, is refused before anything is built or written.
func runOwnerRulesComponent(opts runtimeOptions, cfg runtimecore.Config, stdout, stderr io.Writer, exit func(int)) {
	if opts.Target != runtimecore.TargetClaude {
		fmt.Fprintln(stderr, "error: --component owner-rules supports --target claude only")
		exit(1)
		return
	}
	adapter := runtimepkg.NewClaudeOwnerRulesAdapter(cfg.ClaudeRoot(), runtimepkg.OverlayOwnerRules{OverlayDir: cfg.OverlayDir})
	result := runtimecore.Perform(adapter, opts.Action)
	fmt.Fprintln(stdout, result.String())
	if runtimecore.ComponentFailed(opts.Action, result) {
		exit(1)
		return
	}
	exit(0)
}

// runtimeOptions is what the command line of 'runtime <action>' asks for. The zero value of a
// field means the flag was not given; Target and Component carry their defaults after parsing.
type runtimeOptions struct {
	// Action is one of status, install, update and uninstall.
	Action runtimecore.Action
	// Target is the runtime acted on, or all of them (--component runtime-parity only).
	Target runtimecore.Target
	// ConfigRoot, when it is not empty, is the one directory every runtime works in (--config-root).
	ConfigRoot string
	// Component is componentRuntimeParity or componentOwnerRules.
	Component string
}

// parseRuntimeArgs reads the command line of 'runtime <action>' into its options. The flags are
// read, and the first one that cannot be used ends the parse, before the action is judged. On an
// error the options are empty.
func parseRuntimeArgs(args []string, registry *runtimecore.Registry) (runtimeOptions, error) {
	if len(args) == 0 {
		return runtimeOptions{}, fmt.Errorf("error: runtime requires an action")
	}
	action := args[0]
	if strings.HasPrefix(action, "-") {
		return runtimeOptions{}, fmt.Errorf("error: runtime requires an action: status | install | update | uninstall | capabilities")
	}

	opts := runtimeOptions{Target: runtimecore.TargetClaude, Component: componentRuntimeParity}
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--target":
			i++
			if i >= len(args) {
				return runtimeOptions{}, fmt.Errorf("error: --target requires a value")
			}
			target, err := registry.Parse(args[i])
			if err != nil {
				return runtimeOptions{}, err
			}
			opts.Target = target
		case "--config-root":
			i++
			if i >= len(args) {
				return runtimeOptions{}, fmt.Errorf("error: --config-root requires a value")
			}
			opts.ConfigRoot = args[i]
		case "--component":
			i++
			if i >= len(args) {
				return runtimeOptions{}, fmt.Errorf("error: --component requires a value")
			}
			switch args[i] {
			case componentRuntimeParity, componentOwnerRules:
				opts.Component = args[i]
			default:
				return runtimeOptions{}, fmt.Errorf("error: unknown --component %q (expected %q or %q)", args[i], componentRuntimeParity, componentOwnerRules)
			}
		default:
			if strings.HasPrefix(a, "--") {
				return runtimeOptions{}, fmt.Errorf("error: unknown flag %q", a)
			}
			return runtimeOptions{}, fmt.Errorf("error: unexpected runtime argument %q", a)
		}
	}

	switch runtimecore.Action(action) {
	case runtimecore.ActionStatus, runtimecore.ActionInstall, runtimecore.ActionUpdate, runtimecore.ActionUninstall:
		opts.Action = runtimecore.Action(action)
	default:
		return runtimeOptions{}, fmt.Errorf("error: unknown runtime action %q", action)
	}
	return opts, nil
}
