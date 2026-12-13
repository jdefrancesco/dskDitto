package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	runewidth "github.com/mattn/go-runewidth"
)

// LaunchTUI builds and runs the Bubble Tea program that visualizes duplicate files.
func LaunchTUI(dMap *dmap.Dmap, viewOptions dupview.Options, applyOptions dupview.ApplyOptions) {
	if dMap == nil {
		dsklog.Dlogger.Warn("nil duplicate map supplied to LaunchTUI")
		return
	}

	program := tea.NewProgram(newModel(dMap, viewOptions, applyOptions), tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithReportFocus())
	setCurrentProgram(program)
	defer clearCurrentProgram(program)

	if _, err := program.Run(); err != nil {
		panic(err)
	}
}

// StopTUI signals the currently running Bubble Tea program (if any) to quit.
func StopTUI() {
	programMu.Lock()
	defer programMu.Unlock()
	if currentProgram != nil {
		currentProgram.Quit()
	}
}

var (
	programMu      sync.Mutex
	currentProgram *tea.Program
)

func setCurrentProgram(p *tea.Program) {
	programMu.Lock()
	defer programMu.Unlock()
	currentProgram = p
}

func clearCurrentProgram(p *tea.Program) {
	programMu.Lock()
	defer programMu.Unlock()
	if currentProgram == p {
		currentProgram = nil
	}
}

type viewMode int

const (
	modeTree viewMode = iota
	modeConfirm
	modeHelp
)

// model struct for Bubble Tea. This core structure
// holds bulk of what is needed to render TUI.
// See Bubble Tea github page for tutorial.
type model struct {
	// list holds the groups, the rows on show, the cursor and the result
	// line; the GUI shares the same code.
	list *dupview.List

	// double-click tracking
	lastClickIdx int
	lastClickAt  time.Time

	mode   viewMode
	action dupview.Action

	confirmCode  string
	confirmInput string
	confirmError string

	applyOptions dupview.ApplyOptions

	// refreshing is set while a background check for vanished files runs.
	refreshing bool
	// refreshPending is set when a refresh was asked for while the help or a
	// confirmation was open; it runs when the list is shown again.
	refreshPending bool
	// lastCheckTook is how long the last re-check ran; it spaces out the
	// automatic ones.
	lastCheckTook time.Duration

	width  int
	height int
}

var _ tea.Model = (*model)(nil)

// newModel constructs a model initialized with duplicate groups derived from the provided dmap,
// filtering out groups below the minimum duplicate threshold, preparing file entries, and
// rebuilding the visible UI nodes before returning the result.
func newModel(dMap *dmap.Dmap, viewOptions dupview.Options, applyOptions dupview.ApplyOptions) *model {
	m := &model{mode: modeTree, applyOptions: applyOptions}
	m.list = dupview.NewList(dupview.New(dMap, viewOptions), m.listAreaHeight)
	return m
}

func (m *model) Init() tea.Cmd {
	return m.scheduleAutoRefresh()
}

// Update our Bubble Tea view. Handle key presses and mouse
// activity as well.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch m.mode {
		case modeConfirm:
			return m.handleConfirmKeys(msg)
		case modeHelp:
			return m.handleHelpKeys(msg)
		}
		return m.handleTreeKeys(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.KeepCursorVisible()

	// Coming back to the terminal is when files may have been removed
	// elsewhere, so re-check the list.
	case tea.FocusMsg:
		return m, m.startRefresh(false)

	// Not every terminal reports focus, so the list is also re-checked on a
	// timer.
	case autoRefreshMsg:
		return m, tea.Batch(m.autoRefresh(), m.scheduleAutoRefresh())

	case refreshDoneMsg:
		m.applyRefresh(msg)
	}

	return m, nil
}

// View is a primary method used by Bubble Tea. Similiar to MVC.
func (m *model) View() string {
	// Modal window that pops up when user triggers file removal
	// process.
	if m.mode == modeConfirm {
		return m.renderConfirmView()
	}
	if m.mode == modeHelp {
		return m.renderHelpView()
	}

	// Interactive tree view for viewing results and selecting course of action.
	return m.renderTreeView()
}

