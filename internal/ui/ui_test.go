package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

// TestGenerateConfirmationCodes tests the GenConfirmationCode function
func TestGenerateConfirmationCodes(t *testing.T) {

	for i := range 100 {
		code := GenConfirmationCode()

		if len(code) < 5 || len(code) > 8 {
			t.Errorf("Generated code length out of bounds: got %d, want between 5 and 8", len(code))
		}
		for _, c := range code {
			if !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", c) {
				t.Errorf("Generated code contains invalid character: %q", c)
			}
		}

		if i%10 == 0 {
			t.Logf("Sample generated code: %s", code)
		}
	}
}

func TestStartConfirmationPromptUsesSafePromptByDefault(t *testing.T) {
	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{Files: []*dupview.FileEntry{{Path: "/tmp/marked", Marked: true}}},
		},
	}

	m.startConfirmationPrompt(confirmDelete)

	if m.mode != modeConfirm {
		t.Fatalf("expected confirmation mode")
	}
	if m.confirmCode == "" {
		t.Fatalf("expected confirmation code")
	}
}

func TestStartConfirmationPromptSkipsPromptWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "marked.txt")
	keeper := filepath.Join(dir, "keeper.txt")
	for _, p := range []string{path, keeper} {
		if err := os.WriteFile(p, []byte("delete me"), 0o644); err != nil {
			t.Fatalf("write temp file: %v", err)
		}
	}

	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{Files: []*dupview.FileEntry{{Path: keeper}, {Path: path, Marked: true}}},
		},
		applyOptions: dupview.ApplyOptions{SkipConfirm: true},
	}

	m.startConfirmationPrompt(confirmDelete)

	if m.mode != modeTree {
		t.Fatalf("expected tree mode after direct delete")
	}
	if m.confirmCode != "" {
		t.Fatalf("did not expect confirmation code")
	}
	if !strings.Contains(m.deleteResult, "Deleted 1 file") {
		t.Fatalf("expected delete result, got %q", m.deleteResult)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected marked file to be deleted, stat err: %v", err)
	}
}

func TestHandleTreeKeysReflinkStartsConfirmation(t *testing.T) {
	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{Files: []*dupview.FileEntry{{Path: "/tmp/marked", Marked: true}}},
		},
	}

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("R")})

	if m.mode != modeConfirm {
		t.Fatalf("expected confirmation mode")
	}
	if m.action != confirmReflink {
		t.Fatalf("expected reflink action, got %v", m.action)
	}
}

func TestHandleTreeKeysSortsAlphabeticallyWithThree(t *testing.T) {
	m := &model{
		mode:     modeTree,
		sortMode: sortByTotalSize,
		groups: []*dupview.Group{
			{Title: "zeta", TotalSz: 300, Files: []*dupview.FileEntry{{Path: "/var/zeta.bin"}}},
			{Title: "alpha", TotalSz: 100, Files: []*dupview.FileEntry{{Path: "/Users/example/alpha.bin"}}},
		},
	}

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})

	if m.sortMode != sortByPath {
		t.Fatalf("expected path sort mode, got %v", m.sortMode)
	}
	if got := m.groups[0].Title; got != "alpha" {
		t.Fatalf("expected alphabetically first group first, got %q", got)
	}
}

func TestHandleTreeKeysCollapseAndOpenAllGroups(t *testing.T) {
	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{
				Expanded: true,
				Files: []*dupview.FileEntry{
					{Path: "/tmp/a"},
					{Path: "/tmp/b"},
				},
			},
			{
				Expanded: false,
				Files:    []*dupview.FileEntry{{Path: "/tmp/c"}},
			},
		},
	}
	m.rebuildVisibleNodes()

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if m.groups[0].Expanded || m.groups[1].Expanded {
		t.Fatalf("expected all groups to collapse")
	}
	if got, want := len(m.visible), 2; got != want {
		t.Fatalf("expected only group rows after collapse, got %d want %d", got, want)
	}

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	if !m.groups[0].Expanded || !m.groups[1].Expanded {
		t.Fatalf("expected all groups to open")
	}
	if got, want := len(m.visible), 5; got != want {
		t.Fatalf("expected group and file rows after open, got %d want %d", got, want)
	}
}

func TestFormatFileStatusReflinked(t *testing.T) {
	entry := &fileEntry{Path: "/tmp/dup.bin", Status: fileStatusReflinked, Message: "reflinked -> /tmp/target.bin"}

	got := formatFileStatus(entry, 40)
	if !strings.Contains(got, "REFLINK") {
		t.Fatalf("expected status text to contain REFLINK, got %q", got)
	}
}

func TestToggleCurrentFileMarkAllowsFuzzyGroup(t *testing.T) {
	m := &model{
		groups: []*dupview.Group{
			{
				MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content"},
				Expanded:  true,
				Files:     []*dupview.FileEntry{{Path: "/tmp/fuzzy.bin"}},
			},
		},
		visible: []nodeRef{{typ: nodeGroup, group: 0}, {typ: nodeFile, group: 0, file: 0}},
		cursor:  1,
	}

	m.toggleCurrentFileMark()
	if !m.groups[0].Files[0].Marked {
		t.Fatalf("expected fuzzy file to become marked")
	}
}

