//go:build gui && cgo

package rayui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestFooterHelpWidthBuckets(t *testing.T) {
	if got := footerHelp(800); got != "arrows navigate | home/end jump | space marks | d delete | shift+L link | shift+R reflink | q exits" {
		t.Fatalf("unexpected narrow footer help: %q", got)
	}

	if got := footerHelp(1000); got != "jk arrows navigate | home/end jump | enter folds | space marks | a keep one | u clear | d delete | q exits" {
		t.Fatalf("unexpected medium footer help: %q", got)
	}

	if got := footerHelp(1400); got != "jk arrows navigate | home/end jump | enter folds | space/m mark | a keep one | u clear | d delete | shift+L link | shift+R reflink | q exits" {
		t.Fatalf("unexpected wide footer help: %q", got)
	}
}

func TestTruncateMeasuredText(t *testing.T) {
	measure := func(text string, _ int32) float32 { return float32(len([]rune(text))) }

	if got := truncateMeasuredText("abcdef", 12, 6, measure); got != "abcdef" {
		t.Fatalf("expected full text when it fits, got %q", got)
	}

	if got := truncateMeasuredText("abcdef", 12, 3, measure); got != "..." {
		t.Fatalf("expected suffix-only truncation, got %q", got)
	}

	if got := truncateMeasuredText("abcdef", 12, 2, measure); got != "" {
		t.Fatalf("expected empty text when suffix cannot fit, got %q", got)
	}

	got := truncateMeasuredText("abc   def", 12, 7, measure)
	if strings.Contains(got, " ...") {
		t.Fatalf("expected trailing spaces to be trimmed before suffix, got %q", got)
	}
}

func TestHashPrefixMatchesTUIShortHash(t *testing.T) {
	group := &dupview.Group{
		Hash: dmap.Digest{
			0x00, 0x11, 0x22, 0x33,
			0x44, 0x55, 0x66, 0x77,
		},
	}

	if got, want := hashPrefix(group), "0011223"; got != want {
		t.Fatalf("hashPrefix = %q, want %q", got, want)
	}
	if got, want := groupKeyText(group), "0011223"; got != want {
		t.Fatalf("groupKeyText = %q, want %q", got, want)
	}
	if got := hashPrefix(nil); got != "" {
		t.Fatalf("hashPrefix(nil) = %q, want empty", got)
	}
}

func TestGroupKeyTextFuzzy(t *testing.T) {
	group := &dupview.Group{
		MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content >=85% (sig abcdef0123456789)"},
	}
	if got := groupKeyLabel(group); got != "Similarity" {
		t.Fatalf("expected Similarity label, got %q", got)
	}
	if got := groupKeyValue(group); got != group.MatchInfo.Key {
		t.Fatalf("expected fuzzy key value, got %q", got)
	}
	if got := groupKeyText(group); !strings.HasPrefix(got, "Similar: ") {
		t.Fatalf("expected fuzzy key prefix, got %q", got)
	}
}

func TestRebuildVisibleNodesAndToggleMark(t *testing.T) {
	groups := []*dupview.Group{
		{
			Expanded: true,
			Files: []*dupview.FileEntry{
				{Path: "/tmp/a"},
				{Path: "/tmp/b"},
			},
		},
		{
			Expanded: false,
			Files: []*dupview.FileEntry{
				{Path: "/tmp/c"},
			},
		},
	}
	a := newTestApp(groups, 90)

	if got, want := len(a.list.Rows), 4; got != want {
		t.Fatalf("unexpected visible node count: got %d want %d", got, want)
	}
	if !a.list.Rows[0].IsGroup() || a.list.Rows[1].IsGroup() || !a.list.Rows[3].IsGroup() {
		t.Fatalf("unexpected node order: %#v", a.list.Rows)
	}

	a.list.MoveTo(1)
	a.list.ToggleMark()
	if !groups[0].Files[0].Marked {
		t.Fatalf("expected first file to be marked")
	}

	a.list.MoveTo(2)
	groups[0].Files[1].Status = dupview.FileStatusDeleted
	a.list.ToggleMark()
	if groups[0].Files[1].Marked {
		t.Fatalf("expected deleted file to remain unmarked")
	}
}

