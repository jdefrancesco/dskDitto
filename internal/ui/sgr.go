package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// SGR (Select Graphic Rendition) parameter codes. LS_COLORS and
// DSKDITTO_COLORS describe colors as ';'-separated lists of these, e.g.
// "01;34" (bold blue) or "38;5;208" (256-color orange).
const (
	sgrReset         = 0
	sgrBold          = 1
	sgrFaint         = 2
	sgrItalic        = 3
	sgrUnderline     = 4
	sgrBlink         = 5
	sgrReverse       = 7
	sgrStrikethrough = 9
	sgrNormal        = 22 // neither bold nor faint
	sgrNotItalic     = 23
	sgrNotUnderlined = 24
	sgrNotBlinking   = 25
	sgrNotReversed   = 27
	sgrNotStruck     = 29
	sgrFgFirst       = 30
	sgrFgLast        = 37
	sgrFgExtended    = 38
	sgrFgDefault     = 39
	sgrBgFirst       = 40
	sgrBgLast        = 47
	sgrBgExtended    = 48
	sgrBgDefault     = 49
	sgrBrightFgFirst = 90
	sgrBrightFgLast  = 97
	sgrBrightBgFirst = 100
	sgrBrightBgLast  = 107

	sgrExtended256  = 5
	sgrExtendedRGB  = 2
	ansiBrightStart = 8
	maxColorByte    = 255
)

// sgrAttributes holds the codes that switch a single text attribute on or off.
var sgrAttributes = map[int]func(lipgloss.Style) lipgloss.Style{
	sgrBold:          func(s lipgloss.Style) lipgloss.Style { return s.Bold(true) },
	sgrFaint:         func(s lipgloss.Style) lipgloss.Style { return s.Faint(true) },
	sgrItalic:        func(s lipgloss.Style) lipgloss.Style { return s.Italic(true) },
	sgrUnderline:     func(s lipgloss.Style) lipgloss.Style { return s.Underline(true) },
	sgrBlink:         func(s lipgloss.Style) lipgloss.Style { return s.Blink(true) },
	sgrReverse:       func(s lipgloss.Style) lipgloss.Style { return s.Reverse(true) },
	sgrStrikethrough: func(s lipgloss.Style) lipgloss.Style { return s.Strikethrough(true) },
	sgrNormal:        func(s lipgloss.Style) lipgloss.Style { return s.UnsetBold().UnsetFaint() },
	sgrNotItalic:     func(s lipgloss.Style) lipgloss.Style { return s.UnsetItalic() },
	sgrNotUnderlined: func(s lipgloss.Style) lipgloss.Style { return s.UnsetUnderline() },
	sgrNotBlinking:   func(s lipgloss.Style) lipgloss.Style { return s.UnsetBlink() },
	sgrNotReversed:   func(s lipgloss.Style) lipgloss.Style { return s.UnsetReverse() },
	sgrNotStruck:     func(s lipgloss.Style) lipgloss.Style { return s.UnsetStrikethrough() },
	sgrFgDefault:     func(s lipgloss.Style) lipgloss.Style { return s.UnsetForeground() },
	sgrBgDefault:     func(s lipgloss.Style) lipgloss.Style { return s.UnsetBackground() },
}

// parseSGR converts an SGR parameter list such as "01;34" into a lipgloss
// style. An empty list or "0" yields a plain style (terminal defaults), and,
// as terminals do, an empty parameter counts as 0.
func parseSGR(spec string) (lipgloss.Style, error) {
	style := lipgloss.NewStyle()
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return style, nil
	}

	params := strings.Split(spec, ";")
	for i := 0; i < len(params); i++ {
		if params[i] == "" {
			style = lipgloss.NewStyle()
			continue
		}
		code, err := parseSGRNumber(params[i])
		if err != nil {
			return lipgloss.Style{}, err
		}
		next, consumed, err := applySGR(style, code, params[i+1:])
		if err != nil {
			return lipgloss.Style{}, err
		}
		style = next
		i += consumed
	}
	return style, nil
}

// applySGR applies one SGR code to style. Extended colors (38/48) read their
// arguments from rest; consumed reports how many of them were used.
func applySGR(style lipgloss.Style, code int, rest []string) (next lipgloss.Style, consumed int, err error) {
	if apply, ok := sgrAttributes[code]; ok {
		return apply(style), 0, nil
	}
	switch {
	case code == sgrReset:
		return lipgloss.NewStyle(), 0, nil
	case code >= sgrFgFirst && code <= sgrFgLast:
		return style.Foreground(ansiColor(code - sgrFgFirst)), 0, nil
	case code >= sgrBrightFgFirst && code <= sgrBrightFgLast:
		return style.Foreground(ansiColor(code - sgrBrightFgFirst + ansiBrightStart)), 0, nil
	case code >= sgrBgFirst && code <= sgrBgLast:
		return style.Background(ansiColor(code - sgrBgFirst)), 0, nil
	case code >= sgrBrightBgFirst && code <= sgrBrightBgLast:
		return style.Background(ansiColor(code - sgrBrightBgFirst + ansiBrightStart)), 0, nil
	case code == sgrFgExtended || code == sgrBgExtended:
		color, used, err := parseExtendedColor(rest)
		if err != nil {
			return style, 0, err
		}
		if code == sgrFgExtended {
			return style.Foreground(color), used, nil
		}
		return style.Background(color), used, nil
	default:
		return style, 0, fmt.Errorf("unsupported SGR code %d", code)
	}
}

// parseExtendedColor reads the arguments of a 38/48 code: "5;N" for a
// 256-color palette index or "2;R;G;B" for a 24-bit color.
func parseExtendedColor(args []string) (lipgloss.Color, int, error) {
	if len(args) == 0 {
		return "", 0, fmt.Errorf("extended color is missing its mode (5 or 2)")
	}
	mode, err := parseSGRNumber(args[0])
	if err != nil {
		return "", 0, err
	}

	switch mode {
	case sgrExtended256:
		values, err := parseColorBytes(args[1:], 1)
		if err != nil {
			return "", 0, fmt.Errorf("256-color: %w", err)
		}
		return lipgloss.Color(strconv.Itoa(values[0])), 2, nil
	case sgrExtendedRGB:
		values, err := parseColorBytes(args[1:], 3)
		if err != nil {
			return "", 0, fmt.Errorf("24-bit color: %w", err)
		}
		return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", values[0], values[1], values[2])), 4, nil
	default:
		return "", 0, fmt.Errorf("unknown extended color mode %d (want 5 or 2)", mode)
	}
}

// parseColorBytes reads count values in the range 0-255.
func parseColorBytes(args []string, count int) ([]int, error) {
	if len(args) < count {
		return nil, fmt.Errorf("expected %d value(s), got %d", count, len(args))
	}
	values := make([]int, count)
	for i := range count {
		n, err := parseSGRNumber(args[i])
		if err != nil {
			return nil, err
		}
		if n > maxColorByte {
			return nil, fmt.Errorf("value %d is out of range 0-%d", n, maxColorByte)
		}
		values[i] = n
	}
	return values, nil
}

func parseSGRNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid SGR code %q", s)
	}
	return n, nil
}

// ansiColor returns the lipgloss color for a 16-color palette index.
func ansiColor(index int) lipgloss.Color {
	return lipgloss.Color(strconv.Itoa(index))
}
