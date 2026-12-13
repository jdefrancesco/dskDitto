package main

import (
	"fmt"
	"os"

	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
)

// keepActionNames names each action in the error --remove returns when some
// files could not be changed.
var keepActionNames = map[dupview.Action]string{
	dupview.ActionDelete:  "removal",
	dupview.ActionLink:    "linking",
	dupview.ActionReflink: "reflinking",
}

// keepAction returns what --remove does to the extra copies: link or reflink
// them when asked to, otherwise delete them.
func keepAction(opts commandOptions) dupview.Action {
	switch {
	case opts.linkMode:
		return dupview.ActionLink
	case opts.reflinkMode:
		return dupview.ActionReflink
	default:
		return dupview.ActionDelete
	}
}

// applyKeep keeps the first opts.keep copies in every group and deletes, links
// or reflinks the rest. It uses the same code as the TUI and GUI, so a group
// whose kept copies are gone from disk is skipped rather than emptied.
func applyKeep(dMap *dmap.Dmap, opts commandOptions, applyOpts dupview.ApplyOptions) error {
	groups := dupview.New(dMap, dupview.Options{SkipAutoMark: true}).Groups
	dupview.MarkAllButFirst(groups, opts.keep)

	action := keepAction(opts)
	result, err := dupview.ApplyMarked(groups, action, applyOpts)
	if err != nil {
		return err
	}
	if result.BackedUp > 0 {
		successMsg.Printf("Added %d restore entries to %s.\n", result.BackedUp, applyOpts.BackupPath)
	}
	summary := result.Summary()
	if result.Done > 0 {
		summary += fmt.Sprintf(" Kept %d file(s) per group.", opts.keep)
	}
	fmt.Fprintln(os.Stderr, summary)
	if err := result.Err(); err != nil {
		return fmt.Errorf("%s completed with errors: %w", keepActionNames[action], err)
	}
	return nil
}
