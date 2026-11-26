// Package telemetry reads agent usage metadata without exposing conversation content.
package telemetry

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Call is one normalized assistant usage record. Nil CostUSD means not recorded.
type Call struct {
	Source, Project, SessionID, Provider, Model, Role, AgentType, Day string
	Input, CacheRead, CacheWrite, Output, Reasoning                   int64
	CostUSD                                                           *float64
}

// Stats counts JSONL files, files read to the end, physical lines, emitted
// calls, unusable lines, and repeated IDs. UnreadableFiles counts files that
// could not be opened or completely read (they emit nothing) and directories
// that could not be listed. Lines that are not calls (non-assistant,
// usage-free, synthetic or malformed) count as Skipped. A line that would be a
// call but has neither of the source's IDs cannot be deduplicated: it emits
// nothing and counts as NoID instead. Meta files do not count.
type Stats struct {
	Files, Read, Lines, Calls, Skipped, NoID, Duplicates, UnreadableFiles int64
}

// ReadClaude keeps the last occurrence of each message ID (or UUID) per file;
// lines with neither are dropped and counted as NoID.
func ReadClaude(root string, emit func(Call)) (Stats, error) {
	return readLogs(root, emit)
}

// Narrow decoding deliberately excludes all conversation and tool content.
type record struct {
	Type, Timestamp, SessionID, UUID string
	IsSidechain                      bool
	Message                          struct {
		ID, Model string
		Usage     *struct {
			Input      int64 `json:"input_tokens"`
			Output     int64 `json:"output_tokens"`
			CacheRead  int64 `json:"cache_read_input_tokens"`
			CacheWrite int64 `json:"cache_creation_input_tokens"`
		}
	}
}

type entry struct {
	call      Call
	stamp, id string
}

// parse reports whether line is a call. The entry's id is empty when the line
// carries none of the source's IDs, so the caller cannot deduplicate it.
func parse(line []byte) (entry, bool) {
	var r record
	if !bytes.Contains(line, []byte(`"usage"`)) || json.Unmarshal(line, &r) != nil || r.Message.Usage == nil {
		return entry{}, false
	}
	u := r.Message.Usage
	c := Call{Source: "claude", SessionID: r.SessionID, Provider: "anthropic", Model: r.Message.Model, Role: "main"}
	if stamp, err := time.Parse(time.RFC3339Nano, r.Timestamp); err == nil {
		c.Day = stamp.Format("2006-01-02")
	}
	if r.Type != "assistant" || c.Model == "<synthetic>" {
		return entry{}, false
	}
	id := r.Message.ID
	if id == "" {
		id = r.UUID
	}
	c.Input, c.Output, c.CacheRead, c.CacheWrite = u.Input, u.Output, u.CacheRead, u.CacheWrite
	if r.IsSidechain {
		c.Role = "sub"
	}
	return entry{c, r.Timestamp, id}, true
}

func agentType(path string) string {
	f, err := os.Open(strings.TrimSuffix(path, ".jsonl") + ".meta.json")
	if err != nil {
		return ""
	}
	defer f.Close()
	var meta struct{ AgentType string }
	decoder := json.NewDecoder(f)
	if decoder.Decode(&meta) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		return ""
	}
	return meta.AgentType
}

// Files are walked lexically; each file emits in timestamp/ID order. Memory is
// one line plus normalized metadata for one file. Conversation payloads are
// never retained. The caller must not mutate logs during a read if it needs
// reproducible results.
func readLogs(root string, emit func(Call)) (Stats, error) {
	var stats Stats
	info, err := os.Stat(root)
	if err != nil {
		return stats, err
	}
	if !info.IsDir() {
		return stats, fmt.Errorf("log root is not a directory: %s", root)
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			stats.UnreadableFiles++
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		stats.Files++
		f, err := os.Open(path)
		if err != nil {
			stats.UnreadableFiles++
			return nil
		}
		defer f.Close()
		rel, _ := filepath.Rel(root, path)
		rows, ok := readFile(f, &stats)
		if !ok {
			stats.UnreadableFiles++
			return nil
		}
		tag(rows, path, rel)
		stats.Read++
		project, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		for _, e := range ordered(rows) {
			e.call.Project = project
			emit(e.call)
			stats.Calls++
		}
		return nil
	})
	return stats, err
}

// readFile parses one log and stores each call that has an ID, the last line
// per ID winning; a call without an ID is dropped. It
// returns false when the file cannot be read to the end; its rows are then
// dropped so a file counts wholly or not at all.
func readFile(r io.Reader, stats *Stats) (map[string]entry, bool) {
	rows := make(map[string]entry)
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			stats.Lines++
			if e, ok := parse(line); !ok {
				stats.Skipped++
			} else if e.id == "" {
				stats.NoID++
			} else if keepLast(rows, e) {
				stats.Duplicates++
			}
		}
		if err == io.EOF {
			return rows, true
		}
		if err != nil {
			return nil, false
		}
	}
}

// keepLast stores e: the last line per ID in a file wins, and it reports a repeat.
func keepLast(rows map[string]entry, e entry) bool {
	_, dup := rows[e.id]
	rows[e.id] = e
	return dup
}

// tag adds what the file path and its meta.json say about every row.
func tag(rows map[string]entry, path, rel string) {
	agent := agentType(path)
	sub := strings.Contains("/"+filepath.ToSlash(rel), "/subagents/")
	for id, e := range rows {
		e.call.AgentType = agent
		if sub {
			e.call.Role = "sub"
		}
		rows[id] = e
	}
}

func ordered(rows map[string]entry) []entry {
	list := make([]entry, 0, len(rows))
	for _, e := range rows {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].stamp == list[j].stamp {
			return list[i].id < list[j].id
		}
		return list[i].stamp < list[j].stamp
	})
	return list
}
