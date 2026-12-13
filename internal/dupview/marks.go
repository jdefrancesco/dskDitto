package dupview

import (
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
)

// Options controls how New builds the model.
type Options struct {
	// SkipAutoMark leaves every file unmarked instead of pre-selecting all
	// but one copy in each group.
	SkipAutoMark bool
}

// AutoMarkGroup applies the default selection to a group: every copy is
// marked except the first one dskDitto has not acted on yet, so acting on the
// group leaves exactly one copy. Files already deleted, linked or reflinked
// are neither kept nor marked. Similar (fuzzy) files are not interchangeable,
// so those groups are left alone.
func AutoMarkGroup(group *Group) {
	if group == nil || group.MatchInfo.Type == dmap.MatchFuzzy {
		return
	}
	kept := false
	for _, entry := range group.Files {
		if isActedOn(entry) {
			entry.Marked = false
			continue
		}
		entry.Marked = kept
		kept = true
		if entry.Marked && dsklog.Dlogger != nil {
			dsklog.Dlogger.Debugf("Auto-marked file for deletion: %s", entry.Path)
		}
	}
}

// MarkDuplicates applies the default selection to every group, keeping one
// copy of each.
func MarkDuplicates(groups []*Group) {
	for _, group := range groups {
		AutoMarkGroup(group)
	}
}

// UnmarkAll clears every mark, so no file will be acted on.
func UnmarkAll(groups []*Group) {
	for _, group := range groups {
		unmarkGroup(group)
	}
}

// GroupHasMarks reports whether any file in the group is marked.
func GroupHasMarks(group *Group) bool {
	if group == nil {
		return false
	}
	for _, entry := range group.Files {
		if entry.Marked {
			return true
		}
	}
	return false
}

// ToggleGroup switches a group between keeping every copy (nothing marked)
// and the default selection (all but one copy marked). It reports whether
// any mark changed.
func ToggleGroup(group *Group) bool {
	if group == nil {
		return false
	}
	if GroupHasMarks(group) {
		unmarkGroup(group)
		return true
	}
	AutoMarkGroup(group)
	return GroupHasMarks(group)
}

// MarkAllButFirst marks every copy after the first keep in each group and
// unmarks those first keep: the selection --remove, --link and --reflink act
// on from the command line.
func MarkAllButFirst(groups []*Group, keep uint) {
	for _, group := range groups {
		if group == nil {
			continue
		}
		var position uint
		for _, entry := range group.Files {
			if entry != nil {
				entry.Marked = position >= keep
			}
			position++
		}
	}
}

// isActedOn reports whether dskDitto already deleted, linked or reflinked
// the file.
func isActedOn(entry *FileEntry) bool {
	switch entry.Status {
	case FileStatusDeleted, FileStatusLinked, FileStatusReflinked:
		return true
	default:
		return false
	}
}

func unmarkGroup(group *Group) {
	for _, entry := range group.Files {
		entry.Marked = false
	}
}
