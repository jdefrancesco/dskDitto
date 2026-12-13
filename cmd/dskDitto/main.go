package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/pprof"
	"syscall"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/internal/manifest"
	"github.com/jdefrancesco/dskDitto/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run carries out one invocation. Deferred cleanup, such as finishing a CPU
// profile, runs on every way out; main turns an error into exit status 1.
func run() error {
	opts := parseOptions()
	if opts.completionSet {
		// Completion generation needs no logger, signal handler, or scan setup.
		return writeCompletion(os.Stdout, opts.completionShell, flagRegistry)
	}

	dsklog.InitializeDlogger(".dskditto.log")
	dsklog.Dlogger.Info("Logger initialized")
	stopSignals := handleSignals()
	defer stopSignals()

	modes, err := checkModes(opts)
	if err != nil {
		return err
	}

	// Apply --no-color/NO_COLOR, --color-safe, DSKDITTO_COLORS and LS_COLORS
	// before anything is printed.
	colorsOff := setupColors(opts)
	profile, err := startCPUProfile(opts.cpuProfile)
	if err != nil {
		return err
	}
	defer profile.stop()

	if !opts.quiet {
		showHeader(os.Stderr, opts.colorSafe || colorsOff)
	}
	if opts.showVersion {
		showVersion()
		return nil
	}
	if opts.detectFS != "" {
		if err := printFilesystem(); err != nil {
			return err
		}
	}
	if opts.restoreFile != "" {
		return restoreFromManifest(opts)
	}

	limits, err := checkScanLimits(opts)
	if err != nil {
		return err
	}
	announceLimits(opts, limits)
	return scanAndReport(opts, modes, limits, profile)
}

// scanAndReport scans the paths and hands what it found to the chosen output.
func scanAndReport(opts commandOptions, modes modeSettings, limits scanLimits, profile *cpuProfile) error {
	var singleTarget *singleFileTarget
	if opts.singleFile != "" && !modes.shallow {
		target, err := prepareSingleFileTarget(opts.singleFile, limits.hashAlgo, dfs.HashOptions{NoCache: opts.noCache})
		if err != nil {
			return err
		}
		singleTarget = target
		infoMsg.Printf("Searching for duplicates of %s\n", singleTarget.filePath)
	}
	announceModes(opts, modes)

	dMap, err := dmap.NewDmap(opts.minDups)
	if err != nil {
		return fmt.Errorf("create duplicate map: %w", err)
	}
	roots := opts.paths
	if len(roots) == 0 {
		roots = []string{"."}
	}
	stats, err := scanFiles(context.Background(), dMap, scanSettings{
		options:           opts,
		config:            scanConfig(opts, modes, limits),
		roots:             roots,
		singleTarget:      singleTarget,
		shallowTargetName: modes.shallowTargetName,
		fuzzyMinFileSize:  modes.fuzzyMinFileSize,
	})
	if err != nil {
		return err
	}

	// Walkers run concurrently, so give every group a stable alphabetical order
	// before anything displays or acts on it. This must run before
	// FilterToDigest, which moves the --file target to the front of its group.
	dMap.SortPaths()
	// The profile covers the scan only, not the time spent in the results.
	profile.stop()

	if scanSummaryWanted(opts) {
		writeScanSummary(os.Stderr, stats, opts.fuzzy, modes.shallow)
	}
	if !narrowResults(dMap, opts, modes, singleTarget) {
		return nil
	}
	return processResults(dMap, opts, limits.hashAlgo)
}

// narrowResults keeps only the matches the options asked about and reports
// whether any are left, telling the user when there are none.
func narrowResults(dMap *dmap.Dmap, opts commandOptions, modes modeSettings, singleTarget *singleFileTarget) bool {
	switch {
	case opts.fuzzy:
		if dMap.IsEmpty() {
			infoMsg.Println("No near-duplicate file-content matches found in the provided paths.")
			return false
		}
		return true
	case singleTarget != nil:
		dupCount := dMap.FilterToDigest(singleTarget.digest, singleTarget.filePath)
		if dupCount == 0 {
			reportNoSingleFileMatches(singleTarget.filePath)
			return false
		}
		infoMsg.Printf("Found %d duplicate(s) of %s.\n", dupCount, singleTarget.filePath)
	}
	if modes.shallowTargetName == "" {
		return true
	}
	files, _ := dMap.Get(dmap.NameDigest(modes.shallowTargetName))
	if len(files) == 0 {
		infoMsg.Printf("No shallow duplicates named %s found in the provided paths.\n", modes.shallowTargetName)
		return false
	}
	infoMsg.Printf("Found %d file(s) named %s.\n", len(files), modes.shallowTargetName)
	return true
}

