//go:build gui && cgo

package rayui

import (
	"os"
	"testing"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

func TestAutoRefreshWaitsUntilItIsDue(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	now := time.Now()
	a.nextAutoRefresh = now.Add(time.Second)

	a.autoRefresh(now)

	if a.refreshDone != nil {
		t.Fatalf("expected no refresh before it is due")
	}
}

func TestAutoRefreshDropsFilesRemovedElsewhere(t *testing.T) {
	paths := writeTestFiles(t, "a1", "a2", "a3")
	a := newMarkTestApp([]*dupview.Group{testGroup(1, paths...)})
	a.results.MinDuplicates = 2
	if err := os.Remove(paths[2]); err != nil {
		t.Fatalf("remove: %v", err)
	}
	now := time.Now()

	a.autoRefresh(now)
	finishRefresh(t, a)

	if len(a.results.Groups) != 1 || len(a.results.Groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files left, got %+v", a.results.Groups)
	}
	if want := now.Add(dupview.MinAutoRefreshInterval); !a.nextAutoRefresh.Equal(want) {
		t.Fatalf("next automatic refresh at %v, want %v", a.nextAutoRefresh, want)
	}
}

func TestAutoRefreshWaitsForTheConfirmationToClose(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	a.mode = modeConfirm

	a.autoRefresh(time.Now())

	if a.refreshDone != nil || a.refreshPending {
		t.Fatalf("expected no refresh, now or queued, while the confirmation is open")
	}
}

func TestAutoRefreshSpacesOutSlowChecks(t *testing.T) {
	a := newMarkTestApp([]*dupview.Group{testGroup(1, "/a", "/b")})
	a.applyRefresh(refreshDone{check: dupview.RefreshCheck{Took: 2 * time.Second}})
	now := time.Now()

	a.autoRefresh(now)

	if want := now.Add(dupview.NextAutoRefresh(2 * time.Second)); !a.nextAutoRefresh.Equal(want) {
		t.Fatalf("next automatic refresh at %v, want %v", a.nextAutoRefresh, want)
	}
	finishRefresh(t, a)
}
