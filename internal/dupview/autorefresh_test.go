package dupview

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNextAutoRefresh(t *testing.T) {
	tests := []struct {
		name      string
		lastCheck time.Duration
		want      time.Duration
	}{
		{"before any check", 0, MinAutoRefreshInterval},
		{"quick check waits the minimum", 50 * time.Millisecond, MinAutoRefreshInterval},
		{"check at the threshold", MinAutoRefreshInterval / autoRefreshCostFactor, MinAutoRefreshInterval},
		{"slow check waits ten times as long", 2 * time.Second, 20 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextAutoRefresh(tt.lastCheck); got != tt.want {
				t.Fatalf("NextAutoRefresh(%v) = %v, want %v", tt.lastCheck, got, tt.want)
			}
		})
	}
}

func TestCheckFilesRecordsHowLongItTook(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gone")

	check := CheckFiles([]string{path}, false)

	if check.Took <= 0 {
		t.Fatalf("Took = %v, want a positive duration", check.Took)
	}
}
