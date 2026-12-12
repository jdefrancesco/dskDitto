package dupview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

func entriesOf(paths ...string) []*FileEntry {
	entries := make([]*FileEntry, len(paths))
	for i, path := range paths {
		entries[i] = &FileEntry{Path: path, Size: 100}
	}
	return entries
}

func pathsOf(group *Group) []string {
	paths := make([]string, len(group.Files))
	for i, entry := range group.Files {
		paths[i] = entry.Path
	}
	return paths
}

func TestPendingPathsSkipsFilesAlreadyActedOn(t *testing.T) {
	group := &Group{Files: []*FileEntry{
		{Path: "/a"},
		{Path: "/b", Status: FileStatusDeleted},
		{Path: "/c", Status: FileStatusLinked},
		{Path: "/d", Status: FileStatusSkipped},
	}}

	got := PendingPaths([]*Group{group})

	if strings.Join(got, ",") != "/a,/d" {
		t.Fatalf("PendingPaths = %v, want [/a /d]", got)
	}
}

func TestFindMissing(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "present")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	dangling := filepath.Join(dir, "dangling")
	if err := os.Symlink(filepath.Join(dir, "nowhere"), dangling); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	gone := filepath.Join(dir, "gone")

	missing := findMissing([]string{present, dangling, gone})

	if len(missing) != 1 || !missing[gone] {
		t.Fatalf("findMissing = %v, want only %s", missing, gone)
	}
}

func TestPruneDropsMissingFiles(t *testing.T) {
	group := &Group{Hash: dmap.Digest{0xab}, Files: entriesOf("/a", "/b", "/c"), TotalSz: 300}

	result := prune([]*Group{group}, map[string]bool{"/c": true}, 2)

	if len(result.Groups) != 1 || strings.Join(pathsOf(result.Groups[0]), ",") != "/a,/b" {
		t.Fatalf("expected /a and /b to remain, got %+v", result.Groups)
	}
	pruned := result.Groups[0]
	if pruned.TotalSz != 200 {
		t.Fatalf("TotalSz = %d, want 200", pruned.TotalSz)
	}
	if !strings.Contains(pruned.Title, "2 files") {
		t.Fatalf("expected the title to show 2 files, got %q", pruned.Title)
	}
	if result.MissingFiles != 1 || result.DroppedGroups != 0 {
		t.Fatalf("counts = %d missing, %d dropped; want 1, 0", result.MissingFiles, result.DroppedGroups)
	}
	if len(group.Files) != 3 {
		t.Fatalf("expected the original group to be left unchanged")
	}
}

func TestPruneDropsGroupsBelowTheMinimum(t *testing.T) {
	tests := []struct {
		name    string
		files   []*FileEntry
		missing map[string]bool
		minimum uint
		want    int
	}{
		{name: "one copy left", files: entriesOf("/a", "/b"), missing: map[string]bool{"/b": true}, minimum: 2, want: 0},
		{name: "every copy gone", files: entriesOf("/a", "/b"), missing: map[string]bool{"/a": true, "/b": true}, minimum: 2, want: 0},
		{name: "below a higher minimum", files: entriesOf("/a", "/b", "/c"), missing: map[string]bool{"/c": true}, minimum: 3, want: 0},
		{name: "zero minimum means two", files: entriesOf("/a", "/b"), missing: map[string]bool{"/b": true}, minimum: 0, want: 0},
		{name: "enough copies left", files: entriesOf("/a", "/b", "/c"), missing: map[string]bool{"/c": true}, minimum: 2, want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := prune([]*Group{{Files: tc.files}}, tc.missing, tc.minimum)

			if len(result.Groups) != tc.want {
				t.Fatalf("groups = %d, want %d", len(result.Groups), tc.want)
			}
			if result.DroppedGroups != 1-tc.want {
				t.Fatalf("dropped = %d, want %d", result.DroppedGroups, 1-tc.want)
			}
		})
	}
}

func TestPruneKeepsFilesAlreadyActedOn(t *testing.T) {
	files := entriesOf("/a", "/b", "/c")
	files[1].Status = FileStatusDeleted

	result := prune([]*Group{{Files: files}}, map[string]bool{"/c": true}, 2)

	if len(result.Groups) != 1 || strings.Join(pathsOf(result.Groups[0]), ",") != "/a,/b" {
		t.Fatalf("expected /a and the deleted /b to remain, got %+v", result.Groups)
	}
}

func TestPruneKeepsOneCopyWhenTheKeptCopyIsGone(t *testing.T) {
	files := entriesOf("/a", "/b", "/c")
	files[1].Marked = true
	files[2].Marked = true

	result := prune([]*Group{{Files: files}}, map[string]bool{"/a": true}, 2)

	assertMarks(t, result.Groups[0], []bool{false, true})
	if !files[1].Marked {
		t.Fatalf("expected the original entries to be left unchanged")
	}
}

