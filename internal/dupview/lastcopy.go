package dupview

import (
	"fmt"
	"os"
)

// lastCopyMessage explains why a marked file was left alone.
const lastCopyMessage = "no other copy would remain"

// isCopyOnDisk reports whether entry's path is still a regular file. A symlink
// doesn't count: it would dangle once the file it points to is gone.
func isCopyOnDisk(entry *FileEntry) bool {
	info, err := os.Lstat(entry.Path)
	return err == nil && info.Mode().IsRegular()
}

// survivorOnDisk returns the first unmarked copy in group that still exists on
// disk as a regular file, or nil when there is none.
func survivorOnDisk(group *Group) *FileEntry {
	if group == nil {
		return nil
	}
	for _, entry := range group.Files {
		if isKeptCopy(entry) && isCopyOnDisk(entry) {
			return entry
		}
	}
	return nil
}

// isKeptCopy reports whether entry is a copy the user is keeping: unmarked
// and not deleted.
func isKeptCopy(entry *FileEntry) bool {
	return entry != nil && !entry.Marked && entry.Status != FileStatusDeleted
}

// hasKeptCopy reports whether group still lists an unmarked copy dskDitto has
// not acted on, without checking the disk.
func hasKeptCopy(group *Group) bool {
	for _, entry := range group.Files {
		if entry != nil && !entry.Marked && !isActedOn(entry) {
			return true
		}
	}
	return false
}

// protectLastCopies unmarks the marked files of every group that has no
// unmarked copy left on disk, so a delete/link/reflink can never remove the
// last copy of a file. The files are flagged FileStatusSkipped. It returns how
// many groups were skipped.
func protectLastCopies(groups []*Group) int {
	skipped := 0
	for _, group := range groups {
		marked := markedActionEntries(group)
		if len(marked) == 0 || survivorOnDisk(group) != nil {
			continue
		}
		for _, entry := range marked {
			entry.Marked = false
			entry.Status = FileStatusSkipped
			entry.Message = lastCopyMessage
		}
		skipped++
	}
	return skipped
}

// withSkipNote appends the skipped-group count to an action's result text.
func withSkipNote(result string, skipped int) string {
	if skipped == 0 {
		return result
	}
	note := fmt.Sprintf("Skipped %d group(s) where %s.", skipped, lastCopyMessage)
	if result == "" || result == "No files were deleted." || result == "No files were converted." {
		return note
	}
	return result + " " + note
}
