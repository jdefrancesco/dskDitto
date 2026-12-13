package dupview

import (
	"errors"
	"testing"
)

func failures(n int) []error {
	errs := make([]error, n)
	for i := range errs {
		errs[i] = errors.New("boom")
	}
	return errs
}

func TestResultSummary(t *testing.T) {
	tests := []struct {
		name   string
		result Result
		want   string
	}{
		{"delete nothing", Result{Action: ActionDelete}, "No files were deleted."},
		{"delete all", Result{Action: ActionDelete, Done: 2}, "Deleted 2 file(s)."},
		{"delete none ok", Result{Action: ActionDelete, Errors: failures(2)}, "Failed to delete 2 file(s)."},
		{"delete mixed", Result{Action: ActionDelete, Done: 1, Errors: failures(2)}, "Deleted 1 file(s); 2 error(s) occurred."},
		{"link nothing", Result{Action: ActionLink}, "No files were converted."},
		{"link all", Result{Action: ActionLink, Done: 3}, "Converted 3 file(s) to symlinks."},
		{"link none ok", Result{Action: ActionLink, Errors: failures(1)}, "Failed to convert 1 file(s) to symlinks."},
		{"link mixed", Result{Action: ActionLink, Done: 2, Errors: failures(1)}, "Converted 2 file(s); 1 error(s) occurred."},
		{"reflink nothing", Result{Action: ActionReflink}, "No files were converted."},
		{"reflink all", Result{Action: ActionReflink, Done: 2}, "Converted 2 file(s) to reflinks."},
		{"reflink none ok", Result{Action: ActionReflink, Errors: failures(2)}, "Failed to convert 2 file(s) to reflinks."},
		{"reflink mixed", Result{Action: ActionReflink, Done: 1, Errors: failures(1)}, "Converted 1 file(s); 1 error(s) occurred."},
		{"only skipped", Result{Action: ActionDelete, Skipped: 2}, "Skipped 2 group(s) where no other copy would remain."},
		{"done and skipped", Result{Action: ActionLink, Done: 1, Skipped: 1}, "Converted 1 file(s) to symlinks. Skipped 1 group(s) where no other copy would remain."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.result.Summary(); got != tc.want {
				t.Fatalf("Summary() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResultErr(t *testing.T) {
	first, second := errors.New("first"), errors.New("second")

	if err := (Result{Done: 3}).Err(); err != nil {
		t.Fatalf("Err() = %v, want nil when nothing failed", err)
	}
	err := Result{Errors: []error{first, second}}.Err()
	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatalf("Err() = %v, want both failures joined", err)
	}
}
