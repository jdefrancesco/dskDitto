package dfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// dirNames lists the names in dir, so a test can spot leftover temp files.
func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestLinkReplaceSwapsFileForSymlink(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	target := filepath.Join(dir, "target.bin")
	dup := filepath.Join(dir, "dup.bin")
	writeTestFile(t, target, "same")
	writeTestFile(t, dup, "same")

	// Act
	err := LinkReplace(dup, target)

	// Assert
	if err != nil {
		t.Fatalf("LinkReplace: %v", err)
	}
	got, err := os.Readlink(dup)
	if err != nil {
		t.Fatalf("dup.bin should be a symlink: %v", err)
	}
	if got != target {
		t.Fatalf("dup.bin points at %s, want %s", got, target)
	}
	if names := dirNames(t, dir); len(names) != 2 {
		t.Fatalf("directory should hold only the two files, got %v", names)
	}
}

func TestLinkReplaceKeepsFileWhenLinkFails(t *testing.T) {
	// Arrange: no file system accepts a symlink target this long, so the link
	// itself fails after the old file could already have been removed.
	dir := t.TempDir()
	dup := filepath.Join(dir, "dup.bin")
	writeTestFile(t, dup, "keep me")
	tooLong := filepath.Join(dir, strings.Repeat("x", 5000))

	// Act
	err := LinkReplace(dup, tooLong)

	// Assert
	if err == nil {
		t.Fatalf("LinkReplace should fail for an impossible target")
	}
	content, readErr := os.ReadFile(dup)
	if readErr != nil {
		t.Fatalf("dup.bin should still exist: %v", readErr)
	}
	if string(content) != "keep me" {
		t.Fatalf("dup.bin content changed to %q", content)
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Fatalf("no temp file should be left behind, got %v", names)
	}
}

func TestLinkReplaceRejectsEmptyPaths(t *testing.T) {
	tests := []struct {
		name, path, target string
	}{
		{name: "empty path", path: "", target: "/tmp/target"},
		{name: "empty target", path: "/tmp/dup", target: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := LinkReplace(tc.path, tc.target); err == nil {
				t.Fatalf("LinkReplace(%q, %q) should fail", tc.path, tc.target)
			}
		})
	}
}

// TestReplaceRefusesWhatIsNotAFile covers every file operation dskDitto
// applies to a marked copy: none may bring back a file removed since the scan
// or act on a directory.
func TestReplaceRefusesWhatIsNotAFile(t *testing.T) {
	operations := map[string]func(path, target string) error{
		"RemoveFile":     func(path, _ string) error { return RemoveFile(path) },
		"LinkReplace":    LinkReplace,
		"ReflinkReplace": ReflinkReplace,
	}
	setups := map[string]func(t *testing.T, path string){
		"missing":   func(t *testing.T, path string) {},
		"directory": func(t *testing.T, path string) { mustMkdir(t, path) },
	}

	for opName, operation := range operations {
		for setupName, setup := range setups {
			t.Run(opName+"/"+setupName, func(t *testing.T) {
				// Arrange
				dir := t.TempDir()
				target := filepath.Join(dir, "target.bin")
				writeTestFile(t, target, "same")
				path := filepath.Join(dir, "marked")
				setup(t, path)
				before := dirNames(t, dir)

				// Act
				err := operation(path, target)

				// Assert
				if err == nil {
					t.Fatalf("%s on a %s path should fail", opName, setupName)
				}
				if after := dirNames(t, dir); len(after) != len(before) {
					t.Fatalf("directory changed from %v to %v", before, after)
				}
			})
		}
	}
}

func TestRemoveFileRemovesFilesAndSymlinks(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.bin")
	link := filepath.Join(dir, "link.bin")
	writeTestFile(t, file, "same")
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	for _, path := range []string{link, file} {
		if err := RemoveFile(path); err != nil {
			t.Fatalf("RemoveFile(%s): %v", filepath.Base(path), err)
		}
	}
	if names := dirNames(t, dir); len(names) != 0 {
		t.Fatalf("both entries should be gone, got %v", names)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}
