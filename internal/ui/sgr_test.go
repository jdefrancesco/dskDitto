package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestParseSGR(t *testing.T) {
	tests := []struct {
		name          string
		spec          string
		wantFg        lipgloss.TerminalColor
		wantBg        lipgloss.TerminalColor
		wantBold      bool
		wantFaint     bool
		wantUnderline bool
		wantReverse   bool
	}{
		{name: "empty means terminal default", spec: "", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}},
		{name: "reset", spec: "0", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}},
		{name: "bold blue as in ls", spec: "01;34", wantFg: lipgloss.Color("4"), wantBg: lipgloss.NoColor{}, wantBold: true},
		{name: "faint", spec: "2", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}, wantFaint: true},
		{name: "bright foreground", spec: "92", wantFg: lipgloss.Color("10"), wantBg: lipgloss.NoColor{}},
		{name: "background", spec: "30;43", wantFg: lipgloss.Color("0"), wantBg: lipgloss.Color("3")},
		{name: "bright background", spec: "104", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.Color("12")},
		{name: "256 color", spec: "38;5;208", wantFg: lipgloss.Color("208"), wantBg: lipgloss.NoColor{}},
		{name: "truecolor", spec: "38;2;255;128;0;4", wantFg: lipgloss.Color("#ff8000"), wantBg: lipgloss.NoColor{}, wantUnderline: true},
		{name: "256 background", spec: "48;5;17", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.Color("17")},
		{name: "reverse", spec: "7", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}, wantReverse: true},
		{name: "reset in the middle clears earlier codes", spec: "1;31;0;32", wantFg: lipgloss.Color("2"), wantBg: lipgloss.NoColor{}},
		{name: "default foreground clears color", spec: "31;39", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}},
		{name: "empty parameter means reset", spec: "01;;34", wantFg: lipgloss.Color("4"), wantBg: lipgloss.NoColor{}},
		{name: "normal intensity clears bold", spec: "1;22;34", wantFg: lipgloss.Color("4"), wantBg: lipgloss.NoColor{}},
		{name: "not underlined and not reversed", spec: "4;7;24;27", wantFg: lipgloss.NoColor{}, wantBg: lipgloss.NoColor{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			style, err := parseSGR(tc.spec)
			if err != nil {
				t.Fatalf("parseSGR(%q) error: %v", tc.spec, err)
			}
			if got := style.GetForeground(); got != tc.wantFg {
				t.Errorf("foreground = %#v, want %#v", got, tc.wantFg)
			}
			if got := style.GetBackground(); got != tc.wantBg {
				t.Errorf("background = %#v, want %#v", got, tc.wantBg)
			}
			if got := style.GetBold(); got != tc.wantBold {
				t.Errorf("bold = %v, want %v", got, tc.wantBold)
			}
			if got := style.GetFaint(); got != tc.wantFaint {
				t.Errorf("faint = %v, want %v", got, tc.wantFaint)
			}
			if got := style.GetUnderline(); got != tc.wantUnderline {
				t.Errorf("underline = %v, want %v", got, tc.wantUnderline)
			}
			if got := style.GetReverse(); got != tc.wantReverse {
				t.Errorf("reverse = %v, want %v", got, tc.wantReverse)
			}
		})
	}
}

func TestParseSGRRejectsInvalidSpecs(t *testing.T) {
	for _, spec := range []string{
		"red",          // not a number
		"38;5",         // 256-color index missing
		"38;5;256",     // index out of range
		"38;2;1;2",     // truecolor component missing
		"38;2;1;2;300", // component out of range
		"38;9;1",       // unknown extended color mode
		"8",            // conceal: unsupported
		"-1",           // negative
	} {
		t.Run(spec, func(t *testing.T) {
			if _, err := parseSGR(spec); err == nil {
				t.Fatalf("parseSGR(%q) succeeded, want error", spec)
			}
		})
	}
}
