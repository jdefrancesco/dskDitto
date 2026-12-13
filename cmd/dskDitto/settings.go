package main

import (
	"errors"
	"fmt"
	"math"
	"os"

	"github.com/jdefrancesco/dskDitto/internal/config"
	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/pkg/utils"
)

// modeSettings are the scan modes the options pick, checked before anything
// is printed.
type modeSettings struct {
	// shallow matches files by name instead of content.
	shallow bool
	// shallowTargetName is the one name to look for, if any.
	shallowTargetName string
	// fuzzyMinFileSize skips smaller files in fuzzy mode.
	fuzzyMinFileSize int64
}

// scanLimits bound which files a scan looks at and how it hashes them.
type scanLimits struct {
	minFileSize int64
	maxFileSize int64
	maxDepth    int
	hashAlgo    dfs.HashAlgorithm
}

// checkModes rejects option combinations that make no sense together and
// works out the scan mode.
func checkModes(opts commandOptions) (modeSettings, error) {
	if opts.gui {
		if err := validateGUIBuild(); err != nil {
			return modeSettings{}, err
		}
	}

	modes := modeSettings{shallow: opts.nameOnly || opts.fileShallow != ""}
	target, err := validateShallowMode(opts.nameOnly, opts.fileShallow, opts.singleFile, opts.backupFile)
	if err != nil {
		return modeSettings{}, fmt.Errorf("warning: %w", err)
	}
	modes.shallowTargetName = target

	if opts.linkMode && opts.reflinkMode {
		return modeSettings{}, errors.New("invalid invocation: --link and --reflink cannot be combined")
	}
	if err := validateFuzzyMode(opts.fuzzy, modes.shallow, opts.singleFile, opts.backupFile, opts.restoreFile,
		opts.keep, opts.linkMode || opts.reflinkMode, opts.fuzzyThreshold); err != nil {
		return modeSettings{}, fmt.Errorf("invalid fuzzy invocation: %w", err)
	}
	if opts.fuzzy && opts.fuzzyMinSize != "" && opts.fuzzyMinSize != "0" {
		size, err := parseSizeFlag("fuzzy-min-size", opts.fuzzyMinSize)
		if err != nil {
			return modeSettings{}, err
		}
		modes.fuzzyMinFileSize = size
	}
	return modes, nil
}

// checkScanLimits reads the size, depth, hash and duplicate-count options.
func checkScanLimits(opts commandOptions) (scanLimits, error) {
	var limits scanLimits
	if opts.minFileSize != "" {
		size, err := parseSizeFlag("min-size", opts.minFileSize)
		if err != nil {
			return scanLimits{}, err
		}
		limits.minFileSize = size
	}

	maxFileSize, err := resolveMaxFileSize(opts.allSizes, opts.maxFileSize)
	if err != nil {
		return scanLimits{}, err
	}
	limits.maxFileSize = maxFileSize

	if opts.depth < -1 {
		return scanLimits{}, fmt.Errorf("invalid depth %d; must be -1 or greater", opts.depth)
	}
	limits.maxDepth = opts.depth
	if opts.noRecurse {
		limits.maxDepth = 0
	}

	hashAlgo, err := dfs.ParseHashAlgorithm(opts.hashAlgo)
	if err != nil {
		return scanLimits{}, fmt.Errorf("unsupported hash algorithm %q; must be 'sha256' or 'blake3'", opts.hashAlgo)
	}
	limits.hashAlgo = hashAlgo

	if opts.minDups < 2 {
		return scanLimits{}, fmt.Errorf("duplicate threshold %d is invalid; --dups must be >= 2", opts.minDups)
	}
	return limits, nil
}

// parseSizeFlag reads the value of the size flag --name, such as "100MiB",
// as a byte count a file size can be compared with.
func parseSizeFlag(name, value string) (int64, error) {
	size, err := utils.ParseSize(value)
	if err != nil {
		return 0, fmt.Errorf("invalid value for --%s: %w", name, err)
	}
	if size > uint64(math.MaxInt64) {
		return 0, fmt.Errorf("--%s %s exceeds supported file size limit (%d bytes)", name, value, int64(math.MaxInt64))
	}
	return int64(size), nil // #nosec G115 -- bounds checked above
}

// announceLimits tells the user about size limits they set, and logs the rest.
func announceLimits(opts commandOptions, limits scanLimits) {
	if limits.minFileSize > 0 {
		fmt.Fprintf(os.Stderr, "Skipping files smaller than: ~ %s.\n", utils.DisplaySize(uint64(limits.minFileSize)))
	}
	if opts.allSizes || opts.maxFileSize != "" {
		if limits.maxFileSize > 0 {
			fmt.Fprintf(os.Stderr, "Skipping files larger than: %s (%d bytes).\n", utils.DisplaySize(uint64(limits.maxFileSize)), limits.maxFileSize)
		} else {
			fmt.Fprintln(os.Stderr, "No maximum file size limit configured.")
		}
	}
	dsklog.Dlogger.Debugf("File sizes from %d to %d bytes; depth %d; hash %s.", limits.minFileSize, limits.maxFileSize, limits.maxDepth, limits.hashAlgo)
}

// announceModes tells the user which kind of search runs, and how many
// copies --remove keeps.
func announceModes(opts commandOptions, modes modeSettings) {
	announceSearch(opts, modes)
	if opts.keep != 0 {
		infoMsg.Printf("Keep count set; will leave %d files at least\n", opts.keep)
	}
}

func announceSearch(opts commandOptions, modes modeSettings) {
	if opts.fuzzy {
		infoMsg.Printf("Searching for near-duplicate file content (threshold >= %d%%)\n", opts.fuzzyThreshold)
		if opts.fuzzySameExt {
			infoMsg.Println("Fuzzy mode extension filter enabled")
		}
		if modes.fuzzyMinFileSize > 0 {
			infoMsg.Printf("Fuzzy mode skipping files smaller than %s (use --fuzzy-min-size 0 to disable)\n", utils.DisplaySize(uint64(modes.fuzzyMinFileSize)))
		}
		return
	}
	if !modes.shallow {
		return
	}
	if modes.shallowTargetName == "" {
		infoMsg.Println("Searching for shallow duplicates by exact file name")
		return
	}
	infoMsg.Printf("Searching for shallow duplicates named %s\n", modes.shallowTargetName)
	if shallowTargetIsHidden(modes.shallowTargetName) && !opts.includeHidden {
		infoMsg.Println("Including hidden files and directories for hidden shallow target")
	}
}

// scanConfig gathers what the walker and hasher need to know.
func scanConfig(opts commandOptions, modes modeSettings, limits scanLimits) config.Config {
	return config.Config{
		SkipEmpty:      !opts.includeEmpty,
		SkipSymLinks:   opts.skipSymLinks,
		SkipHidden:     resolveSkipHidden(opts.includeHidden, modes.shallowTargetName, opts.singleFile),
		SkipVirtualFS:  !opts.includeVFS,
		OneFileSystem:  opts.oneFileSystem || opts.xdev,
		ExcludePaths:   []string(opts.excludePaths),
		MaxDepth:       limits.maxDepth,
		DirConcurrency: opts.dirConcurrency,
		NoCache:        opts.noCache,
		MinFileSize:    limits.minFileSize,
		MaxFileSize:    limits.maxFileSize,
		MinDuplicates:  opts.minDups,
		HashAlgorithm:  limits.hashAlgo,
	}
}
