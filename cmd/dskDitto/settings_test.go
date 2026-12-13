package main

import (
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dwalk"
)

func TestParseSizeFlag(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int64
		wantErr string
	}{
		{name: "binary suffix", value: "2KiB", want: 2048},
		{name: "plain bytes", value: "512", want: 512},
		{name: "not a size", value: "lots", wantErr: "invalid value for --min-size"},
		{name: "beyond int64", value: "10000000000000000000", wantErr: "exceeds supported file size limit"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSizeFlag("min-size", tc.value)

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parseSizeFlag(%q) error = %v, want %q", tc.value, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("parseSizeFlag(%q) = %d, %v; want %d", tc.value, got, err, tc.want)
			}
		})
	}
}

func TestCheckModes(t *testing.T) {
	tests := []struct {
		name    string
		opts    commandOptions
		want    modeSettings
		wantErr string
	}{
		{name: "plain scan", opts: commandOptions{}, want: modeSettings{}},
		{name: "name only", opts: commandOptions{nameOnly: true}, want: modeSettings{shallow: true}},
		{
			name: "fuzzy minimum size",
			opts: commandOptions{fuzzy: true, fuzzyThreshold: 75, fuzzyMinSize: "4KiB"},
			want: modeSettings{fuzzyMinFileSize: 4096},
		},
		{name: "fuzzy minimum size off", opts: commandOptions{fuzzy: true, fuzzyThreshold: 75, fuzzyMinSize: "0"}, want: modeSettings{}},
		{name: "link and reflink", opts: commandOptions{linkMode: true, reflinkMode: true}, wantErr: "--link and --reflink cannot be combined"},
		{name: "bad fuzzy threshold", opts: commandOptions{fuzzy: true, fuzzyThreshold: 500}, wantErr: "invalid fuzzy invocation"},
		{name: "bad fuzzy minimum size", opts: commandOptions{fuzzy: true, fuzzyThreshold: 75, fuzzyMinSize: "lots"}, wantErr: "--fuzzy-min-size"},
		{name: "shallow with backup", opts: commandOptions{nameOnly: true, backupFile: "b.jsonl"}, wantErr: "warning:"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := checkModes(tc.opts)

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("checkModes error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("checkModes = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestCheckScanLimits(t *testing.T) {
	base := commandOptions{minDups: 2, depth: -1}
	with := func(change func(*commandOptions)) commandOptions {
		opts := base
		change(&opts)
		return opts
	}
	defaults := scanLimits{maxFileSize: dwalk.MAX_FILE_SIZE, maxDepth: -1, hashAlgo: dfs.HashSHA256}

	tests := []struct {
		name    string
		opts    commandOptions
		want    scanLimits
		wantErr string
	}{
		{name: "defaults", opts: base, want: defaults},
		{name: "minimum size", opts: with(func(o *commandOptions) { o.minFileSize = "1KiB" }), want: scanLimits{minFileSize: 1024, maxFileSize: dwalk.MAX_FILE_SIZE, maxDepth: -1, hashAlgo: dfs.HashSHA256}},
		{name: "every size", opts: with(func(o *commandOptions) { o.allSizes = true }), want: scanLimits{maxDepth: -1, hashAlgo: dfs.HashSHA256}},
		{name: "depth", opts: with(func(o *commandOptions) { o.depth = 3 }), want: scanLimits{maxFileSize: dwalk.MAX_FILE_SIZE, maxDepth: 3, hashAlgo: dfs.HashSHA256}},
		{name: "no recursion wins over depth", opts: with(func(o *commandOptions) { o.depth = 3; o.noRecurse = true }), want: scanLimits{maxFileSize: dwalk.MAX_FILE_SIZE, maxDepth: 0, hashAlgo: dfs.HashSHA256}},
		{name: "blake3", opts: with(func(o *commandOptions) { o.hashAlgo = "blake3" }), want: scanLimits{maxFileSize: dwalk.MAX_FILE_SIZE, maxDepth: -1, hashAlgo: dfs.HashBLAKE3}},
		{name: "bad minimum size", opts: with(func(o *commandOptions) { o.minFileSize = "lots" }), wantErr: "--min-size"},
		{name: "bad depth", opts: with(func(o *commandOptions) { o.depth = -2 }), wantErr: "invalid depth -2"},
		{name: "bad hash", opts: with(func(o *commandOptions) { o.hashAlgo = "md5" }), wantErr: `unsupported hash algorithm "md5"`},
		{name: "too few duplicates", opts: with(func(o *commandOptions) { o.minDups = 1 }), wantErr: "--dups must be >= 2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := checkScanLimits(tc.opts)

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("checkScanLimits error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("checkScanLimits = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestCPUProfileStopsOnce(t *testing.T) {
	path := t.TempDir() + "/cpu.prof"
	profile, err := startCPUProfile(path)
	if err != nil {
		t.Fatalf("startCPUProfile: %v", err)
	}

	profile.stop()
	profile.stop() // a deferred stop after the explicit one must be harmless

	if profile.f != nil {
		t.Fatalf("the profile should be closed")
	}
}

func TestNoCPUProfileWithoutAPath(t *testing.T) {
	profile, err := startCPUProfile("")
	if err != nil || profile.f != nil {
		t.Fatalf("startCPUProfile(\"\") = %+v, %v; want no profile", profile, err)
	}
	profile.stop()
}
