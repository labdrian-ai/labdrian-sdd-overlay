package telemetry

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func fixture(t *testing.T, root, name, data string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

const stamp = "2026-10-20T13:57:50.903Z"

func claude(id string, output int) string {
	b, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": stamp, "sessionId": "session", "uuid": "fallback", "message": map[string]any{"id": id, "model": "claude-sonnet-5-5", "usage": map[string]int{"input_tokens": 3, "cache_read_input_tokens": 4, "cache_creation_input_tokens": 5, "output_tokens": output}}})
	return string(b) + "\n"
}

func collect(t *testing.T, root string) ([]Call, Stats) {
	t.Helper()
	var calls []Call
	s, err := ReadClaude(root, func(c Call) { calls = append(calls, c) })
	if err != nil {
		t.Fatal(err)
	}
	return calls, s
}

func TestClaudeDedupeLast(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "project/session.jsonl", claude("msg", 1)+claude("msg", 6))
	calls, s := collect(t, root)
	want := Call{Source: "claude", Project: "project", SessionID: "session", Provider: "anthropic", Model: "claude-sonnet-5-5", Role: "main", Day: "2026-10-20", Input: 3, CacheRead: 4, CacheWrite: 5, Output: 6}
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], want) || s != (Stats{Files: 1, Read: 1, Lines: 2, Calls: 1, Duplicates: 1}) {
		t.Fatalf("calls=%+v stats=%+v", calls, s)
	}
}

