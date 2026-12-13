package dupview

import (
	"fmt"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

// listOf builds a list whose groups hold the given numbers of files, all
// unfolded, with pageRows rows on screen.
func listOf(pageRows int, sizes ...int) *List {
	model := &Model{SortMode: SortByTotalSize, MinDuplicates: 2}
	for gi, n := range sizes {
		group := &Group{Title: fmt.Sprintf("g%d", gi), Hash: dmap.Digest{byte(gi + 1)}, Expanded: true}
		for fi := range n {
			group.Files = append(group.Files, &FileEntry{Path: fmt.Sprintf("/g%d/f%d", gi, fi)})
		}
		model.Groups = append(model.Groups, group)
	}
	return NewList(model, func() int { return pageRows })
}

func header(group int) Row { return Row{Group: group, File: -1} }

func file(group, index int) Row { return Row{Group: group, File: index} }

func assertRows(t *testing.T, l *List, want ...Row) {
	t.Helper()
	if len(l.Rows) != len(want) {
		t.Fatalf("rows = %v, want %v", l.Rows, want)
	}
	for i := range want {
		if l.Rows[i] != want[i] {
			t.Fatalf("rows = %v, want %v", l.Rows, want)
		}
	}
}

func assertPosition(t *testing.T, l *List, cursor, scroll int) {
	t.Helper()
	if l.Cursor != cursor || l.Scroll != scroll {
		t.Fatalf("cursor/scroll = %d/%d, want %d/%d", l.Cursor, l.Scroll, cursor, scroll)
	}
}

func TestNewListShowsHeadersThenFiles(t *testing.T) {
	l := listOf(10, 2, 1)

	assertRows(t, l, header(0), file(0, 0), file(0, 1), header(1), file(1, 0))
	assertPosition(t, l, 0, 0)
}

func TestNewListWithoutGroups(t *testing.T) {
	l := NewList(nil, func() int { return 5 })

	l.Move(3)
	l.ToggleMarkAndAdvance()

	if _, ok := l.Current(); ok {
		t.Fatalf("an empty list has no current row")
	}
	assertPosition(t, l, 0, 0)
}

func TestListMoveKeepsTheCursorOnScreen(t *testing.T) {
	tests := []struct {
		name           string
		moves          []int
		cursor, scroll int
	}{
		{name: "within the first page", moves: []int{2}, cursor: 2, scroll: 0},
		{name: "past the page scrolls", moves: []int{5}, cursor: 5, scroll: 3},
		{name: "past the end stops on the last row", moves: []int{50}, cursor: 6, scroll: 4},
		{name: "before the start stops on the first row", moves: []int{50, -50}, cursor: 0, scroll: 0},
		{name: "back up inside the page keeps the scroll", moves: []int{6, -1}, cursor: 5, scroll: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := listOf(3, 2, 3) // seven rows, three on screen

			for _, delta := range tc.moves {
				l.Move(delta)
			}

			assertPosition(t, l, tc.cursor, tc.scroll)
		})
	}
}

func TestListPageAndMoveTo(t *testing.T) {
	l := listOf(3, 2, 3)

	l.Page(1)
	assertPosition(t, l, 3, 1)
	l.Page(-1)
	assertPosition(t, l, 0, 0)
	l.MoveTo(99)
	assertPosition(t, l, 6, 4)
	l.MoveTo(-4)
	assertPosition(t, l, 0, 0)
}

func TestListScrollByCarriesTheCursor(t *testing.T) {
	l := listOf(3, 2, 3)

	l.ScrollBy(2)
	assertPosition(t, l, 2, 2)
	l.ScrollBy(10)
	assertPosition(t, l, 4, 4)
	l.ScrollBy(-10)
	assertPosition(t, l, 0, 0)
}

func TestListMoveToNextGroup(t *testing.T) {
	l := listOf(10, 2, 1)

	l.MoveToNextGroup()
	assertPosition(t, l, 3, 0)
	l.MoveToNextGroup() // no group after the last
	assertPosition(t, l, 3, 0)
}

func TestListFolding(t *testing.T) {
	l := listOf(10, 2, 1)

	l.CollapseCurrentGroup()
	assertRows(t, l, header(0), header(1), file(1, 0))
	l.CollapseCurrentGroup()
	assertRows(t, l, header(0), header(1), file(1, 0))
	l.ExpandCurrentGroup()
	assertRows(t, l, header(0), file(0, 0), file(0, 1), header(1), file(1, 0))
	l.ToggleCurrentGroup()
	assertRows(t, l, header(0), header(1), file(1, 0))

	l.Move(2) // onto a file: folding needs a header
	l.ToggleCurrentGroup()
	assertRows(t, l, header(0), header(1), file(1, 0))

	l.SetAllExpanded(false)
	assertRows(t, l, header(0), header(1))
	assertPosition(t, l, 1, 0)
	l.SetAllExpanded(true)
	assertRows(t, l, header(0), file(0, 0), file(0, 1), header(1), file(1, 0))
}

