package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

// refreshDoneMsg carries the result of a background check for listed files
// that no longer exist.
type refreshDoneMsg struct {
	check dupview.RefreshCheck
}

// autoRefreshMsg says it is time for the next automatic re-check.
type autoRefreshMsg struct{}

// scheduleAutoRefresh sends autoRefreshMsg after a wait that grows with how
// long the last check took.
func (m *model) scheduleAutoRefresh() tea.Cmd {
	return tea.Tick(dupview.NextAutoRefresh(m.lastCheckTook), func(time.Time) tea.Msg {
		return autoRefreshMsg{}
	})
}

// autoRefresh re-checks the list so files removed elsewhere drop out on
// their own. It does nothing while the help or a confirmation is shown, or
// while a check is already running; the next tick tries again.
func (m *model) autoRefresh() tea.Cmd {
	if m.mode != modeTree {
		return nil
	}
	return m.startRefresh(false)
}

// startRefresh begins re-checking the listed files in the background. The
// check only reads paths copied here, so it never touches the model.
// manual marks a refresh the user asked for, which always reports back. A
// refresh asked for while the help or a confirmation is open waits until the
// list is shown again.
func (m *model) startRefresh(manual bool) tea.Cmd {
	if m.mode != modeTree {
		m.refreshPending = true
		return nil
	}
	if m.refreshing {
		return nil
	}
	m.refreshing = true
	paths := dupview.PendingPaths(m.list.Groups)
	return func() tea.Msg {
		return refreshDoneMsg{check: dupview.CheckFiles(paths, manual)}
	}
}

// returnToTree closes the help or confirmation and brings the list up to
// date: the scroll position, in case the window was resized meanwhile, and
// any refresh that waited for the list.
func (m *model) returnToTree() tea.Cmd {
	m.mode = modeTree
	m.list.KeepCursorVisible()
	if !m.refreshPending {
		return nil
	}
	m.refreshPending = false
	return m.startRefresh(false)
}

// applyRefresh takes the missing files out of the list and keeps the cursor
// on the row it was on, when that row is still listed.
func (m *model) applyRefresh(msg refreshDoneMsg) {
	m.refreshing = false
	m.lastCheckTook = msg.check.Took
	m.list.ApplyRefresh(msg.check)
}
