package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

func newLayoutTestModel(width, height int) *model {
	m := listed(&model{
		mode:   modeTree,
		width:  width,
		height: height,
	}, dupview.Model{
		Groups: []*dupview.Group{
			{Title: "abc1234 - 2 files - 1 KiB", Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2", Marked: true}}},
		},
	})
	m.list.Rebuild()
	return m
}

func pressKey(m *model, key string) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	return cmd
}

func TestTreeViewStartsWithTheListAndEndsWithOneStatusLine(t *testing.T) {
	m := newLayoutTestModel(80, 10)

	lines := strings.Split(m.View(), "\n")

	if len(lines) != 10 {
		t.Fatalf("view has %d lines, want the full height of 10", len(lines))
	}
	if !strings.Contains(lines[0], "abc1234") {
		t.Fatalf("expected the first line to be the first group, got %q", lines[0])
	}
	if !strings.Contains(lines[9], "marked: 1") {
		t.Fatalf("expected the status line last, got %q", lines[9])
	}
	view := m.View()
	for _, unwanted := range []string{"Interactive Results", "──"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("expected no %q in the view", unwanted)
		}
	}
}

func TestListUsesEveryLineButTheStatusLine(t *testing.T) {
	m := newLayoutTestModel(80, 10)
	m.list.Result = "Deleted 1 file."

	if got := m.listAreaHeight(); got != 9 {
		t.Fatalf("listAreaHeight = %d, want 9", got)
	}
}

func TestStatusLine(t *testing.T) {
	tests := []struct {
		name    string
		result  string
		want    []string
		notWant []string
	}{
		{name: "hints when there is no result", want: []string{"marked: 1", "d delete", "? help", "q quit"}},
		{name: "result replaces the hints", result: "Deleted 2 files.", want: []string{"marked: 1", "Deleted 2 files."}, notWant: []string{"q quit"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := newLayoutTestModel(120, 10)
			m.list.Result = tc.result

			line := m.statusLine(120)

			for _, want := range tc.want {
				if !strings.Contains(line, want) {
					t.Fatalf("status line %q should contain %q", line, want)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(line, notWant) {
					t.Fatalf("status line %q should not contain %q", line, notWant)
				}
			}
		})
	}
}

func TestStatusLineFitsTheWidth(t *testing.T) {
	m := newLayoutTestModel(30, 10)
	m.list.Result = "Deleted 120 files. Skipped 3 groups where no other copy would remain."

	if got := lipgloss.Width(m.statusLine(30)); got > 30 {
		t.Fatalf("status line is %d wide, want at most 30", got)
	}
}

func TestHelpKeyOpensAndClosesTheHelp(t *testing.T) {
	for _, closeKey := range []string{"?", "q", "esc"} {
		t.Run(closeKey, func(t *testing.T) {
			m := newLayoutTestModel(100, 40)

			pressKey(m, "?")
			if m.mode != modeHelp {
				t.Fatalf("expected ? to open the help")
			}

			var cmd tea.Cmd
			if closeKey == "esc" {
				_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			} else {
				cmd = pressKey(m, closeKey)
			}
			if m.mode != modeTree {
				t.Fatalf("expected %q to close the help", closeKey)
			}
			if cmd != nil {
				t.Fatalf("expected %q to close the help without quitting", closeKey)
			}
		})
	}
}

func TestHelpListsEveryKeyAndExplainsSorting(t *testing.T) {
	m := newLayoutTestModel(100, 40)
	pressKey(m, "?")

	help := m.View()

	for _, want := range []string{
		"enter", "c / o", "m / space", "keep one copy", "u", "r", "d", "L", "R", "q",
		"1", "biggest groups first", "2", "most copies first", "3", "first file path, A to Z", "s",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("expected the help to mention %q:\n%s", want, help)
		}
	}
}

func TestMouseClickOnTheFirstLineSelectsTheFirstRow(t *testing.T) {
	m := newLayoutTestModel(80, 10)
	m.list.Cursor = 2

	m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, Y: 0})

	if m.list.Cursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.list.Cursor)
	}
}

func TestCtrlCQuitsFromTheHelp(t *testing.T) {
	m := newLayoutTestModel(100, 40)
	pressKey(m, "?")

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

	if cmd == nil {
		t.Fatalf("expected ctrl+c to quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected a quit message")
	}
}

// listed gives m a duplicate list built from results, the way newModel builds
// one, and returns m.
func listed(m *model, results dupview.Model) *model {
	m.list = dupview.NewList(&results, m.listAreaHeight)
	return m
}
