package ui

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
)

// LS_COLORS keys this tool uses. Every duplicate is a file, so only the keys
// that can apply to a file path, plus "di" for its directory part, matter.
const (
	lsKeyDir     = "di"
	lsKeyFile    = "fi"
	lsKeySymlink = "ln"
	lsKeyExec    = "ex"

	// lsLinkTarget is the special "ln" value meaning "color a symlink like the
	// file it points to".
	lsLinkTarget = "target"

	// execPermBits is set on files that ls would color with "ex".
	execPermBits = 0o111

	// 16-color palette indexes used by ls's built-in defaults.
	ansiGreen = 2
	ansiBlue  = 4
	ansiCyan  = 6
)

var lsTypeKeys = map[string]bool{lsKeyDir: true, lsKeyFile: true, lsKeySymlink: true, lsKeyExec: true}

// pathKind is the file type that decides which LS_COLORS key colors a path.
type pathKind int

const (
	kindFile pathKind = iota
	kindSymlink
	kindExec
)

// lsColors holds the parts of a GNU LS_COLORS value that apply to the TUI's
// file list.
type lsColors struct {
	types    map[string]lipgloss.Style
	suffixes []suffixColor // in LS_COLORS order; as in ls, the last match wins
}

type suffixColor struct {
	suffix string // lower case, e.g. ".jpg"
	style  lipgloss.Style
}

var (
	pathColorsMu sync.RWMutex
	pathColors   *lsColors
)

func currentPathColors() *lsColors {
	pathColorsMu.RLock()
	defer pathColorsMu.RUnlock()
	return pathColors
}

func setPathColors(colors *lsColors) {
	pathColorsMu.Lock()
	defer pathColorsMu.Unlock()
	pathColors = colors
}

// parseLSColors reads a GNU LS_COLORS value ("di=01;34:*.jpg=01;35:...") on
// top of ls's built-in defaults for directories, symlinks and executables.
// Keys that don't apply to a file list are ignored, and entries whose colors
// can't be parsed are skipped and logged, matching how tolerant ls is of a
// shared, system-wide setting. It returns nil when spec is empty.
func parseLSColors(spec string) *lsColors {
	if strings.TrimSpace(spec) == "" {
		return nil
	}
	colors := &lsColors{types: lsDefaultTypeStyles()}
	for _, entry := range strings.Split(spec, ":") {
		colors.addEntry(strings.TrimSpace(entry))
	}
	return colors
}

// lsDefaultTypeStyles returns the colors GNU ls uses for these types when
// LS_COLORS doesn't set them: di=01;34, ln=01;36, ex=01;32.
func lsDefaultTypeStyles() map[string]lipgloss.Style {
	bold := lipgloss.NewStyle().Bold(true)
	return map[string]lipgloss.Style{
		lsKeyDir:     bold.Foreground(ansiColor(ansiBlue)),
		lsKeySymlink: bold.Foreground(ansiColor(ansiCyan)),
		lsKeyExec:    bold.Foreground(ansiColor(ansiGreen)),
	}
}

// addEntry records one key=value entry of an LS_COLORS value being parsed.
func (c *lsColors) addEntry(entry string) {
	key, value, ok := strings.Cut(entry, "=")
	if !ok || key == "" {
		return
	}
	isSuffix := strings.HasPrefix(key, "*") && len(key) > 1
	if !isSuffix && !lsTypeKeys[key] {
		return
	}
	if key == lsKeySymlink && value == lsLinkTarget {
		// A duplicate's symlink points at a file with the same content, so
		// coloring it by its own name approximates ls's "color like target".
		delete(c.types, lsKeySymlink)
		return
	}
	style, err := parseSGR(value)
	if err != nil {
		logDebugf("ignoring LS_COLORS entry %q: %v", entry, err)
		return
	}
	if isSuffix {
		c.suffixes = append(c.suffixes, suffixColor{suffix: strings.ToLower(key[1:]), style: style})
		return
	}
	c.types[key] = style
}

// dirStyle returns the "di" style, if LS_COLORS sets one.
func (c *lsColors) dirStyle() (lipgloss.Style, bool) {
	style, ok := c.types[lsKeyDir]
	return style, ok
}

// nameStyle picks the style ls would give a file name: "ln" for symlinks and
// "ex" for executables, otherwise the last matching suffix pattern
// (case-insensitive), otherwise "fi". It reports false when none is set.
func (c *lsColors) nameStyle(name string, kind pathKind) (lipgloss.Style, bool) {
	switch kind {
	case kindSymlink:
		if style, ok := c.types[lsKeySymlink]; ok {
			return style, true
		}
	case kindExec:
		if style, ok := c.types[lsKeyExec]; ok {
			return style, true
		}
	}
	lower := strings.ToLower(name)
	for i := len(c.suffixes) - 1; i >= 0; i-- {
		if strings.HasSuffix(lower, c.suffixes[i].suffix) {
			return c.suffixes[i].style, true
		}
	}
	style, ok := c.types[lsKeyFile]
	return style, ok
}

// pathKindOf reports whether path is a symlink, an executable or a plain file.
// Paths that can't be read (for example, ones just deleted) count as plain
// files: this only affects coloring.
func pathKindOf(path string) pathKind {
	info, err := os.Lstat(path)
	if err != nil {
		return kindFile
	}
	mode := info.Mode()
	switch {
	case mode&os.ModeSymlink != 0:
		return kindSymlink
	case mode.IsRegular() && mode.Perm()&execPermBits != 0:
		return kindExec
	default:
		return kindFile
	}
}

// splitPathForDisplay splits visible, a possibly truncated or annotated copy
// of fullPath, into its directory part and its file-name part. When the cut
// falls inside the directory, all of visible is directory.
func splitPathForDisplay(fullPath, visible string) (dir, name string) {
	dirLen := strings.LastIndexAny(fullPath, "/"+string(filepath.Separator)) + 1
	if dirLen == 0 {
		return "", visible
	}
	if !strings.HasPrefix(visible, fullPath[:dirLen]) {
		return visible, ""
	}
	return visible[:dirLen], visible[dirLen:]
}

// renderPath colors visible, the on-screen form of fullPath. Without
// LS_COLORS the whole path uses the theme's file style; with it, the directory
// part uses "di" and the name uses the style ls would give the file.
func renderPath(fullPath, visible string, kind pathKind) string {
	colors := currentPathColors()
	if colors == nil {
		return fileStyle.Render(visible)
	}

	dirStyle, ok := colors.dirStyle()
	if !ok {
		dirStyle = fileStyle
	}
	nameStyle, ok := colors.nameStyle(filepath.Base(fullPath), kind)
	if !ok {
		nameStyle = fileStyle
	}

	dir, name := splitPathForDisplay(fullPath, visible)
	return dirStyle.Render(dir) + nameStyle.Render(name)
}

func logDebugf(format string, args ...any) {
	if dsklog.Dlogger != nil {
		dsklog.Dlogger.Debugf(format, args...)
	}
}