func TestPruneLeavesAGroupWithoutMarksUnmarked(t *testing.T) {
	result := prune([]*Group{{Files: entriesOf("/a", "/b", "/c")}}, map[string]bool{"/a": true}, 2)

	assertMarks(t, result.Groups[0], []bool{false, false})
}

func TestPruneReturnsUnchangedGroupsAsIs(t *testing.T) {
	group := &Group{Files: entriesOf("/a", "/b")}

	result := prune([]*Group{group}, map[string]bool{"/elsewhere": true}, 2)

	if len(result.Groups) != 1 || result.Groups[0] != group {
		t.Fatalf("expected the same group back")
	}
	if result.MissingFiles != 0 {
		t.Fatalf("MissingFiles = %d, want 0", result.MissingFiles)
	}
}

func TestRefreshMessage(t *testing.T) {
	tests := []struct {
		name   string
		result RefreshResult
		manual bool
		want   string
	}{
		{name: "nothing changed on request", manual: true, want: "All listed files still exist."},
		{name: "nothing changed on focus", manual: false, want: ""},
		{name: "one file", result: RefreshResult{MissingFiles: 1}, want: "1 file no longer exists."},
		{name: "files and groups", result: RefreshResult{MissingFiles: 12, DroppedGroups: 3}, want: "12 files no longer exist; removed 3 groups."},
		{name: "one group", result: RefreshResult{MissingFiles: 2, DroppedGroups: 1}, want: "2 files no longer exist; removed 1 group."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := refreshMessage(tc.result, tc.manual); got != tc.want {
				t.Fatalf("refreshMessage = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewRecordsFileSizes(t *testing.T) {
	initDupviewTestLogger()
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "one"), filepath.Join(dir, "two")}
	dMap, err := dmap.NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte("12345"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
		dMap.AddPath(dmap.Digest{0x02}, path)
	}

	model := New(dMap, Options{})

	for _, entry := range model.Groups[0].Files {
		if entry.Size != 5 {
			t.Fatalf("%s: Size = %d, want 5", entry.Path, entry.Size)
		}
	}
}

func TestGroupIndex(t *testing.T) {
	groups := []*Group{{Hash: dmap.Digest{1}}, {Hash: dmap.Digest{2}}}

	if got := GroupIndex(groups, dmap.Digest{2}); got != 1 {
		t.Fatalf("GroupIndex = %d, want 1", got)
	}
	if got := GroupIndex(groups, dmap.Digest{3}); got != -1 {
		t.Fatalf("GroupIndex = %d, want -1", got)
	}
}

func TestRefreshLeavesTheListAloneWhenEveryFileIsMissing(t *testing.T) {
	groups := []*Group{{Files: entriesOf("/a", "/b")}}
	allMissing := map[string]bool{"/a": true, "/b": true}

	tests := []struct {
		name        string
		check       RefreshCheck
		wantGroups  int
		wantMessage string
	}{
		{
			name:        "automatic check holds back",
			check:       RefreshCheck{Missing: allMissing, Checked: 2},
			wantGroups:  1,
			wantMessage: UnreachableMessage,
		},
		{
			name:        "check the user asked for applies",
			check:       RefreshCheck{Missing: allMissing, Checked: 2, Manual: true},
			wantGroups:  0,
			wantMessage: "2 files no longer exist; removed 1 group.",
		},
		{
			name:        "some files missing applies",
			check:       RefreshCheck{Missing: map[string]bool{"/b": true}, Checked: 3},
			wantGroups:  0,
			wantMessage: "1 file no longer exists; removed 1 group.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, message := Refresh(groups, tc.check, 2)

			if len(result.Groups) != tc.wantGroups || message != tc.wantMessage {
				t.Fatalf("got %d groups and %q, want %d and %q", len(result.Groups), message, tc.wantGroups, tc.wantMessage)
			}
		})
	}
}

func TestCheckFiles(t *testing.T) {
	present := filepath.Join(t.TempDir(), "present")
	if err := os.WriteFile(present, []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	check := CheckFiles([]string{present, present + ".gone"}, true)

	if check.Checked != 2 || len(check.Missing) != 1 || !check.Manual {
		t.Fatalf("unexpected check %+v", check)
	}
}

func TestPruneDropsAGroupWithNothingLeftToActOn(t *testing.T) {
	files := entriesOf("/a", "/b", "/c")
	files[1].Status = FileStatusDeleted
	files[2].Status = FileStatusLinked

	result := prune([]*Group{{Files: files}}, map[string]bool{"/a": true}, 2)

	if len(result.Groups) != 0 || result.DroppedGroups != 1 {
		t.Fatalf("expected the group to be dropped, got %d groups", len(result.Groups))
	}
}

func TestPruneUnmarksSimilarFilesWhenTheKeptCopyIsGone(t *testing.T) {
	files := entriesOf("/a", "/b", "/c")
	files[1].Marked = true
	files[2].Marked = true

	result := prune([]*Group{{MatchInfo: fuzzyMatch, Files: files}}, map[string]bool{"/a": true}, 2)

	assertMarks(t, result.Groups[0], []bool{false, false})
}
