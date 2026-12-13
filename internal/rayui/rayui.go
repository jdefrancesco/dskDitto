//go:build gui && cgo

package rayui

import (
	"runtime"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	initialWidth  int32 = 1000
	initialHeight int32 = 760
	minWidth            = 760
	minHeight           = 520

	defaultMargin       float32 = 18
	defaultGap          float32 = 14
	defaultHeaderHeight float32 = 66
	defaultFooterHeight float32 = 38
	defaultRowHeight    float32 = 34
	minListHeight       float32 = 150
	bottomInspectorH    float32 = 116

	hashHeaderLetterSpacing float32 = 1.15
)

var (
	colorBackground = rl.NewColor(246, 248, 250, 255)
	colorHeader     = rl.NewColor(12, 80, 70, 255)
	colorHeaderDeep = rl.NewColor(8, 55, 49, 255)
	colorHeaderText = rl.NewColor(250, 252, 252, 255)
	colorSurface    = rl.NewColor(255, 255, 255, 255)
	colorBorder     = rl.NewColor(210, 220, 229, 255)
	colorBorderSoft = rl.NewColor(228, 235, 241, 255)
	colorText       = rl.NewColor(17, 24, 39, 255)
	colorMuted      = rl.NewColor(96, 111, 128, 255)
	colorAccent     = rl.NewColor(15, 118, 110, 255)
	colorAccentBtn  = rl.NewColor(13, 148, 136, 255)
	colorAccentSoft = rl.NewColor(218, 242, 238, 255)
	colorSelected   = rl.NewColor(228, 244, 240, 255)
	colorMarked     = rl.NewColor(180, 83, 9, 255)
	colorMarkedSoft = rl.NewColor(255, 247, 237, 255)
	colorSuccess    = rl.NewColor(22, 101, 52, 255)
	colorDanger     = rl.NewColor(185, 28, 28, 255)
	colorWarning    = rl.NewColor(180, 83, 9, 255)
	colorDangerBtn  = rl.NewColor(248, 113, 113, 255) // Soft red color for Delete button
	colorDisabled   = rl.NewColor(232, 238, 244, 255)
)

type viewMode int

const (
	modeTree viewMode = iota
	modeConfirm
)

type button struct {
	id      string
	label   string
	rect    rl.Rectangle
	enabled bool
	danger  bool
	primary bool
}

type layout struct {
	screenWidth  float32
	screenHeight float32
	margin       float32
	gap          float32

	header  rl.Rectangle
	toolbar rl.Rectangle
	list    rl.Rectangle
	sidebar rl.Rectangle
	footer  rl.Rectangle

	showSidebar bool
	rowHeight   float32

	titleSize int32
	bodySize  int32
	rowSize   int32
	smallSize int32

	toolbarButtons []button
}

type fontSet struct {
	regular       rl.Font
	mono          rl.Font
	regularLoaded bool
	monoLoaded    bool
}

type app struct {
	// list holds the groups, the rows on show, the cursor and the result
	// line; the TUI shares the same code.
	list         *dupview.List
	layout       layout
	applyOptions dupview.ApplyOptions

	mode   viewMode
	action dupview.Action

	confirmCode  string
	confirmInput string
	confirmError string

	lastClickIdx int
	lastClickAt  time.Time

	wheelRemainder float32
	quit           bool

	// focused tracks window focus so regaining it can trigger a refresh.
	focused bool
	// refreshDone is non-nil while a background check for vanished files
	// runs, and delivers its result.
	refreshDone chan refreshDone
	// refreshPending is set when a refresh was asked for during a
	// confirmation; it runs once the confirmation closes.
	refreshPending bool
	// nextAutoRefresh is when the list is next re-checked on a timer, and
	// lastCheckTook how long the last check ran, which spaces those out.
	nextAutoRefresh time.Time
	lastCheckTook   time.Duration
}

var activeFonts fontSet

func Launch(dMap *dmap.Dmap, viewOptions dupview.Options, applyOptions dupview.ApplyOptions) {
	if dMap == nil {
		if dsklog.Dlogger != nil {
			dsklog.Dlogger.Warn("nil duplicate map supplied to Raylib UI")
		}
		return
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Suppress raylib startup INFO output while still surfacing warnings and errors.
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagMsaa4xHint | rl.FlagWindowHighdpi)
	rl.InitWindow(initialWidth, initialHeight, "dskDitto - Results")
	defer rl.CloseWindow()
	rl.SetWindowMinSize(minWidth, minHeight)
	rl.SetExitKey(rl.KeyNull)
	rl.SetTargetFPS(60)
	activeFonts = loadFonts()
	defer activeFonts.unload()

	a := newApp(dupview.New(dMap, viewOptions), applyOptions)
	a.focused = true
	for !a.quit && !rl.WindowShouldClose() {
		a.update()
		rl.BeginDrawing()
		a.draw()
		rl.EndDrawing()
	}
}

func newApp(results *dupview.Model, applyOptions dupview.ApplyOptions) *app {
	a := &app{
		applyOptions: applyOptions,
		lastClickIdx: -1,
		// The scan has just looked at every file, so wait before re-checking.
		nextAutoRefresh: time.Now().Add(dupview.MinAutoRefreshInterval),
	}
	a.list = dupview.NewList(results, a.visibleRows)
	a.refreshLayout()
	a.list.KeepCursorVisible()
	return a
}

func (a *app) update() {
	oldRows := a.visibleRows()
	a.refreshLayout()
	if rl.IsWindowResized() || oldRows != a.visibleRows() {
		a.list.KeepCursorVisible()
	}
	a.noteFocus(rl.IsWindowFocused())
	a.autoRefresh(time.Now())
	a.pollRefresh()

	if a.mode == modeConfirm {
		a.updateConfirm()
		return
	}

	a.updateKeyboard()
	a.updateMouse()
}
