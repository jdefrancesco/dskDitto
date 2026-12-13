package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

// writeFiles creates each named file in dir and returns their paths.
func writeFiles(t *testing.T, dir string, names ...string) []string {
	t.Helper()
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = filepath.Join(dir, name)
		if err := os.WriteFile(paths[i], []byte(name), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return paths
}

func groupFor(hash byte, paths ...string) *dupview.Group {
	group := &dupview.Group{Hash: dmap.Digest{hash}, Expanded: true}
	for _, path := range paths {
		group.Files = append(group.Files, &dupview.FileEntry{Path: path})
	}
	return group
}

// runRefresh runs the background check a key or focus event started and
// feeds its result back to the model.
func runRefresh(t *testing.T, m *model, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatalf("expected a refresh command")
	}
	m.Update(cmd())
}

func TestRefreshKeyDropsFilesThatNoLongerExist(t *testing.T) {
	dir := t.TempDir()
	paths := writeFiles(t, dir, "a1", "a2", "a3", "b1", "b2")
	m := listed(&model{
		mode: modeTree,
	}, dupview.Model{
		MinDuplicates: 2,
		Groups: []*dupview.Group{
			groupFor(1, paths[0], paths[1], paths[2]),
			groupFor(2, paths[3], paths[4]),
		},
	})
	m.list.Rebuild()
	for _, gone := range []string{paths[2], paths[4]} {
		if err := os.Remove(gone); err != nil {
			t.Fatalf("remove: %v", err)
		}
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if len(m.list.Groups) != 1 || len(m.list.Groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files, got %d groups", len(m.list.Groups))
	}
	if want := "2 files no longer exist; removed 1 group."; m.list.Result != want {
		t.Fatalf("result = %q, want %q", m.list.Result, want)
	}
	if m.refreshing {
		t.Fatalf("expected the refresh to be finished")
	}
}

func TestRefreshKeyReportsWhenNothingChanged(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2")
	m := listed(&model{mode: modeTree}, dupview.Model{Groups: []*dupview.Group{groupFor(1, paths...)}})
	m.list.Rebuild()

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if m.list.Result != "All listed files still exist." {
		t.Fatalf("result = %q", m.list.Result)
	}
}

func TestFocusRefreshIsQuietWhenNothingChanged(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2")
	m := listed(&model{mode: modeTree}, dupview.Model{Result: "Deleted 1 file.", Groups: []*dupview.Group{groupFor(1, paths...)}})
	m.list.Rebuild()

	_, cmd := m.Update(tea.FocusMsg{})
	runRefresh(t, m, cmd)

	if m.list.Result != "Deleted 1 file." {
		t.Fatalf("expected the previous result to stay, got %q", m.list.Result)
	}
}

func TestRefreshIsNotStartedTwice(t *testing.T) {
	m := listed(&model{mode: modeTree, refreshing: true}, dupview.Model{Groups: []*dupview.Group{groupFor(1, "/a", "/b")}})
	m.list.Rebuild()

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no second refresh while one is running")
	}
}

func TestFocusDoesNotRefreshDuringConfirmation(t *testing.T) {
	m := listed(&model{mode: modeConfirm}, dupview.Model{Groups: []*dupview.Group{groupFor(1, "/a", "/b")}})

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no refresh while the confirmation prompt is open")
	}
}

func TestRefreshKeepsTheCursorOnTheSameFile(t *testing.T) {
	dir := t.TempDir()
	paths := writeFiles(t, dir, "a1", "a2", "b1", "b2")
	m := listed(&model{
		mode: modeTree,
	}, dupview.Model{
		Groups: []*dupview.Group{
			groupFor(1, paths[0], paths[1]),
			groupFor(2, paths[2], paths[3]),
		},
	})
	m.list.Rebuild()
	m.list.Cursor = 5 // b2: [group 1, a1, a2, group 2, b1, b2]
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	row, ok := m.list.Current()
	if !ok || row.IsGroup() || m.list.Groups[row.Group].Files[row.File].Path != paths[3] {
		t.Fatalf("expected the cursor to stay on %s, cursor=%d visible=%v", paths[3], m.list.Cursor, m.list.Rows)
	}
}

