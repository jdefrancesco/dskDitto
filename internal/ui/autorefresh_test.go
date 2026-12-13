package ui

import (
	"os"
	"testing"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

func TestInitSchedulesTheFirstAutomaticRefresh(t *testing.T) {
	m := &model{mode: modeTree}

	if cmd := m.Init(); cmd == nil {
		t.Fatalf("expected Init to schedule an automatic refresh")
	}
}

func TestAutoRefreshDropsFilesRemovedElsewhere(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2", "a3")
	m := &model{mode: modeTree, minDuplicates: 2, groups: []*dupview.Group{groupFor(1, paths...)}}
	m.rebuildVisibleNodes()
	if err := os.Remove(paths[2]); err != nil {
		t.Fatalf("remove: %v", err)
	}

	runRefresh(t, m, m.autoRefresh())

	if len(m.groups) != 1 || len(m.groups[0].Files) != 2 {
		t.Fatalf("expected one group with two files left, got %+v", m.groups)
	}
	if want := "1 file no longer exists."; m.deleteResult != want {
		t.Fatalf("result = %q, want %q", m.deleteResult, want)
	}
}

func TestAutoRefreshIsQuietWhenNothingChanged(t *testing.T) {
	paths := writeFiles(t, t.TempDir(), "a1", "a2")
	m := &model{mode: modeTree, deleteResult: "Deleted 1 file.", groups: []*dupview.Group{groupFor(1, paths...)}}
	m.rebuildVisibleNodes()

	runRefresh(t, m, m.autoRefresh())

	if m.deleteResult != "Deleted 1 file." {
		t.Fatalf("expected the previous result to stay, got %q", m.deleteResult)
	}
}

func TestAutoRefreshWaitsForTheListToBeShown(t *testing.T) {
	for _, mode := range []viewMode{modeHelp, modeConfirm} {
		m := &model{mode: mode, groups: []*dupview.Group{groupFor(1, "/a", "/b")}}

		if cmd := m.autoRefresh(); cmd != nil {
			t.Fatalf("mode %d: expected no refresh while the list is hidden", mode)
		}
		if m.refreshPending {
			t.Fatalf("mode %d: a timed refresh should not queue one for later", mode)
		}
	}
}

func TestAutoRefreshIsSkippedWhileACheckRuns(t *testing.T) {
	m := &model{mode: modeTree, refreshing: true, groups: []*dupview.Group{groupFor(1, "/a", "/b")}}

	if cmd := m.autoRefresh(); cmd != nil {
		t.Fatalf("expected no second check while one is running")
	}
}

func TestAutoRefreshTickAlwaysSchedulesTheNextOne(t *testing.T) {
	m := &model{mode: modeHelp}

	if _, cmd := m.Update(autoRefreshMsg{}); cmd == nil {
		t.Fatalf("expected the next automatic refresh to be scheduled")
	}
}

func TestRefreshRecordsHowLongTheCheckTook(t *testing.T) {
	m := &model{mode: modeTree, refreshing: true}
	took := 1500 * time.Millisecond

	m.Update(refreshDoneMsg{check: dupview.RefreshCheck{Took: took}})

	if m.lastCheckTook != took {
		t.Fatalf("lastCheckTook = %v, want %v", m.lastCheckTook, took)
	}
}
