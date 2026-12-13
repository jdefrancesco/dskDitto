package dupview

import (
	"fmt"
	"path/filepath"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/manifest"
)

type ApplyOptions struct {
	BackupPath    string
	HashAlgorithm dfs.HashAlgorithm
	SkipConfirm   bool
}

// actionSpec describes one action: what it does to a file and the words used
// to report it.
type actionSpec struct {
	apply   func(path, target string) error
	status  FileStatus
	message func(path, target string) string
	past    string // "Deleted": how a summary says it happened
	verb    string // "delete": how a summary says it failed
	outcome string // " to symlinks": what files became, if anything
}

var actionSpecs = map[Action]actionSpec{
	ActionDelete: {
		apply:   func(path, _ string) error { return dfs.RemoveFile(path) },
		status:  FileStatusDeleted,
		message: func(path, _ string) string { return fmt.Sprintf("deleted (%s)", filepath.Base(path)) },
		past:    "Deleted",
		verb:    "delete",
	},
	ActionLink: {
		apply:   dfs.LinkReplace,
		status:  FileStatusLinked,
		message: func(_, target string) string { return "linked -> " + filepath.Base(target) },
		past:    "Converted",
		verb:    "convert",
		outcome: " to symlinks",
	},
	ActionReflink: {
		apply:   dfs.ReflinkReplace,
		status:  FileStatusReflinked,
		message: func(_, target string) string { return "reflinked -> " + filepath.Base(target) },
		past:    "Converted",
		verb:    "convert",
		outcome: " to reflinks",
	},
}

// plannedMutation is one group's share of an action: the marked files to act
// on and the copy that stays behind.
type plannedMutation struct {
	hash       string
	targetPath string
	affected   []*FileEntry
}

// ApplyMarked deletes, symlinks or reflinks the marked files. Groups that would
// be left without a copy on disk are skipped first (see protectLastCopies).
// With a backup path, restore entries for the files about to change are
// written before any of them is touched, so a file that then fails to change
// keeps an entry too; restoring it finds the file intact and moves on.
// Failures on single files land in the Result; the error is for problems
// that stopped the whole run.
func ApplyMarked(groups []*Group, action Action, opts ApplyOptions) (Result, error) {
	spec, ok := actionSpecs[action]
	if !ok {
		return Result{}, fmt.Errorf("unknown action %d", action)
	}
	if opts.BackupPath != "" && opts.HashAlgorithm == "" {
		return Result{}, fmt.Errorf("backup manifest requires a hash algorithm")
	}

	skipped := protectLastCopies(groups)
	plan, err := buildMutationPlan(groups)
	if err != nil {
		return Result{}, err
	}
	backedUp, err := backUp(plan, opts)
	if err != nil {
		return Result{}, err
	}
	done, errs := executePlan(plan, spec)
	return Result{Action: action, Done: done, Errors: errs, Skipped: skipped, BackedUp: backedUp}, nil
}

func buildMutationPlan(groups []*Group) ([]plannedMutation, error) {
	plan := make([]plannedMutation, 0, len(groups))
	for _, group := range groups {
		marked := markedActionEntries(group)
		if len(marked) == 0 {
			continue
		}
		target := survivorOnDisk(group)
		if target == nil {
			return nil, fmt.Errorf("group %q has no copy left to keep", group.Title)
		}
		plan = append(plan, plannedMutation{
			hash:       fmt.Sprintf("%x", group.Hash),
			targetPath: target.Path,
			affected:   marked,
		})
	}
	return plan, nil
}

// backUp records how to restore every file in plan, when a backup path is
// set, and returns how many entries it wrote.
func backUp(plan []plannedMutation, opts ApplyOptions) (int, error) {
	if opts.BackupPath == "" {
		return 0, nil
	}
	entries, err := restoreEntries(plan, opts.HashAlgorithm)
	if err != nil {
		return 0, err
	}
	if err := manifest.AppendUnique(opts.BackupPath, entries); err != nil {
		return 0, fmt.Errorf("write restore manifest %s: %w", opts.BackupPath, err)
	}
	return len(entries), nil
}

func restoreEntries(plan []plannedMutation, algo dfs.HashAlgorithm) ([]manifest.Entry, error) {
	entries := make([]manifest.Entry, 0)
	var groupID uint64
	for _, step := range plan {
		groupID++
		for _, entry := range step.affected {
			manifestEntry, err := manifest.NewEntry(groupID, algo, step.hash, step.targetPath, entry.Path)
			if err != nil {
				return nil, err
			}
			entries = append(entries, manifestEntry)
		}
	}
	return entries, nil
}

func markedActionEntries(group *Group) []*FileEntry {
	if group == nil {
		return nil
	}

	entries := make([]*FileEntry, 0, len(group.Files))
	for _, entry := range group.Files {
		if entry == nil || !entry.Marked || entry.Status == FileStatusDeleted {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

// executePlan applies spec to every planned file and returns how many
// succeeded and the error for each one that did not.
func executePlan(plan []plannedMutation, spec actionSpec) (int, []error) {
	done := 0
	var errs []error
	for _, step := range plan {
		for _, entry := range step.affected {
			if err := applyToEntry(entry, step.targetPath, spec); err != nil {
				errs = append(errs, err)
				continue
			}
			done++
		}
	}
	return done, errs
}

// applyToEntry acts on one file and records the outcome on its entry.
func applyToEntry(entry *FileEntry, target string, spec actionSpec) error {
	entry.Marked = false
	if err := spec.apply(entry.Path, target); err != nil {
		entry.Status = FileStatusError
		entry.Message = err.Error()
		if dsklog.Dlogger != nil {
			dsklog.Dlogger.Errorf("Failed to %s %s: %v", spec.verb, entry.Path, err)
		}
		return err
	}
	entry.Status = spec.status
	entry.Message = spec.message(entry.Path, target)
	if dsklog.Dlogger != nil {
		dsklog.Dlogger.Infof("%s %s (%s)", spec.past, entry.Path, entry.Message)
	}
	return nil
}
