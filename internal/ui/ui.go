package ui

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
	"github.com/jdefrancesco/dskDitto/pkg/utils"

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

type nodeType int

const (
	nodeGroup nodeType = iota
	nodeFile
)

type fileStatus = dupview.FileStatus

const (
	fileStatusPending   = dupview.FileStatusPending
	fileStatusDeleted   = dupview.FileStatusDeleted
	fileStatusLinked    = dupview.FileStatusLinked
	fileStatusReflinked = dupview.FileStatusReflinked
	fileStatusError     = dupview.FileStatusError
	fileStatusSkipped   = dupview.FileStatusSkipped
)

type confirmAction = dupview.Action

const (
	confirmDelete  = dupview.ActionDelete
	confirmLink    = dupview.ActionLink
	confirmReflink = dupview.ActionReflink
)

type fileEntry = dupview.FileEntry

type sortMode = dupview.SortMode

const (
	sortByTotalSize = dupview.SortByTotalSize
	sortByCount     = dupview.SortByCount
	sortByPath      = sortMode(dupview.SortModeCount)
)

const sortModeCount = dupview.SortModeCount + 1

type duplicateGroup = dupview.Group

type nodeRef struct {
	// typ tracks the classification of the current node within the UI layer.
	typ   nodeType
	group int
	file  int
}

