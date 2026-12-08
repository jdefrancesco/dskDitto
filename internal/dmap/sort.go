package dmap

import (
	"slices"
	"strings"
)

// SortPaths orders the paths inside every group by full path, ignoring case,
// with a case-sensitive comparison as the tie break for paths that differ only
// in case.
//
// Files are discovered by concurrent walkers, so without this the order inside
// a group (and with it the copy that is kept by default) can change from run to
// run. Each group receives a new sorted slice; slices handed out earlier by Get
// or GetMap are left untouched.
//
// Call it once the scan is complete and before FilterToDigest, which moves the
// single-file target to the front of its group.
func (d *Dmap) SortPaths() {
	if d == nil {
		return
	}
	for hash, paths := range d.filesMap {
		if len(paths) < 2 {
			continue
		}
		d.filesMap[hash] = sortedPaths(paths)
	}
}

// sortedPaths returns a sorted copy of paths.
func sortedPaths(paths []string) []string {
	sorted := slices.Clone(paths)
	slices.SortFunc(sorted, comparePaths)
	return sorted
}

func comparePaths(a, b string) int {
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
