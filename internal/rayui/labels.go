//go:build gui && cgo

package rayui

import (
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dupview"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// hashPrefix returns the same short hash the TUI shows, so a group is labelled
// identically in both front ends.
func hashPrefix(group *dupview.Group) string {
	if group == nil {
		return ""
	}
	return dupview.ShortHash(group.Hash)
}

func groupKeyLabel(group *dupview.Group) string {
	if group != nil && group.MatchInfo.Type == dmap.MatchName {
		return "Name"
	}
	if group != nil && group.MatchInfo.Type == dmap.MatchFuzzy {
		return "Similarity"
	}
	return "Hash prefix"
}

func groupKeyValue(group *dupview.Group) string {
	if group == nil {
		return ""
	}
	if group.MatchInfo.Type == dmap.MatchName {
		return group.MatchInfo.Key
	}
	if group.MatchInfo.Type == dmap.MatchFuzzy {
		return group.MatchInfo.Key
	}
	return hashPrefix(group)
}

func groupKeyText(group *dupview.Group) string {
	if group == nil {
		return ""
	}
	if group.MatchInfo.Type == dmap.MatchName {
		return "Name: " + group.MatchInfo.Key
	}
	if group.MatchInfo.Type == dmap.MatchFuzzy {
		return "Similar: " + group.MatchInfo.Key
	}
	return hashPrefix(group)
}

// footerHelp attempts to adapt to the window size.
func footerHelp(width float32) string {
	switch {
	case width < 850:
		return "arrows navigate | home/end jump | space marks | d delete | shift+L link | shift+R reflink | q exits"
	case width < 1180:
		return "jk arrows navigate | home/end jump | enter folds | space marks | a keep one | u clear | d delete | q exits"
	default:
		return "jk arrows navigate | home/end jump | enter folds | space/m mark | a keep one | u clear | d delete | shift+L link | shift+R reflink | q exits"
	}
}

func fileStatusLabel(entry *dupview.FileEntry) string {
	switch entry.Status {
	case dupview.FileStatusDeleted:
		return "DELETED"
	case dupview.FileStatusLinked:
		return "LINKED"
	case dupview.FileStatusReflinked:
		return "REFLINK"
	case dupview.FileStatusError:
		if entry.Message != "" {
			return "ERROR: " + entry.Message
		}
		return "ERROR"
	case dupview.FileStatusSkipped:
		return "SKIPPED: " + entry.Message
	default:
		return ""
	}
}

func fileStatusColor(entry *dupview.FileEntry) rl.Color {
	switch entry.Status {
	case dupview.FileStatusDeleted, dupview.FileStatusLinked, dupview.FileStatusReflinked:
		return colorSuccess
	case dupview.FileStatusError:
		return colorDanger
	case dupview.FileStatusSkipped:
		return colorWarning
	default:
		return colorMuted
	}
}
