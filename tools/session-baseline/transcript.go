package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
)

// Tokens holds the four token counters a Claude Code transcript reports in
// the `usage` of an assistant message.
type Tokens struct {
	Input         int64 `json:"input"`
	Output        int64 `json:"output"`
	CacheRead     int64 `json:"cache_read"`
	CacheCreation int64 `json:"cache_creation"`
}

// Add returns the field-wise sum of t and o.
func (t Tokens) Add(o Tokens) Tokens {
	return Tokens{
		Input:         t.Input + o.Input,
		Output:        t.Output + o.Output,
		CacheRead:     t.CacheRead + o.CacheRead,
		CacheCreation: t.CacheCreation + o.CacheCreation,
	}
}

// Measure is what one transcript file yields: the tokens of its assistant
// messages, each counted once, and the time between its first and last
// timestamped line.
type Measure struct {
	Messages int           `json:"messages"`
	Tokens   Tokens        `json:"tokens"`
	Start    time.Time     `json:"start"`
	End      time.Time     `json:"end"`
	Wall     time.Duration `json:"-"`
	WallSec  int64         `json:"wall_seconds"`
	Models   []string      `json:"models"`
	Skipped  int           `json:"skipped_lines"`
}

type line struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Message   *struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			Input         int64 `json:"input_tokens"`
			Output        int64 `json:"output_tokens"`
			CacheRead     int64 `json:"cache_read_input_tokens"`
			CacheCreation int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// MeasureFile reads one transcript. Claude Code writes an assistant message
// as one line per content block, and every line repeats the message `usage`,
// so a message is counted once by its id; when the same id appears with
// different usage, the last line wins. A line without a message id counts on
// its own. A line that is not JSON is skipped and counted in Skipped.
func MeasureFile(path string) (Measure, error) {
	f, err := os.Open(path)
	if err != nil {
		return Measure{}, err
	}
	defer f.Close()
	return measure(f)
}

func measure(r io.Reader) (Measure, error) {
	var m Measure
	byID := map[string]Tokens{}
	var anonymous Tokens
	models := map[string]bool{}
	br := bufio.NewReader(r)
	for {
		raw, err := br.ReadBytes('\n')
		if len(raw) > 0 {
			m.consume(raw, byID, &anonymous, models)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return Measure{}, err
		}
	}
	m.Tokens = anonymous
	for _, t := range byID {
		m.Tokens = m.Tokens.Add(t)
	}
	if !m.Start.IsZero() {
		m.Wall = m.End.Sub(m.Start)
		m.WallSec = int64(m.Wall.Seconds())
	}
	for name := range models {
		m.Models = append(m.Models, name)
	}
	sortStrings(m.Models)
	return m, nil
}

func (m *Measure) consume(raw []byte, byID map[string]Tokens, anonymous *Tokens, models map[string]bool) {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		if len(trimSpace(raw)) > 0 {
			m.Skipped++
		}
		return
	}
	if ts, err := time.Parse(time.RFC3339Nano, l.Timestamp); err == nil {
		if m.Start.IsZero() || ts.Before(m.Start) {
			m.Start = ts
		}
		if ts.After(m.End) {
			m.End = ts
		}
	}
	if l.Type != "assistant" || l.Message == nil || l.Message.Usage == nil {
		return
	}
	u := l.Message.Usage
	t := Tokens{Input: u.Input, Output: u.Output, CacheRead: u.CacheRead, CacheCreation: u.CacheCreation}
	if l.Message.Model != "" {
		models[l.Message.Model] = true
	}
	if l.Message.ID == "" {
		*anonymous = anonymous.Add(t)
		m.Messages++
		return
	}
	if _, seen := byID[l.Message.ID]; !seen {
		m.Messages++
	}
	byID[l.Message.ID] = t
}
