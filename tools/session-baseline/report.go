package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Agent is one subagent transcript of a session.
type Agent struct {
	ID          string `json:"id"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	Measure
}

// Session is one main transcript, its subagents, and the sum of both.
type Session struct {
	ID string `json:"id"`
	Measure
	Subagents []Agent `json:"subagents"`
	// WithSubagents is the tokens of the session plus all its subagents.
	WithSubagents Tokens `json:"tokens_with_subagents"`
}

// Report is the whole output of one run.
type Report struct {
	Sessions []Session `json:"sessions"`
	Total    Tokens    `json:"total_tokens_with_subagents"`
}

type agentMeta struct {
	AgentType   string `json:"agentType"`
	Description string `json:"description"`
}

// Build measures every transcript named by paths. A path is a transcript
// (`<id>.jsonl`) or a directory holding transcripts; the subagents of a
// session are the `agent-*.jsonl` files in `<dir>/<id>/subagents/`.
func Build(paths []string) (Report, error) {
	files, err := expand(paths)
	if err != nil {
		return Report{}, err
	}
	var rep Report
	for _, file := range files {
		s, err := buildSession(file)
		if err != nil {
			return Report{}, err
		}
		rep.Sessions = append(rep.Sessions, s)
		rep.Total = rep.Total.Add(s.WithSubagents)
	}
	sort.SliceStable(rep.Sessions, func(i, j int) bool {
		return rep.Sessions[i].Start.Before(rep.Sessions[j].Start)
	})
	return rep, nil
}

func expand(paths []string) ([]string, error) {
	var files []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			files = append(files, p)
		}
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			add(p)
			continue
		}
		matches, err := filepath.Glob(filepath.Join(p, "*.jsonl"))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			add(m)
		}
	}
	return files, nil
}

func buildSession(file string) (Session, error) {
	m, err := MeasureFile(file)
	if err != nil {
		return Session{}, err
	}
	id := strings.TrimSuffix(filepath.Base(file), ".jsonl")
	s := Session{ID: id, Measure: m, WithSubagents: m.Tokens}
	subs, err := filepath.Glob(filepath.Join(filepath.Dir(file), id, "subagents", "agent-*.jsonl"))
	if err != nil {
		return Session{}, err
	}
	for _, sub := range subs {
		am, err := MeasureFile(sub)
		if err != nil {
			return Session{}, err
		}
		a := Agent{ID: strings.TrimPrefix(strings.TrimSuffix(filepath.Base(sub), ".jsonl"), "agent-"), Measure: am}
		if raw, err := os.ReadFile(strings.TrimSuffix(sub, ".jsonl") + ".meta.json"); err == nil {
			var meta agentMeta
			if json.Unmarshal(raw, &meta) == nil {
				a.Type, a.Description = meta.AgentType, meta.Description
			}
		}
		s.Subagents = append(s.Subagents, a)
		s.WithSubagents = s.WithSubagents.Add(am.Tokens)
	}
	sort.SliceStable(s.Subagents, func(i, j int) bool {
		return s.Subagents[i].Start.Before(s.Subagents[j].Start)
	})
	return s, nil
}

// WriteJSON prints the report as indented JSON.
func WriteJSON(w io.Writer, rep Report) error {
	if rep.Sessions == nil {
		rep.Sessions = []Session{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteTable prints one row per session and, under it, one per subagent.
// The first column is left-aligned, the others right-aligned.
func WriteTable(w io.Writer, rep Report) {
	rows := [][]string{{"WHO", "WALL", "MSGS", "INPUT", "OUTPUT", "CACHE_READ", "CACHE_CREATE"}}
	sum := func(who string, t Tokens) []string {
		return []string{who, "", "", itoa(t.Input), itoa(t.Output), itoa(t.CacheRead), itoa(t.CacheCreation)}
	}
	for _, s := range rep.Sessions {
		rows = append(rows, measureRow("session "+short(s.ID), s.Measure))
		for _, a := range s.Subagents {
			label := "  agent " + short(a.ID)
			if a.Type != "" {
				label += " " + a.Type
			}
			rows = append(rows, measureRow(label, a.Measure))
		}
		if len(s.Subagents) > 0 {
			rows = append(rows, sum("  with subagents", s.WithSubagents))
		}
	}
	rows = append(rows, sum("TOTAL", rep.Total))
	widths := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			if len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			if i == 0 {
				b.WriteString(c + strings.Repeat(" ", widths[0]-len(c)))
				continue
			}
			b.WriteString("  " + strings.Repeat(" ", widths[i]-len(c)) + c)
		}
		fmt.Fprintln(w, b.String())
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func measureRow(who string, m Measure) []string {
	return []string{who, formatWall(m.Wall), strconv.Itoa(m.Messages),
		itoa(m.Tokens.Input), itoa(m.Tokens.Output), itoa(m.Tokens.CacheRead), itoa(m.Tokens.CacheCreation)}
}

func short(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func formatWall(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	min := int(d.Minutes()) % 60
	sec := int(d.Seconds()) % 60
	switch {
	case h > 0:
		return fmt.Sprintf("%dh%02dm", h, min)
	case min > 0:
		return fmt.Sprintf("%dm%02ds", min, sec)
	default:
		return fmt.Sprintf("%ds", sec)
	}
}
