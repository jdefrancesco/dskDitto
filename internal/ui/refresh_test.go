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
	m := &model{mode: modeTree, minDuplicates: 2, groups: []*dupview.Group{
		groupFor(1, paths[0], paths[1], paths[2]),
		groupFor(2, paths[3], paths[4]),
	}}
	m.rebuildVisibleNodes()
	for _, gone := range []string{paths[2], paths[4]} {
		if err := os.Remove(gone); err != nil {
			t.Fatalf("remove: %v", err)
		}
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if len(m.groups) != 1 || len(m.groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files, got %d groups", len(m.groups))
	}
	if want := "2 files no longer exist; removed 1 group."; m.deleteResult != want {
		t.Fatalf("result = %q, want %q", m.deleteResult, want)
	}
	if m.refreshing {
		t.Fatalf("expected the refresh to be finished")
	}
}

func TestRefreshKeyReportsWhenNothingChanged(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2")
	m := &model{mode: modeTree, groups: []*dupview.Group{groupFor(1, paths...)}}
	m.rebuildVisibleNodes()

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if m.deleteResult != "All listed files still exist." {
		t.Fatalf("result = %q", m.deleteResult)
	}
}

func TestFocusRefreshIsQuietWhenNothingChanged(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2")
	m := &model{mode: modeTree, deleteResult: "Deleted 1 file.", groups: []*dupview.Group{groupFor(1, paths...)}}
	m.rebuildVisibleNodes()

	_, cmd := m.Update(tea.FocusMsg{})
	runRefresh(t, m, cmd)

	if m.deleteResult != "Deleted 1 file." {
		t.Fatalf("expected the previous result to stay, got %q", m.deleteResult)
	}
}

func TestRefreshIsNotStartedTwice(t *testing.T) {
	m := &model{mode: modeTree, refreshing: true, groups: []*dupview.Group{groupFor(1, "/a", "/b")}}
	m.rebuildVisibleNodes()

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no second refresh while one is running")
	}
}

func TestFocusDoesNotRefreshDuringConfirmation(t *testing.T) {
	m := &model{mode: modeConfirm, groups: []*dupview.Group{groupFor(1, "/a", "/b")}}

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no refresh while the confirmation prompt is open")
	}
}

func TestRefreshKeepsTheCursorOnTheSameFile(t *testing.T) {
	dir := t.TempDir()
	paths := writeFiles(t, dir, "a1", "a2", "b1", "b2")
	m := &model{mode: modeTree, groups: []*dupview.Group{
		groupFor(1, paths[0], paths[1]),
		groupFor(2, paths[2], paths[3]),
	}}
	m.rebuildVisibleNodes()
	m.cursor = 5 // b2: [group 1, a1, a2, group 2, b1, b2]
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	node := m.currentNode()
	if node == nil || node.typ != nodeFile || m.groups[node.group].Files[node.file].Path != paths[3] {
		t.Fatalf("expected the cursor to stay on %s, cursor=%d visible=%v", paths[3], m.cursor, m.visible)
	}
}

func TestRefreshKeepsTheCursorOnTheSameGroup(t *testing.T) {
	dir := t.TempDir()
	paths := writeFiles(t, dir, "a1", "a2", "b1", "b2")
	m := &model{mode: modeTree, groups: []*dupview.Group{
		groupFor(1, paths[0], paths[1]),
		groupFor(2, paths[2], paths[3]),
	}}
	m.rebuildVisibleNodes()
	m.cursor = 3 // group 2
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	runRefresh(t, m, cmd)

	if m.cursor != 0 || m.currentNode().typ != nodeGroup {
		t.Fatalf("expected the cursor on the remaining group row, got %d", m.cursor)
	}
}

func TestClosingHelpAfterARefreshKeepsTheCursorOnScreen(t *testing.T) {
	dir := t.TempDir()
	var groups []*dupview.Group
	for i := range 6 {
		paths := writeFiles(t, dir, string(rune('a'+i))+"1", string(rune('a'+i))+"2")
		groups = append(groups, groupFor(byte(i+1), paths...))
	}
	m := &model{mode: modeTree, height: 5, groups: groups}
	m.rebuildVisibleNodes()
	m.cursor = len(m.visible) - 1
	m.adjustScroll()
	if err := os.Remove(groups[0].Files[0].Path); err != nil {
		t.Fatalf("remove: %v", err)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	pressKey(m, "?")
	runRefresh(t, m, cmd)
	pressKey(m, "?")

	if m.cursor < m.scroll || m.cursor >= m.scroll+m.listAreaHeight() {
		t.Fatalf("cursor %d is off screen (scroll %d, height %d)", m.cursor, m.scroll, m.listAreaHeight())
	}
}

func TestFocusWhileHelpIsOpenRefreshesWhenItCloses(t *testing.T) {
	m := &model{mode: modeHelp, groups: []*dupview.Group{groupFor(1, "/a", "/b")}}
	m.rebuildVisibleNodes()

	if _, cmd := m.Update(tea.FocusMsg{}); cmd != nil {
		t.Fatalf("expected no refresh while the help is open")
	}
	if cmd := pressKey(m, "?"); cmd == nil {
		t.Fatalf("expected the refresh to start when the help closes")
	}
}

func TestFocusRefreshKeepsTheListWhenEveryFileIsMissing(t *testing.T) {
	m := &model{mode: modeTree, groups: []*dupview.Group{groupFor(1, "/nowhere/a", "/nowhere/b")}}
	m.rebuildVisibleNodes()

	_, cmd := m.Update(tea.FocusMsg{})
	runRefresh(t, m, cmd)

	if len(m.groups) != 1 {
		t.Fatalf("expected the list to be kept")
	}
	if m.deleteResult != dupview.UnreachableMessage {
		t.Fatalf("result = %q", m.deleteResult)
	}
}

func TestMarkKeyOnASimilarFilesGroupExplainsWhyNothingChanged(t *testing.T) {
	m := &model{mode: modeTree, groups: []*dupview.Group{
		{MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy}, Expanded: true, Files: []*dupview.FileEntry{{Path: "/a"}, {Path: "/b"}}},
	}}
	m.rebuildVisibleNodes()

	pressKey(m, "m")

	if m.deleteResult != similarGroupNote {
		t.Fatalf("result = %q, want %q", m.deleteResult, similarGroupNote)
	}
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want it to stay on the group", m.cursor)
	}
}
