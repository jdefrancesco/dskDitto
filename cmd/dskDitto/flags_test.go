package main

import (
	"flag"
	"os"
	"reflect"
	"testing"
)

func TestParseOptions(t *testing.T) {
	originalFlags, originalRegistry, originalArgs := flag.CommandLine, flagRegistry, os.Args
	t.Cleanup(func() {
		flag.CommandLine, flagRegistry, os.Args = originalFlags, originalRegistry, originalArgs
	})

	for _, args := range [][]string{
		{"--remove", "3", "--hash", "blake3", "--exclude", "one", "--exclude", "two", "--text", "--no-symlinks=false", "root"},
		{"-r", "3", "-H", "blake3", "-x", "one", "-x", "two", "-t", "--no-symlinks=false", "root"},
	} {
		flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
		flagRegistry = nil
		os.Args = append([]string{"dskDitto"}, args...)
		opts := parseOptions()
		if opts.keep != 3 || opts.hashAlgo != "blake3" || !opts.textOutput || opts.skipSymLinks {
			t.Fatalf("unexpected parsed options: %+v", opts)
		}
		if !reflect.DeepEqual(opts.excludePaths, stringListFlag{"one", "two"}) || !reflect.DeepEqual(opts.paths, []string{"root"}) {
			t.Fatalf("unexpected paths: exclusions=%v roots=%v", opts.excludePaths, opts.paths)
		}
		if opts.depth != -1 || opts.minDups != 2 || !opts.verifyHash {
			t.Fatalf("command defaults changed: %+v", opts)
		}
	}
}

func TestParseCompletionOptions(t *testing.T) {
	originalFlags, originalRegistry, originalArgs := flag.CommandLine, flagRegistry, os.Args
	t.Cleanup(func() {
		flag.CommandLine, flagRegistry, os.Args = originalFlags, originalRegistry, originalArgs
	})

	for _, tt := range []struct {
		name      string
		args      []string
		shell     string
		requested bool
	}{
		{name: "omitted"},
		{name: "bash", args: []string{"--completion", "bash"}, shell: "bash", requested: true},
		{name: "zsh", args: []string{"--completion=zsh"}, shell: "zsh", requested: true},
		{name: "single dash", args: []string{"-completion", "bash"}, shell: "bash", requested: true},
		{name: "empty explicit value", args: []string{"--completion="}, requested: true},
		{name: "after positional path", args: []string{"root", "--completion=bash"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
			flagRegistry = nil
			os.Args = append([]string{"dskDitto"}, tt.args...)
			opts := parseOptions()
			if opts.completionShell != tt.shell || opts.completionSet != tt.requested {
				t.Fatalf("completion = (%q, %t), want (%q, %t)", opts.completionShell, opts.completionSet, tt.shell, tt.requested)
			}
		})
	}
}

func TestParseNoColorOption(t *testing.T) {
	originalFlags, originalRegistry, originalArgs := flag.CommandLine, flagRegistry, os.Args
	t.Cleanup(func() {
		flag.CommandLine, flagRegistry, os.Args = originalFlags, originalRegistry, originalArgs
	})

	for _, tt := range []struct {
		args []string
		want bool
	}{
		{args: nil, want: false},
		{args: []string{"--no-color"}, want: true},
		{args: []string{"--no-color=false"}, want: false},
	} {
		flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
		flagRegistry = nil
		os.Args = append([]string{"dskDitto"}, tt.args...)
		if got := parseOptions().noColor; got != tt.want {
			t.Fatalf("args %v: noColor = %v, want %v", tt.args, got, tt.want)
		}
	}
}

func TestColorsDisabled(t *testing.T) {
	for _, tt := range []struct {
		name       string
		flag       bool
		noColorEnv string
		want       bool
	}{
		{name: "default", want: false},
		{name: "flag", flag: true, want: true},
		{name: "NO_COLOR set", noColorEnv: "1", want: true},
		{name: "NO_COLOR empty is ignored", noColorEnv: "", want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorsDisabled(commandOptions{noColor: tt.flag}, tt.noColorEnv); got != tt.want {
				t.Fatalf("colorsDisabled = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHelpColorEnabledFor(t *testing.T) {
	for _, tt := range []struct {
		name       string
		args       []string
		noColorEnv string
		want       bool
	}{
		{name: "default", args: []string{"--help"}, want: true},
		{name: "color-safe", args: []string{"--color-safe", "--help"}, want: false},
		{name: "no-color after help", args: []string{"--help", "--no-color"}, want: false},
		{name: "NO_COLOR", args: []string{"--help"}, noColorEnv: "1", want: false},
		{name: "single-dash no-color", args: []string{"-help", "-no-color"}, want: false},
		{name: "single-dash color-safe", args: []string{"-color-safe", "-h"}, want: false},
		{name: "explicit true", args: []string{"--no-color=true", "--help"}, want: false},
		{name: "explicit false keeps color", args: []string{"--no-color=false", "--help"}, want: true},
		{name: "similar flag name is not a match", args: []string{"--no-colorx", "--help"}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := helpColorEnabledFor(tt.args, tt.noColorEnv); got != tt.want {
				t.Fatalf("helpColorEnabledFor = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseQuietOutputOptions(t *testing.T) {
	originalFlags, originalRegistry, originalArgs := flag.CommandLine, flagRegistry, os.Args
	t.Cleanup(func() {
		flag.CommandLine, flagRegistry, os.Args = originalFlags, originalRegistry, originalArgs
	})

	for _, tt := range []struct {
		name       string
		args       []string
		quiet      bool
		stats      bool
		noAutoMark bool
	}{
		{name: "banner shown by default"},
		{name: "-q hides the banner", args: []string{"-q"}, quiet: true},
		{name: "--quiet hides the banner", args: []string{"--quiet"}, quiet: true},
		{name: "--no-banner still hides the banner", args: []string{"--no-banner"}, quiet: true},
		{name: "--banner is still accepted", args: []string{"--banner"}},
		{name: "--banner does not override -q", args: []string{"--banner", "-q"}, quiet: true},
		{name: "-q wins before --banner too", args: []string{"-q", "--banner"}, quiet: true},
		{name: "--stats", args: []string{"--stats"}, stats: true},
		{name: "--no-auto-mark", args: []string{"--no-auto-mark"}, noAutoMark: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
			flagRegistry = nil
			os.Args = append([]string{"dskDitto"}, tt.args...)

			opts := parseOptions()

			if opts.quiet != tt.quiet || opts.stats != tt.stats || opts.noAutoMark != tt.noAutoMark {
				t.Fatalf("quiet=%v stats=%v noAutoMark=%v, want %v %v %v",
					opts.quiet, opts.stats, opts.noAutoMark, tt.quiet, tt.stats, tt.noAutoMark)
			}
		})
	}
}

func TestBannerFlagsInHelp(t *testing.T) {
	originalFlags, originalRegistry, originalArgs := flag.CommandLine, flagRegistry, os.Args
	t.Cleanup(func() {
		flag.CommandLine, flagRegistry, os.Args = originalFlags, originalRegistry, originalArgs
	})
	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	flagRegistry = nil
	os.Args = []string{"dskDitto"}

	parseOptions()

	quietListed := false
	for _, meta := range flagRegistry {
		switch meta.long {
		case "no-banner", "banner":
			t.Fatalf("expected --%s to be hidden from --help and completion", meta.long)
		case "quiet":
			if meta.short != "q" {
				t.Fatalf("expected --quiet to have the short form -q, got %q", meta.short)
			}
			quietListed = true
		}
	}
	if !quietListed {
		t.Fatalf("expected --quiet to be listed in --help and completion")
	}
}
