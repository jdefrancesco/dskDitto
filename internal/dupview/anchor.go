package dupview

import "github.com/jdefrancesco/dskDitto/internal/dmap"

// Row locates one line of the duplicate list: a group's header when File is
// negative, otherwise one of the group's files.
type Row struct {
	Group int
	File  int
}

// Anchor remembers a row by its group's hash and its file's path, so the row
// can be found again after files are taken out of the list.
type Anchor struct {
	hash dmap.Digest
	path string
	ok   bool
}

// AnchorRow returns the anchor for row. A row outside groups gives an anchor
// that matches nothing.
func AnchorRow(groups []*Group, row Row) Anchor {
	if row.Group < 0 || row.Group >= len(groups) {
		return Anchor{}
	}
	group := groups[row.Group]
	anchor := Anchor{hash: group.Hash, ok: true}
	if row.File >= 0 && row.File < len(group.Files) {
		anchor.path = group.Files[row.File].Path
	}
	return anchor
}

// GroupIn returns the index of the anchored group in groups, or -1.
func (a Anchor) GroupIn(groups []*Group) int {
	if !a.ok {
		return -1
	}
	return GroupIndex(groups, a.hash)
}

// RowIn returns the index in rows of the anchored file, falling back to its
// group's header, or -1 when neither is listed.
func (a Anchor) RowIn(groups []*Group, rows []Row) int {
	group := a.GroupIn(groups)
	if group < 0 {
		return -1
	}
	header := -1
	for i, row := range rows {
		if row.Group != group {
			continue
		}
		if row.File < 0 {
			header = i
			continue
		}
		if a.path != "" && groups[group].Files[row.File].Path == a.path {
			return i
		}
	}
	return header
}
