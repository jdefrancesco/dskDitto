package dupview

import (
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

var fuzzyMatch = dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content"}

// groupOf builds a group whose entries carry the given marks and statuses.
func groupOf(info dmap.MatchInfo, marks []bool, statuses ...FileStatus) *Group {
	group := &Group{MatchInfo: info}
	for i, marked := range marks {
		entry := &FileEntry{Path: "/tmp/file" + string(rune('a'+i)), Marked: marked}
		if i < len(statuses) {
			entry.Status = statuses[i]
		}
		group.Files = append(group.Files, entry)
	}
	return group
}

func marksOf(group *Group) []bool {
	marks := make([]bool, len(group.Files))
	for i, entry := range group.Files {
		marks[i] = entry.Marked
	}
	return marks
}

func assertMarks(t *testing.T, group *Group, want []bool) {
	t.Helper()
	got := marksOf(group)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("marks = %v, want %v", got, want)
		}
	}
}

func TestAutoMarkGroupKeepsOneCopy(t *testing.T) {
	tests := []struct {
		name     string
		group    *Group
		wantMark []bool
	}{
		{
			name:     "keeps the first file",
			group:    groupOf(dmap.MatchInfo{}, []bool{false, false, false}),
			wantMark: []bool{false, true, true},
		},
		{
			name:     "keeps the first file not yet deleted",
			group:    groupOf(dmap.MatchInfo{}, []bool{false, false, false}, FileStatusDeleted),
			wantMark: []bool{false, false, true},
		},
		{
			name:     "clears a mark on the kept file",
			group:    groupOf(dmap.MatchInfo{}, []bool{true, false}),
			wantMark: []bool{false, true},
		},
		{
			name:     "never keeps or marks a file already linked",
			group:    groupOf(dmap.MatchInfo{}, []bool{true, false, false}, FileStatusLinked),
			wantMark: []bool{false, false, true},
		},
		{
			name:     "never keeps or marks a file already reflinked",
			group:    groupOf(dmap.MatchInfo{}, []bool{false, false, false}, FileStatusPending, FileStatusReflinked),
			wantMark: []bool{false, false, true},
		},
		{
			name:     "leaves similar files alone",
			group:    groupOf(fuzzyMatch, []bool{false, false}),
			wantMark: []bool{false, false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			AutoMarkGroup(tc.group)
			assertMarks(t, tc.group, tc.wantMark)
		})
	}
}

func TestMarkDuplicatesKeepsOneCopyPerGroup(t *testing.T) {
	first := groupOf(dmap.MatchInfo{}, []bool{false, false, false})
	second := groupOf(dmap.MatchInfo{}, []bool{true, true})
	similar := groupOf(fuzzyMatch, []bool{false, true})

	MarkDuplicates([]*Group{first, second, similar})

	assertMarks(t, first, []bool{false, true, true})
	assertMarks(t, second, []bool{false, true})
	assertMarks(t, similar, []bool{false, true})
}

func TestToggleGroup(t *testing.T) {
	tests := []struct {
		name        string
		group       *Group
		wantChanged bool
		wantMark    []bool
	}{
		{
			name:        "group with marks keeps every copy",
			group:       groupOf(dmap.MatchInfo{}, []bool{false, true, true}),
			wantChanged: true,
			wantMark:    []bool{false, false, false},
		},
		{
			name:        "group without marks gets the default selection",
			group:       groupOf(dmap.MatchInfo{}, []bool{false, false, false}),
			wantChanged: true,
			wantMark:    []bool{false, true, true},
		},
		{
			name:        "similar files with marks are cleared",
			group:       groupOf(fuzzyMatch, []bool{true, false}),
			wantChanged: true,
			wantMark:    []bool{false, false},
		},
		{
			name:        "similar files without marks stay unmarked",
			group:       groupOf(fuzzyMatch, []bool{false, false}),
			wantChanged: false,
			wantMark:    []bool{false, false},
		},
		{
			name:        "a group with one copy left has nothing to mark",
			group:       groupOf(dmap.MatchInfo{}, []bool{false, false}, FileStatusDeleted),
			wantChanged: false,
			wantMark:    []bool{false, false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ToggleGroup(tc.group); got != tc.wantChanged {
				t.Fatalf("ToggleGroup changed = %v, want %v", got, tc.wantChanged)
			}
			assertMarks(t, tc.group, tc.wantMark)
		})
	}
}

func TestToggleGroupIgnoresNil(t *testing.T) {
	if ToggleGroup(nil) {
		t.Fatalf("expected no change for a nil group")
	}
}

func TestGroupHasMarks(t *testing.T) {
	if GroupHasMarks(groupOf(dmap.MatchInfo{}, []bool{false, false})) {
		t.Fatalf("expected no marks")
	}
	if !GroupHasMarks(groupOf(dmap.MatchInfo{}, []bool{false, true})) {
		t.Fatalf("expected marks")
	}
	if GroupHasMarks(nil) {
		t.Fatalf("expected a nil group to have no marks")
	}
}

func TestNewAutoMarkOption(t *testing.T) {
	initDupviewTestLogger()
	dMap, err := dmap.NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	hash := dmap.Digest{0x01}
	dMap.AddPath(hash, "/tmp/one")
	dMap.AddPath(hash, "/tmp/two")

	tests := []struct {
		name       string
		opts       Options
		wantMarked int
	}{
		{name: "marks all but one copy by default", opts: Options{}, wantMarked: 1},
		{name: "marks nothing when auto-mark is off", opts: Options{SkipAutoMark: true}, wantMarked: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model := New(dMap, tc.opts)
			if got := CountMarked(model.Groups); got != tc.wantMarked {
				t.Fatalf("marked = %d, want %d", got, tc.wantMarked)
			}
		})
	}
}

func TestUnmarkAllClearsEveryMark(t *testing.T) {
	groups := []*Group{
		groupOf(dmap.MatchInfo{}, []bool{false, true}),
		groupOf(fuzzyMatch, []bool{true, true}),
	}

	UnmarkAll(groups)

	if got := CountMarked(groups); got != 0 {
		t.Fatalf("marked = %d, want 0", got)
	}
}

func TestMarkAllButFirst(t *testing.T) {
	tests := []struct {
		name    string
		initial []bool
		keep    uint
		want    []bool
	}{
		{name: "keep one of three", initial: []bool{false, false, false}, keep: 1, want: []bool{false, true, true}},
		{name: "keep two of three", initial: []bool{false, false, false}, keep: 2, want: []bool{false, false, true}},
		{name: "keep every copy", initial: []bool{false, false, false}, keep: 3, want: []bool{false, false, false}},
		{name: "keep more than exist", initial: []bool{false, false}, keep: 5, want: []bool{false, false}},
		{name: "earlier marks are replaced", initial: []bool{true, false, true}, keep: 1, want: []bool{false, true, true}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			group := groupOf(dmap.MatchInfo{}, tc.initial)

			MarkAllButFirst([]*Group{group, nil}, tc.keep)

			assertMarks(t, group, tc.want)
		})
	}
}
