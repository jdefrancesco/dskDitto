//go:build gui && cgo

package rayui

import (
	"fmt"

	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) updateConfirm() {
	if rl.IsKeyPressed(rl.KeyEscape) {
		a.cancelConfirmation()
		return
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		if a.confirmInput == a.confirmCode {
			a.applyConfirmedAction()
		} else {
			a.confirmError = "Incorrect code. Try again."
			a.confirmInput = ""
		}
		return
	}
	if rl.IsKeyPressed(rl.KeyBackspace) && len(a.confirmInput) > 0 {
		a.confirmInput = a.confirmInput[:len(a.confirmInput)-1]
		return
	}

	for ch := rl.GetCharPressed(); ch != 0; ch = rl.GetCharPressed() {
		if len(a.confirmInput) >= len(a.confirmCode) {
			continue
		}
		r := rune(ch)
		if dupview.IsAlphaNumeric(r) {
			a.confirmInput += string(r)
		}
	}
}

// drawConfirmModal prevents user from shooting themselves in foot. Clobbering a bunch
// of files warrants care
func (a *app) drawConfirmModal() {
	width := float32(rl.GetScreenWidth())
	height := float32(rl.GetScreenHeight())
	rl.DrawRectangleRec(rl.NewRectangle(0, 0, width, height), rl.NewColor(15, 23, 42, 135))

	panel := rl.NewRectangle(width/2-235, height/2-126, 470, 252)
	rl.DrawRectangleRounded(panel, 0.04, 8, colorSurface)
	rl.DrawRectangleRoundedLinesEx(panel, 0.04, 8, 1, colorBorder)

	title := "Confirm Deletion"
	verb := "delete"
	switch a.action {
	case dupview.ActionLink:
		title = "Confirm Symlink Conversion"
		verb = "convert to symlinks"
	case dupview.ActionReflink:
		title = "Confirm Reflink Conversion"
		verb = "convert to reflinks (copy-on-write clones)"
	}

	x := panel.X + 24
	y := panel.Y + 22
	drawText(title, x, y, 22, colorText)
	y += 42
	drawText(fmt.Sprintf("You are about to %s %d file(s).", verb, dupview.CountMarked(a.list.Groups)), x, y, 16, colorMuted)
	y += 36
	drawText("Confirmation code", x, y, 15, colorMuted)
	y += 24
	drawText(a.confirmCode, x, y, 24, colorMarked)
	y += 42
	drawText("Your input", x, y, 15, colorMuted)
	drawMonoText(a.confirmInput, x+92, y-2, 18, colorText)
	y += 32
	if a.confirmError != "" {
		drawText(a.confirmError, x, y, 15, colorDanger)
	} else {
		drawText("Enter confirms. Esc cancels.", x, y, 15, colorMuted)
	}
}

func (a *app) startConfirmation(action dupview.Action) {
	if dupview.CountMarked(a.list.Groups) == 0 {
		return
	}
	a.action = action
	if a.applyOptions.SkipConfirm {
		a.applyConfirmedAction()
		return
	}
	a.confirmCode = dupview.GenConfirmationCode()
	a.confirmInput = ""
	a.confirmError = ""
	a.list.Result = ""
	a.mode = modeConfirm
}

func (a *app) applyConfirmedAction() {
	a.mode = modeTree
	a.confirmError = ""
	a.confirmInput = ""
	result, err := dupview.ApplyMarked(a.list.Groups, a.action, a.applyOptions)
	if err != nil {
		a.list.Result = err.Error()
		return
	}
	a.list.Result = result.Summary()
}

func (a *app) cancelConfirmation() {
	a.mode = modeTree
	a.confirmInput = ""
	a.confirmError = ""
}
