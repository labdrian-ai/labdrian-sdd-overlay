package main

// The 'plugin-release' subcommand: write into a checkout what the commit of a release holds
// (engine/plugingen, trysm-launch-37). .github/scripts/publish-release.sh runs it.

import (
	"errors"
	"fmt"
	"os"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

var errPluginReleaseArgs = errors.New("want --version, --assets-url and --checksums, and nothing else")

// pluginReleaseArgs reads the three flags of plugin-release, each with its value, each once.
func pluginReleaseArgs(args []string) (version, url, checksums string, err error) {
	values := map[string]string{}
	for i := 0; i < len(args); i += 2 {
		switch args[i] {
		case "--version", "--assets-url", "--checksums":
		default:
			return "", "", "", errPluginReleaseArgs
		}
		if _, twice := values[args[i]]; twice || i+1 >= len(args) {
			return "", "", "", errPluginReleaseArgs
		}
		values[args[i]] = args[i+1]
	}
	version, url, checksums = values["--version"], values["--assets-url"], values["--checksums"]
	if version == "" || url == "" || checksums == "" {
		return "", "", "", errPluginReleaseArgs
	}
	return version, url, checksums, nil
}

// runPluginRelease implements 'plugin-release --version <v> --assets-url <url> --checksums <file>'.
// OVERLAY_DIR names the repository, as for plugin-generate.
func runPluginRelease(p process, d deps, args []string) {
	version, err := pluginRelease(d, args)
	if err != nil {
		fmt.Fprintf(p.stderr, "plugin-release: %v\n", err)
		p.exit(1)
		return
	}
	fmt.Fprintf(p.stdout, "plugin-release: %s written\n", version)
}

// pluginRelease writes the release the arguments describe and says which version it was.
func pluginRelease(d deps, args []string) (string, error) {
	version, url, sums, err := pluginReleaseArgs(args)
	if err != nil {
		return "", err
	}
	root, err := overlayRoot(d.env)
	if err != nil {
		return "", err
	}
	checksums, err := os.ReadFile(sums)
	if err != nil {
		return "", err
	}
	return version, plugingen.WriteRelease(root, version, url, checksums)
}
