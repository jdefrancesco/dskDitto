package dmap

import (
	"bytes"
	"cmp"
	"slices"
)

// Group is one set of matching files.
type Group struct {
	Digest Digest
	Match  MatchInfo
	Files  []string
}

// Groups returns the groups with at least the minimum number of files, in a
// stable order: by match type, then match key, then digest. Each group's
// Files is a copy, so changing it leaves the map alone.
func (d *Dmap) Groups() []Group {
	if d == nil {
		return nil
	}
	groups := make([]Group, 0, len(d.filesMap))
	for digest, files := range d.filesMap {
		if uint(len(files)) < d.minDuplicates {
			continue
		}
		groups = append(groups, Group{
			Digest: digest,
			Match:  d.MatchInfo(digest),
			Files:  slices.Clone(files),
		})
	}
	slices.SortFunc(groups, func(a, b Group) int {
		return cmp.Or(
			cmp.Compare(a.Match.Type, b.Match.Type),
			cmp.Compare(a.Match.Key, b.Match.Key),
			bytes.Compare(a.Digest[:], b.Digest[:]),
		)
	})
	return groups
}
