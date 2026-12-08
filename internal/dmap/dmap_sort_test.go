package dmap

import (
	"slices"
	"testing"
)

func TestSortPathsOrdersEachGroupAlphabetically(t *testing.T) {
	setupLogging()

	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "case-insensitive with case-sensitive tie break",
			input: []string{"/zeta/x.bin", "/alpha/x.bin", "/AA_to_sort/x.bin", "/Alpha/x.bin"},
			want:  []string{"/AA_to_sort/x.bin", "/Alpha/x.bin", "/alpha/x.bin", "/zeta/x.bin"},
		},
		{
			name:  "already sorted group is unchanged",
			input: []string{"/a/1", "/b/1"},
			want:  []string{"/a/1", "/b/1"},
		},
		{
			name:  "nested directories sort by full path",
			input: []string{"/data/z.txt", "/data/sub/a.txt", "/data/a.txt"},
			want:  []string{"/data/a.txt", "/data/sub/a.txt", "/data/z.txt"},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			d, err := NewDmap(2)
			if err != nil {
				t.Fatalf("NewDmap: %v", err)
			}
			hash := Digest{byte(i + 1)}
			for _, p := range tc.input {
				d.AddPath(hash, p)
			}

			// Act
			d.SortPaths()

			// Assert
			got, _ := d.Get(hash)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("SortPaths order = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSortPathsSortsEveryGroup(t *testing.T) {
	setupLogging()

	// Arrange
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	groups := map[Digest][]string{
		{0x01}: {"/z/1", "/a/1"},
		{0x02}: {"/y/2", "/c/2", "/b/2"},
		{0x03}: {"/only/one"},
	}
	for hash, paths := range groups {
		for _, p := range paths {
			d.AddPath(hash, p)
		}
	}

	// Act
	d.SortPaths()

	// Assert
	for hash, paths := range groups {
		want := slices.Sorted(slices.Values(paths))
		got, _ := d.Get(hash)
		if !slices.Equal(got, want) {
			t.Fatalf("group %x = %v, want %v", hash[0], got, want)
		}
	}
}

func TestSortPathsOnNilDmapIsNoop(t *testing.T) {
	var d *Dmap
	d.SortPaths() // must not panic
}

func TestSortPathsDoesNotMutatePreviouslyReturnedSlices(t *testing.T) {
	setupLogging()

	// Arrange
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	hash := Digest{0xAB}
	d.AddPath(hash, "/b")
	d.AddPath(hash, "/a")
	before, _ := d.Get(hash)
	snapshot := slices.Clone(before)

	// Act
	d.SortPaths()

	// Assert
	if !slices.Equal(before, snapshot) {
		t.Fatalf("SortPaths mutated a slice returned earlier: got %v, want %v", before, snapshot)
	}
}

func TestFilterToDigestAfterSortPathsKeepsTargetFirst(t *testing.T) {
	setupLogging()

	// Arrange
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	hash := Digest{0xCD}
	d.AddPath(hash, "/z/target.bin")
	d.AddPath(hash, "/a/copy.bin")
	d.AddPath(hash, "/m/copy.bin")

	// Act
	d.SortPaths()
	dups := d.FilterToDigest(hash, "/z/target.bin")

	// Assert
	if dups != 2 {
		t.Fatalf("FilterToDigest dups = %d, want 2", dups)
	}
	got, _ := d.Get(hash)
	want := []string{"/z/target.bin", "/a/copy.bin", "/m/copy.bin"}
	if !slices.Equal(got, want) {
		t.Fatalf("order after filter = %v, want %v", got, want)
	}
}
