package dmap

import (
	"slices"
	"testing"
)

func digestOf(b byte) Digest {
	var d Digest
	d[0] = b
	return d
}

func TestGroupsSkipsSmallGroupsAndSortsByMatch(t *testing.T) {
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	d.AddNamePath("same.txt", "/a/same.txt")
	d.AddNamePath("same.txt", "/b/same.txt")
	d.AddPath(digestOf(2), "/x/1")
	d.AddPath(digestOf(2), "/x/2")
	d.AddPath(digestOf(1), "/y/1")
	d.AddPath(digestOf(1), "/y/2")
	d.AddPath(digestOf(3), "/lonely")

	groups := d.Groups()

	var got [][]string
	for _, g := range groups {
		got = append(got, g.Files)
	}
	want := [][]string{{"/y/1", "/y/2"}, {"/x/1", "/x/2"}, {"/a/same.txt", "/b/same.txt"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Groups files = %v, want %v", got, want)
	}
	if groups[0].Digest != digestOf(1) || groups[0].Match.Type != MatchContent {
		t.Errorf("first group = %+v, want content group of digest 1", groups[0])
	}
	if groups[2].Match != (MatchInfo{Type: MatchName, Key: "same.txt"}) {
		t.Errorf("last group match = %+v, want name same.txt", groups[2].Match)
	}
}

func TestGroupsReturnsCopies(t *testing.T) {
	d, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap: %v", err)
	}
	d.AddPath(digestOf(1), "/y/1")
	d.AddPath(digestOf(1), "/y/2")

	d.Groups()[0].Files[0] = "changed"

	if files, _ := d.Get(digestOf(1)); files[0] != "/y/1" {
		t.Fatalf("map changed through Groups: %v", files)
	}
}

func TestGroupsOfNilMapIsEmpty(t *testing.T) {
	var d *Dmap

	if groups := d.Groups(); len(groups) != 0 {
		t.Fatalf("Groups of nil map = %v, want none", groups)
	}
}