// handleTreeKeys allows user to navigate the TUI.
// It wraps the finer detail handling so we can keep our Update
// method clean. We provide some vim key binding too!
func (m *model) handleTreeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {

	// Prefer string-based matching for common keys.
	switch msg.String() {

	// Quit application
	case "ctrl+c", "esc", "q":
		return m, tea.Quit

	// Move cursor up with arrow and vim like binding
	case "up", "k":
		m.list.Move(-1)

	case "down", "j":
		m.list.Move(1)

	case "left", "h":
		m.list.CollapseCurrentGroup()

	case "right", "l":
		m.list.ExpandCurrentGroup()

	case "c", "C":
		m.list.SetAllExpanded(false)

	case "o", "O":
		m.list.SetAllExpanded(true)

	case "pgup":
		m.list.Page(-1)

	case "pgdown", "pgdn":
		m.list.Page(1)

	case "ctrl+u":
		m.halfPageMove(-1)

	case "ctrl+d":
		m.halfPageMove(1)

	case "a", "A", "ctrl+a":
		m.markAllFiles()

	case "u", "U":
		m.unmarkAllFiles()

	case "r":
		return m, m.startRefresh(true)

	case "?":
		m.mode = modeHelp

	case "enter":
		m.list.ToggleCurrentGroup()

	// m and space bar mark the row under the cursor, then step forward so a
	// run of files or groups can be marked with repeated presses.
	case "m", " ":
		m.list.ToggleMarkAndAdvance()

	case "d":
		m.startConfirmationPrompt(dupview.ActionDelete)

	case "L":
		m.startConfirmationPrompt(dupview.ActionLink)

	case "R":
		m.startConfirmationPrompt(dupview.ActionReflink)

	case "1":
		m.list.SetSortMode(dupview.SortByTotalSize)

	case "2":
		m.list.SetSortMode(dupview.SortByCount)

	case "3":
		m.list.SetSortMode(dupview.SortByPath)

	case "s", "S":
		m.list.CycleSortMode()
	}

	// Also catch PageUp/PageDown by key type for wider terminal support.
	switch msg.Type {

	case tea.KeyPgUp:
		m.list.Page(-1)

	case tea.KeyPgDown:
		m.list.Page(1)
	}

	return m, nil
}

// handleMouse supports scroll wheel and selecting a row by clicking.
// TODO: Refactor and remove any deprecated Bubble Tea types.
func (m *model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {

	if m.mode != modeTree {
		return m, nil
	}

	// Refactor later as some of these methods seem to be deprecated.
	switch msg.Action {
	case tea.MouseActionPress:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			// Scroll up a few lines per tick.
			m.list.Move(-3)
			return m, nil
		case tea.MouseButtonWheelDown:
			m.list.Move(3)
			return m, nil
		case tea.MouseButtonLeft:
			// Map Y position to list row; the list starts on the first line.
			row := msg.Y
			if row >= 0 && row < m.listAreaHeight() {
				idx := m.list.Scroll + row
				if idx >= 0 && idx < len(m.list.Rows) {
					// Detect double-click on the same row within a short threshold
					const dbl = 350 * time.Millisecond
					now := time.Now()
					if idx == m.lastClickIdx && now.Sub(m.lastClickAt) <= dbl {
						// Double-click: toggle group if clicking on a group header
						if m.list.Rows[idx].IsGroup() {
							// Keep cursor on the group and toggle expansion
							m.list.MoveTo(idx)
							m.list.ToggleCurrentGroup()
						}
						// Reset to avoid repeated toggles on subsequent events
						m.lastClickIdx = -1
						m.lastClickAt = time.Time{}
					} else {
						// Single click: move cursor and record for potential double-click
						m.list.MoveTo(idx)
						m.lastClickIdx = idx
						m.lastClickAt = now
					}
				}
			}
		}
	}

	return m, nil
}

// handleConfirmKeys ensures the user doesn't shoot themselves in the foot. The files will
// be removed only if they type the code correctly.
func (m *model) handleConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {

	switch msg.Type {

	case tea.KeyEsc:
		m.confirmError = ""
		m.confirmInput = ""
		return m, m.returnToTree()

	case tea.KeyEnter:
		if m.confirmInput == m.confirmCode {
			m.processConfirmedAction()
			return m, m.returnToTree()
		}
		m.confirmError = "Incorrect code. Try again."
		m.confirmInput = ""

	case tea.KeyBackspace:
		if len(m.confirmInput) > 0 {
			m.confirmInput = m.confirmInput[:len(m.confirmInput)-1]
		}

	case tea.KeyRunes:
		if len(m.confirmInput) >= len(m.confirmCode) {
			return m, nil
		}
		for _, r := range msg.Runes {
			if dupview.IsAlphaNumeric(r) {
				m.confirmInput += string(r)
			}
		}
	}

	return m, nil
}

