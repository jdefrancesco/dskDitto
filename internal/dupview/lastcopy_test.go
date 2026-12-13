package dupview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
)

// assertUntouched fails if any path no longer exists as a regular file.
func assertUntouched(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatalf("%s should still exist: %v", filepath.Base(path), err)
		}
		if !info.Mode().IsRegular() {
			t.Fatalf("%s should still be a regular file, mode %v", filepath.Base(path), info.Mode())
		}
	}
}

func assertSkipped(t *testing.T, entries ...*FileEntry) {
	t.Helper()
	for _, entry := range entries {
		if entry.Status != FileStatusSkipped || entry.Marked {
			t.Fatalf("%s: status=%v marked=%v, want skipped and unmarked", filepath.Base(entry.Path), entry.Status, entry.Marked)
		}
	}
}

func TestApplyMarkedNeverRemovesTheLastCopy(t *testing.T) {
	initDupviewTestLogger()

	scenarios := []struct {
		name string
		// setup prepares a group of a.bin (index 0), b.bin, c.bin and returns
		// the entries that must end up skipped.
		setup func(t *testing.T, group *Group, paths []string) []*FileEntry
	}{
		{
			name: "every copy marked",
			setup: func(t *testing.T, group *Group, paths []string) []*FileEntry {
				for _, entry := range group.Files {
					entry.Marked = true
				}
				return group.Files
			},
		},
		{
			name: "kept copy deleted outside dskDitto",
			setup: func(t *testing.T, group *Group, paths []string) []*FileEntry {
				if err := os.Remove(paths[0]); err != nil {
					t.Fatalf("remove keeper: %v", err)
				}
				return group.Files[1:]
			},
		},
		{
			name: "kept copy replaced by a symlink",
			setup: func(t *testing.T, group *Group, paths []string) []*FileEntry {
				if err := os.Remove(paths[0]); err != nil {
					t.Fatalf("remove keeper: %v", err)
				}
				if err := os.Symlink(paths[1], paths[0]); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
				return group.Files[1:]
			},
		},
	}

	for _, action := range []Action{ActionDelete, ActionLink, ActionReflink} {
		for _, backup := range []bool{false, true} {
			for _, sc := range scenarios {
				name := map[Action]string{ActionDelete: "delete", ActionLink: "link", ActionReflink: "reflink"}[action]
				if backup {
					name += "+backup"
				}
				t.Run(name+"/"+sc.name, func(t *testing.T) {
					dir := t.TempDir()
					group, paths := newTestGroup(t, dir, "same-content", []testFileSpec{
						{name: "a.bin"}, {name: "b.bin", marked: true}, {name: "c.bin", marked: true},
					})
					wantSkipped := sc.setup(t, group, paths)
					opts := ApplyOptions{}
					if backup {
						opts = ApplyOptions{BackupPath: filepath.Join(dir, "restore.jsonl"), HashAlgorithm: dfs.HashSHA256}
					}

					result, err := ApplyMarked([]*Group{group}, action, opts)

					if err != nil {
						t.Fatalf("ApplyMarked error: %v", err)
					}
					if !strings.Contains(result.Summary(), "Skipped 1 group") {
						t.Fatalf("result %q should report the skipped group", result.Summary())
					}
					assertUntouched(t, paths[1], paths[2])
					assertSkipped(t, wantSkipped...)
					if backup {
						if _, statErr := os.Stat(opts.BackupPath); !os.IsNotExist(statErr) {
							t.Fatalf("no manifest should be written when nothing changes (stat err %v)", statErr)
						}
					}
				})
			}
		}
	}
}

func TestApplyMarkedSkipsOnlyUnsafeGroups(t *testing.T) {
	initDupviewTestLogger()

	dir := t.TempDir()
	unsafe, unsafePaths := newTestGroup(t, filepath.Join(dir, "unsafe"), "one", []testFileSpec{
		{name: "a.bin", marked: true}, {name: "b.bin", marked: true},
	})
	safe, safePaths := newTestGroup(t, filepath.Join(dir, "safe"), "two", []testFileSpec{
		{name: "a.bin"}, {name: "b.bin", marked: true},
	})

	result, err := ApplyMarked([]*Group{unsafe, safe}, ActionDelete, ApplyOptions{})

	if err != nil {
		t.Fatalf("ApplyMarked error: %v", err)
	}
	if !strings.Contains(result.Summary(), "Deleted 1 file") || !strings.Contains(result.Summary(), "Skipped 1 group") {
		t.Fatalf("result %q should report one deletion and one skipped group", result.Summary())
	}
	assertUntouched(t, unsafePaths...)
	assertUntouched(t, safePaths[0])
	if _, statErr := os.Lstat(safePaths[1]); !os.IsNotExist(statErr) {
		t.Fatalf("marked file in the safe group should be deleted (stat err %v)", statErr)
	}
	assertSkipped(t, unsafe.Files...)
}

func TestApplyMarkedLinksToACopyThatExists(t *testing.T) {
	initDupviewTestLogger()

	dir := t.TempDir()
	group, paths := newTestGroup(t, dir, "same-content", []testFileSpec{
		{name: "a.bin"}, {name: "b.bin"}, {name: "c.bin", marked: true},
	})
	// a.bin, the first unmarked copy, vanished; b.bin is still a valid target.
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	if _, err := ApplyMarked([]*Group{group}, ActionLink, ApplyOptions{}); err != nil {
		t.Fatalf("ApplyMarked error: %v", err)
	}

	target, err := os.Readlink(paths[2])
	if err != nil {
		t.Fatalf("c.bin should now be a symlink: %v", err)
	}
	if target != paths[1] {
		t.Fatalf("c.bin links to %s, want the existing copy %s", filepath.Base(target), filepath.Base(paths[1]))
	}
}
