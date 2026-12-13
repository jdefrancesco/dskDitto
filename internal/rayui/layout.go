//go:build gui && cgo

package rayui

import (
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *app) refreshLayout() {
	width := float32(rl.GetScreenWidth())
	height := float32(rl.GetScreenHeight())
	margin := defaultMargin
	gap := defaultGap
	if width < 920 {
		margin = 12
		gap = 10
	}

	rowHeight := defaultRowHeight
	rowSize := int32(14)
	bodySize := int32(15)
	smallSize := int32(13)
	if height < 620 {
		rowHeight = 30
		rowSize = 13
		bodySize = 14
		smallSize = 12
	}

	buttons, toolbarHeight := a.buildToolbarButtons(width, margin, gap)
	footerHeight := defaultFooterHeight
	headerHeight := defaultHeaderHeight
	contentTop := headerHeight + toolbarHeight + gap
	contentBottom := height - footerHeight - margin
	if contentBottom < contentTop+minListHeight {
		contentBottom = contentTop + minListHeight
	}

	showSidebar := width >= 1040
	var list rl.Rectangle
	var sidebar rl.Rectangle
	if showSidebar {
		sidebarW := clamp(width*0.18, 240, 280)
		listW := width - sidebarW - gap - margin*2
		list = rl.NewRectangle(margin, contentTop, max(listW, 280), contentBottom-contentTop)
		sidebar = rl.NewRectangle(list.X+list.Width+gap, contentTop, sidebarW, list.Height)
	} else {
		inspectorH := bottomInspectorH
		if height < 650 {
			inspectorH = 96
		}
		available := contentBottom - contentTop
		listH := max(available-inspectorH-gap, minListHeight)
		sidebar = rl.NewRectangle(margin, contentTop+listH+gap, width-margin*2, min(inspectorH, max(available-listH-gap, 0)))
		list = rl.NewRectangle(margin, contentTop, width-margin*2, listH)
	}

	a.layout = layout{
		screenWidth:    width,
		screenHeight:   height,
		margin:         margin,
		gap:            gap,
		header:         rl.NewRectangle(0, 0, width, headerHeight),
		toolbar:        rl.NewRectangle(0, headerHeight, width, toolbarHeight),
		list:           list,
		sidebar:        sidebar,
		footer:         rl.NewRectangle(0, height-footerHeight, width, footerHeight),
		showSidebar:    showSidebar,
		rowHeight:      rowHeight,
		titleSize:      20,
		bodySize:       bodySize,
		rowSize:        rowSize,
		smallSize:      smallSize,
		toolbarButtons: buttons,
	}
}

// sortLabels names each sort order on the toolbar's sort button.
var sortLabels = map[dupview.SortMode]string{
	dupview.SortByTotalSize: "Sort: size",
	dupview.SortByCount:     "Sort: count",
	dupview.SortByPath:      "Sort: path",
}

func (a *app) buildToolbarButtons(width, margin, gap float32) ([]button, float32) {
	y := defaultHeaderHeight + 14
	marked := dupview.CountMarked(a.list.Groups)
	sortLabel := sortLabels[a.list.SortMode]

	hasRows := len(a.list.Rows) > 0
	viewSpecs := []button{
		{id: "mark", label: "Keep one", enabled: len(a.list.Groups) > 0},
		{id: "clear", label: "Clear", enabled: marked > 0},
		{id: "refresh", label: "Refresh", enabled: len(a.list.Groups) > 0 && a.refreshDone == nil},
		{id: "collapse-all", label: "Collapse all", enabled: a.hasExpandedGroups()},
		{id: "expand-all", label: "Expand all", enabled: a.hasCollapsedGroups()},
		{id: "goto-start", label: "Go to Start", enabled: hasRows && a.list.Cursor > 0},
		{id: "goto-end", label: "Go to End", enabled: hasRows && a.list.Cursor < len(a.list.Rows)-1},
		{id: "sort", label: sortLabel, enabled: len(a.list.Groups) > 0},
	}
	actionSpecs := []button{
		{id: "delete", label: "Delete", enabled: marked > 0, danger: true},
		{id: "link", label: "Link", enabled: marked > 0, primary: true},
		{id: "reflink", label: "Reflink", enabled: marked > 0, primary: true},
	}

	buttons := make([]button, 0, len(viewSpecs)+len(actionSpecs))
	buttonHeight := float32(32)
	rowGap := float32(8)
	maxX := width - margin
	actionWidth := buttonGroupWidth(actionSpecs, gap)
	actionX := maxX - actionWidth
	actionY := y
	actionBelowView := false
	viewMaxX := actionX - gap*2
	if viewMaxX < margin+buttonWidth(viewSpecs[0].label) {
		viewMaxX = maxX
		actionY = y + buttonHeight + rowGap
		actionBelowView = true
	}

	x := margin
	viewY := y
	for _, spec := range viewSpecs {
		width := buttonWidth(spec.label)
		if x > margin && x+width > viewMaxX {
			x = margin
			viewY += buttonHeight + rowGap
		}
		spec.rect = rl.NewRectangle(x, viewY, width, buttonHeight)
		buttons = append(buttons, spec)
		x += width + gap
	}
	if actionBelowView {
		actionY = viewY + buttonHeight + rowGap
	}

	actionX = maxX - actionWidth
	for _, spec := range actionSpecs {
		width := buttonWidth(spec.label)
		spec.rect = rl.NewRectangle(actionX, actionY, width, buttonHeight)
		buttons = append(buttons, spec)
		actionX += width + gap
	}

	bottomY := max(viewY, actionY) + buttonHeight
	toolbarHeight := (bottomY - defaultHeaderHeight) + 14
	return buttons, toolbarHeight
}

func buttonWidth(label string) float32 {
	return measureText(label, 14) + 30
}

func buttonGroupWidth(buttons []button, gap float32) float32 {
	width := float32(0)
	for i, b := range buttons {
		if i > 0 {
			width += gap
		}
		width += buttonWidth(b.label)
	}
	return width
}

func (a *app) visibleRows() int {
	if a.layout.rowHeight <= 0 {
		return 1
	}
	return max(int(insetRect(a.layout.list, 1).Height/a.layout.rowHeight), 1)
}

func (a *app) hasExpandedGroups() bool {
	for _, group := range a.list.Groups {
		if group.Expanded {
			return true
		}
	}
	return false
}

func (a *app) hasCollapsedGroups() bool {
	for _, group := range a.list.Groups {
		if !group.Expanded {
			return true
		}
	}
	return false
}

func insetRect(rect rl.Rectangle, amount float32) rl.Rectangle {
	return rl.NewRectangle(rect.X+amount, rect.Y+amount, max(rect.Width-amount*2, 0), max(rect.Height-amount*2, 0))
}

func textY(rect rl.Rectangle, size int32) float32 {
	return rect.Y + (rect.Height-float32(size))/2 - 1
}

func clamp[T int | float32](v, minValue, maxValue T) T {
	if v < minValue {
		return minValue
	}
	if v > maxValue {
		return maxValue
	}
	return v
}

func min[T int | float32](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func max[T int | float32](a, b T) T {
	if a > b {
		return a
	}
	return b
}
