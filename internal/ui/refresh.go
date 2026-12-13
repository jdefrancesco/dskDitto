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
	paths := dupview.PendingPaths(m.groups)
	return func() tea.Msg {
		return refreshDoneMsg{check: dupview.CheckFiles(paths, manual)}
	}
}

// returnToTree closes the help or confirmation and brings the list up to
// date: the scroll position, which is not kept while another view is shown,
// and any refresh that waited for the list.
func (m *model) returnToTree() tea.Cmd {
	m.mode = modeTree
	m.adjustScroll()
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
	result, message := dupview.Refresh(m.groups, msg.check, m.minDuplicates)
	if message != "" {
		m.deleteResult = message
	}
	if result.MissingFiles == 0 {
		return
	}

	cursorAnchor := dupview.AnchorRow(m.groups, m.rowAt(m.cursor))
	infoAnchor := dupview.AnchorRow(m.groups, dupview.Row{Group: m.lastGroupIdx, File: -1})
	m.groups = result.Groups
	m.rebuildVisibleNodes()
	m.lastGroupIdx = infoAnchor.GroupIn(m.groups)
	if row := cursorAnchor.RowIn(m.groups, m.rows()); row >= 0 {
		m.cursor = row
	}
	m.adjustScroll()
}

// rowAt describes visible row i for dupview, or no row when i is out of range.
func (m *model) rowAt(i int) dupview.Row {
	if i < 0 || i >= len(m.visible) {
		return dupview.Row{Group: -1, File: -1}
	}
	return toRow(m.visible[i])
}

// rows describes every visible row for dupview.
func (m *model) rows() []dupview.Row {
	rows := make([]dupview.Row, len(m.visible))
	for i, ref := range m.visible {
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
