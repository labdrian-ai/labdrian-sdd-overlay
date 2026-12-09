package retirelongterm

// SetBeforeClaudeJSONWrite makes f run between the last read of ~/.claude.json and its replacement, which is where
// another writer (Claude Code, while it runs) could change the file. It returns the call that puts the hook back. The hook
// is one variable of the package: a test that sets it must not run in parallel with another that does.
func SetBeforeClaudeJSONWrite(f func()) (restore func()) {
	previous := beforeClaudeJSONWrite
	beforeClaudeJSONWrite = f
	return func() { beforeClaudeJSONWrite = previous }
}

// AsideName is asideName, for a test that gives it a path no free name can be found for.
func AsideName(file string) (string, error) { return asideName(file) }