func TestListToggleMarkAndAdvance(t *testing.T) {
	tests := []struct {
		name       string
		fuzzy      bool
		deleted    bool
		start      int
		wantMarks  []bool // marks of group 0 afterwards
		wantCursor int
		wantResult string
	}{
		{name: "file row marks it and moves down", start: 1, wantMarks: []bool{true, false}, wantCursor: 2},
		{name: "group row keeps one copy and moves to the next group", start: 0, wantMarks: []bool{false, true}, wantCursor: 3},
		{name: "similar group row is left alone", fuzzy: true, start: 0, wantMarks: []bool{false, false}, wantCursor: 0, wantResult: SimilarGroupNote},
		{name: "similar files are marked one at a time", fuzzy: true, start: 2, wantMarks: []bool{false, true}, wantCursor: 3},
		{name: "a deleted file cannot be marked", deleted: true, start: 1, wantMarks: []bool{false, false}, wantCursor: 1, wantResult: "earlier"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := listOf(10, 2, 1)
			l.Result = "earlier"
			if tc.fuzzy {
				l.Groups[0].MatchInfo = dmap.MatchInfo{Type: dmap.MatchFuzzy}
			}
			if tc.deleted {
				l.Groups[0].Files[0].Status = FileStatusDeleted
			}
			l.MoveTo(tc.start)

			l.ToggleMarkAndAdvance()

			assertMarks(t, l.Groups[0], tc.wantMarks)
			if l.Cursor != tc.wantCursor {
				t.Fatalf("cursor = %d, want %d", l.Cursor, tc.wantCursor)
			}
			if l.Result != tc.wantResult {
				t.Fatalf("Result = %q, want %q", l.Result, tc.wantResult)
			}
		})
	}
}

func TestListSetSortModeReordersTheRows(t *testing.T) {
	l := listOf(10, 1, 3) // the bigger group second
	l.Groups[0].TotalSz, l.Groups[1].TotalSz = 900, 300

	l.SetSortMode(SortByCount)

	if l.SortMode != SortByCount || l.Groups[0].Title != "g1" {
		t.Fatalf("sort = %v, first group %s; want count order with g1 first", l.SortMode, l.Groups[0].Title)
	}
	assertRows(t, l, header(0), file(0, 0), file(0, 1), file(0, 2), header(1), file(1, 0))

	l.CycleSortMode()
	if l.SortMode != SortByPath || l.Groups[0].Title != "g0" {
		t.Fatalf("sort = %v, first group %s; want path order with g0 first", l.SortMode, l.Groups[0].Title)
	}
}

func TestListApplyRefreshKeepsTheCursorRow(t *testing.T) {
	l := listOf(10, 3, 3)
	l.MoveTo(6) // /g1/f1
	l.Result = "earlier"

	l.ApplyRefresh(RefreshCheck{Missing: map[string]bool{"/g0/f0": true}, Checked: 6})

	if row, _ := l.Current(); l.Groups[row.Group].Files[row.File].Path != "/g1/f1" {
		t.Fatalf("cursor moved off /g1/f1 to %v", row)
	}
	if l.Cursor != 5 {
		t.Fatalf("cursor = %d, want 5 once a row above it is gone", l.Cursor)
	}
	if l.Result == "earlier" {
		t.Fatalf("Result should report the refresh")
	}
}

func TestSortGroupsByPath(t *testing.T) {
	groups := []*Group{
		{Title: "zeta", Files: []*FileEntry{{Path: "zeta.bin"}, {Path: "omega.bin"}}},
		{Title: "alpha", Files: []*FileEntry{{Path: "Alpha.bin"}}},
		{Title: "middle", Files: []*FileEntry{{Path: "middle.bin"}}},
	}

	SortGroups(groups, SortByPath)

	for i, want := range []string{"alpha", "middle", "zeta"} {
		if groups[i].Title != want {
			t.Fatalf("group %d = %s, want %s", i, groups[i].Title, want)
		}
	}
}

func TestSortGroupsBySizeAndCount(t *testing.T) {
	newGroups := func() []*Group {
		return []*Group{
			{Title: "two", TotalSz: 300, Files: []*FileEntry{{Path: "a"}, {Path: "b"}}},
			{Title: "three", TotalSz: 200, Files: []*FileEntry{{Path: "c"}, {Path: "d"}, {Path: "e"}}},
			{Title: "one", TotalSz: 400, Files: []*FileEntry{{Path: "f"}}},
		}
	}
	tests := []struct {
		mode SortMode
		want []string
	}{
		{mode: SortByTotalSize, want: []string{"one", "two", "three"}},
		{mode: SortByCount, want: []string{"three", "two", "one"}},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprint(tc.mode), func(t *testing.T) {
			groups := newGroups()

			SortGroups(groups, tc.mode)

			for i, want := range tc.want {
				if groups[i].Title != want {
					t.Fatalf("group %d = %s, want %s", i, groups[i].Title, want)
				}
			}
		})
	}
}

func TestCycleSortModeVisitsEveryOrder(t *testing.T) {
	l := listOf(10, 1)

	for _, want := range []SortMode{SortByCount, SortByPath, SortByTotalSize} {
		l.CycleSortMode()
		if l.SortMode != want {
			t.Fatalf("SortMode = %v, want %v", l.SortMode, want)
		}
	}
}

func TestListToggleMarkStaysPut(t *testing.T) {
	l := listOf(10, 2, 2) // rows: header, two files, header, two files

	l.MoveTo(1)
	changed := l.ToggleMark()
	if !changed || !l.Groups[0].Files[0].Marked || l.Cursor != 1 {
		t.Fatalf("clicking a file should mark it in place: changed %v, cursor %d", changed, l.Cursor)
	}

	l.MoveTo(3)
	changed = l.ToggleMark()
	assertMarks(t, l.Groups[1], []bool{false, true})
	if !changed || l.Cursor != 3 {
		t.Fatalf("clicking a group should toggle it in place: changed %v, cursor %d", changed, l.Cursor)
	}
}
