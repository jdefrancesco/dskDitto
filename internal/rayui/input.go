//go:build gui && cgo

package rayui

import (
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// updateKeyboard checks for keyboard activity
func (a *app) updateKeyboard() {
	switch {
	case rl.IsKeyPressed(rl.KeyQ):
		a.quit = true
	case rl.IsKeyPressed(rl.KeyEscape):
		a.quit = true
	case keyPressed(rl.KeyUp) || keyPressed(rl.KeyK):
		a.list.Move(-1)
	case keyPressed(rl.KeyDown) || keyPressed(rl.KeyJ):
		a.list.Move(1)
	case keyPressed(rl.KeyPageUp):
		a.list.Page(-1)
	case keyPressed(rl.KeyPageDown):
		a.list.Page(1)
	case rl.IsKeyPressed(rl.KeyHome):
		a.list.MoveTo(0)
	case rl.IsKeyPressed(rl.KeyEnd):
		a.list.MoveTo(len(a.list.Rows) - 1)
	case rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressed(rl.KeyH):
		a.list.CollapseCurrentGroup()
	case rl.IsKeyPressed(rl.KeyRight):
		a.list.ExpandCurrentGroup()
	case rl.IsKeyPressed(rl.KeyL):
		if shiftDown() {
			a.startConfirmation(dupview.ActionLink)
		} else {
			a.list.ExpandCurrentGroup()
		}
	case rl.IsKeyPressed(rl.KeyR) && shiftDown():
		a.startConfirmation(dupview.ActionReflink)
	case rl.IsKeyPressed(rl.KeyR):
		a.startRefresh(true)
	case rl.IsKeyPressed(rl.KeyEnter):
		a.list.ToggleCurrentGroup()
	case rl.IsKeyPressed(rl.KeySpace) || rl.IsKeyPressed(rl.KeyM):
		a.list.ToggleMarkAndAdvance()
	case rl.IsKeyPressed(rl.KeyA):
		a.markDuplicates()
	case rl.IsKeyPressed(rl.KeyU):
		dupview.UnmarkAll(a.list.Groups)
		a.list.Result = ""
	case rl.IsKeyPressed(rl.KeyD):
		a.startConfirmation(dupview.ActionDelete)
	case rl.IsKeyPressed(rl.KeyOne):
		a.list.SetSortMode(dupview.SortByTotalSize)
	case rl.IsKeyPressed(rl.KeyTwo):
		a.list.SetSortMode(dupview.SortByCount)
	case rl.IsKeyPressed(rl.KeyThree):
		a.list.SetSortMode(dupview.SortByPath)
	case rl.IsKeyPressed(rl.KeyS):
		a.list.CycleSortMode()
	}
}

func (a *app) updateMouse() {
	mouse := rl.GetMousePosition()
	for _, b := range a.layout.toolbarButtons {
		if !b.enabled || !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			continue
		}
		if rl.CheckCollisionPointRec(mouse, b.rect) {
			a.handleButton(b.id)
			return
		}
	}

	listContent := insetRect(a.layout.list, 1)
	if !rl.CheckCollisionPointRec(mouse, listContent) {
		return
	}

	if wheel := rl.GetMouseWheelMove(); wheel != 0 {
		a.applyWheelScroll(wheel)
	}

	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return
	}

	row := int((mouse.Y-listContent.Y)/a.layout.rowHeight) + a.list.Scroll
	if row < 0 || row >= len(a.list.Rows) {
		return
	}

	now := time.Now()
	doubleClick := row == a.lastClickIdx && now.Sub(a.lastClickAt) <= 350*time.Millisecond
	a.list.MoveTo(row)

	isGroup := a.list.Rows[row].IsGroup()
	if isGroup && markColumnHit(isGroup, mouse.X-listContent.X) {
		a.list.ToggleMark()
		a.lastClickIdx = -1
		a.lastClickAt = time.Time{}
		return
	}
	if isGroup && doubleClick {
		a.list.ToggleCurrentGroup()
		a.lastClickIdx = -1
		a.lastClickAt = time.Time{}
		return
	}
	if !isGroup && markColumnHit(isGroup, mouse.X-listContent.X) {
		a.list.ToggleMark()
	}

	a.lastClickIdx = row
	a.lastClickAt = now
}

func (a *app) handleButton(id string) {
	switch id {
	case "mark":
		a.markDuplicates()
	case "clear":
		dupview.UnmarkAll(a.list.Groups)
		a.list.Result = ""
	case "refresh":
		a.startRefresh(true)
	case "delete":
		a.startConfirmation(dupview.ActionDelete)
	case "link":
		a.startConfirmation(dupview.ActionLink)
	case "reflink":
		a.startConfirmation(dupview.ActionReflink)
	case "sort":
		a.list.CycleSortMode()
	case "collapse-all":
		a.list.SetAllExpanded(false)
	case "expand-all":
		a.list.SetAllExpanded(true)
	case "goto-start":
		a.list.MoveTo(0)
	case "goto-end":
		a.list.MoveTo(len(a.list.Rows) - 1)
	}
}

func (a *app) applyWheelScroll(wheel float32) {
	if len(a.list.Rows) == 0 {
		a.wheelRemainder = 0
		return
	}

	a.wheelRemainder += wheel * 3
	delta := int(a.wheelRemainder)
	if delta == 0 {
		return
	}

	a.wheelRemainder -= float32(delta)
	// The wheel turns up for positive values, which scrolls the list back.
	a.list.ScrollBy(-delta)
}

func keyPressed(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

func shiftDown() bool {
	return rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
}
