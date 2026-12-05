package main

import (
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	runtimepkg "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
	runtimecore "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

// Two packages are imported here, and the split is deliberate: runtimecore (runtime/core) holds the
// vocabulary and the ports of the lifecycle that every runtime shares (Target, Adapter,
// LifecycleResult, Registry, Config); runtimepkg (runtime) holds the adapter, the Register
// function, and the ports that only the adapter uses, such as the Claude adapter's HookInstaller
// (H27).

// newRuntimeRegistry is the one place the runtimes the program ships are named. The order is the
// order `--target all` acts on them in. Claude reaches the hooks of its settings.json through hooks.
func newRuntimeRegistry(hooks runtimepkg.HookInstaller) (*runtimecore.Registry, error) {
	r := runtimecore.NewRegistry()
	for _, register := range []func(*runtimecore.Registry) error{
		func(r *runtimecore.Registry) error { return runtimepkg.RegisterClaudeWithOwnerRules(r, hooks) },
	} {
		if err := register(r); err != nil {
			return nil, fmt.Errorf("registering the runtimes: %w", err)
		}
	}
	return r, nil
}

// buildRuntimeAdapters builds the adapter of every target, or none: the first target the registry
// cannot build is the error.
func buildRuntimeAdapters(registry *runtimecore.Registry, targets []runtimecore.Target, cfg runtimecore.Config) ([]runtimecore.Adapter, error) {
	adapters := make([]runtimecore.Adapter, 0, len(targets))
	for _, target := range targets {
		adapter, err := registry.New(target, cfg)
		if err != nil {
			return nil, err
		}
		adapters = append(adapters, adapter)
	}
	return adapters, nil
}

// runtimeConfigFromEnv reads the environment the runtime adapters depend on, once, and hands it
// down as a value. The home is $HOME without surrounding space, else the one the system names
// for the user, else empty: an adapter never guesses where a home is. The caller sets ConfigRoot
// when the command line gave a --config-root.
func runtimeConfigFromEnv(getenv func(string) string, userHomeDir func() (string, error)) runtimecore.Config {
	home := strings.TrimSpace(getenv("HOME"))
	if home == "" {
		if dir, err := userHomeDir(); err == nil {
			home = dir
		}
	}
	return runtimecore.Config{
		Home:     home,
		StateDir: getenv("STATE_DIR"),
		// The checkout the owner rules are read from; the adapter judges it.
		LabdrianOverlayDir: brand.Env(getenv, brand.OverlayDirVariable),
	}
}
