package ui

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleMu sync.RWMutex

	titleStyle          lipgloss.Style
	dividerStyle        lipgloss.Style
	cursorActiveStyle   lipgloss.Style
	cursorInactiveStyle lipgloss.Style
	groupStyle          lipgloss.Style
	groupCollapsedStyle lipgloss.Style
	fileStyle           lipgloss.Style
	markedStyle         lipgloss.Style
	unmarkedStyle       lipgloss.Style
	statusDeletedStyle  lipgloss.Style
	statusErrorStyle    lipgloss.Style
	statusInfoStyle     lipgloss.Style
	footerStyle         lipgloss.Style
	resultStyle         lipgloss.Style
	emptyStateStyle     lipgloss.Style
	confirmPanelStyle   lipgloss.Style
	confirmCodeStyle    lipgloss.Style
	confirmInputStyle   lipgloss.Style
	errorTextStyle      lipgloss.Style
)

// mutedTextColor is the default theme's color for secondary text: group lines
// and the key help at the bottom.
var mutedTextColor = lipgloss.AdaptiveColor{Light: "#4B5563", Dark: "#9CA3AF"}

type uiTheme int

const (
	themeDefault uiTheme = iota
	themeSafe
)

func init() {
	applyTheme(themeDefault)
}

// ColorOptions says how the TUI should color its output.
type ColorOptions struct {
	// Disabled turns every color off (--no-color or NO_COLOR). The TUI then
	// uses only bold, faint and reverse video, and ignores Overrides and LSColors.
	Disabled bool
	// Safe selects the conservative palette (--color-safe): no built-in
	// colors, but Overrides and LSColors still apply.
	Safe bool
	// Overrides is the DSKDITTO_COLORS value, e.g. "group=2:cursor=1;31".
	Overrides string
	// LSColors is the LS_COLORS value used to color file paths.
	LSColors string
}

// ConfigureColors sets up the TUI styles from opts. Call it before LaunchTUI.
// DSKDITTO_COLORS entries that can't be used are skipped and reported together
// in the returned error; the rest still take effect.
func ConfigureColors(opts ColorOptions) error {
	if opts.Disabled {
		applyTheme(themeSafe)
		setPathColors(nil)
		return nil
	}

	theme := themeDefault
	if opts.Safe {
		theme = themeSafe
	}
	applyTheme(theme)
	setPathColors(parseLSColors(opts.LSColors))
	return applyOverrides(opts.Overrides)
}

// styleOverride applies one DSKDITTO_COLORS value to the styles it controls.
type styleOverride func(spec lipgloss.Style)

// overrideTargets maps each DSKDITTO_COLORS element name to the TUI styles it
// recolors. The names are documented in the README.
func overrideTargets() map[string]styleOverride {
	text := func(targets ...*lipgloss.Style) styleOverride {
		return func(spec lipgloss.Style) {
			for _, target := range targets {
				*target = restyle(*target, spec)
			}
		}
	}
	return map[string]styleOverride{
		"title":    text(&titleStyle),
		"divider":  text(&dividerStyle),
		"cursor":   text(&cursorActiveStyle),
		"group":    text(&groupStyle, &groupCollapsedStyle),
		"file":     text(&fileStyle),
		"marked":   text(&markedStyle),
		"unmarked": text(&unmarkedStyle),
		"done":     text(&statusDeletedStyle),
		"error":    text(&statusErrorStyle, &errorTextStyle),
		"info":     text(&statusInfoStyle, &emptyStateStyle),
		"footer":   text(&footerStyle),
		"result":   text(&resultStyle),
		"code":     text(&confirmCodeStyle),
		"input":    text(&confirmInputStyle),
		"border": func(spec lipgloss.Style) {
			confirmPanelStyle = confirmPanelStyle.BorderForeground(spec.GetForeground())
		},
	}
}

// restyle replaces the colors and text attributes of base with those of spec,
// keeping its layout (padding, borders, width).
func restyle(base, spec lipgloss.Style) lipgloss.Style {
	return base.
		UnsetForeground().
		UnsetBackground().
		UnsetBold().
		UnsetFaint().
		UnsetItalic().
		UnsetUnderline().
		UnsetBlink().
		UnsetReverse().
		UnsetStrikethrough().
		Inherit(spec)
}