func TestClaudeUUIDFallback(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/session.jsonl", claude("", 1)+claude("", 7))
	calls, s := collect(t, root)
	if len(calls) != 1 || calls[0].Output != 7 || s.Duplicates != 1 {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestClaudeSyntheticSkipped(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/session.jsonl", claude("real", 1)+strings.ReplaceAll(claude("fake", 2), "claude-sonnet-5-5", "<synthetic>"))
	calls, s := collect(t, root)
	if len(calls) != 1 || calls[0].Output != 1 || s.Skipped != 1 {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestClaudeSidechain(t *testing.T) {
	for _, path := range []string{"p/session/subagents/agent-a.jsonl", "p/session.jsonl"} {
		t.Run(path, func(t *testing.T) {
			root := t.TempDir()
			line := claude("m", 1)
			if path == "p/session.jsonl" {
				line = strings.Replace(line, `"type":"assistant"`, `"isSidechain":true,"type":"assistant"`, 1)
			}
			fixture(t, root, path, line)
			calls, _ := collect(t, root)
			if len(calls) != 1 || calls[0].Role != "sub" {
				t.Fatalf("%+v", calls)
			}
		})
	}
}

func TestClaudeAgentType(t *testing.T) {
	for _, meta := range []string{`{"agentType":"Explore","description":"private"}`, "", `{bad`, `{"agentType":"Explore"} garbage`} {
		t.Run(meta, func(t *testing.T) {
			root := t.TempDir()
			fixture(t, root, "p/s/subagents/agent-a.jsonl", claude("m", 1))
			if meta != "" {
				fixture(t, root, "p/s/subagents/agent-a.meta.json", meta)
			}
			calls, s := collect(t, root)
			want := ""
			if meta == `{"agentType":"Explore","description":"private"}` {
				want = "Explore"
			}
			if len(calls) != 1 || calls[0].AgentType != want || s.Files != 1 || s.UnreadableFiles != 0 {
				t.Fatalf("%+v %+v", calls, s)
			}
		})
	}
}

func TestProjectFromDirectory(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "project-name/ts_session.jsonl", claude("m", 1))
	calls, _ := collect(t, root)
	if len(calls) != 1 || calls[0].Project != "project-name" || calls[0].SessionID != "session" {
		t.Fatalf("%+v", calls)
	}
}

func TestMalformedLineNotFatal(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/ts_session.jsonl", "{bad \"usage\":\n"+claude("m", 1))
	calls, s := collect(t, root)
	if len(calls) != 1 || s.Lines != 2 || s.Skipped != 1 || s.UnreadableFiles != 0 {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestLargeLine(t *testing.T) {
	root := t.TempDir()
	line := strings.Replace(claude("m", 1), `{`, `{"private":"`+strings.Repeat("x", 2<<20)+`",`, 1)
	fixture(t, root, "p/ts_session.jsonl", strings.TrimSuffix(line, "\n"))
	calls, s := collect(t, root)
	if len(calls) != 1 || s.Lines != 1 {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestMissingRoot(t *testing.T) {
	s, err := ReadClaude(filepath.Join(t.TempDir(), "missing"), func(Call) { t.Fatal("unexpected call") })
	if err == nil || s != (Stats{}) {
		t.Fatalf("stats=%+v err=%v", s, err)
	}
}

// A file that fails mid-read contributes no calls.
func TestPartialFileDropped(t *testing.T) {
	var s Stats
	r := io.MultiReader(strings.NewReader(claude("m", 1)), iotest.ErrReader(errors.New("disk")))
	rows, ok := readFile(r, &s)
	if ok || rows != nil || s.Lines != 1 {
		t.Fatalf("%v %+v %+v", ok, rows, s)
	}
}

func TestUnreadableDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any directory")
	}
	root := t.TempDir()
	fixture(t, root, "p/ts_session.jsonl", `{"type":"user"}`+"\n")
	locked := filepath.Join(root, "q")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0700) })
	calls, s := collect(t, root)
	if len(calls) != 0 || s != (Stats{Files: 1, Read: 1, Lines: 1, Skipped: 1, UnreadableFiles: 1}) {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestNonAssistantIgnored(t *testing.T) {
	root := t.TempDir()
	line := claude("m", 1)
	other := strings.ReplaceAll(line, "assistant", "user")
	fixture(t, root, "p/ts_session.jsonl", other+`{"type":"message","message":{"role":"assistant"}}`+"\n"+line)
	calls, s := collect(t, root)
	if len(calls) != 1 || s.Skipped != 2 {
		t.Fatalf("%+v %+v", calls, s)
	}
}

// A line that would be a call but has no usable ID cannot be deduplicated: it
// is dropped and counted as NoID, never as a duplicate of another such line,
// while lines that are not calls stay Skipped.
func TestNoIDCounted(t *testing.T) {
	noID := strings.Replace(claude("", 1), `,"uuid":"fallback"`, "", 1)
	root := t.TempDir()
	fixture(t, root, "p/ts_session.jsonl", noID+noID+`{"type":"user"}`+"\n"+claude("m", 1))
	calls, s := collect(t, root)
	if len(calls) != 1 || s != (Stats{Files: 1, Read: 1, Lines: 4, Calls: 1, Skipped: 1, NoID: 2}) {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestUnreadableFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(root, "absent"), filepath.Join(root, "broken.jsonl")); err != nil {
		t.Fatal(err)
	}
	calls, s := collect(t, root)
	if len(calls) != 0 || s != (Stats{Files: 1, UnreadableFiles: 1}) {
		t.Fatalf("%+v %+v", calls, s)
	}
}

func TestTimestampTieBreak(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/ts_s.jsonl", claude("b", 2)+claude("a", 1))
	calls, _ := collect(t, root)
	if len(calls) != 2 || calls[0].Output != 1 {
		t.Fatalf("ID tie-break: %+v", calls)
	}
}

func TestDeterminism(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "z/ts_s.jsonl", strings.ReplaceAll(claude("a", 1), stamp, "invalid"))
	fixture(t, root, "a/ts_s.jsonl", claude("b", 2)+strings.ReplaceAll(claude("a", 1), stamp, "2026-10-21T00:00:00Z"))
	first, s := collect(t, root)
	second, s2 := collect(t, root)
	if len(first) != 3 || !reflect.DeepEqual(first, second) || s != s2 {
		t.Fatalf("%+v / %+v", first, second)
	}
	if first[0].Day != "2026-10-20" || first[1].Day != "2026-10-21" {
		t.Fatalf("order: %+v", first)
	}
	if first[2].Day != "" {
		t.Fatal("invalid day must be empty")
	}
}

func TestReadOnly(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/ts_s.jsonl", claude("m", 1))
	fixture(t, root, "p/s/subagents/agent-a.meta.json", `{"agentType":"Explore"}`)
	type snapshot struct {
		Hash  [32]byte
		Size  int64
		Mode  os.FileMode
		Mtime string
	}
	snap := func() map[string]snapshot {
		result := map[string]snapshot{}
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			result[path] = snapshot{sha256.Sum256(data), info.Size(), info.Mode(), info.ModTime().String()}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := snap()
	if calls, _ := collect(t, root); len(calls) != 1 {
		t.Fatalf("%+v", calls)
	}
	if !reflect.DeepEqual(before, snap()) {
		t.Fatal("reader modified files")
	}
}
