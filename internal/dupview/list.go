package dupview

// SimilarGroupNote explains why a group of similar files can't be marked as
// a whole.
const SimilarGroupNote = "Similar files are not interchangeable; mark them one at a time."

// noRow is the Row for a position outside the list.
var noRow = Row{Group: -1, File: -1}

// IsGroup reports whether row is a group's header line.
func (r Row) IsGroup() bool { return r.File < 0 }

// List is the duplicate list as the TUI and GUI show it: the groups, the rows
// on show, the cursor and the scroll offset. It embeds the Model, so Groups,
// SortMode and Result read straight through.
type List struct {
	*Model
	// Rows are the lines on show: each group's header, followed by its
	// files while the group is unfolded.
	Rows   []Row
	Cursor int
	Scroll int
	// pageRows reports how many rows fit on screen.
	pageRows func() int
}

// NewList shows model's groups. pageRows reports how many rows fit on
// screen; it is asked each time the scroll offset is worked out. A nil model
// gives an empty list.
func NewList(model *Model, pageRows func() int) *List {
	if model == nil {
		model = New(nil, Options{})
	}
	l := &List{Model: model, pageRows: pageRows}
	l.Rebuild()
	return l
}

// PageRows returns how many rows fit on screen, at least one.
func (l *List) PageRows() int {
	if l.pageRows == nil {
		return 1
	}
	return max(l.pageRows(), 1)
}

// Rebuild lists the rows again after groups were added, removed, sorted,
// folded or unfolded, keeping the cursor in range.
func (l *List) Rebuild() {
	rows := make([]Row, 0, len(l.Groups))
	for gi, group := range l.Groups {
		rows = append(rows, Row{Group: gi, File: -1})
		if !group.Expanded {
			continue
		}
		for fi := range group.Files {
			rows = append(rows, Row{Group: gi, File: fi})
		}
	}
	l.Rows = rows
	l.KeepCursorVisible()
}

// RowAt returns row i, or a row matching nothing when i is out of range.
func (l *List) RowAt(i int) Row {
	if i < 0 || i >= len(l.Rows) {
		return noRow
	}
	return l.Rows[i]
}

// Current returns the row under the cursor, if there is one.
func (l *List) Current() (Row, bool) {
	row := l.RowAt(l.Cursor)
	return row, row != noRow
}

// MoveTo puts the cursor on row i, or the nearest row that exists.
func (l *List) MoveTo(i int) {
	l.Cursor = i
	l.KeepCursorVisible()
}

// Move moves the cursor delta rows, stopping at either end.
func (l *List) Move(delta int) {
	l.MoveTo(l.Cursor + delta)
}

// Page moves the cursor a screenful down, or up for a negative direction.
func (l *List) Page(direction int) {
	if direction < 0 {
		l.Move(-l.PageRows())
		return
	}
	l.Move(l.PageRows())
}

// MoveToNextGroup moves the cursor to the next group's header, if any.
func (l *List) MoveToNextGroup() {
	for i := l.Cursor + 1; i < len(l.Rows); i++ {
		if l.Rows[i].IsGroup() {
			l.MoveTo(i)
			return
		}
	}
}

// ScrollBy scrolls the list delta rows, down when positive, and carries the
// cursor along by as far as the list actually moved.
func (l *List) ScrollBy(delta int) {
	if len(l.Rows) == 0 {
		return
	}
	before := l.Scroll
	l.Scroll = clampInt(l.Scroll+delta, 0, l.maxScroll())
	l.Cursor = clampInt(l.Cursor+l.Scroll-before, 0, len(l.Rows)-1)
}

// KeepCursorVisible keeps the cursor on a listed row and scrolls just enough
// to show it.
func (l *List) KeepCursorVisible() {
	if len(l.Rows) == 0 {
		l.Cursor, l.Scroll = 0, 0
		return
	}
	l.Cursor = clampInt(l.Cursor, 0, len(l.Rows)-1)
	page := l.PageRows()
	scroll := clampInt(l.Scroll, 0, l.maxScroll())
	if l.Cursor < scroll {
		scroll = l.Cursor
	}
	if l.Cursor >= scroll+page {
		scroll = l.Cursor - page + 1
	}
	l.Scroll = clampInt(scroll, 0, l.maxScroll())
}

func (l *List) maxScroll() int {
	return max(len(l.Rows)-l.PageRows(), 0)
}

func clampInt(v, low, high int) int {
	return min(max(v, low), high)
}