func reportNoSingleFileMatches(path string) {
	if singleFileTargetIsHidden(path) {
		infoMsg.Printf("No exact duplicates of %s found in the provided paths. Hidden file targets are matched by content; use --name-only or --file-shallow if you want same-name matching.\n", path)
		return
	}
	infoMsg.Printf("No duplicates of %s found in the provided paths.\n", path)
}

// restoreFromManifest puts back the files a --backup manifest recorded.
func restoreFromManifest(opts commandOptions) error {
	if err := validateRestoreMode(opts.restoreFile, opts.backupFile, opts.paths, opts.gui, opts.textOutput, opts.showBullets, opts.csvOut,
		opts.jsonOut, opts.singleFile, opts.fileShallow, opts.nameOnly, opts.keep, opts.linkMode || opts.reflinkMode); err != nil {
		return fmt.Errorf("invalid restore invocation: %w", err)
	}
	restoreOptions := manifest.RestoreOptions{
		DryRun:       opts.dryRun,
		VerifyHash:   opts.verifyHash,
		RestoreMode:  true,
		RestoreMTime: true,
	}
	if err := manifest.RestoreManifest(opts.restoreFile, restoreOptions); err != nil {
		return fmt.Errorf("restore failed: %w", err)
	}
	successMsg.Printf("Restore completed from manifest %s.\n", opts.restoreFile)
	return nil
}

func printFilesystem() error {
	fs, err := dfs.DetectFilesystem(".")
	if err != nil {
		return fmt.Errorf("detect filesystem: %w", err)
	}
	fmt.Printf("Filesystem: %s\n\n", fs)
	return nil
}

// handleSignals makes Ctrl+C stop the TUI, put the terminal back and exit.
// The returned function stops listening.
func handleSignals() func() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	go func() {
		for sig := range sigChan {
			signalHandler(sig)
		}
	}()
	return func() {
		signal.Stop(sigChan)
		close(sigChan)
	}
}

// signalHandler shuts down after sig. The terminal settings might be in a
// state that messes up later output, so they are reset first.
func signalHandler(sig os.Signal) {
	dsklog.Dlogger.Infof("Signal received: %v", sig)
	ui.StopTUI()
	restoreKeyMode()
	if sig == syscall.SIGINT {
		fmt.Fprintf(os.Stderr, "\r[!] SIGINT! Quitting...\n")
	} else {
		fmt.Fprintf(os.Stderr, "\r[!] Unhandled/Unknown signal.\n")
	}
	os.Exit(1)
}

// cpuProfile is the CPU profile --profile asked for; f is nil when there is
// none, or once it has stopped.
type cpuProfile struct {
	f    *os.File
	path string
}

// startCPUProfile starts profiling into path, or does nothing for an empty
// path.
func startCPUProfile(path string) (*cpuProfile, error) {
	if path == "" {
		return &cpuProfile{}, nil
	}
	f, err := os.Create(path) // #nosec G304 -- the user names this file with --profile
	if err != nil {
		return nil, fmt.Errorf("create CPU profile %s: %w", path, err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		return nil, errors.Join(fmt.Errorf("start CPU profile: %w", err), f.Close())
	}
	return &cpuProfile{f: f, path: path}, nil
}

// stop finishes the profile. Calling it again does nothing.
func (p *cpuProfile) stop() {
	stopCPUProfile(p.f, p.path)
	p.f = nil
}

// stopCPUProfile ends CPU profiling started on f and closes f, reporting a
// failed close since the profile may then be incomplete. A nil f means no
// profile was started.
func stopCPUProfile(f *os.File, path string) {
	if f == nil {
		return
	}
	pprof.StopCPUProfile()
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close CPU profile %s: %v\n", path, err)
	}
}
