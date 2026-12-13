package main

import (
	"fmt"
	"os"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dupview"
	"github.com/jdefrancesco/dskDitto/internal/manifest"
	"github.com/jdefrancesco/dskDitto/internal/ui"
)

func processResults(dMap *dmap.Dmap, opts commandOptions, hashAlgo dfs.HashAlgorithm) error {
	// Report-only modes write the whole backup manifest up front. --remove
	// and the TUI/GUI add entries for just the files they change, through
	// applyOptions.BackupPath, once they know which copy each group keeps.
	if opts.backupFile != "" && (opts.timeOnly || opts.textOutput || opts.showBullets || opts.csvOut != "" || opts.jsonOut != "") {
		if err := writeBackupManifest(dMap, hashAlgo, opts.backupFile); err != nil {
			return err
		}
	}

	applyOptions := dupview.ApplyOptions{
		BackupPath:    opts.backupFile,
		HashAlgorithm: hashAlgo,
		SkipConfirm:   opts.noConfirm,
	}

	switch {
	case opts.keep > 0:
		return applyKeep(dMap, opts, applyOptions)
	case opts.csvOut != "":
		infoMsg.Printf("Writing CSV to %s...\n", opts.csvOut)
		if err := dMap.WriteCSV(opts.csvOut); err != nil {
			return fmt.Errorf("failed to write CSV output: %w", err)
		}
		successMsg.Printf("CSV file %s written to disk.\n", opts.csvOut)
	case opts.jsonOut != "":
		infoMsg.Printf("Writing JSON to %s...\n", opts.jsonOut)
		if err := dMap.WriteJSON(opts.jsonOut); err != nil {
			return fmt.Errorf("failed to write JSON output: %w", err)
		}
		successMsg.Printf("JSON file %s written to disk.\n", opts.jsonOut)
	case opts.timeOnly:
		// scan-only benchmark mode; elapsed time already printed above
	case opts.textOutput:
		if err := writeTextResults(os.Stdout, dMap.Groups()); err != nil {
			return err
		}
	case opts.showBullets:
		if err := writeBulletResults(os.Stdout, dMap.Groups()); err != nil {
			return err
		}
	case opts.gui:
		if err := launchGUI(dMap, viewOptions(opts), applyOptions); err != nil {
			return err
		}
	default:
		ui.LaunchTUI(dMap, viewOptions(opts), applyOptions)
	}
	return nil
}

// viewOptions turns the command-line settings into the options the TUI and
// GUI use to build their duplicate list.
func viewOptions(opts commandOptions) dupview.Options {
	return dupview.Options{SkipAutoMark: opts.noAutoMark}
}

func writeBackupManifest(dMap *dmap.Dmap, algo dfs.HashAlgorithm, path string) error {
	entries, err := manifest.EntriesFromDmap(dMap, algo)
	if err != nil {
		return fmt.Errorf("failed to build restore manifest: %w", err)
	}
	if err := manifest.Write(path, entries); err != nil {
		return fmt.Errorf("failed to write restore manifest: %w", err)
	}
	successMsg.Printf("Restore backup file with %d entries written to %s.\n", len(entries), path)
	return nil
}
