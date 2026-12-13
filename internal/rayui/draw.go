//go:build gui && cgo

package rayui

import (
	"fmt"
	"strings"

	"github.com/jdefrancesco/dskDitto/internal/buildinfo"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
	"github.com/jdefrancesco/dskDitto/pkg/utils"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) draw() {
	rl.ClearBackground(colorBackground)
	a.drawHeader()
	a.drawToolbar()
	a.drawList()
	a.drawSelectionPanel()
	a.drawFooter()
	if a.mode == modeConfirm {
		a.drawConfirmModal()
	}
}

func (a *app) drawHeader() {
	l := a.layout
	rl.DrawRectangleRec(l.header, colorHeaderDeep)
	rl.DrawRectangleRec(rl.NewRectangle(0, 0, l.screenWidth, l.header.Height-5), colorHeader)
	rl.DrawRectangleRec(rl.NewRectangle(0, l.header.Height-5, l.screenWidth, 5), colorAccent)
	drawText("dskDitto", l.margin, 13, 28, colorHeaderText)
	drawText("Duplicate review", l.margin+126, 23, 16, rl.NewColor(204, 251, 241, 255))

	pill := buildinfo.Version
	if !strings.HasPrefix(pill, "v") {
		pill = "v" + pill
	}
	pillW := measureText(pill, 14) + 24
	pillRect := rl.NewRectangle(l.screenWidth-pillW-l.margin, 18, pillW, 28)
	rl.DrawRectangleRounded(pillRect, 0.45, 12, rl.NewColor(9, 65, 57, 255))
	drawText(pill, pillRect.X+12, pillRect.Y+7, 14, rl.NewColor(217, 249, 240, 255))
}

func (a *app) drawToolbar() {
	l := a.layout
	rl.DrawRectangleRec(l.toolbar, colorBackground)
	rl.DrawLine(0, int32(l.toolbar.Y+l.toolbar.Height), int32(l.screenWidth), int32(l.toolbar.Y+l.toolbar.Height), colorBorderSoft)
	for _, b := range l.toolbarButtons {
		drawButton(b)
	}
}

func (a *app) drawList() {
	list := a.layout.list
	drawPanel(list)

	if len(a.list.Rows) == 0 {
		title := "No duplicates found"
		subtitle := "This scan has no duplicate groups to review."
		titleW := measureText(title, 22)
		subtitleW := measureText(subtitle, 15)
		centerY := list.Y + list.Height/2 - 22
		rl.DrawCircle(int32(list.X+list.Width/2), int32(centerY-32), 22, colorAccentSoft)
		drawText(title, list.X+(list.Width-titleW)/2, centerY, 22, colorText)
		drawText(subtitle, list.X+(list.Width-subtitleW)/2, centerY+32, 15, colorMuted)
		return
	}

	content := insetRect(list, 1)
	rows := a.visibleRows()
	start := clamp(a.list.Scroll, 0, max(len(a.list.Rows)-1, 0))
	end := min(start+rows, len(a.list.Rows))
	y := content.Y
	rl.BeginScissorMode(int32(content.X), int32(content.Y), int32(content.Width), int32(content.Height))
	for i := start; i < end; i++ {
		row := rl.NewRectangle(content.X, y, content.Width, a.layout.rowHeight)
		a.drawRow(a.list.Rows[i], row, i == a.list.Cursor)
		y += a.layout.rowHeight
	}
	rl.EndScissorMode()
}

func (a *app) drawRow(row dupview.Row, rect rl.Rectangle, selected bool) {
	if row.IsGroup() {
		a.drawGroupHeaderRow(a.list.Groups[row.Group], rect, selected)
	} else {
		if selected {
			rl.DrawRectangleRec(rect, colorSelected)
		}
		entry := a.list.Groups[row.Group].Files[row.File]
		drawCheckbox(markBoxRect(rect), entry.Marked)

		path := entry.Path
		if dupview.IsSymlink(entry.Path) {
			path += " [symlink]"
		}
		status := fileStatusLabel(entry)
		statusWidth := measureText(status, a.layout.smallSize)
		pathMax := rect.Width - 82 - statusWidth
		if pathMax < 80 {
			pathMax = rect.Width - 82
			status = ""
			statusWidth = 0
		}
		drawText(truncateText(path, a.layout.rowSize, pathMax), rect.X+68, textY(rect, a.layout.rowSize), a.layout.rowSize, colorText)
		if status != "" {
			drawText(status, rect.X+rect.Width-statusWidth-14, textY(rect, a.layout.smallSize), a.layout.smallSize, fileStatusColor(entry))
		}
	}

	rl.DrawLine(int32(rect.X), int32(rect.Y+rect.Height), int32(rect.X+rect.Width), int32(rect.Y+rect.Height), colorBorder)
}