func TestSimilarFilesAreMarkedOneAtATime(t *testing.T) {
	groups := []*dupview.Group{
		{
			MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content"},
			Expanded:  true,
			Files:     []*dupview.FileEntry{{Path: "/tmp/fuzzy.bin"}},
		},
	}
	a := newMarkTestApp(groups)
	a.list.MoveTo(1)

	a.list.ToggleMark()

	if !groups[0].Files[0].Marked {
		t.Fatalf("expected the similar file to be marked")
	}
}

func TestHandleButtonExpandsAndCollapsesAllGroups(t *testing.T) {
	groups := []*dupview.Group{
		{
			Expanded: true,
			Files: []*dupview.FileEntry{
				{Path: "/tmp/a"},
				{Path: "/tmp/b"},
			},
		},
		{
			Expanded: false,
			Files: []*dupview.FileEntry{
				{Path: "/tmp/c"},
			},
		},
	}

	a := newTestApp(groups, 120)

	if !a.hasExpandedGroups() {
		t.Fatalf("expected expanded groups before collapsing")
	}
	if !a.hasCollapsedGroups() {
		t.Fatalf("expected collapsed groups before expanding")
	}

	a.handleButton("collapse-all")
	if a.hasExpandedGroups() {
		t.Fatalf("expected all groups to collapse")
	}
	if got, want := len(a.list.Rows), 2; got != want {
		t.Fatalf("expected only group rows after collapse, got %d want %d", got, want)
	}

	a.handleButton("expand-all")
	if a.hasCollapsedGroups() {
		t.Fatalf("expected all groups to expand")
	}
	if got, want := len(a.list.Rows), 5; got != want {
		t.Fatalf("expected group and file rows after expand, got %d want %d", got, want)
	}
}

func TestStartConfirmationUsesSafePromptByDefault(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{
		{Files: []*dupview.FileEntry{{Path: "/tmp/marked", Marked: true}}},
	})

	a.startConfirmation(dupview.ActionDelete)

	if a.mode != modeConfirm {
		t.Fatalf("expected confirmation mode")
	}
	if a.confirmCode == "" {
		t.Fatalf("expected confirmation code")
	}
}

func TestStartConfirmationSkipsPromptWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "marked.txt")
	keeper := filepath.Join(dir, "keeper.txt")
	for _, p := range []string{path, keeper} {
		if err := os.WriteFile(p, []byte("delete me"), 0o644); err != nil {
			t.Fatalf("write temp file: %v", err)
		}
	}

	a := newMarkTestApp([]*dupview.Group{
		{Files: []*dupview.FileEntry{{Path: keeper}, {Path: path, Marked: true}}},
	})
	a.applyOptions = dupview.ApplyOptions{SkipConfirm: true}

	a.startConfirmation(dupview.ActionDelete)

	if a.mode != modeTree {
		t.Fatalf("expected tree mode after direct delete")
	}
	if a.confirmCode != "" {
		t.Fatalf("did not expect confirmation code")
	}
	if !strings.Contains(a.list.Result, "Deleted 1 file") {
		t.Fatalf("expected delete result, got %q", a.list.Result)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected marked file to be deleted, stat err: %v", err)
	}
}

func TestAdjustScrollKeepsCursorVisible(t *testing.T) {
	// insetRect(list, 1).Height => 58, so visibleRows() == 2
	a := newTestApp(foldedGroups(5), 60)

	a.list.MoveTo(4)
	if got, want := a.list.Scroll, 3; got != want {
		t.Fatalf("expected scroll to follow cursor, got %d want %d", got, want)
	}

	a.list.Scroll = 99
	a.list.KeepCursorVisible()
	if got, want := a.list.Scroll, 3; got != want {
		t.Fatalf("expected scroll clamped to max, got %d want %d", got, want)
	}
}

func TestApplyWheelScrollMovesCursorWithViewport(t *testing.T) {
	// insetRect(list, 1).Height => 58, so visibleRows() == 2
	a := newTestApp(foldedGroups(8), 60)
	a.list.MoveTo(1)

	a.applyWheelScroll(-1)

	if got, want := a.list.Scroll, 3; got != want {
		t.Fatalf("expected viewport to scroll, got %d want %d", got, want)
	}
	if got, want := a.list.Cursor, 4; got != want {
		t.Fatalf("expected cursor to move with viewport, got %d want %d", got, want)
	}
	if got := a.wheelRemainder; got != 0 {
		t.Fatalf("expected wheel remainder to be cleared after whole-step scroll, got %v", got)
	}
}

