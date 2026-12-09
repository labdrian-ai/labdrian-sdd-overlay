package retirelongterm

// SetBeforeClaudeJSONWrite makes f run between the last read of ~/.claude.json and its replacement, which is where
// another writer (Claude Code, while it runs) could change the file. It returns the call that puts the hook back.
func SetBeforeClaudeJSONWrite(f func()) (restore func()) {
	previous := beforeClaudeJSONWrite
	beforeClaudeJSONWrite = f
	return func() { beforeClaudeJSONWrite = previous }
}
