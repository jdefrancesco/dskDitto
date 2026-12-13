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
func markColumnHit(isGroup bool, offsetX float32) bool {
	if isGroup {
		return offsetX >= markBoxOffset-markHitSlack && offsetX <= groupMarkColumnTo
	}
	return offsetX <= fileMarkColumnTo
}

// markDuplicates marks every copy except one in each group.
func (a *app) markDuplicates() {
	dupview.MarkDuplicates(a.list.Groups)
	a.list.Result = ""
}