func (a *app) drawGroupHeaderRow(group *dupview.Group, rect rl.Rectangle, selected bool) {
	fill := colorAccentSoft
	if selected {
		fill = colorSelected
	}
	rl.DrawRectangleRec(rect, fill)
	rl.DrawRectangleRec(rl.NewRectangle(rect.X, rect.Y, 4, rect.Height), colorAccent)
	drawChevron(rect.X+18, rect.Y+rect.Height/2, group.Expanded, colorAccent)
	drawCheckbox(markBoxRect(rect), dupview.GroupHasMarks(group))

	hash := strings.ToUpper(groupKeyText(group))
	hashSize := a.layout.rowSize
	badgeSize := a.layout.smallSize - 1
	if badgeSize < 12 {
		badgeSize = 12
	}
	hashX := rect.X + groupTitleOffset
	rightEdge := rect.X + rect.Width - 12
	badgeGap := float32(8)

	sizeLabel := utils.DisplaySize(group.TotalSz)
	sizeWidth := badgeWidth(sizeLabel, badgeSize)
	if rightEdge-hashX >= sizeWidth+96 {
		rightEdge = drawBadgeRight(sizeLabel, rightEdge, rect, badgeSize, colorHeaderDeep, colorHeaderDeep, colorHeaderText) - badgeGap
	}

	filesLabel := fmt.Sprintf("%d files", len(group.Files))
	filesWidth := badgeWidth(filesLabel, badgeSize)
	if rightEdge-hashX >= filesWidth+136 {
		rightEdge = drawBadgeRight(filesLabel, rightEdge, rect, badgeSize, colorSurface, colorBorder, colorMuted) - badgeGap
	}

	hashMaxWidth := max(rightEdge-hashX, float32(0))
	hashLabel := truncateHashHeaderText(hash, hashSize, hashMaxWidth)
	if hashLabel == "" {
		return
	}
	drawHashHeaderText(hashLabel, hashX, textY(rect, hashSize), hashSize, colorHeaderDeep)
}

func (a *app) drawSelectionPanel() {
	panel := a.layout.sidebar
	if panel.Width <= 0 || panel.Height <= 0 {
		return
	}
	drawPanel(panel)

	marked := dupview.CountMarked(a.list.Groups)
	markedLabel := fmt.Sprintf("%d marked files", marked)
	chipW := measureText(markedLabel, a.layout.bodySize) + 22
	chipY := panel.Y + 54
	chipX := panel.X + 18
	if !a.layout.showSidebar {
		chipY = panel.Y + 14
		chipX = panel.X + 112
	}
	drawText("Selection", panel.X+18, panel.Y+18, a.layout.titleSize, colorText)
	chipMaxW := max(panel.Width-(chipX-panel.X)-18, 0)
	chip := rl.NewRectangle(chipX, chipY, min(chipW, chipMaxW), 28)
	rl.DrawRectangleRounded(chip, 0.45, 12, colorMarkedSoft)
	drawText(truncateText(markedLabel, a.layout.bodySize, chip.Width-22), chip.X+11, chip.Y+7, a.layout.bodySize, colorMarked)

	group := a.selectedGroup()
	if group == nil {
		y := panel.Y + 104
		if !a.layout.showSidebar {
			y = panel.Y + 58
		}
		drawText("Select a group to inspect it.", panel.X+18, y, a.layout.bodySize, colorMuted)
		return
	}

	if a.layout.showSidebar {
		a.drawSidebarDetails(panel, group)
		return
	}
	a.drawBottomInspector(panel, group)
}

func (a *app) drawSidebarDetails(panel rl.Rectangle, group *dupview.Group) {
	y := panel.Y + 108
	drawText("Current group", panel.X+18, y, a.layout.bodySize, colorMuted)
	y += 30
	drawText(fmt.Sprintf("%d files", len(group.Files)), panel.X+18, y, 18, colorText)
	y += 28
	drawText(utils.DisplaySize(group.TotalSz), panel.X+18, y, 18, colorText)
	y += 34

	hash := groupKeyValue(group)
	drawText(groupKeyLabel(group), panel.X+18, y, a.layout.bodySize, colorMuted)
	y += 26
	drawText(truncateText(hash, 16, panel.Width-36), panel.X+18, y, 16, colorText)
}

func (a *app) drawBottomInspector(panel rl.Rectangle, group *dupview.Group) {
	y := panel.Y + 58
	x := panel.X + 18
	metricGap := float32(120)
	drawText("Current group", x, y, a.layout.bodySize, colorMuted)
	drawText(fmt.Sprintf("%d files", len(group.Files)), x, y+24, 17, colorText)
	drawText(utils.DisplaySize(group.TotalSz), x+metricGap, y+24, 17, colorText)

	hash := groupKeyValue(group)
	hashX := x + metricGap*2.25
	available := panel.X + panel.Width - hashX - 18
	if available > 80 {
		drawText(groupKeyLabel(group), hashX, y, a.layout.bodySize, colorMuted)
		drawText(truncateText(hash, 15, available), hashX, y+26, 15, colorText)
	}
}

func (a *app) drawFooter() {
	footer := a.layout.footer
	rl.DrawRectangleRec(footer, colorSurface)
	rl.DrawLine(0, int32(footer.Y), int32(a.layout.screenWidth), int32(footer.Y), colorBorder)

	help := footerHelp(a.layout.screenWidth)
	helpMax := a.layout.screenWidth - a.layout.margin*2
	if a.list.Result != "" {
		resultWidth := measureText(a.list.Result, a.layout.smallSize)
		helpMax = max(120, a.layout.screenWidth-resultWidth-a.layout.margin*3)
		drawText(a.list.Result, a.layout.screenWidth-resultWidth-a.layout.margin, footer.Y+12, a.layout.smallSize, colorSuccess)
	}
	drawText(truncateText(help, a.layout.smallSize, helpMax), a.layout.margin, footer.Y+12, a.layout.smallSize, colorMuted)
}

func (a *app) selectedGroup() *dupview.Group {
	if row, ok := a.list.Current(); ok {
		return a.list.Groups[row.Group]
	}
	return nil
}