// applyOverrides applies a DSKDITTO_COLORS value: ':'-separated
// element=SGR entries, the same syntax LS_COLORS uses.
func applyOverrides(spec string) error {
	if strings.TrimSpace(spec) == "" {
		return nil
	}

	styleMu.Lock()
	defer styleMu.Unlock()

	targets := overrideTargets()
	var errs []error
	for _, entry := range strings.Split(spec, ":") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			errs = append(errs, fmt.Errorf("DSKDITTO_COLORS entry %q: expected element=color", entry))
			continue
		}
		apply, known := targets[key]
		if !known {
			errs = append(errs, fmt.Errorf("DSKDITTO_COLORS: unknown element %q (valid: %s)", key, strings.Join(sortedKeys(targets), ", ")))
			continue
		}
		style, err := parseSGR(value)
		if err != nil {
			errs = append(errs, fmt.Errorf("DSKDITTO_COLORS %s: %w", entry, err))
			continue
		}
		apply(style)
	}
	return errors.Join(errs...)
}

func sortedKeys(m map[string]styleOverride) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func applyTheme(theme uiTheme) {
	styleMu.Lock()
	defer styleMu.Unlock()

	switch theme {
	case themeSafe:
		// "Safe" theme: avoid picking colors entirely.
		// Some terminals/themes remap both truecolor and ANSI palettes in surprising ways.
		// Using terminal defaults plus basic text attributes tends to maximize contrast.
		titleStyle = lipgloss.NewStyle().Bold(true).PaddingBottom(0)
		dividerStyle = lipgloss.NewStyle().Faint(true)
		cursorActiveStyle = lipgloss.NewStyle().Reverse(true).Bold(true)
		cursorInactiveStyle = lipgloss.NewStyle()
		groupStyle = lipgloss.NewStyle().Bold(true)
		groupCollapsedStyle = lipgloss.NewStyle().Bold(true)
		fileStyle = lipgloss.NewStyle()
		markedStyle = lipgloss.NewStyle().Bold(true)
		unmarkedStyle = lipgloss.NewStyle().Faint(true)
		statusDeletedStyle = lipgloss.NewStyle().Bold(true)
		statusErrorStyle = lipgloss.NewStyle().Bold(true).Underline(true)
		statusInfoStyle = lipgloss.NewStyle().Faint(true)
		footerStyle = lipgloss.NewStyle().Faint(true)
		resultStyle = lipgloss.NewStyle().Bold(true)
		emptyStateStyle = lipgloss.NewStyle().Faint(true).Italic(true)
		confirmPanelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
		confirmCodeStyle = lipgloss.NewStyle().Bold(true)
		confirmInputStyle = lipgloss.NewStyle().Bold(true)
		errorTextStyle = lipgloss.NewStyle().Bold(true).Underline(true)
	default:
		// Default theme: adaptive truecolor/hex tuned for light+dark.
		titleStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#065F46", Dark: "#A6E22E"}).Bold(true).PaddingBottom(0)
		dividerStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#3F3F46"})
		cursorActiveStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#FF5555"}).Bold(true)
		cursorInactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#5C6370"})
		// Group lines are secondary to the file paths, so they use the muted
		// color rather than competing with them.
		groupStyle = lipgloss.NewStyle().Foreground(mutedTextColor)
		groupCollapsedStyle = lipgloss.NewStyle().Foreground(mutedTextColor)
		fileStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#111827", Dark: "#E5E5E5"})
		markedStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#50FA7B"}).Bold(true)
		unmarkedStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#9CA3AF", Dark: "#6B7280"})
		statusDeletedStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#50FA7B"}).Bold(true)
		statusErrorStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#FF5555"}).Bold(true)
		statusInfoStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#4B5563", Dark: "#7F848E"})
		footerStyle = lipgloss.NewStyle().Foreground(mutedTextColor)
		resultStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FFB86C"})
		emptyStateStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#6C7086"}).Italic(true)
		confirmPanelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#86fb71ff"}).Padding(1, 2)
		confirmCodeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#92400E", Dark: "#FBBF24"})
		confirmInputStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#111827", Dark: "#E2E8F0"})
		errorTextStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}).Bold(true)
	}
}
