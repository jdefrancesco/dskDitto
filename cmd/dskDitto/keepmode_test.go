package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
	"github.com/jdefrancesco/dskDitto/internal/manifest"
)

// keepOrder lists the copies in scan order. It is deliberately not sorted, so
// a test notices if the kept copy is chosen by name instead of scan order.
var keepOrder = []string{"z.bin", "a.bin", "m.bin"}

// newKeepDmap writes one identical file per name into dir and adds them to a
// dmap in the order given.
func newKeepDmap(t *testing.T, dir string, names ...string) (*dmap.Dmap, []string) {
	t.Helper()
	dsklog.InitializeDlogger(filepath.Join(t.TempDir(), "test.log"))
	dm, err := dmap.NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	const content = "same bytes"
	paths := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		df, err := dfs.NewDfile(path, int64(len(content)), dfs.HashSHA256)
		if err != nil {
			t.Fatalf("hash %s: %v", path, err)
		}
		dm.Add(df)
		paths = append(paths, path)
	}
	return dm, paths
}

func assertRegularFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("%s should exist: %v", filepath.Base(path), err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("%s should be a regular file, mode %v", filepath.Base(path), info.Mode())
	}
}

func assertGone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s should be gone (lstat err %v)", filepath.Base(path), err)
	}
}

func TestProcessResultsRemoveKeepsTheFirstCopies(t *testing.T) {
	for _, keep := range []uint{1, 2, 3} {
		t.Run(strings.Repeat("k", int(keep)), func(t *testing.T) {
			// Arrange
			dm, paths := newKeepDmap(t, t.TempDir(), keepOrder...)

			// Act
			err := processResults(dm, commandOptions{keep: keep}, dfs.HashSHA256)

			// Assert
			if err != nil {
				t.Fatalf("processResults: %v", err)
			}
			for i, path := range paths {
				if uint(i) < keep {
					assertRegularFile(t, path)
				} else {
					assertGone(t, path)
				}
			}
		})
	}
}

func TestProcessResultsLinkPointsAtTheKeptCopy(t *testing.T) {
	dm, paths := newKeepDmap(t, t.TempDir(), keepOrder...)

	err := processResults(dm, commandOptions{keep: 1, linkMode: true}, dfs.HashSHA256)

	if err != nil {
		t.Fatalf("processResults: %v", err)
	}
	assertRegularFile(t, paths[0])
	for _, path := range paths[1:] {
		target, err := os.Readlink(path)
		if err != nil {
			t.Fatalf("%s should be a symlink: %v", filepath.Base(path), err)
		}
		if target != paths[0] {
			t.Fatalf("%s points at %s, want %s", filepath.Base(path), target, paths[0])
		}
	}
}

func TestProcessResultsRemoveNeverDeletesTheLastCopy(t *testing.T) {
	dm, paths := newKeepDmap(t, t.TempDir(), keepOrder...)
	// The copy --remove would keep vanished after the scan.
	if err := os.Remove(paths[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	err := processResults(dm, commandOptions{keep: 1}, dfs.HashSHA256)

	if err != nil {
		t.Fatalf("processResults: %v", err)
	}
	assertRegularFile(t, paths[1])
	assertRegularFile(t, paths[2])
}

func TestProcessResultsRemoveBackupNamesTheKeptCopy(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	dm, paths := newKeepDmap(t, dir, keepOrder...)
	backup := filepath.Join(t.TempDir(), "restore.jsonl")

	// Act
	err := processResults(dm, commandOptions{keep: 1, backupFile: backup}, dfs.HashSHA256)

	// Assert
	if err != nil {
		t.Fatalf("processResults: %v", err)
	}
	entries, err := manifest.Read(backup)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("manifest has %d entries, want 2", len(entries))
	}
	for _, entry := range entries {
		if entry.Canonical != paths[0] {
			t.Fatalf("entry for %s restores from %s, want the kept copy %s", entry.RestorePath, entry.Canonical, paths[0])
		}
	}
	if err := manifest.RestoreManifest(backup, manifest.RestoreOptions{VerifyHash: true}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	for _, path := range paths {
		assertRegularFile(t, path)
	}
}

func TestProcessResultsRemoveReportsFailures(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can delete from a read-only directory")
	}
	// Arrange: the copy to delete sits in a directory nobody may write to.
	dir := t.TempDir()
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	dm, paths := newKeepDmap(t, dir, "keep.bin", filepath.Join("locked", "dup.bin"))
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(locked, 0o755); err != nil {
			t.Errorf("restore permissions: %v", err)
		}
	})

	// Act
	err := processResults(dm, commandOptions{keep: 1}, dfs.HashSHA256)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "removal completed with errors") {
		t.Fatalf("processResults error = %v, want a removal failure", err)
	}
	assertRegularFile(t, paths[1])
}

func TestProcessResultsReflinkKeepsRegularFiles(t *testing.T) {
	dm, paths := newKeepDmap(t, t.TempDir(), keepOrder...)

	err := processResults(dm, commandOptions{keep: 1, reflinkMode: true}, dfs.HashSHA256)

	if errors.Is(err, dfs.ErrReflinkUnsupported) {
		t.Skipf("reflink not supported here: %v", err)
	}
	if err != nil {
		t.Fatalf("processResults: %v", err)
	}
	for _, path := range paths {
		assertRegularFile(t, path)
	}
}

func TestKeepAction(t *testing.T) {
	tests := []struct {
		name string
		opts commandOptions
		want dupview.Action
	}{
		{name: "remove deletes", opts: commandOptions{keep: 1}, want: dupview.ActionDelete},
		{name: "link", opts: commandOptions{keep: 1, linkMode: true}, want: dupview.ActionLink},
		{name: "reflink", opts: commandOptions{keep: 1, reflinkMode: true}, want: dupview.ActionReflink},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := keepAction(tc.opts); got != tc.want {
				t.Fatalf("keepAction = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestProcessResultsBackupRestoresMixedCaseNames(t *testing.T) {
	// Arrange: the scan sorts groups case-insensitively, so a.bin is kept and
	// Photo.bin, which sorts first byte by byte, is the one removed.
	dir := t.TempDir()
	dm, _ := newKeepDmap(t, dir, "Photo.bin", "a.bin")
	dm.SortPaths()
	backup := filepath.Join(t.TempDir(), "restore.jsonl")

	// Act
	err := processResults(dm, commandOptions{keep: 1, backupFile: backup}, dfs.HashSHA256)

	// Assert
	if err != nil {
		t.Fatalf("processResults: %v", err)
	}
	assertGone(t, filepath.Join(dir, "Photo.bin"))
	if err := manifest.RestoreManifest(backup, manifest.RestoreOptions{VerifyHash: true}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	assertRegularFile(t, filepath.Join(dir, "Photo.bin"))
}
