package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/pterm/pterm"
)

func textResultsGroups() []dmap.Group {
	return []dmap.Group{
		{Match: dmap.MatchInfo{Type: dmap.MatchContent, Key: "abc"}, Files: []string{"/a", "/b"}},
		{Match: dmap.MatchInfo{Type: dmap.MatchName, Key: "x.txt"}, Files: []string{"/1/x.txt", "/2/x.txt"}},
		{Match: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "k"}, Files: []string{"/p", "/q"}},
	}
}

func TestWriteTextResults(t *testing.T) {
	var out bytes.Buffer

	if err := writeTextResults(&out, textResultsGroups()); err != nil {
		t.Fatalf("writeTextResults: %v", err)
	}

	want := "Hash: abc  \n 1: /a \n 2: /b \n\n\n" +
		"Name: x.txt  \n 1: /1/x.txt \n 2: /2/x.txt \n\n\n" +
		"Similar: k  \n 1: /p \n 2: /q \n\n\n"
	if out.String() != want {
		t.Fatalf("text output =\n%q\nwant\n%q", out.String(), want)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("pipe closed") }

func TestWriteTextResultsReportsAFailedWrite(t *testing.T) {
	err := writeTextResults(failingWriter{}, textResultsGroups())

	if err == nil || !strings.Contains(err.Error(), "pipe closed") {
		t.Fatalf("err = %v, want the write error", err)
	}
}

func TestWriteBulletResultsReportsAFailedWrite(t *testing.T) {
	err := writeBulletResults(failingWriter{}, textResultsGroups())

	if err == nil || !strings.Contains(err.Error(), "pipe closed") {
		t.Fatalf("err = %v, want the write error", err)
	}
}

func TestWriteBulletResults(t *testing.T) {
	pterm.DisableStyling()
	t.Cleanup(pterm.EnableStyling)
	var out bytes.Buffer

	if err := writeBulletResults(&out, textResultsGroups()); err != nil {
		t.Fatalf("writeBulletResults: %v", err)
	}

	got := out.String()
	order := []string{"Hash: abc", "/a", "/b", "Name: x.txt", "/1/x.txt", "/2/x.txt", "Similar: k", "/p", "/q"}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("bullet output missing %q after offset %d:\n%s", part, at, got)
		}
		at += i + len(part)
	}
}

func TestMatchLabel(t *testing.T) {
	tests := []struct {
		matchType dmap.MatchType
		want      string
	}{
		{dmap.MatchContent, "Hash: "},
		{dmap.MatchName, "Name: "},
		{dmap.MatchFuzzy, "Similar: "},
		{"", "Hash: "},
	}
	for _, tt := range tests {
		if got := matchLabel(tt.matchType); got != tt.want {
			t.Errorf("matchLabel(%q) = %q, want %q", tt.matchType, got, tt.want)
		}
	}
}
