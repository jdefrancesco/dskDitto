package main

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pterm/pterm"
)

func TestStatusMessagesGoToStderr(t *testing.T) {
	for name, writer := range map[string]any{
		"info":    infoMsg.Writer,
		"success": successMsg.Writer,
		"error":   errorMsg.Writer,
		"warning": warnMsg.Writer,
	} {
		// Compare descriptors, not os.Stderr: go test -json points os.Stderr
		// at stdout while the printers keep the real stderr.
		file, ok := writer.(*os.File)
		if !ok || file.Fd() != uintptr(syscall.Stderr) {
			t.Fatalf("%s messages should go to stderr", name)
		}
	}
}

func TestShowHeaderWritesToTheGivenWriter(t *testing.T) {
	var out bytes.Buffer

	showHeader(&out, true)

	if out.Len() == 0 {
		t.Fatalf("expected the banner to be written")
	}
}

func TestScanSummaryWanted(t *testing.T) {
	tests := []struct {
		name string
		opts commandOptions
		want bool
	}{
		{name: "quiet by default", opts: commandOptions{}, want: false},
		{name: "--stats", opts: commandOptions{stats: true}, want: true},
		{name: "--time-only", opts: commandOptions{timeOnly: true}, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := scanSummaryWanted(tc.opts); got != tc.want {
				t.Fatalf("scanSummaryWanted = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWriteScanSummary(t *testing.T) {
	var out bytes.Buffer
	stats := scanStats{scannedFiles: 466, sampledFiles: 153, fullHashedFiles: 48, duration: 10 * time.Millisecond}

	writeScanSummary(&out, stats, false, false)

	summary := pterm.RemoveColorFromString(out.String())
	if !strings.Contains(summary, "Scanned 466 files") || !strings.Contains(summary, "10ms") {
		t.Fatalf("unexpected summary %q", summary)
	}
}

func TestProgressIsSilentWhenNotATerminal(t *testing.T) {
	var out bytes.Buffer

	progress := startProgress(&out, false)
	progress.update("Scanned 10 files...")
	progress.stop()

	if out.Len() != 0 {
		t.Fatalf("expected no progress output off a terminal, got %q", out.String())
	}
}

func TestProgressIsRemovedWhenDone(t *testing.T) {
	var out bytes.Buffer

	progress := startProgress(&out, true)
	progress.update("Scanned 10 files...")
	progress.stop()

	if strings.Contains(lastLine(out.String()), "Scanned") {
		t.Fatalf("expected the progress line to be cleared, got %q", out.String())
	}
}

// lastLine returns what is left on the terminal's last line after carriage
// returns and line clears.
func lastLine(s string) string {
	lines := strings.Split(s, "\n")
	last := lines[len(lines)-1]
	if i := strings.LastIndexAny(last, "\r"); i >= 0 {
		last = last[i+1:]
	}
	return strings.ReplaceAll(last, "\x1b[K", "")
}

func TestIsTerminalIsFalseForAFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("close file: %v", err)
		}
	}()

	if isTerminal(f) {
		t.Fatalf("expected a regular file not to count as a terminal")
	}
}
