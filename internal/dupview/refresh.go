package dupview

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
)

// defaultMinDuplicates is the smallest group worth listing: one file and
// one copy of it.
const defaultMinDuplicates = 2

// UnreachableMessage is shown instead of emptying the list when an automatic
// refresh finds none of the listed files.
const UnreachableMessage = "None of the listed files can be found; is a drive unmounted? Press r to drop them."

// RefreshCheck is what a background re-check of the listed files found.
type RefreshCheck struct {
	Missing map[string]bool
	Checked int
	// Manual is set when the user asked for the check.
	Manual bool
	// Took is how long the check ran, which spaces out automatic re-checks.
	Took time.Duration
}

// CheckFiles looks for the paths that no longer exist. It touches only the
// disk and the slice it is given, so it can run in the background.
func CheckFiles(paths []string, manual bool) RefreshCheck {
	start := time.Now()
	missing := findMissing(paths)
	return RefreshCheck{Missing: missing, Checked: len(paths), Manual: manual, Took: time.Since(start)}
}

// Refresh applies a finished check to groups and returns the new list with a
// message for the status line (empty when there is nothing to say). When an
// automatic check finds every file missing, a drive or network share has more
// likely gone away than every copy been deleted, so the list is left as it is
// rather than emptied; a check the user asked for always applies.
func Refresh(groups []*Group, check RefreshCheck, minDuplicates uint) (RefreshResult, string) {
	if !check.Manual && check.Checked > 0 && len(check.Missing) >= check.Checked {
		return RefreshResult{Groups: groups}, UnreachableMessage
	}
	result := prune(groups, check.Missing, minDuplicates)
	return result, refreshMessage(result, check.Manual)
}

// RefreshResult is the duplicate list after files that vanished from disk
// were taken out of it.
type RefreshResult struct {
	Groups        []*Group
	MissingFiles  int
	DroppedGroups int
}

// PendingPaths lists the files dskDitto has not acted on yet. Only these
// are re-checked: files it deleted or linked already show their outcome.
func PendingPaths(groups []*Group) []string {
	var paths []string
	for _, group := range groups {
		for _, entry := range group.Files {
			if isActedOn(entry) {
				continue
			}
			paths = append(paths, entry.Path)
		}
	}
	return paths
}

// findMissing returns the paths that no longer exist. A symlink counts as
// present even when its target is gone, because the link itself is the
// listed file. Paths that cannot be checked for another reason (such as
// permissions) are kept, since they may still be there.
func findMissing(paths []string) map[string]bool {
	missing := make(map[string]bool)
	for _, path := range paths {
		if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			missing[path] = true
		}
	}
	return missing
}

// prune returns the groups without the missing files. Groups left with
// fewer than minDuplicates files, or with no file left to act on, are
// dropped. When a group's kept copy is gone, the default selection is applied
// again so one copy is still kept. The groups passed in are not changed.
func prune(groups []*Group, missing map[string]bool, minDuplicates uint) RefreshResult {
	minimum := max(int(minDuplicates), defaultMinDuplicates)
	result := RefreshResult{Groups: make([]*Group, 0, len(groups))}
	for _, group := range groups {
		files := presentFiles(group, missing)
		removed := len(group.Files) - len(files)
		result.MissingFiles += removed
		switch {
		case removed == 0:
			result.Groups = append(result.Groups, group)
		case len(files) < minimum || !hasPending(files):
			result.DroppedGroups++
		default:
			result.Groups = append(result.Groups, regroup(group, files))
		}
	}
	return result
}

// refreshMessage describes a refresh for the status line. A refresh that
// found nothing says so only when the user asked for it.
func refreshMessage(result RefreshResult, manual bool) string {
	if result.MissingFiles == 0 {
		if manual {
			return "All listed files still exist."
		}
		return ""
	}
	files := fmt.Sprintf("%d %s no longer %s", result.MissingFiles,
		plural(result.MissingFiles, "file", "files"), plural(result.MissingFiles, "exists", "exist"))
	if result.DroppedGroups == 0 {
		return files + "."
	}
	return fmt.Sprintf("%s; removed %d %s.", files,
		result.DroppedGroups, plural(result.DroppedGroups, "group", "groups"))
}

// presentFiles copies the group's entries that are still on disk.
func presentFiles(group *Group, missing map[string]bool) []*FileEntry {
	files := make([]*FileEntry, 0, len(group.Files))
	for _, entry := range group.Files {
		if !isActedOn(entry) && missing[entry.Path] {
			continue
		}
		copied := *entry
		files = append(files, &copied)
	}
	return files
}

// regroup builds a copy of group holding files, with its size and title
// brought up to date.
func regroup(group *Group, files []*FileEntry) *Group {
	updated := *group
	updated.Files = files
	updated.TotalSz = 0
	for _, entry := range files {
		updated.TotalSz += entry.Size
	}
	updated.Title = FormatGroupTitle(group.Hash, group.MatchInfo, len(files), updated.TotalSz)
	if GroupHasMarks(&updated) && !hasKeptCopy(&updated) {
		AutoMarkGroup(&updated)
	}
	// AutoMarkGroup leaves similar files alone, so if no copy is kept yet,
	// keep them all rather than leave every one marked.
	if !hasKeptCopy(&updated) {
		unmarkGroup(&updated)
	}
	return &updated
}

func hasPending(files []*FileEntry) bool {
	for _, entry := range files {
		if !isActedOn(entry) {
			return true
		}
	}
	return false
}

func plural(count int, one, many string) string {
	if count == 1 {
		return one
	}
	return many
}

// GroupIndex returns the position of the group with hash, or -1. Each group
// has its own hash, so it finds a group again after the list changes.
func GroupIndex(groups []*Group, hash dmap.Digest) int {
	for i, group := range groups {
		if group.Hash == hash {
			return i
		}
	}
	return -1
}