// renderTreeView provides View with primary tree based TUI the user interacts with.
func (m *model) renderTreeView() string {
	width := m.effectiveWidth()
	listHeight := m.listAreaHeight()
	lines := make([]string, 0, listHeight+statusLineCount)

	if len(m.list.Rows) == 0 {
		lines = append(lines, emptyStateStyle.Render("No duplicate groups found. Press q to exit."))
	} else {
		// Render only the portion of the list that fits in the viewport.
		start := max(m.list.Scroll, 0)
		end := min(start+listHeight, len(m.list.Rows))
		for i := start; i < end; i++ {
			lines = append(lines, m.renderNodeLine(m.list.Rows[i], i == m.list.Cursor))
		}
	}
	// Pad the list so the status line stays on the bottom line.
	for len(lines) < listHeight {
		lines = append(lines, "")
	}

	lines = append(lines, m.statusLine(width))
	return strings.Join(lines, "\n")
}

// renderConfirmView is our modal box that prevents the user from "shooting themelves in the foot"
// In order to delete files they have selected, they must first enter small code. Dunno how far or useful
// this type of thing really is but it satisfies my OCD for time being.
func (m *model) renderConfirmView() string {
	width := m.effectiveWidth()
	title := "Confirm Deletion"
	verb := "delete"
	switch m.action {
	case dupview.ActionLink:
		title = "Confirm Symlink Conversion"
		verb = "convert to symlinks"
	case dupview.ActionReflink:
		title = "Confirm Reflink Conversion"
		verb = "convert to reflinks (copy-on-write clones)"
	}
	content := []string{
		titleStyle.Render(title),
		statusInfoStyle.Render(fmt.Sprintf("You are about to %s %d file(s).", verb, m.countMarked())),
		"",
		fmt.Sprintf("Confirmation code: %s", confirmCodeStyle.Render(m.confirmCode)),
		fmt.Sprintf("Your input: %s", confirmInputStyle.Render(m.confirmInput)),
	}

	if m.confirmError != "" {
		content = append(content, "", errorTextStyle.Render(m.confirmError))
	}

	content = append(content, "", footerStyle.Render("Enter confirms • Esc cancels"))
	panel := confirmPanelStyle.Width(min(width, 80)).Render(strings.Join(content, "\n"))
	renderWidth := max(width, lipgloss.Width(panel))
	return lipgloss.Place(renderWidth, lipgloss.Height(panel), lipgloss.Center, lipgloss.Center, panel)
}

// halfPageMove moves the cursor by half the viewport height.
// Ctrl+D/U will let the user navigate by half page up or down.
func (m *model) halfPageMove(direction int) {
	amount := max(m.list.PageRows()/2, 1)
	if direction < 0 {
		amount = -amount
	}
	m.list.Move(amount)
}

// markAllFiles marks every copy except one in each group.
func (m *model) markAllFiles() {
	dupview.MarkDuplicates(m.list.Groups)
	m.list.Result = ""
}

// unmarkAllFiles clears the marked flag for every file.
func (m *model) unmarkAllFiles() {
	dupview.UnmarkAll(m.list.Groups)
	m.list.Result = ""
}

// startConfirmationPrompt is modal window to tell user what is about to happen
// and asking them to confirm moving forward with file removal
func (m *model) startConfirmationPrompt(action dupview.Action) {
	if m.countMarked() == 0 {
		return
	}
	m.action = action
	if m.applyOptions.SkipConfirm {
		m.processConfirmedAction()
		return
	}
	m.confirmCode = dupview.GenConfirmationCode()
	m.confirmInput = ""
	m.confirmError = ""
	m.list.Result = ""
	m.mode = modeConfirm
}

