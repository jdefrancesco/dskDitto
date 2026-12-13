package utils

import (
	"fmt"
	"math"
	"testing"
)

// Test the DisplaySize function
func TestDisplaySize(t *testing.T) {
	tests := []struct {
		bytes uint64
		want  string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{1024, "1.00 KiB"},
		{1024 * 1024, "1.00 MiB"},
		{1024 * 1024 * 1024, "1.00 GiB"},
		{1024 * 1024 * 1024 * 1024, "1.00 TiB"},
		{1024 * 1024 * 1024 * 1024 * 1024, "1.00 PiB"},
		{1024 * 1024 * 1024 * 1024 * 1024 * 1024, "1.00 EiB"},
		{234, "234 B"},
		{200034, "195.35 KiB"},
	}

	for _, test := range tests {
		got := DisplaySize(test.bytes)
		if got != test.want {
			t.Errorf("DisplaySize(%d) = %q; want %q", test.bytes, got, test.want)
		}
		fmt.Printf("Success. DisplaySize(%d) = %s\n", test.bytes, got)
	}
}

func TestParseSize(t *testing.T) {
	tests := []struct {
		input string
		want  uint64
	}{
		{"0", 0},
		{"1024", 1024},
		{"1K", KB},
		{"1KB", KB},
		{"1KiB", uint64(KiB)},
		{"1.5G", GB + GB/2},
		{"2Gi", 2 * uint64(GiB)},
		{"2GB", 2 * GB},
		{"750MiB", 750 * uint64(MiB)},
		{"1e3", 1000},
		{"512b", 512},
		{"2 GiB", 2 * uint64(GiB)},
	}

	for _, tc := range tests {
		got, err := ParseSize(tc.input)
		if err != nil {
			t.Fatalf("ParseSize(%q) returned error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseSize(%q) = %d; want %d", tc.input, got, tc.want)
		}
	}

	invalid := []string{"", "abc", "-1", "1XB"}
	for _, input := range invalid {
		if _, err := ParseSize(input); err == nil {
			t.Errorf("ParseSize(%q) expected error, got nil", input)
		}
	}
}

func TestToUint64(t *testing.T) {
	if got, ok := ToUint64(int32(42)); !ok || got != 42 {
		t.Errorf("ToUint64(int32(42)) = %d, %v; want 42, true", got, ok)
	}
	if got, ok := ToUint64(int32(-1)); ok || got != 0 {
		t.Errorf("ToUint64(int32(-1)) = %d, %v; want 0, false", got, ok)
	}
	if got, ok := ToUint64(uint64(math.MaxUint64)); !ok || got != math.MaxUint64 {
		t.Errorf("ToUint64(MaxUint64) = %d, %v; want MaxUint64, true", got, ok)
	}
	if got, ok := ToUint64(int64(math.MinInt64)); ok || got != 0 {
		t.Errorf("ToUint64(MinInt64) = %d, %v; want 0, false", got, ok)
	}
}