func TestMarkKeyAdvancesCursorToNextEntry(t *testing.T) {
	// Layout: [0] group A (expanded), [1] /a/1, [2] /a/2, [3] group B (expanded), [4] /b/1
	newTestModel := func(cursor int) *model {
		m := &model{
			mode: modeTree,
			groups: []*dupview.Group{
				{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}},
				{Expanded: true, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2", Status: fileStatusDeleted}}},
			},
		}
		m.rebuildVisibleNodes()
		m.cursor = cursor
		return m
	}

	tests := []struct {
		name       string
		key        string
		cursor     int
		wantCursor int
		wantMarked bool
		group      int
		file       int
	}{
		{name: "m on file moves to next file", key: "m", cursor: 1, wantCursor: 2, wantMarked: true, group: 0, file: 0},
		{name: "space on file moves to next file", key: " ", cursor: 1, wantCursor: 2, wantMarked: true, group: 0, file: 0},
		{name: "last file in group moves to next group", key: "m", cursor: 2, wantCursor: 3, wantMarked: true, group: 0, file: 1},
		{name: "m on group header marks the group and moves to the next group", key: "m", cursor: 0, wantCursor: 3, wantMarked: true, group: 0, file: 1},
		{name: "m on group header keeps the first copy", key: "m", cursor: 0, wantCursor: 3, wantMarked: false, group: 0, file: 0},
		{name: "group with one copy left is not marked and cursor stays", key: "m", cursor: 3, wantCursor: 3, wantMarked: false, group: 1, file: 0},
		{name: "deleted entry is not toggled and cursor stays", key: "m", cursor: 5, wantCursor: 5, wantMarked: false, group: 1, file: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(tc.cursor)

			m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)})

			if m.cursor != tc.wantCursor {
				t.Fatalf("cursor = %d, want %d", m.cursor, tc.wantCursor)
			}
			if got := m.groups[tc.group].Files[tc.file].Marked; got != tc.wantMarked {
				t.Fatalf("marked = %v, want %v", got, tc.wantMarked)
			}
		})
	}
}

func TestMarkKeyOnLastRowKeepsCursorInBounds(t *testing.T) {
	m := &model{
		mode:   modeTree,
		groups: []*dupview.Group{{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}}},
	}
	m.rebuildVisibleNodes()
	m.cursor = len(m.visible) - 1

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})

	if m.cursor != len(m.visible)-1 {
		t.Fatalf("cursor = %d, want last row %d", m.cursor, len(m.visible)-1)
	}
	if !m.groups[0].Files[1].Marked {
		t.Fatalf("expected last file to be marked")
	}
}

func TestEffectiveWidthUsesWideTerminalWidth(t *testing.T) {
	m := &model{width: 180}

	if got := m.effectiveWidth(); got != 180 {
		t.Fatalf("expected effective width to use terminal width, got %d", got)
	}
}

func TestFormatFileStatusSkipped(t *testing.T) {
	entry := &fileEntry{Path: "/tmp/dup.bin", Status: dupview.FileStatusSkipped, Message: "no other copy would remain"}

	got := formatFileStatus(entry, 60)
	if !strings.Contains(got, "SKIPPED: no other copy would remain") {
		t.Fatalf("expected skipped status with reason, got %q", got)
	}
}

func TestMarkKeyOnMarkedGroupHeaderKeepsEveryCopy(t *testing.T) {
	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2", Marked: true}}},
			{Expanded: false, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2"}}},
		},
	}
	m.rebuildVisibleNodes()

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})

	if dupview.GroupHasMarks(m.groups[0]) {
		t.Fatalf("expected the group to keep every copy")
	}
	if m.cursor != 3 {
		t.Fatalf("cursor = %d, want next group header at 3", m.cursor)
	}
}

func TestMarkKeyOnLastGroupHeaderKeepsCursor(t *testing.T) {
	m := &model{
		mode:   modeTree,
		groups: []*dupview.Group{{Expanded: false, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}}},
	}
	m.rebuildVisibleNodes()

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})

	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.cursor)
	}
	if !m.groups[0].Files[1].Marked {
		t.Fatalf("expected the group to be marked")
	}
}

func TestMarkAllKeyKeepsOneCopyPerGroup(t *testing.T) {
	m := &model{
		mode: modeTree,
		groups: []*dupview.Group{
			{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}, {Path: "/a/3"}}},
			{Expanded: true, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2"}}},
		},
		deleteResult: "old result",
	}
	m.rebuildVisibleNodes()

	m.handleTreeKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})

	for i, group := range m.groups {
		if group.Files[0].Marked {
			t.Fatalf("group %d: expected the first copy to be kept", i)
		}
		for _, entry := range group.Files[1:] {
			if !entry.Marked {
				t.Fatalf("group %d: expected %s to be marked", i, entry.Path)
			}
		}
	}
	if m.deleteResult != "" {
		t.Fatalf("expected the old result to be cleared, got %q", m.deleteResult)
	}
}

func TestGroupLineShowsWhetherTheGroupIsMarked(t *testing.T) {
	tests := []struct {
		name    string
		files   []*dupview.FileEntry
		want    string
		notWant string
	}{
		{name: "marked group", files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2", Marked: true}}, want: "■", notWant: "□"},
		{name: "kept group", files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}, want: "□", notWant: "■"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := &model{width: 80, groups: []*dupview.Group{{Title: "abc1234 - 2 files - 1 KiB", Files: tc.files}}}

			line := m.renderNodeLine(nodeRef{typ: nodeGroup, group: 0}, false)

			if !strings.Contains(line, tc.want) || strings.Contains(line, tc.notWant) {
				t.Fatalf("group line %q: want %q and not %q", line, tc.want, tc.notWant)
			}
		})
	}
}

func TestNewModelHonorsSkipAutoMark(t *testing.T) {
	dsklog.InitializeDlogger("/dev/null")
	dMap, err := dmap.NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	dMap.AddPath(dmap.Digest{0x01}, "/tmp/one")
	dMap.AddPath(dmap.Digest{0x01}, "/tmp/two")

	m := newModel(dMap, dupview.Options{SkipAutoMark: true}, dupview.ApplyOptions{})

	if got := m.countMarked(); got != 0 {
		t.Fatalf("marked = %d, want 0", got)
	}
}
