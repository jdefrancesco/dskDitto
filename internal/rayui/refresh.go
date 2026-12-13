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
	paths := dupview.PendingPaths(a.results.Groups)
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
	result, message := dupview.Refresh(a.results.Groups, done.check, a.results.MinDuplicates)
	if message != "" {
		a.results.Result = message
	}
	if result.MissingFiles == 0 {
		return
	}

	cursorAnchor := dupview.AnchorRow(a.results.Groups, a.rowAt(a.cursor))
	infoAnchor := dupview.AnchorRow(a.results.Groups, dupview.Row{Group: a.lastGroupIdx, File: -1})
	a.results.Groups = result.Groups
	a.rebuildVisibleNodes()
	a.lastGroupIdx = infoAnchor.GroupIn(a.results.Groups)
	if row := cursorAnchor.RowIn(a.results.Groups, a.rows()); row >= 0 {
		a.cursor = row
	} else {
		a.cursor = clamp(a.cursor, 0, max(len(a.visible)-1, 0))
	}
	a.adjustScroll()
}

// rowAt describes visible row i for dupview, or no row when i is out of range.
func (a *app) rowAt(i int) dupview.Row {
	if i < 0 || i >= len(a.visible) {
		return dupview.Row{Group: -1, File: -1}
	}
	return toRow(a.visible[i])
}

// rows describes every visible row for dupview.
func (a *app) rows() []dupview.Row {
	rows := make([]dupview.Row, len(a.visible))
	for i, ref := range a.visible {
		rows[i] = toRow(ref)
	}
	return rows
}

func toRow(ref nodeRef) dupview.Row {
	if ref.typ == nodeGroup {
		return dupview.Row{Group: ref.group, File: -1}
	}
	return dupview.Row{Group: ref.group, File: ref.file}
}