func TestApplyWheelScrollKeepsCursorStableAtClamp(t *testing.T) {
	// insetRect(list, 1).Height => 58, so visibleRows() == 2
	a := newTestApp(foldedGroups(8), 60)
	a.list.MoveTo(7)
	a.list.MoveTo(6)

	a.applyWheelScroll(-1)

	if got, want := a.list.Scroll, 6; got != want {
		t.Fatalf("expected viewport to stay clamped at bottom, got %d want %d", got, want)
	}
	if got, want := a.list.Cursor, 6; got != want {
		t.Fatalf("expected cursor to stay put when viewport cannot move, got %d want %d", got, want)
	}
}

func TestFileStatusLabelSkipped(t *testing.T) {
	entry := &dupview.FileEntry{Status: dupview.FileStatusSkipped, Message: "no other copy would remain"}

	if got := fileStatusLabel(entry); got != "SKIPPED: no other copy would remain" {
		t.Fatalf("fileStatusLabel = %q", got)
	}
	if fileStatusColor(entry) == colorMuted {
		t.Fatalf("skipped files should stand out from pending ones")
	}
}

// newTestApp builds an app around groups without opening a window. The list
// panel is listHeight pixels tall, with rows 20 pixels high.
func newTestApp(groups []*dupview.Group, listHeight float32) *app {
	a := &app{
		layout:       layout{rowHeight: 20, list: rl.NewRectangle(0, 0, 120, listHeight)},
		lastClickIdx: -1,
	}
	a.list = dupview.NewList(&dupview.Model{Groups: groups}, a.visibleRows)
	return a
}

func newMarkTestApp(groups []*dupview.Group) *app {
	return newTestApp(groups, 400)
}

// foldedGroups returns n folded groups of two files, one row each.
func foldedGroups(n int) []*dupview.Group {
	groups := make([]*dupview.Group, n)
	for i := range groups {
		groups[i] = &dupview.Group{Files: []*dupview.FileEntry{{Path: "/a"}, {Path: "/b"}}}
	}
	return groups
}

func TestToggleMarkAtCursorOnGroupRow(t *testing.T) {
	groups := []*dupview.Group{
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}},
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2", Marked: true}}},
	}
	a := newMarkTestApp(groups)
	a.list.Result = "old result"

	a.list.ToggleMarkAndAdvance()

	if groups[0].Files[0].Marked || !groups[0].Files[1].Marked {
		t.Fatalf("expected all but the first copy to be marked")
	}
	if a.list.Cursor != 3 {
		t.Fatalf("cursor = %d, want next group row 3", a.list.Cursor)
	}
	if a.list.Result != "" {
		t.Fatalf("expected the old result to be cleared")
	}

	a.list.ToggleMarkAndAdvance()

	if dupview.GroupHasMarks(groups[1]) {
		t.Fatalf("expected the second group to keep every copy")
	}
	if a.list.Cursor != 3 {
		t.Fatalf("cursor = %d, want it to stay on the last group row", a.list.Cursor)
	}
}

func TestToggleMarkAtCursorOnFileRow(t *testing.T) {
	groups := []*dupview.Group{{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}}}
	a := newMarkTestApp(groups)
	a.list.Cursor = 1

	a.list.ToggleMarkAndAdvance()

	if !groups[0].Files[0].Marked {
		t.Fatalf("expected the file under the cursor to be marked")
	}
}

func TestMarkButtonKeepsOneCopyPerGroup(t *testing.T) {
	groups := []*dupview.Group{
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}, {Path: "/a/3"}}},
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2"}}},
	}
	a := newMarkTestApp(groups)

	a.handleButton("mark")

	for i, group := range groups {
		if group.Files[0].Marked {
			t.Fatalf("group %d: expected the first copy to be kept", i)
		}
		for _, entry := range group.Files[1:] {
			if !entry.Marked {
				t.Fatalf("group %d: expected %s to be marked", i, entry.Path)
			}
		}
	}
}

func TestMarkColumnHit(t *testing.T) {
	tests := []struct {
		name    string
		isGroup bool
		offsetX float32
		want    bool
	}{
		{name: "group box", isGroup: true, offsetX: 40, want: true},
		{name: "group chevron", isGroup: true, offsetX: 18, want: false},
		{name: "group title", isGroup: true, offsetX: 90, want: false},
		{name: "file box", isGroup: false, offsetX: 40, want: true},
		{name: "file path", isGroup: false, offsetX: 90, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := markColumnHit(tc.isGroup, tc.offsetX); got != tc.want {
				t.Fatalf("markColumnHit(%v, %v) = %v, want %v", tc.isGroup, tc.offsetX, got, tc.want)
			}
		})
	}
}