func TestRefreshKeepsTheCursorOnTheSameGroup(t *testing.T) {
	dir := t.TempDir()
	paths := writeFiles(t, dir, "a1", "a2", "b1", "b2")
	m := listed(&model{
		mode: modeTree,
	}, dupview.Model{
		Groups: []*dupview.Group{
			groupFor(1, paths[0], paths[1]),
			groupFor(2, paths[2], paths[3]),
		},
	})
	m.list.Rebuild()
	m.list.Cursor = 3 // group 2
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if row, _ := m.list.Current(); m.list.Cursor != 0 || !row.IsGroup() {
		t.Fatalf("expected the cursor on the remaining group row, got %d", m.list.Cursor)
	}
}

func TestClosingHelpAfterARefreshKeepsTheCursorOnScreen(t *testing.T) {
	dir := t.TempDir()
	var groups []*dupview.Group
	for i := range 6 {
		paths := writeFiles(t, dir, string(rune('a'+i))+"1", string(rune('a'+i))+"2")
		groups = append(groups, groupFor(byte(i+1), paths...))
	}
	m := listed(&model{mode: modeTree, height: 5}, dupview.Model{Groups: groups})
	m.list.Rebuild()
	m.list.Cursor = len(m.list.Rows) - 1
	m.list.KeepCursorVisible()
	if err := os.Remove(groups[0].Files[0].Path); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	pressKey(m, "?")
	runRefresh(t, m, cmd)
	pressKey(m, "?")

	if m.list.Cursor < m.list.Scroll || m.list.Cursor >= m.list.Scroll+m.listAreaHeight() {
		t.Fatalf("cursor %d is off screen (scroll %d, height %d)", m.list.Cursor, m.list.Scroll, m.listAreaHeight())
	}
}

func TestFocusWhileHelpIsOpenRefreshesWhenItCloses(t *testing.T) {
	m := listed(&model{mode: modeHelp}, dupview.Model{Groups: []*dupview.Group{groupFor(1, "/a", "/b")}})
	m.list.Rebuild()

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no refresh while the help is open")
	}
	if cmd := pressKey(m, "?"); cmd == nil {
		t.Fatalf("expected the refresh to start when the help closes")
	}
}

func TestFocusRefreshKeepsTheListWhenEveryFileIsMissing(t *testing.T) {
	m := listed(&model{mode: modeTree}, dupview.Model{Groups: []*dupview.Group{groupFor(1, "/nowhere/a", "/nowhere/b")}})
	m.list.Rebuild()

	_, cmd := m.Update(tea.FocusMsg{})
	runRefresh(t, m, cmd)

	if len(m.list.Groups) != 1 {
		t.Fatalf("expected the list to be kept")
	}
	if m.list.Result != dupview.UnreachableMessage {
		t.Fatalf("result = %q", m.list.Result)
	}
}

func TestMarkKeyOnASimilarFilesGroupExplainsWhyNothingChanged(t *testing.T) {
	m := listed(&model{
		mode: modeTree,
	}, dupview.Model{
		Groups: []*dupview.Group{
			{MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy}, Expanded: true, Files: []*dupview.FileEntry{{Path: "/a"}, {Path: "/b"}}},
		},
	})
	m.list.Rebuild()

	pressKey(m, "m")

	if m.list.Result != dupview.SimilarGroupNote {
		t.Fatalf("result = %q, want %q", m.list.Result, dupview.SimilarGroupNote)
	}
	if m.list.Cursor != 0 {
		t.Fatalf("cursor = %d, want it to stay on the group", m.list.Cursor)
	}
}
