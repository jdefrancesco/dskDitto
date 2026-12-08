package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

const sampleLSColors = "rs=0:di=01;34:ln=01;36:ex=01;32:fi=0:*.tar=01;31:*.JPG=01;35:*.tar.gz=33:*README=4:*.bad=nope:mi=00"

func TestParseLSColorsEmptyReturnsNil(t *testing.T) {
	for _, spec := range []string{"", "   "} {
		if got := parseLSColors(spec); got != nil {
			t.Fatalf("parseLSColors(%q) = %+v, want nil", spec, got)
		}
	}
}

func TestLSColorsNameStyle(t *testing.T) {
	colors := parseLSColors(sampleLSColors)
	if colors == nil {
		t.Fatalf("parseLSColors returned nil for a valid spec")
	}

	tests := []struct {
		name   string
		file   string
		kind   pathKind
		wantFg lipgloss.TerminalColor
		wantOK bool
	}{
		{name: "extension match", file: "backup.tar", kind: kindFile, wantFg: lipgloss.Color("1"), wantOK: true},
		{name: "extension match ignores case", file: "photo.jpg", kind: kindFile, wantFg: lipgloss.Color("5"), wantOK: true},
		{name: "longest suffix wins", file: "src.tar.gz", kind: kindFile, wantFg: lipgloss.Color("3"), wantOK: true},
		{name: "suffix without a dot", file: "README", kind: kindFile, wantFg: lipgloss.NoColor{}, wantOK: true},
		{name: "symlink uses ln", file: "backup.tar", kind: kindSymlink, wantFg: lipgloss.Color("6"), wantOK: true},
		{name: "executable uses ex", file: "run.tar", kind: kindExec, wantFg: lipgloss.Color("2"), wantOK: true},
		{name: "unmatched regular file falls back to fi", file: "notes.txt", kind: kindFile, wantFg: lipgloss.NoColor{}, wantOK: true},
		{name: "unparsable entry is skipped", file: "x.bad", kind: kindFile, wantFg: lipgloss.NoColor{}, wantOK: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			style, ok := colors.nameStyle(tc.file, tc.kind)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if got := style.GetForeground(); got != tc.wantFg {
				t.Fatalf("foreground = %#v, want %#v", got, tc.wantFg)
			}
		})
	}
}

func TestLSColorsWithoutFileEntryReportsNoStyle(t *testing.T) {
	colors := parseLSColors("di=01;34")

	if _, ok := colors.nameStyle("notes.txt", kindFile); ok {
		t.Fatalf("expected no file style when LS_COLORS sets neither fi nor a matching suffix")
	}
	dir, ok := colors.dirStyle()
	if !ok || dir.GetForeground() != lipgloss.Color("4") || !dir.GetBold() {
		t.Fatalf("dirStyle = %#v (ok=%v), want bold blue", dir.GetForeground(), ok)
	}
}

func TestSplitPathForDisplay(t *testing.T) {
	sep := string(filepath.Separator)
	full := sep + filepath.Join("home", "user", "photos", "cat.jpg")
	dir := sep + filepath.Join("home", "user", "photos") + sep

	tests := []struct {
		name     string
		visible  string
		wantDir  string
		wantName string
	}{
		{name: "whole path", visible: full, wantDir: dir, wantName: "cat.jpg"},
		{name: "annotated path", visible: full + " [symlink]", wantDir: dir, wantName: "cat.jpg [symlink]"},
		{name: "truncated inside the file name", visible: dir + "ca…", wantDir: dir, wantName: "ca…"},
		{name: "truncated inside the directory", visible: sep + "home" + sep + "us…", wantDir: sep + "home" + sep + "us…", wantName: ""},
		{name: "bare file name", visible: "cat.jpg", wantDir: "", wantName: "cat.jpg"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fullPath := full
			if tc.name == "bare file name" {
				fullPath = "cat.jpg"
			}
			gotDir, gotName := splitPathForDisplay(fullPath, tc.visible)
			if gotDir != tc.wantDir || gotName != tc.wantName {
				t.Fatalf("splitPathForDisplay = (%q, %q), want (%q, %q)", gotDir, gotName, tc.wantDir, tc.wantName)
			}
		})
	}
}

func TestPathKindOf(t *testing.T) {
	dir := t.TempDir()
	regular := filepath.Join(dir, "plain.txt")
	executable := filepath.Join(dir, "tool.sh")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatalf("write regular file: %v", err)
	}
	if err := os.WriteFile(executable, []byte("x"), 0o755); err != nil {
		t.Fatalf("write executable: %v", err)
	}
	if err := os.Symlink(regular, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	tests := []struct {
		path string
		want pathKind
	}{
		{regular, kindFile},
		{executable, kindExec},
		{link, kindSymlink},
		{filepath.Join(dir, "missing"), kindFile},
	}
	for _, tc := range tests {
		if got := pathKindOf(tc.path); got != tc.want {
			t.Errorf("pathKindOf(%s) = %v, want %v", filepath.Base(tc.path), got, tc.want)
		}
	}
}

func TestLSColorsSuffixPrecedenceMatchesLs(t *testing.T) {
	// GNU ls uses the last matching entry in LS_COLORS order, not the longest.
	tests := []struct {
		name string
		spec string
		want lipgloss.Color
	}{
		{name: "longer suffix listed last", spec: "*.gz=32:*.tar.gz=31", want: lipgloss.Color("1")},
		{name: "shorter suffix listed last", spec: "*.tar.gz=31:*.gz=32", want: lipgloss.Color("2")},
		{name: "duplicate key, last wins", spec: "*.gz=31:*.gz=32", want: lipgloss.Color("2")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			style, ok := parseLSColors(tc.spec).nameStyle("a.tar.gz", kindFile)
			if !ok || style.GetForeground() != tc.want {
				t.Fatalf("a.tar.gz foreground = %#v (ok=%v), want %#v", style.GetForeground(), ok, tc.want)
			}
		})
	}
}

func TestLSColorsFallsBackToLsDefaults(t *testing.T) {
	// ls colors directories, symlinks and executables even when LS_COLORS
	// doesn't mention them.
	colors := parseLSColors("*.gz=32")

	dir, ok := colors.dirStyle()
	if !ok || dir.GetForeground() != lipgloss.Color("4") || !dir.GetBold() {
		t.Errorf("default di = %#v bold=%v (ok=%v), want bold 4", dir.GetForeground(), dir.GetBold(), ok)
	}
	if style, _ := colors.nameStyle("c.gz", kindExec); style.GetForeground() != lipgloss.Color("2") || !style.GetBold() {
		t.Errorf("default ex = %#v bold=%v, want bold 2", style.GetForeground(), style.GetBold())
	}
	if style, _ := colors.nameStyle("c.gz", kindSymlink); style.GetForeground() != lipgloss.Color("6") || !style.GetBold() {
		t.Errorf("default ln = %#v bold=%v, want bold 6", style.GetForeground(), style.GetBold())
	}
	if style, _ := colors.nameStyle("c.gz", kindFile); style.GetForeground() != lipgloss.Color("2") || style.GetBold() {
		t.Errorf("suffix = %#v bold=%v, want plain 2", style.GetForeground(), style.GetBold())
	}
}

func TestLSColorsLinkTargetColorsSymlinksByName(t *testing.T) {
	colors := parseLSColors("ln=target:*.jpg=35")

	style, ok := colors.nameStyle("cat.jpg", kindSymlink)
	if !ok || style.GetForeground() != lipgloss.Color("5") {
		t.Fatalf("ln=target symlink = %#v (ok=%v), want the *.jpg color 5", style.GetForeground(), ok)
	}
}
