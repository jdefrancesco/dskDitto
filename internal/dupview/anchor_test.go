package dupview

import (
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

func TestAnchorFindsTheSameRowAfterTheListChanges(t *testing.T) {
	before := []*Group{
		{Hash: dmap.Digest{1}, Files: entriesOf("/a1", "/a2")},
		{Hash: dmap.Digest{2}, Files: entriesOf("/b1", "/b2")},
	}
	after := []*Group{{Hash: dmap.Digest{2}, Files: entriesOf("/b1", "/b2")}}
	afterRows := []Row{{Group: 0, File: -1}, {Group: 0, File: 0}, {Group: 0, File: 1}}

	tests := []struct {
		name string
		row  Row
		rows []Row
		want int
	}{
		{name: "file row", row: Row{Group: 1, File: 1}, rows: afterRows, want: 2},
		{name: "group row", row: Row{Group: 1, File: -1}, rows: afterRows, want: 0},
		{name: "collapsed group falls back to its header", row: Row{Group: 1, File: 1}, rows: afterRows[:1], want: 0},
		{name: "dropped group", row: Row{Group: 0, File: 0}, rows: afterRows, want: -1},
		{name: "row out of range", row: Row{Group: 5, File: -1}, rows: afterRows, want: -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			anchor := AnchorRow(before, tc.row)
			if got := anchor.RowIn(after, tc.rows); got != tc.want {
				t.Fatalf("RowIn = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAnchorGroupIn(t *testing.T) {
	before := []*Group{{Hash: dmap.Digest{1}}, {Hash: dmap.Digest{2}}}
	after := []*Group{{Hash: dmap.Digest{2}}}

	if got := AnchorRow(before, Row{Group: 1, File: -1}).GroupIn(after); got != 0 {
		t.Fatalf("GroupIn = %d, want 0", got)
	}
	if got := AnchorRow(before, Row{Group: -1, File: -1}).GroupIn(after); got != -1 {
		t.Fatalf("GroupIn = %d, want -1 for no group", got)
	}
}
