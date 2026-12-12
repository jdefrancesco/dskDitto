//go:build gui && cgo

package rayui

import (
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Row offsets, from the left edge of the list, of the check box drawn on
// group and file rows. Clicks inside the mark column toggle the box.
const (
	markBoxOffset     = float32(32)
	markBoxSize       = float32(16)
	groupMarkColumnTo = float32(52)
	fileMarkColumnTo  = float32(68)
	groupTitleOffset  = float32(60)
	markHitSlack      = float32(4)
)

// markBoxRect places the check box inside a list row.
func markBoxRect(row rl.Rectangle) rl.Rectangle {
	return rl.NewRectangle(row.X+markBoxOffset, row.Y+(row.Height-markBoxSize)/2, markBoxSize, markBoxSize)
}

// markColumnHit reports whether a click offsetX pixels into a row lands on
// that row's check box.
func markColumnHit(typ nodeType, offsetX float32) bool {
	if typ == nodeGroup {
		return offsetX >= markBoxOffset-markHitSlack && offsetX <= groupMarkColumnTo
	}
	return offsetX <= fileMarkColumnTo
}

// toggleMarkAtCursor toggles the row under the cursor. A group row then moves
// on to the next group, so groups can be decided one after another.
func (a *app) toggleMarkAtCursor() {
	node := a.currentNode()
	if node == nil {
		return
	}
	if node.typ == nodeFile {
		a.toggleCurrentFileMark()
		return
	}
	if a.toggleCurrentGroupMarks() {
		a.moveToNextGroup()
	}
}

// toggleCurrentGroupMarks switches the group under the cursor between
// keeping every copy and keeping one, and reports whether anything changed.
func (a *app) toggleCurrentGroupMarks() bool {
	node := a.currentNode()
	if node == nil || node.typ != nodeGroup {
		return false
	}
	if !dupview.ToggleGroup(a.results.Groups[node.group]) {
		return false
	}
	a.results.Result = ""
	return true
}

// moveToNextGroup moves the cursor to the next group row, if there is one.
func (a *app) moveToNextGroup() {
	for i := a.cursor + 1; i < len(a.visible); i++ {
		if a.visible[i].typ == nodeGroup {
			a.cursor = i
			a.adjustScroll()
			return
		}
	}
}

// markDuplicates marks every copy except one in each group.
func (a *app) markDuplicates() {
	dupview.MarkDuplicates(a.results.Groups)
	a.results.Result = ""
}
