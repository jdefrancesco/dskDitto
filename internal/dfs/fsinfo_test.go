package dfs

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dsklog"
)

// Need to initialize logger
func TestMain(m *testing.M) {
	dsklog.InitializeDlogger("/dev/null")
	os.Exit(m.Run())
}

// Check if we can correctly enumerate disk information.
func TestListFileSystems(t *testing.T) {
	var out bytes.Buffer

	if err := ListFileSystems(&out); err != nil {
		t.Fatalf("ListFileSystems: %v", err)
	}

	if !strings.HasPrefix(out.String(), "Filesystem") {
		t.Fatalf("expected the table header first, got %q", out.String())
	}
	if strings.Count(out.String(), "\n") < 2 {
		t.Fatalf("expected at least one filesystem row, got %q", out.String())
	}
}

// failingWriter fails every write, like a closed pipe.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestListFileSystemsReportsWriteErrors(t *testing.T) {
	if err := ListFileSystems(failingWriter{}); err == nil {
		t.Fatalf("expected the write error to be returned")
	}
}

func TestGetFileUidGid(t *testing.T) {
	test_files := []string{"./test_files/fileOne.bin",
		"./test_files/fileTwo.bin"}

	curr_uid := os.Getuid()
	// XXX: Need to fix this test and get UID from env variable
	for _, test := range test_files {
		uid, _ := GetFileUidGid(test)
		if uid != curr_uid {
			t.Errorf("uid incorrect (%v)", uid)
		}
	}
}
func TestGetFileSize(t *testing.T) {
	// Create a temporary file
	tmpFile, err := os.CreateTemp(t.TempDir(), "testfile")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	// Write some data to the file
	data := []byte("hello world")
	if _, err := tmpFile.Write(data); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	if err := tmpFile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	// Test: valid file
	got := GetFileSize(tmpFile.Name())
	want := uint64(len(data))
	if got != want {
		t.Errorf("GetFileSize(%q) = %d, want %d", tmpFile.Name(), got, want)
	}

	// Test: empty file name
	got = GetFileSize("")
	if got != 0 {
		t.Errorf("GetFileSize(\"\") = %d, want 0", got)
	}

	// Test: non-existent file
	got = GetFileSize("non_existent_file.txt")
	if got != 0 {
		t.Errorf("GetFileSize(non_existent_file.txt) = %d, want 0", got)
	}
}
