//go:build gui && cgo

package rayui

import (
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

// refreshDone carries the result of a background check for listed files
// that no longer exist.
type refreshDone struct {
	check dupview.RefreshCheck
}

// autoRefresh re-checks the list on a timer, so files removed elsewhere drop
// out even while the window keeps focus. When a confirmation is open or a
// check is already running it waits for the next turn.
func (a *app) autoRefresh(now time.Time) {
	if now.Before(a.nextAutoRefresh) {
		return
	}
	a.nextAutoRefresh = now.Add(dupview.NextAutoRefresh(a.lastCheckTook))
	if a.mode == modeTree {
		a.startRefresh(false)
	}
}

// noteFocus starts a refresh when the window regains focus, since that is
// when files may have been removed elsewhere.
func (a *app) noteFocus(focused bool) {
	if focused && !a.focused {
		a.startRefresh(false)
	}
	a.focused = focused
}

// startRefresh re-checks the listed files in a goroutine. It only reads paths
// copied here; the frame loop picks up the result through pollRefresh.
// manual marks a refresh the user asked for, which always reports back. A
// refresh asked for during a confirmation waits until it closes.
func (a *app) startRefresh(manual bool) {
	if a.mode != modeTree {
		a.refreshPending = true
		return
	}
	if a.refreshDone != nil {
		return
	}
	paths := dupview.PendingPaths(a.list.Groups)
	done := make(chan refreshDone, 1)
	a.refreshDone = done
	go func() {
		done <- refreshDone{check: dupview.CheckFiles(paths, manual)}
	}()
}

// pollRefresh applies a finished refresh without blocking the frame, and
// starts one that waited for a confirmation to close.
func (a *app) pollRefresh() {
	if a.refreshPending && a.mode == modeTree {
		a.refreshPending = false
		a.startRefresh(false)
	}
	if a.refreshDone == nil {
		return
	}
	select {
	case done := <-a.refreshDone:
		a.applyRefresh(done)
	default:
	}
}

// applyRefresh takes the missing files out of the list and keeps the cursor
// on the row it was on, when that row is still listed.
func (a *app) applyRefresh(done refreshDone) {
	a.refreshDone = nil
	a.lastCheckTook = done.check.Took
	a.list.ApplyRefresh(done.check)
}