// processConfirmedAction deletes, links or reflinks the marked files and
// shows what happened.
func (m *model) processConfirmedAction() {
	m.mode = modeTree
	m.confirmInput = ""
	m.confirmError = ""
	result, err := dupview.ApplyMarked(m.list.Groups, m.action, m.applyOptions)
	if err != nil {
		m.list.Result = err.Error()
		return
	}
	m.list.Result = result.Summary()
}

func (m *model) countMarked() int {
	return dupview.CountMarked(m.list.Groups)
}

// renderNodeLine renders the visual line for the provided node reference, applying the appropriate
// cursor state, group or file styling, truncation, and status formatting based on the available width
// and whether the node is currently selected.
func (m *model) renderNodeLine(row dupview.Row, selected bool) string {
	cursor := cursorInactiveStyle.Render("  ")
	if selected {
		cursor = cursorActiveStyle.Render("▸ ")
	}

	var content string
	width := m.effectiveWidth()
	avail := width - lipgloss.Width(cursor)
	if row.IsGroup() {
		group := m.list.Groups[row.Group]
		indicator := groupCollapsedStyle.Render("▸")
		if group.Expanded {
			indicator = groupStyle.Render("▾")
		}
		box := markBox(dupview.GroupHasMarks(group))
		// Truncate group title to avoid line wrapping.
		// Reserve room for the indicator, the box and the spaces between them.
		titleMax := max(avail-(lipgloss.Width(indicator)+lipgloss.Width(box)+2), 0)
		title := group.Title
		if runewidth.StringWidth(title) > titleMax {
			title = runewidth.Truncate(title, titleMax, "…")
		}
		body := lipgloss.JoinHorizontal(lipgloss.Left, indicator, " ", box, " ", groupStyle.Render(title))
		content = body
	} else {
		entry := m.list.Groups[row.Group].Files[row.File]
		mark := markBox(entry.Marked)
		// Add a bit of space between the checkbox and filename for readability.
		markStr := "  " + mark + "  "

		// First, estimate a status width budget as a third of available after mark.
		markW := lipgloss.Width(markStr)
		baseAvail := max(avail-markW, 1)
		// Make sure we have enough room to display "DELETED"
		statusBudget := max(baseAvail/3, 8)
		statusStr := formatFileStatus(entry, statusBudget)

		// Now compute remaining width for the path and recompute status if needed.
		used := lipgloss.Width(markStr) + lipgloss.Width(statusStr)
		pathMax := max(avail-used, 1)
		path := entry.Path
		kind := pathKindOf(entry.Path)
		// If this path is currently a symlink on disk, annotate it so the user
		// can distinguish converted duplicates.
		if kind == kindSymlink {
			path += " [symlink]"
		}
		if runewidth.StringWidth(path) > pathMax {
			path = runewidth.Truncate(path, pathMax, "…")
		}

		// Recompute status with the final remaining width after mark+path (in case status was too big).
		usedAfterPath := lipgloss.Width(markStr) + lipgloss.Width(path)
		rem := max(avail-usedAfterPath, 0)
		statusStr = formatFileStatus(entry, rem)
		body := lipgloss.JoinHorizontal(lipgloss.Left,
			markStr,
			renderPath(entry.Path, path, kind),
			statusStr,
		)
		content = body
	}

	line := lipgloss.JoinHorizontal(lipgloss.Left, cursor, content)
	return line
}

// markBox renders the check box shown on group and file rows.
func markBox(marked bool) string {
	if marked {
		return markedStyle.Render("■")
	}
	return unmarkedStyle.Render("□")
}

// After action is performed we cam update the status of file so the user
// can see what has actually happened.
func formatFileStatus(entry *dupview.FileEntry, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	switch entry.Status {
	case dupview.FileStatusDeleted:
		text := "DELETED"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case dupview.FileStatusLinked:
		text := "LINKED"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case dupview.FileStatusReflinked:
		text := "REFLINK"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case dupview.FileStatusSkipped:
		text := "SKIPPED: " + entry.Message
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + resultStyle.Render(text)
	case dupview.FileStatusError:
		text := "ERROR"
		if entry.Message != "" {
			text = "ERROR: " + entry.Message
		}
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusErrorStyle.Render(text)
	default:
		return ""
	}
}

// effectiveWidth returns the current terminal width, defaulting to 80 when
// the current width is non-positive.
func (m *model) effectiveWidth() int {
	if m.width <= 0 {
		return 80
	}
	return m.width
}
