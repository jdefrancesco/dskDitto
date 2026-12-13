//go:build gui && cgo

package rayui

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func drawButton(b button) {
	fill := colorSurface
	text := colorText
	border := colorBorder
	if !b.enabled {
		fill = colorDisabled
		text = colorMuted
		border = colorBorderSoft
	} else if b.danger {
		fill = colorDangerBtn
		text = rl.White
		border = colorDangerBtn
	} else if b.primary {
		fill = colorAccentBtn
		text = rl.White
		border = colorAccentBtn
	}
	rl.DrawRectangleRounded(b.rect, 0.20, 10, fill)
	rl.DrawRectangleRoundedLinesEx(b.rect, 0.20, 10, 1, border)

	textWidth := measureText(b.label, 14)
	drawButtonText(b.label, b.rect.X+(b.rect.Width-textWidth)/2, b.rect.Y+9, 14, text)
}

func drawButtonText(text string, x, y float32, size int32, color rl.Color) {
	drawText(text, x, y, size, color)
	drawText(text, x+0.3, y, size, color)
}

func drawPanel(rect rl.Rectangle) {
	shadow := rl.NewRectangle(rect.X+1, rect.Y+2, rect.Width, rect.Height)
	rl.DrawRectangleRounded(shadow, 0.025, 10, rl.NewColor(15, 23, 42, 18))
	rl.DrawRectangleRounded(rect, 0.025, 10, colorSurface)
	rl.DrawRectangleRoundedLinesEx(rect, 0.025, 10, 1, colorBorder)
}

func badgeWidth(text string, size int32) float32 {
	if text == "" {
		return 0
	}
	return measureText(text, size) + 18
}

func drawBadgeRight(text string, right float32, rect rl.Rectangle, size int32, fill, border, textColor rl.Color) float32 {
	width := badgeWidth(text, size)
	badge := rl.NewRectangle(right-width, rect.Y+(rect.Height-22)/2, width, 22)
	rl.DrawRectangleRounded(badge, 0.42, 8, fill)
	rl.DrawRectangleRoundedLinesEx(badge, 0.42, 8, 1, border)
	drawText(text, badge.X+9, badge.Y+5, size, textColor)
	return badge.X
}

func drawCheckbox(rect rl.Rectangle, checked bool) {
	fill := colorSurface
	border := colorBorder
	if checked {
		fill = colorMarkedSoft
		border = colorMarked
	}
	rl.DrawRectangleRounded(rect, 0.18, 6, fill)
	rl.DrawRectangleRoundedLinesEx(rect, 0.18, 6, 1, border)
	if !checked {
		return
	}
	x := rect.X
	y := rect.Y
	rl.DrawLineEx(rl.NewVector2(x+4, y+8), rl.NewVector2(x+7, y+11), 2, colorMarked)
	rl.DrawLineEx(rl.NewVector2(x+7, y+11), rl.NewVector2(x+12, y+5), 2, colorMarked)
}

func drawChevron(x, y float32, expanded bool, color rl.Color) {
	if expanded {
		rl.DrawTriangle(
			rl.NewVector2(x-5, y-3),
			rl.NewVector2(x+5, y-3),
			rl.NewVector2(x, y+4),
			color,
		)
		return
	}
	rl.DrawTriangle(
		rl.NewVector2(x-3, y-5),
		rl.NewVector2(x-3, y+5),
		rl.NewVector2(x+4, y),
		color,
	)
}
