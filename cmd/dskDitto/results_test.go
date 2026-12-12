package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
)

func TestProcessResultsStopsWhenBackupFails(t *testing.T) {
	dir := t.TempDir()
	dsklog.InitializeDlogger(filepath.Join(dir, "test.log"))
	dm, err := dmap.NewDmap(2)
	if err != nil {
		t.Fatal(err)
	}
	algo, err := dfs.ParseHashAlgorithm("sha256")
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "results.csv")
	err = processResults(dm, commandOptions{backupFile: dir, csvOut: output}, algo)
	if err == nil || !strings.Contains(err.Error(), "failed to write restore manifest") {
		t.Fatalf("expected backup failure, got %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output should not be written after backup failure; stat error: %v", err)
	}
}

func TestViewOptionsFollowsNoAutoMark(t *testing.T) {
	tests := []struct {
		name string
		opts commandOptions
		want bool
	}{
		{name: "auto-mark by default", opts: commandOptions{}, want: false},
		{name: "--no-auto-mark leaves files unmarked", opts: commandOptions{noAutoMark: true}, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := viewOptions(tc.opts).SkipAutoMark; got != tc.want {
				t.Fatalf("SkipAutoMark = %v, want %v", got, tc.want)
			}
		})
	}
}
