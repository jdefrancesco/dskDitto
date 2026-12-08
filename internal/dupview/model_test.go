package dupview

import (
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

func TestFormatGroupTitleFuzzy(t *testing.T) {
	title := FormatGroupTitle(dmap.Digest{}, dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content >=85%"}, 3, 4096)
	if !strings.Contains(title, "Similar: near-content >=85%") {
		t.Fatalf("expected fuzzy title prefix, got %q", title)
	}
}

func TestFormatGroupTitleIsCompact(t *testing.T) {
	hash := dmap.Digest{0x55, 0xe5, 0x93, 0x4a, 0xee, 0x84, 0xf7, 0x44}

	tests := []struct {
		name  string
		info  dmap.MatchInfo
		count int
		size  uint64
		want  string
	}{
		{
			name:  "content match uses short hash and plain size",
			info:  dmap.MatchInfo{Type: dmap.MatchContent},
			count: 2,
			size:  80424,
			want:  "55e5934 - 2 files - 78.54 KiB",
		},
		{
			name:  "name match keeps its key",
			info:  dmap.MatchInfo{Type: dmap.MatchName, Key: "notes.txt"},
			count: 3,
			size:  512,
			want:  "Name: notes.txt - 3 files - 512 B",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatGroupTitle(hash, tc.info, tc.count, tc.size)
			if got != tc.want {
				t.Fatalf("FormatGroupTitle = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShortHashIsSevenHexChars(t *testing.T) {
	hash := dmap.Digest{0x00, 0x11, 0x22, 0x33, 0x44}

	if got, want := ShortHash(hash), "0011223"; got != want {
		t.Fatalf("ShortHash = %q, want %q", got, want)
	}
}

func TestAutoMarkGroupSkipsFuzzy(t *testing.T) {
	group := &Group{
		MatchInfo: dmap.MatchInfo{Type: dmap.MatchFuzzy, Key: "near-content"},
		Files: []*FileEntry{
			{Path: "/tmp/a"},
			{Path: "/tmp/b"},
		},
	}

	AutoMarkGroup(group)
	if group.Files[0].Marked || group.Files[1].Marked {
		t.Fatalf("expected fuzzy group entries to remain unmarked")
	}
}
