// Package runtime holds the adapter of the runtime the overlay is applied to (Claude Code) and of
// the longterm-mem component, and the Register function of Claude. They implement the Adapter port
// of runtime/core and reach the machine: the settings file of Claude and the MCP registry.
//
// What needs no machine lives next to it. runtime/core is the vocabulary, the port, the Registry,
// the Config and the prompt rules.
//
// The ports that only one adapter uses stay with that adapter: the Claude adapter's HookInstaller is
// declared in claude_ports.go, which is why a caller finds it in this package and the lifecycle
// vocabulary in runtime/core.
//
// The adapters read no environment: the composition root (cmd) reads it once into a core.Config and
// the options of each adapter, builds a core.Registry, and registers the runtimes it ships.
package runtime