func writeTestFiles(t *testing.T, names ...string) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = filepath.Join(dir, name)
		if err := os.WriteFile(paths[i], []byte(name), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return paths
}

func testGroup(hash byte, paths ...string) *dupview.Group {
	group := &dupview.Group{Hash: dmap.Digest{hash}, Expanded: true}
	for _, path := range paths {
		group.Files = append(group.Files, &dupview.FileEntry{Path: path})
	}
	return group
}

// finishRefresh waits for the background check and applies its result, as
// the frame loop would.
func finishRefresh(t *testing.T, a *app) {
	t.Helper()
	if a.refreshDone == nil {
		t.Fatalf("expected a refresh to be running")
	}
	select {
	case done := <-a.refreshDone:
		a.applyRefresh(done)
	case <-time.After(5 * time.Second):
		t.Fatalf("refresh did not finish")
	}
}

func TestRefreshDropsFilesThatNoLongerExist(t *testing.T) {
	paths := writeTestFiles(t, "a1", "a2", "a3", "b1", "b2")
	a := newMarkTestApp([]*dupview.Group{testGroup(1, paths[0], paths[1], paths[2]), testGroup(2, paths[3], paths[4])})
	a.list.MinDuplicates = 2
	for _, gone := range []string{paths[2], paths[4]} {
		if err := os.Remove(gone); err != nil {
			t.Fatalf("remove: %v", err)
		}
	}

	a.startRefresh(true)
	finishRefresh(t, a)

	if len(a.list.Groups) != 1 || len(a.list.Groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files, got %d groups", len(a.list.Groups))
	}
	if want := "2 files no longer exist; removed 1 group."; a.list.Result != want {
		t.Fatalf("result = %q, want %q", a.list.Result, want)
	}
	if a.refreshDone != nil {
		t.Fatalf("expected the refresh to be finished")
	}
}

func TestRefreshKeepsTheCursorOnTheSameFile(t *testing.T) {
	paths := writeTestFiles(t, "a1", "a2", "b1", "b2")
	a := newMarkTestApp([]*dupview.Group{testGroup(1, paths[0], paths[1]), testGroup(2, paths[2], paths[3])})
	a.list.Cursor = 5 // b2
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	a.startRefresh(true)
	finishRefresh(t, a)

	row, ok := a.list.Current()
	if !ok || row.IsGroup() || a.list.Groups[row.Group].Files[row.File].Path != paths[3] {
		t.Fatalf("expected the cursor to stay on %s, cursor=%d", paths[3], a.list.Cursor)
	}
}

func TestRefreshIsNotStartedTwiceOrDuringConfirmation(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	a.startRefresh(false)
	running := a.refreshDone

	a.startRefresh(true)
	if a.refreshDone != running {
		t.Fatalf("expected the running refresh to be kept")
	}
	finishRefresh(t, a)

	a.mode = modeConfirm
	a.startRefresh(true)
	if a.refreshDone != nil {
		t.Fatalf("expected no refresh while the confirmation prompt is open")
	}
}

func TestRefreshButtonStartsARefresh(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})

	a.handleButton("refresh")

	finishRefresh(t, a)
}

func TestRegainingFocusStartsARefresh(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	a.focused = true

	a.noteFocus(true)
	if a.refreshDone != nil {
		t.Fatalf("expected no refresh while focus is unchanged")
	}

	a.noteFocus(false)
	a.noteFocus(true)
	finishRefresh(t, a)
}

func TestFocusDuringConfirmationRefreshesAfterwards(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	a.mode = modeConfirm

	a.noteFocus(true)
	if a.refreshDone != nil {
		t.Fatalf("expected no refresh while the confirmation is open")
	}

	a.mode = modeTree
	a.pollRefresh()
	finishRefresh(t, a)
}

func TestFocusRefreshKeepsTheListWhenEveryFileIsMissing(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/nowhere/a", "/nowhere/b")})

	a.noteFocus(true)
	finishRefresh(t, a)

	if len(a.list.Groups) != 1 || a.list.Result != dupview.UnreachableMessage {
		t.Fatalf("expected the list kept with a note, got %d groups and %q", len(a.list.Groups), a.list.Result)
	}
}