// model struct for Bubble Tea. This core structure
// holds bulk of what is needed to render TUI.
// See Bubble Tea github page for tutorial.
type model struct {
	groups        []*duplicateGroup
	sortMode      sortMode
	visible       []nodeRef
	cursor        int
	scroll        int
	minDuplicates uint

	// double-click tracking
	lastClickIdx int
	lastClickAt  time.Time
	// Sticky group info tracking: last group header cursor was on.
	lastGroupIdx int

	mode   viewMode
	action confirmAction

	confirmCode  string
	confirmInput string
	confirmError string

	deleteResult string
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
	shared := dupview.New(dMap, viewOptions)
	m := &model{
		mode:          modeTree,
		groups:        shared.Groups,
		sortMode:      shared.SortMode,
		minDuplicates: shared.MinDuplicates,
		lastGroupIdx:  -1,
		applyOptions:  applyOptions,
	}

	m.rebuildVisibleNodes()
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
		m.adjustScroll()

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
		m.moveCursor(-1)

	case "down", "j":
		m.moveCursor(1)

	case "left", "h":
		m.collapseCurrentGroup()

	case "right", "l":
		m.expandCurrentGroup()

	case "c", "C":
		m.setAllGroupsExpanded(false)

	case "o", "O":
		m.setAllGroupsExpanded(true)

	case "pgup":
		m.pageMove(-1)

	case "pgdown", "pgdn":
		m.pageMove(1)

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
		m.toggleCurrentGroup()

	// m and space bar mark the row under the cursor, then step forward so a
	// run of files or groups can be marked with repeated presses.
	case "m", " ":
		m.toggleMarkAtCursor()

	case "d":
		m.startConfirmationPrompt(confirmDelete)

	case "L":
		m.startConfirmationPrompt(confirmLink)

	case "R":
		m.startConfirmationPrompt(confirmReflink)

	case "1":
		m.setSortMode(sortByTotalSize)

	case "2":
		m.setSortMode(sortByCount)

	case "3":
		m.setSortMode(sortByPath)

	case "s", "S":
		m.cycleSortMode()
	}

	// Also catch PageUp/PageDown by key type for wider terminal support.
	switch msg.Type {

	case tea.KeyPgUp:
		m.pageMove(-1)

	case tea.KeyPgDown:
		m.pageMove(1)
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
			m.moveCursor(-3)
			return m, nil
		case tea.MouseButtonWheelDown:
			m.moveCursor(3)
			return m, nil
		case tea.MouseButtonLeft:
			// Map Y position to list row; the list starts on the first line.
			row := msg.Y
			if row >= 0 && row < m.listAreaHeight() {
				idx := m.scroll + row
				if idx >= 0 && idx < len(m.visible) {
					// Detect double-click on the same row within a short threshold
					const dbl = 350 * time.Millisecond
					now := time.Now()
					if idx == m.lastClickIdx && now.Sub(m.lastClickAt) <= dbl {
						// Double-click: toggle group if clicking on a group header
						ref := m.visible[idx]
						if ref.typ == nodeGroup {
							// Keep cursor on the group and toggle expansion
							m.cursor = idx
							m.toggleCurrentGroup()
						}
						// Reset to avoid repeated toggles on subsequent events
						m.lastClickIdx = -1
						m.lastClickAt = time.Time{}
					} else {
						// Single click: move cursor and record for potential double-click
						m.cursor = idx
						m.adjustScroll()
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
			if isAlphaNumeric(r) {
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

	if len(m.visible) == 0 {
		lines = append(lines, emptyStateStyle.Render("No duplicate groups found. Press q to exit."))
	} else {
		// Render only the portion of the list that fits in the viewport.
		start := max(m.scroll, 0)
		end := min(start+listHeight, len(m.visible))
		for i := start; i < end; i++ {
			lines = append(lines, m.renderNodeLine(m.visible[i], i == m.cursor))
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
	case confirmLink:
		title = "Confirm Symlink Conversion"
		verb = "convert to symlinks"
	case confirmReflink:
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

// moveCursor moves the indicator on the left of the listed items.
func (m *model) moveCursor(delta int) {
	if len(m.visible) == 0 {
		m.cursor = 0
		return
	}

	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	m.adjustScroll()
}

// pageMove moves the cursor up or down by one viewport height and adjusts scroll.
func (m *model) pageMove(direction int) {
	if len(m.visible) == 0 {
		return
	}
	amount := max(m.listAreaHeight(), 1)
	if direction < 0 {
		m.cursor -= amount
	} else {
		m.cursor += amount
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	m.adjustScroll()
}

// halfPageMove moves the cursor by half the viewport height.
// Ctrl+D/U will let the user navigate by half page up or down.
func (m *model) halfPageMove(direction int) {
	if len(m.visible) == 0 {
		return
	}
	amount := max(m.listAreaHeight()/2, 1)
	if direction < 0 {
		m.cursor -= amount
	} else {
		m.cursor += amount
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	m.adjustScroll()
}

func (m *model) currentNode() *nodeRef {
	if len(m.visible) == 0 || m.cursor < 0 || m.cursor >= len(m.visible) {
		return nil
	}
	return &m.visible[m.cursor]
}

// collapseCurrentGroup collapses the currently selected group node,
// ensuring its expanded state is false and refreshing the visible node list when needed.
func (m *model) collapseCurrentGroup() {
	node := m.currentNode()
	if node == nil || node.typ != nodeGroup {
		return
	}
	group := m.groups[node.group]
	if group.Expanded {
		group.Expanded = false
		m.rebuildVisibleNodes()
	}
}

// expandCurrentGroup marks the currently selected group as expanded.
func (m *model) expandCurrentGroup() {
	node := m.currentNode()
	if node == nil || node.typ != nodeGroup {
		return
	}
	group := m.groups[node.group]
	if !group.Expanded {
		group.Expanded = true
		m.rebuildVisibleNodes()
	}
}

// toggleCurrentGroup toggles between collapsed and expanded view.
func (m *model) toggleCurrentGroup() {
	node := m.currentNode()
	if node == nil || node.typ != nodeGroup {
		return
	}
	group := m.groups[node.group]
	group.Expanded = !group.Expanded
	m.rebuildVisibleNodes()
}

func (m *model) setAllGroupsExpanded(expanded bool) {
	changed := false
	for _, group := range m.groups {
		if group.Expanded == expanded {
			continue
		}
		group.Expanded = expanded
		changed = true
	}
	if changed {
		m.rebuildVisibleNodes()
	}
}

// similarGroupNote explains why m does nothing on a group of similar files.
const similarGroupNote = "Similar files are not interchangeable; mark them one at a time."

// toggleMarkAtCursor toggles the row under the cursor. A file row moves on to
// the next row; a group row moves on to the next group.
func (m *model) toggleMarkAtCursor() {
	node := m.currentNode()
	if node == nil {
		return
	}
	if node.typ == nodeGroup {
		if m.toggleCurrentGroupMarks() {
			m.moveToNextGroup()
		}
		return
	}
	if m.toggleCurrentFileMark() {
		m.moveCursor(1)
	}
}

// toggleCurrentGroupMarks switches the group under the cursor between
// keeping every copy and keeping one, and reports whether anything changed.
func (m *model) toggleCurrentGroupMarks() bool {
	node := m.currentNode()
	if node == nil || node.typ != nodeGroup {
		return false
	}
	group := m.groups[node.group]
	if !dupview.ToggleGroup(group) {
		if group.MatchInfo.Type == dmap.MatchFuzzy {
			m.deleteResult = similarGroupNote
		}
		return false
	}
	m.deleteResult = ""
	return true
}

// moveToNextGroup moves the cursor to the next group row, if there is one.
func (m *model) moveToNextGroup() {
	for i := m.cursor + 1; i < len(m.visible); i++ {
		if m.visible[i].typ == nodeGroup {
			m.cursor = i
			m.adjustScroll()
			return
		}
	}
}

// toggleCurrentFileMark flips the mark on the file under the cursor and reports
// whether anything changed. Group rows and deleted files are left alone.
func (m *model) toggleCurrentFileMark() bool {
	node := m.currentNode()
	if node == nil || node.typ != nodeFile {
		return false
	}

	entry := m.groups[node.group].Files[node.file]
	if entry.Status == fileStatusDeleted {
		return false
	}

	entry.Marked = !entry.Marked
	m.deleteResult = ""
	return true
}

// markAllFiles marks every copy except one in each group.
func (m *model) markAllFiles() {
	dupview.MarkDuplicates(m.groups)
	m.deleteResult = ""
}

// unmarkAllFiles clears the marked flag for every file.
func (m *model) unmarkAllFiles() {
	dupview.UnmarkAll(m.groups)
	m.deleteResult = ""
}

// startConfirmationPrompt is modal window to tell user what is about to happen
// and asking them to confirm moving forward with file removal
func (m *model) startConfirmationPrompt(action confirmAction) {
	if m.countMarked() == 0 {
		return
	}
	m.action = action
	if m.applyOptions.SkipConfirm {
		m.processConfirmedAction()
		return
	}
	m.confirmCode = GenConfirmationCode()
	m.confirmInput = ""
	m.confirmError = ""
	m.deleteResult = ""
	m.mode = modeConfirm
}

func (m *model) processConfirmedAction() {
	switch m.action {
	case confirmLink:
		m.processLinking()
	case confirmReflink:
		m.processReflink()
	default:
		m.processDeletion()
	}
}

// processDeletion actually removes the duplicate files.
// TODO: Factor out logic that removes file.
func (m *model) processDeletion() {
	m.mode = modeTree
	m.confirmInput = ""
	m.confirmError = ""
	result, err := dupview.ApplyMarked(m.groups, dupview.ActionDelete, m.applyOptions)
	if err != nil {
		m.deleteResult = err.Error()
		return
	}
	m.deleteResult = result
}

func (m *model) processLinking() {
	m.mode = modeTree
	m.confirmInput = ""
	m.confirmError = ""
	result, err := dupview.ApplyMarked(m.groups, dupview.ActionLink, m.applyOptions)
	if err != nil {
		m.deleteResult = err.Error()
		return
	}
	m.deleteResult = result
}

func (m *model) processReflink() {
	m.mode = modeTree
	m.confirmInput = ""
	m.confirmError = ""
	result, err := dupview.ApplyMarked(m.groups, dupview.ActionReflink, m.applyOptions)
	if err != nil {
		m.deleteResult = err.Error()
		return
	}
	m.deleteResult = result
}

// markedEntries return a slice of files selected (marked) for removal.
func (m *model) markedEntries() []*fileEntry {
	return dupview.MarkedEntries(m.groups)
}

func (m *model) countMarked() int {
	return dupview.CountMarked(m.groups)
}

// rebuildVisibleNodes regenerates the flattened list of UI nodes currently selected.
// It also clamps the cursor/scroll state to valid bounds and ensures the cursor
// always remains visible.
func (m *model) rebuildVisibleNodes() {
	m.visible = m.visible[:0]
	for gi, group := range m.groups {
		m.visible = append(m.visible, nodeRef{typ: nodeGroup, group: gi})
		if group.Expanded {
			for fi := range group.Files {
				m.visible = append(m.visible, nodeRef{typ: nodeFile, group: gi, file: fi})
			}
		}
	}
	if len(m.visible) == 0 {
		m.cursor = 0
		m.scroll = 0
		m.lastGroupIdx = -1
		return
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.adjustScroll()
}

// renderNodeLine renders the visual line for the provided node reference, applying the appropriate
// cursor state, group or file styling, truncation, and status formatting based on the available width
// and whether the node is currently selected.
func (m *model) renderNodeLine(ref nodeRef, selected bool) string {
	cursor := cursorInactiveStyle.Render("  ")
	if selected {
		cursor = cursorActiveStyle.Render("▸ ")
	}

	var content string
	width := m.effectiveWidth()
	avail := width - lipgloss.Width(cursor)
	switch ref.typ {
	case nodeGroup:
		group := m.groups[ref.group]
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

	case nodeFile:
		entry := m.groups[ref.group].Files[ref.file]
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
func formatFileStatus(entry *fileEntry, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	switch entry.Status {
	case fileStatusDeleted:
		text := "DELETED"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case fileStatusLinked:
		text := "LINKED"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case fileStatusReflinked:
		text := "REFLINK"
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + statusDeletedStyle.Render(text)
	case fileStatusSkipped:
		text := "SKIPPED: " + entry.Message
		if runewidth.StringWidth(text) > maxWidth {
			text = runewidth.Truncate(text, maxWidth, "…")
		}
		return " " + resultStyle.Render(text)
	case fileStatusError:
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

// adjustScroll ensures the scroll offset keeps the cursor within the viewport
// and clamps both cursor and scroll to valid ranges.
// TODO: Refactor to use min/max
func (m *model) adjustScroll() {
	if len(m.visible) == 0 || m.mode != modeTree {
		m.scroll = 0
		return
	}
	contentH := max(m.listAreaHeight(), 1)

	// Clamp cursor to valid range.
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}

	// Clamp scroll to [0, maxScroll].
	maxScroll := max(len(m.visible)-contentH, 0)
	if m.scroll < 0 {
		m.scroll = 0
	}
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}

	// Ensure cursor is visible inside [scroll, scroll+contentH-1].
	if m.cursor < m.scroll {
		m.scroll = m.cursor
	} else if m.cursor >= m.scroll+contentH {
		m.scroll = max(m.cursor-contentH+1, 0)
		m.scroll = min(m.scroll, maxScroll)
	}

	m.recordGroupFocus()
}

func (m *model) setSortMode(mode sortMode) {
	if mode < 0 || int(mode) >= sortModeCount {
		return
	}
	if m.sortMode == mode {
		return
	}
	m.sortMode = mode
	m.sortGroups()
	m.rebuildVisibleNodes()
}

func (m *model) cycleSortMode() {
	next := sortMode((int(m.sortMode) + 1) % sortModeCount)
	m.setSortMode(next)
}

func (m *model) sortGroups() {
	if m.sortMode < 0 || int(m.sortMode) >= sortModeCount {
		m.sortMode = sortByTotalSize
	}
	if m.sortMode == sortByPath {
		sortGroupsByPath(m.groups)
		return
	}
	dupview.SortGroups(m.groups, m.sortMode)
}

func sortGroupsByPath(groups []*duplicateGroup) {
	sort.SliceStable(groups, func(i, j int) bool {
		left := groupPathSortKey(groups[i])
		right := groupPathSortKey(groups[j])
		if left == right {
			return groups[i].Title < groups[j].Title
		}
		return left < right
	})
}

func groupPathSortKey(group *duplicateGroup) string {
	if group == nil || len(group.Files) == 0 {
		return ""
	}
	key := ""
	for _, entry := range group.Files {
		if entry == nil || entry.Path == "" {
			continue
		}
		path := strings.ToLower(entry.Path)
		if key == "" || path < key {
			key = path
		}
	}
	return key
}

func (m *model) recordGroupFocus() {
	node := m.currentNode()
	if node == nil || node.typ != nodeGroup {
		return
	}
	if node.group < 0 || node.group >= len(m.groups) {
		return
	}
	m.lastGroupIdx = node.group
}

func (m *model) hasSelectedGroupInfo() bool {
	return m.lastGroupIdx >= 0 && m.lastGroupIdx < len(m.groups)
}

func (m *model) selectedGroupInfoLine() string {
	if !m.hasSelectedGroupInfo() {
		return ""
	}
	group := m.groups[m.lastGroupIdx]
	if group == nil {
		return ""
	}
	count := len(group.Files)
	if count == 0 {
		return ""
	}
	prefix := fmt.Sprintf("Selected group: %d files • Total size: ", count)
	size := utils.DisplaySize(group.TotalSz)
	// Make the size pop using an existing bold highlight style.
	return footerStyle.Render(prefix) + confirmCodeStyle.Render(size)
}

func estimateGroupTotalSize(files []string) uint64 {
	return dupview.EstimateGroupTotalSize(nil, files)
}

// formatGroupTitle builds the label for a digest-based group: a short hash prefix, the file count, and the total size.
func formatGroupTitle(hash dmap.Digest, count int, totalSize uint64) string {
	return dupview.FormatGroupTitle(hash, dmap.MatchInfo{Type: dmap.MatchContent, Key: fmt.Sprintf("%x", hash)}, count, totalSize)
}

// autoMarkGroup marks all but one in the duplicate group. For UX, assumes users will want
// to probably keep at least one of the files.
func autoMarkGroup(group *duplicateGroup) {
	dupview.AutoMarkGroup(group)
}

func isAlphaNumeric(r rune) bool {
	return dupview.IsAlphaNumeric(r)
}

// GenConfirmationCode generates a random alphanumeric confirmation code.
func GenConfirmationCode() string {
	return dupview.GenConfirmationCode()
}
