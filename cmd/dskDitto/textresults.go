package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/pterm/pterm"
)

// writeTextResults writes groups as plain numbered lists for --text.
func writeTextResults(w io.Writer, groups []dmap.Group) error {
	for _, g := range groups {
		if _, err := io.WriteString(w, formatTextGroup(g)); err != nil {
			return fmt.Errorf("write results: %w", err)
		}
	}
	return nil
}

// formatTextGroup lays out one group: a header naming the match, then one
// numbered line per file.
func formatTextGroup(g dmap.Group) string {
	var b strings.Builder
	b.WriteString(matchLabel(g.Match.Type) + g.Match.Key + "  \n")
	for i, f := range g.Files {
		b.WriteString(" " + strconv.Itoa(i+1) + ": " + f + " \n")
	}
	b.WriteString("\n\n")
	return b.String()
}

// writeBulletResults writes groups as coloured bullet lists for --bullet.
func writeBulletResults(w io.Writer, groups []dmap.Group) error {
	for _, g := range groups {
		items := make([]pterm.BulletListItem, 0, len(g.Files))
		for _, f := range g.Files {
			items = append(items, pterm.BulletListItem{Level: 0, Text: f})
		}
		list, err := pterm.DefaultBulletList.WithItems(items).Srender()
		if err != nil {
			return fmt.Errorf("format duplicate group: %w", err)
		}
		header := pterm.Green(matchLabel(g.Match.Type)) + pterm.Cyan(g.Match.Key)
		if _, err := io.WriteString(w, header+"\n"+list+"\n"); err != nil {
			return fmt.Errorf("write results: %w", err)
		}
	}
	return nil
}

// matchLabel names what a group's key is.
func matchLabel(matchType dmap.MatchType) string {
	switch matchType {
	case dmap.MatchName:
		return "Name: "
	case dmap.MatchFuzzy:
		return "Similar: "
	default:
		return "Hash: "
	}
}
