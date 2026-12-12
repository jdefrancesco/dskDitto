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

	a := &app{
		results: &dupview.Model{Groups: groups},
		layout: layout{
			rowHeight: 20,
			list:      rl.NewRectangle(0, 0, 120, 90),
		},
		lastClickIdx: -1,
		lastGroupIdx: -1,
	}

	a.rebuildVisibleNodes()

	if got, want := len(a.visible), 4; got != want {
		t.Fatalf("unexpected visible node count: got %d want %d", got, want)
	}
	if a.visible[0].typ != nodeGroup || a.visible[1].typ != nodeFile || a.visible[3].typ != nodeGroup {
		t.Fatalf("unexpected node order: %#v", a.visible)
	}

	a.cursor = 1
	a.toggleCurrentFileMark()
	if !groups[0].Files[0].Marked {
		t.Fatalf("expected first file to be marked")
	}

	a.cursor = 2
	groups[0].Files[1].Status = dupview.FileStatusDeleted
	a.toggleCurrentFileMark()
	if groups[0].Files[1].Marked {
		t.Fatalf("expected deleted file to remain unmarked")
	}
}

func TestToggleCurrentFileMarkSkipsFuzzyGroup(t *testing.T) {
	groups := []*dupview.Group{
		{
			MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content"},
			Expanded:  true,
			Files:     []*dupview.FileEntry{{Path: "/tmp/fuzzy.bin"}},
		},
	}

	a := &app{
		results:      &dupview.Model{Groups: groups},
		visible:      []nodeRef{{typ: nodeGroup, group: 0}, {typ: nodeFile, group: 0, file: 0}},
		cursor:       1,
		lastClickIdx: -1,
		lastGroupIdx: -1,
	}

	a.toggleCurrentFileMark()
	if groups[0].Files[0].Marked {
		t.Fatalf("expected fuzzy file to remain unmarked")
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

	a := &app{
		results: &dupview.Model{Groups: groups},
		layout: layout{
			rowHeight: 20,
			list:      rl.NewRectangle(0, 0, 120, 120),
		},
		lastClickIdx: -1,
		lastGroupIdx: -1,
	}
	a.rebuildVisibleNodes()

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
	if got, want := len(a.visible), 2; got != want {
		t.Fatalf("expected only group rows after collapse, got %d want %d", got, want)
	}

	a.handleButton("expand-all")
	if a.hasCollapsedGroups() {
		t.Fatalf("expected all groups to expand")
	}
	if got, want := len(a.visible), 5; got != want {
		t.Fatalf("expected group and file rows after expand, got %d want %d", got, want)
	}
}

func TestStartConfirmationUsesSafePromptByDefault(t *testing.T) {
	a := &app{
		results: &dupview.Model{
			Groups: []*dupview.Group{
				{Files: []*dupview.FileEntry{{Path: "/tmp/marked", Marked: true}}},
			},
		},
	}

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

	a := &app{
		results: &dupview.Model{
			Groups: []*dupview.Group{
				{Files: []*dupview.FileEntry{{Path: keeper}, {Path: path, Marked: true}}},
			},
		},
		applyOptions: dupview.ApplyOptions{SkipConfirm: true},
	}

	a.startConfirmation(dupview.ActionDelete)

	if a.mode != modeTree {
		t.Fatalf("expected tree mode after direct delete")
	}
	if a.confirmCode != "" {
		t.Fatalf("did not expect confirmation code")
	}
	if !strings.Contains(a.results.Result, "Deleted 1 file") {
		t.Fatalf("expected delete result, got %q", a.results.Result)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected marked file to be deleted, stat err: %v", err)
	}
}

func TestAdjustScrollKeepsCursorVisible(t *testing.T) {
	groups := []*dupview.Group{
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/tmp/a"}}},
	}

	a := &app{
		results: &dupview.Model{Groups: groups},
		layout: layout{
			rowHeight: 20,
			// insetRect(list, 1).Height => 58, so visibleRows() == 2
			list: rl.NewRectangle(0, 0, 120, 60),
		},
		visible: []nodeRef{
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
		},
		lastClickIdx: -1,
		lastGroupIdx: -1,
	}

	a.cursor = 4
	a.scroll = 0
	a.adjustScroll()
	if got, want := a.scroll, 3; got != want {
		t.Fatalf("expected scroll to follow cursor, got %d want %d", got, want)
	}

	a.scroll = 99
	a.adjustScroll()
	if got, want := a.scroll, 3; got != want {
		t.Fatalf("expected scroll clamped to max, got %d want %d", got, want)
	}
}

func TestApplyWheelScrollMovesCursorWithViewport(t *testing.T) {
	a := &app{
		layout: layout{
			rowHeight: 20,
			// insetRect(list, 1).Height => 58, so visibleRows() == 2
			list: rl.NewRectangle(0, 0, 120, 60),
		},
		visible: []nodeRef{
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
		},
		cursor: 1,
		scroll: 0,
	}

	a.applyWheelScroll(-1)

	if got, want := a.scroll, 3; got != want {
		t.Fatalf("expected viewport to scroll, got %d want %d", got, want)
	}
	if got, want := a.cursor, 4; got != want {
		t.Fatalf("expected cursor to move with viewport, got %d want %d", got, want)
	}
	if got := a.wheelRemainder; got != 0 {
		t.Fatalf("expected wheel remainder to be cleared after whole-step scroll, got %v", got)
	}
}

func TestApplyWheelScrollKeepsCursorStableAtClamp(t *testing.T) {
	a := &app{
		layout: layout{
			rowHeight: 20,
			// insetRect(list, 1).Height => 58, so visibleRows() == 2
			list: rl.NewRectangle(0, 0, 120, 60),
		},
		visible: []nodeRef{
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
			{typ: nodeGroup, group: 0},
		},
		cursor: 6,
		scroll: 6,
	}

	a.applyWheelScroll(-1)

	if got, want := a.scroll, 6; got != want {
		t.Fatalf("expected viewport to stay clamped at bottom, got %d want %d", got, want)
	}
	if got, want := a.cursor, 6; got != want {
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

func newMarkTestApp(groups []*dupview.Group) *app {
	a := &app{
		results:      &dupview.Model{Groups: groups},
		layout:       layout{rowHeight: 20, list: rl.NewRectangle(0, 0, 120, 400)},
		lastClickIdx: -1,
		lastGroupIdx: -1,
	}
	a.rebuildVisibleNodes()
	return a
}

func TestToggleMarkAtCursorOnGroupRow(t *testing.T) {
	groups := []*dupview.Group{
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}},
		{Expanded: true, Files: []*dupview.FileEntry{{Path: "/b/1"}, {Path: "/b/2", Marked: true}}},
	}
	a := newMarkTestApp(groups)
	a.results.Result = "old result"

	a.toggleMarkAtCursor()

	if groups[0].Files[0].Marked || !groups[0].Files[1].Marked {
		t.Fatalf("expected all but the first copy to be marked")
	}
	if a.cursor != 3 {
		t.Fatalf("cursor = %d, want next group row 3", a.cursor)
	}
	if a.results.Result != "" {
		t.Fatalf("expected the old result to be cleared")
	}

	a.toggleMarkAtCursor()

	if dupview.GroupHasMarks(groups[1]) {
		t.Fatalf("expected the second group to keep every copy")
	}
	if a.cursor != 3 {
		t.Fatalf("cursor = %d, want it to stay on the last group row", a.cursor)
	}
}

func TestToggleMarkAtCursorOnFileRow(t *testing.T) {
	groups := []*dupview.Group{{Expanded: true, Files: []*dupview.FileEntry{{Path: "/a/1"}, {Path: "/a/2"}}}}
	a := newMarkTestApp(groups)
	a.cursor = 1

	a.toggleMarkAtCursor()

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
		typ     nodeType
		offsetX float32
		want    bool
	}{
		{name: "group box", typ: nodeGroup, offsetX: 40, want: true},
		{name: "group chevron", typ: nodeGroup, offsetX: 18, want: false},
		{name: "group title", typ: nodeGroup, offsetX: 90, want: false},
		{name: "file box", typ: nodeFile, offsetX: 40, want: true},
		{name: "file path", typ: nodeFile, offsetX: 90, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := markColumnHit(tc.typ, tc.offsetX); got != tc.want {
				t.Fatalf("markColumnHit(%v, %v) = %v, want %v", tc.typ, tc.offsetX, got, tc.want)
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
	a.results.MinDuplicates = 2
	for _, gone := range []string{paths[2], paths[4]} {
		if err := os.Remove(gone); err != nil {
			t.Fatalf("remove: %v", err)
		}
	}

	a.startRefresh(true)
	finishRefresh(t, a)

	if len(a.results.Groups) != 1 || len(a.results.Groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files, got %d groups", len(a.results.Groups))
	}
	if want := "2 files no longer exist; removed 1 group."; a.results.Result != want {
		t.Fatalf("result = %q, want %q", a.results.Result, want)
	}
	if a.refreshDone != nil {
		t.Fatalf("expected the refresh to be finished")
	}
}

func TestRefreshKeepsTheCursorOnTheSameFile(t *testing.T) {
	paths := writeTestFiles(t, "a1", "a2", "b1", "b2")
	a := newMarkTestApp([]*dupview.Group{testGroup(1, paths[0], paths[1]), testGroup(2, paths[2], paths[3])})
	a.cursor = 5 // b2
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	a.startRefresh(true)
	finishRefresh(t, a)

	node := a.currentNode()
	if node == nil || node.typ != nodeFile || a.results.Groups[node.group].Files[node.file].Path != paths[3] {
		t.Fatalf("expected the cursor to stay on %s, cursor=%d", paths[3], a.cursor)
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

	if len(a.results.Groups) != 1 || a.results.Result != dupview.UnreachableMessage {
		t.Fatalf("expected the list kept with a note, got %d groups and %q", len(a.results.Groups), a.results.Result)
	}
}
