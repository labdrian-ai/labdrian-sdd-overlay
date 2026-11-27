package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "testdata/proj"

func TestMeasureFileCountsAMessageOnce(t *testing.T) {
	m, err := MeasureFile(filepath.Join(fixture, "s1.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	// msg_A appears twice and counts once; msg_B once; one line has no id.
	want := Tokens{Input: 2 + 3 + 1, Output: 100 + 50 + 1, CacheRead: 1000 + 1500 + 1, CacheCreation: 500 + 0 + 1}
	if m.Tokens != want {
		t.Fatalf("tokens = %+v, want %+v", m.Tokens, want)
	}
	if m.Messages != 3 {
		t.Fatalf("messages = %d, want 3", m.Messages)
	}
	if m.Skipped != 1 {
		t.Fatalf("skipped = %d, want 1", m.Skipped)
	}
	if m.WallSec != 150 {
		t.Fatalf("wall = %ds, want 150s", m.WallSec)
	}
	if got := strings.Join(m.Models, ","); got != "claude-opus-5-5,claude-sonnet-5-5" {
		t.Fatalf("models = %s", got)
	}
}

func TestLastLineOfAMessageWins(t *testing.T) {
	in := `{"type":"assistant","message":{"id":"m","usage":{"output_tokens":5}}}
{"type":"assistant","message":{"id":"m","usage":{"output_tokens":9}}}
`
	m, err := measure(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.Tokens.Output != 9 || m.Messages != 1 {
		t.Fatalf("got %+v", m)
	}
}

func TestLineWithoutTrailingNewlineAndHugeLine(t *testing.T) {
	huge := strings.Repeat("x", 5<<20)
	in := `{"type":"attachment","blob":"` + huge + `"}` + "\n" +
		`{"type":"assistant","message":{"id":"m","usage":{"input_tokens":7}}}`
	m, err := measure(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.Tokens.Input != 7 || m.Skipped != 0 {
		t.Fatalf("got %+v", m)
	}
}

func TestBuildAddsSubagentsAndFillsTheirMeta(t *testing.T) {
	rep, err := Build([]string{fixture})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sessions) != 1 {
		t.Fatalf("sessions = %d", len(rep.Sessions))
	}
	s := rep.Sessions[0]
	if s.ID != "s1" || len(s.Subagents) != 1 {
		t.Fatalf("session = %+v", s)
	}
	a := s.Subagents[0]
	if a.ID != "abc123" || a.Type != "Explore" || a.Description != "Find files" {
		t.Fatalf("agent = %+v", a)
	}
	if a.Tokens != (Tokens{Input: 10, Output: 20, CacheRead: 30, CacheCreation: 40}) || a.WallSec != 30 {
		t.Fatalf("agent measure = %+v", a.Measure)
	}
	want := Tokens{Input: 6 + 10, Output: 151 + 20, CacheRead: 2501 + 30, CacheCreation: 501 + 40}
	if s.WithSubagents != want || rep.Total != want {
		t.Fatalf("with subagents = %+v total = %+v, want %+v", s.WithSubagents, rep.Total, want)
	}
}

func TestBuildFileAndDirectoryGiveTheSameSession(t *testing.T) {
	a, err := Build([]string{filepath.Join(fixture, "s1.jsonl")})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Build([]string{fixture, filepath.Join(fixture, "s1.jsonl")})
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Sessions) != 1 || a.Total != b.Total {
		t.Fatalf("file %+v, dir %+v", a.Total, b.Total)
	}
}

func TestRunTableAndJSON(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"sessions", fixture}, &out, &errb); code != 0 {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	for _, want := range []string{"session s1", "agent abc123 Explore", "TOTAL", "2m30s"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table lacks %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := run([]string{"sessions", "-json", fixture}, &out, &errb); code != 0 {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	var rep Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Total.Output != 171 || rep.Sessions[0].Subagents[0].Type != "Explore" {
		t.Fatalf("json = %+v", rep)
	}
}

func TestRunErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 || !strings.Contains(errb.String(), "usage") {
		t.Fatalf("no args: code %d, %q", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"sessions"}, &out, &errb); code != 2 {
		t.Fatalf("sessions without paths: code %d", code)
	}
	errb.Reset()
	if code := run([]string{"sessions", "testdata/missing.jsonl"}, &out, &errb); code != 1 || errb.Len() == 0 {
		t.Fatalf("missing: code %d, %q", code, errb.String())
	}
}

func TestEmptyDirectoryPrintsEmptyReport(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	if code := run([]string{"sessions", "-json", dir}, &out, &errb); code != 0 {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), `"sessions": []`) {
		t.Fatalf("output = %s", out.String())
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
}
