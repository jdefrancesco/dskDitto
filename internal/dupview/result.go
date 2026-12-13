package dupview

import (
	"errors"
	"fmt"
	"strings"
)

// Result reports what one ApplyMarked run did.
type Result struct {
	Action   Action
	Done     int     // files deleted, linked or reflinked
	Errors   []error // one for each file the action failed on
	Skipped  int     // groups left alone so a copy remains
	BackedUp int     // restore entries written to the backup before acting
}

// Err joins the per-file failures, or returns nil when there were none.
func (r Result) Err() error {
	return errors.Join(r.Errors...)
}

// Summary describes the run in a sentence or two for the user.
func (r Result) Summary() string {
	parts := make([]string, 0, 2)
	if text := r.outcomeText(); text != "" {
		parts = append(parts, text)
	}
	if r.Skipped > 0 {
		parts = append(parts, fmt.Sprintf("Skipped %d group(s) where %s.", r.Skipped, lastCopyMessage))
	}
	return strings.Join(parts, " ")
}

func (r Result) outcomeText() string {
	spec := actionSpecs[r.Action]
	failed := len(r.Errors)
	switch {
	case r.Done == 0 && failed == 0 && r.Skipped > 0:
		return ""
	case r.Done == 0 && failed == 0:
		return fmt.Sprintf("No files were %s.", strings.ToLower(spec.past))
	case failed == 0:
		return fmt.Sprintf("%s %d file(s)%s.", spec.past, r.Done, spec.outcome)
	case r.Done == 0:
		return fmt.Sprintf("Failed to %s %d file(s)%s.", spec.verb, failed, spec.outcome)
	default:
		return fmt.Sprintf("%s %d file(s); %d error(s) occurred.", spec.past, r.Done, failed)
	}
}
