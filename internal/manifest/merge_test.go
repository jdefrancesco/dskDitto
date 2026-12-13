package manifest

import "testing"

func TestMergeEntriesByRestorePathKeepsTheNewest(t *testing.T) {
	entry := func(restore, canonical string) Entry {
		return Entry{RestorePath: restore, Canonical: canonical}
	}
	tests := []struct {
		name     string
		existing []Entry
		incoming []Entry
		want     map[string]string // restore path -> canonical
	}{
		{
			name:     "new paths are added",
			existing: []Entry{entry("/a", "/keep")},
			incoming: []Entry{entry("/b", "/keep")},
			want:     map[string]string{"/a": "/keep", "/b": "/keep"},
		},
		{
			// /a was restored and then removed again while a different copy
			// was kept: only that copy is sure to exist.
			name:     "a later change replaces an earlier one",
			existing: []Entry{entry("/a", "/old-keep"), entry("/b", "/old-keep")},
			incoming: []Entry{entry("/a", "/new-keep")},
			want:     map[string]string{"/a": "/new-keep", "/b": "/old-keep"},
		},
		{
			name:     "entries without a restore path are dropped",
			existing: []Entry{entry("", "/keep")},
			incoming: []Entry{entry("/a", "/keep"), entry("", "/keep")},
			want:     map[string]string{"/a": "/keep"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MergeEntriesByRestorePath(tc.existing, tc.incoming)

			if len(got) != len(tc.want) {
				t.Fatalf("got %d entries %+v, want %d", len(got), got, len(tc.want))
			}
			for _, e := range got {
				if canonical, ok := tc.want[e.RestorePath]; !ok || canonical != e.Canonical {
					t.Fatalf("entry %s restores from %s, want %s", e.RestorePath, e.Canonical, canonical)
				}
			}
		})
	}
}
