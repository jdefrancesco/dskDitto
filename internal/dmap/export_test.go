package dmap

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// closedFile returns a file that is already closed, so closing it again fails.
func closedFile(t *testing.T) (*os.File, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return file, path
}

func TestCloseWrittenReportsAFailedClose(t *testing.T) {
	file, path := closedFile(t)
	var err error

	closeWritten(file, path, &err)

	if !errors.Is(err, os.ErrClosed) {
		t.Fatalf("err = %v, want it to wrap os.ErrClosed", err)
	}
}

func TestCloseWrittenKeepsAnEarlierError(t *testing.T) {
	file, path := closedFile(t)
	earlier := errors.New("write failed")
	err := earlier

	closeWritten(file, path, &err)

	if err != earlier {
		t.Fatalf("err = %v, want the earlier error kept", err)
	}
}

func TestCloseWrittenLeavesNoErrorOnSuccess(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	closeWritten(file, file.Name(), &err)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
}

func TestShowResultsBulletPrintsWithoutError(t *testing.T) {
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	d.AddNamePath("same.txt", "/a/same.txt")
	d.AddNamePath("same.txt", "/b/same.txt")

	if err := d.ShowResultsBullet(); err != nil {
		t.Fatalf("ShowResultsBullet: %v", err)
	}
}
