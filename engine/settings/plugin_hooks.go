package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// The hooks of a plugin install: hooks.json of the plugin holds the entries an install puts in
// settings.json, built by the same families, so the two cannot drift apart. What differs is where
// things are: Claude Code expands CLAUDE_PLUGIN_DATA, where the engine is kept, and
// CLAUDE_PLUGIN_ROOT, where the plugin's skills are.

const (
	// pluginPlaceholder stands for the engine while the families build their entries: every one of
	// its characters is safe to the shell, so shellQuote leaves it as it is.
	pluginPlaceholder = "/@engine@"
	pluginEngine      = `"${CLAUDE_PLUGIN_DATA}/bin/` + brand.EngineBinaryName + `"`
	pluginRoot        = "${CLAUDE_PLUGIN_ROOT}"
)

// PluginHookFlag tells a hook that judges an Agent call by its agent that it is the plugin's: it then
// judges only the plugin's own agents, named <plugin>:<role> (trysm-launch-48).
const PluginHookFlag = "--plugin"

// agentVerbs are the engine's verbs that judge an Agent call by its agent.
var agentVerbs = []string{" gate-task", " roles builder-guard"}

// PluginDownloadScript is the path, under the plugin's root, of the script that downloads the engine,
// which the plugin carries and an install does not need. Its hook runs it at the start of a session. The
// hooks of one event run at the same time, so in the first session after an install or an update the
// other SessionStart hooks may find no engine, or the former one.
const PluginDownloadScript = "hooks/fetch-engine.sh"

// pluginDownloadSeconds bounds that hook, whose own download gives up sooner.
const pluginDownloadSeconds = 120

func pluginDownloadEntry() map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
		"type":    "command",
		"command": `sh "` + pluginRoot + "/" + PluginDownloadScript + `"`,
		"timeout": pluginDownloadSeconds,
	}}}
}

// PluginAskFirstFile is the path, under the plugin's root, of the one rule the plugin adds to a session
// (trysm-ask-first-3). Its hook prints it with no engine, so that it reaches the session that downloads
// the engine too; what a SessionStart hook prints is added to the session.
const PluginAskFirstFile = "hooks/ask-first.md"

// pluginAskFirstCommand prints the rule unless the CLAUDE.md of the Claude directory the session reads holds
// it already, as the owner rules block of `trysm apply` does: an installation with both gets the line once
// (U4 of trysm-cleanup). The file is the pattern, so a block that words the line otherwise, or no CLAUDE.md,
// leaves the rule printed. Claude Code reads CLAUDE_CONFIG_DIR, else ~/.claude. The file is the pattern, so it
// holds exactly one line and no blank one, which would match any CLAUDE.md: the generator writes it from one
// line, and `plugin-generate --check` refuses a file that is not what it wrote.
func pluginAskFirstCommand() string {
	file := `"` + pluginRoot + "/" + PluginAskFirstFile + `"`
	return `grep -qsF -f ` + file + ` "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md" || cat ` + file
}

func pluginAskFirstEntry() map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
		"type":    "command",
		"command": pluginAskFirstCommand(),
	}}}
}

// homeContract finds a shared contract an entry names under the home, quoted after $HOME or bare
// after a tilde.
var homeContract = regexp.MustCompile(`"?(?:\$HOME|~)/\.claude/(skills/_shared/[A-Za-z0-9._-]+)"?`)

// propagatedFile and propagatedEmbedded find the contract a propagate command writes into the registry: the
// file it reads, or the one the engine carries.
var (
	propagatedFile     = regexp.MustCompile(`--contract-file ("[^"]+")`)
	propagatedEmbedded = regexp.MustCompile(`--embedded-contract ([A-Za-z0-9-]+)`)
)

// pluginPropagate makes a propagate command name the plugin's copy of its contract in the row it writes. The
// row of a command that names none is the default path, skills/_shared/<contract>.md, which a project of a
// plugin install does not hold; the install's own command leaves it, since the contract is where the install
// puts it. The gate-task commands already name the plugin's copy.
func pluginPropagate(command string) string {
	if !strings.Contains(command, " propagate ") || strings.Contains(command, "--contract-path") {
		return command
	}
	if propagatedFile.MatchString(command) {
		return propagatedFile.ReplaceAllString(command, `--contract-file $1 --contract-path $1`)
	}
	return propagatedEmbedded.ReplaceAllString(command, `--embedded-contract $1 --contract-path "`+strings.ReplaceAll(pluginRoot, "$", "$$")+`/skills/_shared/$1.md"`)
}

// pluginCommand is command as the plugin writes it. The redirection "&>" is spelled the POSIX way,
// because a plain sh reads "&>" as running the command in the background.
func pluginCommand(command string) string {
	for _, verb := range agentVerbs {
		command = strings.ReplaceAll(command, pluginPlaceholder+verb, pluginPlaceholder+verb+" "+PluginHookFlag)
	}
	command = strings.ReplaceAll(command, pluginPlaceholder, pluginEngine)
	command = homeContract.ReplaceAllString(command, `"`+strings.ReplaceAll(pluginRoot, "$", "$$")+`/$1"`)
	command = pluginPropagate(command)
	return strings.ReplaceAll(command, "&>/dev/null", ">/dev/null 2>&1")
}

// PluginHooks is the content of the plugin's hooks/hooks.json.
func PluginHooks() ([]byte, error) {
	hooks := map[string][]interface{}{"SessionStart": {pluginDownloadEntry(), pluginAskFirstEntry()}}
	for _, family := range installedFamilies {
		for _, spec := range family.specs {
			entry := family.build(pluginPlaceholder, spec)
			inner, ok := entry["hooks"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("settings: the entry of %s holds no hooks", family.label(spec))
			}
			for _, h := range inner {
				hook, ok := h.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("settings: a hook of %s is not an object", family.label(spec))
				}
				hook["command"] = pluginCommand(commandOf(hook))
			}
			hooks[spec.event] = append(hooks[spec.event], entry)
		}
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(map[string]interface{}{"hooks": hooks}); err != nil {
		return nil, fmt.Errorf("settings: marshal the plugin hooks: %w", err)
	}
	return out.Bytes(), nil
}
