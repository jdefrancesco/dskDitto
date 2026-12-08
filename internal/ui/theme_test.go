package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// resetColorsAfter restores the default theme once the test finishes, since
// the TUI styles are package-level state.
func resetColorsAfter(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		if err := ConfigureColors(ColorOptions{}); err != nil {
			t.Fatalf("reset colors: %v", err)
		}
	})
}

func TestDefaultThemeDimsGroupLines(t *testing.T) {
	resetColorsAfter(t)

	if err := ConfigureColors(ColorOptions{}); err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}

	for name, style := range map[string]lipgloss.Style{"group": groupStyle, "groupCollapsed": groupCollapsedStyle} {
		if got := style.GetForeground(); got != mutedTextColor {
			t.Errorf("%s foreground = %#v, want the muted text color", name, got)
		}
		if style.GetBold() {
			t.Errorf("%s should not be bold", name)
		}
	}
	if fileStyle.GetForeground() == mutedTextColor {
		t.Errorf("file paths must stay brighter than group lines")
	}
}

func TestConfigureColorsAppliesOverrides(t *testing.T) {
	resetColorsAfter(t)

	err := ConfigureColors(ColorOptions{Overrides: "group=2:cursor=1;38;5;208:border=34"})
	if err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}

	for name, style := range map[string]lipgloss.Style{"group": groupStyle, "groupCollapsed": groupCollapsedStyle} {
		if !style.GetFaint() {
			t.Errorf("%s style should be faint", name)
		}
		if got := style.GetForeground(); got != (lipgloss.NoColor{}) {
			t.Errorf("%s foreground = %#v, want theme color replaced by terminal default", name, got)
		}
	}
	if got := cursorActiveStyle.GetForeground(); got != lipgloss.Color("208") || !cursorActiveStyle.GetBold() {
		t.Errorf("cursor = %#v bold=%v, want bold 208", got, cursorActiveStyle.GetBold())
	}
	if got := confirmPanelStyle.GetBorderTopForeground(); got != lipgloss.Color("4") {
		t.Errorf("border foreground = %#v, want 4", got)
	}
	if confirmPanelStyle.GetPaddingLeft() == 0 {
		t.Errorf("override must keep the panel's layout (padding was dropped)")
	}
}

func TestConfigureColorsReportsBadEntriesAndKeepsGoodOnes(t *testing.T) {
	resetColorsAfter(t)

	err := ConfigureColors(ColorOptions{Overrides: "bogus=1:marked=1;32:cursor:file=purple"})
	if err == nil {
		t.Fatalf("expected an error for the invalid entries")
	}
	msg := err.Error()
	for _, want := range []string{`"bogus"`, `"cursor"`, "file=purple"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q should mention %s", msg, want)
		}
	}
	if got := markedStyle.GetForeground(); got != lipgloss.Color("2") {
		t.Errorf("valid entry not applied: marked foreground = %#v, want 2", got)
	}
}

func TestConfigureColorsDisabledIgnoresUserColors(t *testing.T) {
	resetColorsAfter(t)

	err := ConfigureColors(ColorOptions{
		Disabled:  true,
		Overrides: "group=31",
		LSColors:  "di=01;34",
	})
	if err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}

	for name, style := range map[string]lipgloss.Style{
		"title": titleStyle, "group": groupStyle, "file": fileStyle,
		"marked": markedStyle, "cursor": cursorActiveStyle, "error": statusErrorStyle,
	} {
		if got := style.GetForeground(); got != (lipgloss.NoColor{}) {
			t.Errorf("%s foreground = %#v, want none with colors disabled", name, got)
		}
	}
	if !cursorActiveStyle.GetReverse() {
		t.Errorf("cursor should stay visible (reverse video) with colors disabled")
	}
	if currentPathColors() != nil {
		t.Errorf("LS_COLORS must be ignored with colors disabled")
	}
}

func TestConfigureColorsLoadsLSColors(t *testing.T) {
	resetColorsAfter(t)

	if err := ConfigureColors(ColorOptions{LSColors: "di=01;34"}); err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}
	if currentPathColors() == nil {
		t.Fatalf("expected LS_COLORS to be loaded")
	}

	if err := ConfigureColors(ColorOptions{}); err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}
	if currentPathColors() != nil {
		t.Fatalf("expected LS_COLORS to be cleared when unset")
	}
}

func TestConfigureColorsSafeThemeAcceptsOverrides(t *testing.T) {
	resetColorsAfter(t)

	if err := ConfigureColors(ColorOptions{Safe: true, Overrides: "file=33"}); err != nil {
		t.Fatalf("ConfigureColors: %v", err)
	}
	if got := fileStyle.GetForeground(); got != lipgloss.Color("3") {
		t.Errorf("file foreground = %#v, want 3", got)
	}
	if got := groupStyle.GetForeground(); got != (lipgloss.NoColor{}) {
		t.Errorf("safe theme group should stay uncolored, got %#v", got)
	}
}
