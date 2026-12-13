package dupview

import "github.com/jdefrancesco/dskDitto/internal/dmap"

// ToggleCurrentGroup folds or unfolds the group whose header is under the
// cursor.
func (l *List) ToggleCurrentGroup() {
	l.foldCurrent(func(expanded bool) bool { return !expanded })
}

// CollapseCurrentGroup folds the group whose header is under the cursor.
func (l *List) CollapseCurrentGroup() {
	l.foldCurrent(func(bool) bool { return false })
}

// ExpandCurrentGroup unfolds the group whose header is under the cursor.
func (l *List) ExpandCurrentGroup() {
	l.foldCurrent(func(bool) bool { return true })
}

func (l *List) foldCurrent(next func(expanded bool) bool) {
	row, ok := l.Current()
	if !ok || !row.IsGroup() {
		return
	}
	group := l.Groups[row.Group]
	if expanded := next(group.Expanded); expanded != group.Expanded {
		group.Expanded = expanded
		l.Rebuild()
	}
}

// SetAllExpanded folds or unfolds every group.
func (l *List) SetAllExpanded(expanded bool) {
	changed := false
	for _, group := range l.Groups {
		if group.Expanded != expanded {
			group.Expanded = expanded
			changed = true
		}
	}
	if changed {
		l.Rebuild()
	}
}

// SetSortMode reorders the groups and the rows showing them.
func (l *List) SetSortMode(mode SortMode) {
	l.Model.SetSortMode(mode)
	l.Rebuild()
}

// CycleSortMode switches to the next sort order.
func (l *List) CycleSortMode() {
	l.Model.CycleSortMode()
	l.Rebuild()
}

// ToggleMarkAndAdvance toggles the row under the cursor and moves on, so a
// run of rows can be decided with repeated presses. A file is marked or
// unmarked and the cursor moves down a row. A group switches between keeping
// one copy and keeping every copy, and the cursor moves to the next group.
func (l *List) ToggleMarkAndAdvance() {
	row, ok := l.Current()
	if !ok || !l.ToggleMark() {
		return
	}
	if row.IsGroup() {
		l.MoveToNextGroup()
		return
	}
	l.Move(1)
}

// ToggleMark toggles the row under the cursor without moving it, as clicking
// a check box does, and reports whether any mark changed. A deleted file
// can't be marked. A group of similar files is left alone with a note, since
// its files have to be marked one at a time.
func (l *List) ToggleMark() bool {
	row, ok := l.Current()
	if !ok {
		return false
	}
	if row.IsGroup() {
		return l.toggleGroupMarks(row)
	}
	return l.toggleFileMark(row)
}

func (l *List) toggleFileMark(row Row) bool {
	entry := l.Groups[row.Group].Files[row.File]
	if entry.Status == FileStatusDeleted {
		return false
	}
	entry.Marked = !entry.Marked
	l.Result = ""
	return true
}

func (l *List) toggleGroupMarks(row Row) bool {
	group := l.Groups[row.Group]
	if !ToggleGroup(group) {
		if group.MatchInfo.Type == dmap.MatchFuzzy {
			l.Result = SimilarGroupNote
		}
		return false
	}
	l.Result = ""
	return true
}

// ApplyRefresh takes the files check found missing out of the list and keeps
// the cursor on the row it was on, when that row is still listed.
func (l *List) ApplyRefresh(check RefreshCheck) {
	result, message := Refresh(l.Groups, check, l.MinDuplicates)
	if message != "" {
		l.Result = message
	}
	if result.MissingFiles == 0 {
		return
	}

	cursorAnchor := AnchorRow(l.Groups, l.RowAt(l.Cursor))
	l.Groups = result.Groups
	l.Rebuild()
	if row := cursorAnchor.RowIn(l.Groups, l.Rows); row >= 0 {
		l.MoveTo(row)
	}
}
