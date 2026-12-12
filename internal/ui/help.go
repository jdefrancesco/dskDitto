package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	runewidth "github.com/mattn/go-runewidth"
)

const (
	// statusLineCount is the number of lines below the list.
	statusLineCount = 1
	// defaultTermHeight is assumed until the terminal reports its size.
	defaultTermHeight = 24
	// helpPanelMaxWidth keeps the help readable on wide terminals.
	helpPanelMaxWidth = 76
	statusSeparator   = " • "
	statusHints       = "m mark • d delete • ? help • q quit"
)

// helpEntry is one line of the help popup: the keys and what they do.
type helpEntry struct {
	keys string
	does string
}

var helpKeys = []helpEntry{
	{"↑ ↓  k j", "move"},
	{"pgup pgdn", "move a page (ctrl+u / ctrl+d: half a page)"},
	{"enter  ← →", "fold or unfold the group (also h / l)"},
	{"c / o", "fold all / unfold all"},
	{"m / space", "mark the file; on a group row, switch between keeping"},
	{"", "one copy and keeping every copy"},
	{"a", "keep one copy in every group and mark the rest"},
	{"u", "clear every mark"},
	{"r", "re-check the files, dropping ones removed elsewhere"},
	{"d", "delete the marked files"},
	{"L", "replace the marked files with symlinks"},
	{"R", "replace the marked files with reflinks (copy-on-write)"},
	{"?", "show or hide this help"},
	{"q / esc", "quit"},
}

var helpSortKeys = []helpEntry{
	{"1", "biggest groups first (total size)"},
	{"2", "most copies first"},
	{"3", "by each group's first file path, A to Z"},
	{"s", "next sort order"},
}

const helpFootnote = "At least one copy in each group is always kept."

// handleHelpKeys closes the help popup; ctrl+c still quits.
func (m *model) handleHelpKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "?", "q", "esc", "enter":
		return m, m.returnToTree()
	}
	return m, nil
}

// renderHelpView draws the help popup in the middle of the screen.
func (m *model) renderHelpView() string {
	width := m.effectiveWidth()
	content := []string{titleStyle.Render("Keys")}
	content = append(content, helpLines(helpKeys)...)
	panelWidth := min(width, helpPanelMaxWidth)
	rule := strings.Repeat("─", max(panelWidth-confirmPanelStyle.GetHorizontalPadding(), 1))
	content = append(content, dividerStyle.Render(rule), titleStyle.Render("Sort"))
	content = append(content, helpLines(helpSortKeys)...)
	content = append(content, "", footerStyle.Render(helpFootnote), footerStyle.Render("Press ? or esc to close."))

	panel := confirmPanelStyle.Width(panelWidth).Render(strings.Join(content, "\n"))
	renderWidth := max(width, lipgloss.Width(panel))
	return lipgloss.Place(renderWidth, max(m.height, lipgloss.Height(panel)), lipgloss.Center, lipgloss.Center, panel)
}

func helpLines(entries []helpEntry) []string {
	keyWidth := 0
	for _, entry := range entries {
		keyWidth = max(keyWidth, runewidth.StringWidth(entry.keys))
	}
	lines := make([]string, len(entries))
	for i, entry := range entries {
		keys := runewidth.FillRight(entry.keys, keyWidth)
		lines[i] = confirmCodeStyle.Render(keys) + "  " + entry.does
	}
	return lines
}

// statusLine is the single line under the list: the number of marked files,
// then the last result or, when there is none, the most used keys.
func (m *model) statusLine(width int) string {
	label := "marked: "
	count := strconv.Itoa(m.countMarked())
	tail, tailStyle := statusHints, footerStyle
	if m.deleteResult != "" {
		tail, tailStyle = m.deleteResult, resultStyle
	}

	line := footerStyle.Render(label) + markedStyle.Render(count)
	room := width - runewidth.StringWidth(label+count+statusSeparator)
	if width > 0 {
		tail = runewidth.Truncate(tail, max(room, 0), "…")
	}
	if tail == "" {
		return line
	}
	return line + footerStyle.Render(statusSeparator) + tailStyle.Render(tail)
}

// listAreaHeight returns how many rows are available to render the list.
func (m *model) listAreaHeight() int {
	height := m.height
	if height <= 0 {
		height = defaultTermHeight
	}
	return max(1, height-statusLineCount)
}
