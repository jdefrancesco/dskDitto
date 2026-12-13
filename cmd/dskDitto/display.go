package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jdefrancesco/dskDitto/internal/buildinfo"
	"github.com/jdefrancesco/dskDitto/internal/ui"

	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
)

// Environment variables, besides NO_COLOR, that control colors.
const (
	colorsEnvVar   = "DSKDITTO_COLORS"
	lsColorsEnvVar = "LS_COLORS"
)

// setupColors applies --no-color/NO_COLOR, --color-safe, DSKDITTO_COLORS and
// LS_COLORS to the TUI and to pterm's console output, and reports whether
// colors are off. Invalid DSKDITTO_COLORS entries are reported on stderr and
// skipped; they don't stop the run.
func setupColors(opts commandOptions) bool {
	disabled := colorsDisabled(opts, os.Getenv(noColorEnvVar))
	if disabled {
		// pterm forces color on when it loads, so it has to be turned off here.
		pterm.DisableColor()
	}

	err := ui.ConfigureColors(ui.ColorOptions{
		Disabled:  disabled,
		Safe:      opts.colorSafe,
		Overrides: os.Getenv(colorsEnvVar),
		LSColors:  os.Getenv(lsColorsEnvVar),
	})
	if err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			fmt.Fprintf(os.Stderr, "warning: %s\n", line)
		}
	}
	return disabled
}

// showHeader writes the dskDitto banner to w.
// When safe is true, it avoids explicit colors to maximize contrast across themes.
func showHeader(w io.Writer, safe bool) {
	// The banner is decoration on stderr: failing to draw it is no reason to
	// stop, so write errors are not reported.
	_, _ = fmt.Fprintln(w)

	leftStyle := pterm.NewStyle(pterm.FgLightGreen)
	rightStyle := pterm.NewStyle(pterm.FgLightWhite)
	if safe {
		leftStyle = pterm.NewStyle()
		rightStyle = pterm.NewStyle()
	}

	_ = pterm.DefaultBigText.WithWriter(w).WithLetters(
		putils.LettersFromStringWithStyle("dsk", leftStyle),
		putils.LettersFromStringWithStyle("Ditto", rightStyle),
	).Render()
}

func showVersion() {
	fmt.Printf("Version: %s\n", buildinfo.Version)
	fmt.Printf("Github: https://github.com/jdefrancesco/dskDitto\n")
	// Get rid of pesky percent sign some shells show if new line isn't printed correctly.
	fmt.Println("")
}
