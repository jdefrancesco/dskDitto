# dskDitto

[![Go Reference](https://pkg.go.dev/badge/github.com/jdefrancesco/dskDitto.svg)](https://pkg.go.dev/github.com/jdefrancesco/dskDitto)
[![Go Report Card](https://goreportcard.com/badge/github.com/jdefrancesco/dskDitto)](https://goreportcard.com/report/github.com/jdefrancesco/dskDitto)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

![dskDitto gnome logo](./docs/banner.png)

`dskDitto` The ultra-fast, parallel duplicate-file detector with interactive menus that make clearing unnecessary duplicates hassle free!

## Features

- **Blazingly fast duplicate scanning** — Parallel processing finds duplicates across large disks instantly.
- **Interactive TUI by default** — Browse, compare, and manage duplicates with an intuitive terminal interface powered by Bubble Tea.
- **Optional GUI** — Use the experimental Raylib GUI for a graphical alternative to the TUI.
- **Safe deletion, symlink, and reflink conversion** — Remove duplicates, replace them with symlinks, or (on reflink-capable filesystems) convert them into space-saving copy-on-write clones, with confirmation dialogs to prevent accidents.
- **Smart single-file search** — Hash a specific file and instantly find all its duplicates across your filesystem.
- **Flexible hashing** — Choose between SHA-256 (default) or BLAKE3 for content verification.
- **Fine-grained filtering** — Skip files by size, depth, hidden files, symlinks, virtual filesystems, and filesystem boundaries.
- **Export results** — Save findings to CSV, JSON, or plain text for reporting or automation.
- **Unix hard-link aware** — Treats hard-linked files intelligently to avoid false duplicates.

## Install

Install straight from source using Go 1.22+:

```bash
go install -ldflags="-s -w" github.com/jdefrancesco/dskDitto/cmd/dskDitto@latest
```

This drops the CLI/TUI binary at `$(go env GOPATH)/bin/dskDitto` (or `~/go/bin` by default). The default install does not build the optional Raylib GUI. `-ldflags="-s -w"` strips debug symbols, shrinking the binary by roughly a third; drop it if you want a debuggable/profilable build instead.

To install a GUI-capable binary, make sure Raylib and CGo are available, then build with the `gui` tag:

```bash
go install -tags gui -ldflags="-s -w" github.com/jdefrancesco/dskDitto/cmd/dskDitto@latest
```

> **Note:** `go install ...@latest` always compiles from source on your machine, so `-ldflags` has to be passed on the command you run — there's no way for the module to bake that in for you.

### Shell completion (Bash and Zsh)

Generate completion from the installed binary. It includes long flags, short
aliases, `--hash` and `--completion` choices, and file/path arguments.
Place flags before scan paths, as with normal dskDitto invocations.

For Bash, load completion in the current shell:

```bash
source <(dskDitto --completion bash)
```

Add that line to `~/.bashrc` to load it in future interactive shells (on macOS,
ensure `~/.bash_profile` sources `~/.bashrc`). No bash-completion package is required.

For Zsh, initialize completion if your shell configuration has not already done
so, then load the script:

```zsh
autoload -Uz compinit
compinit
source <(dskDitto --completion zsh)
```

Add the `source` line to `~/.zshrc` after your existing `compinit` setup. You can
also save the generated script as `_dskDitto` in a directory on `$fpath`, before
running `compinit`:

```zsh
mkdir -p ~/.zsh/completions
dskDitto --completion zsh > ~/.zsh/completions/_dskDitto
```

Then add `fpath=(~/.zsh/completions $fpath)` to `~/.zshrc` before `compinit`.
Regenerate saved scripts after updating dskDitto to pick up new flags.

## Usage

```bash
dskDitto [options] PATH ...
```

Run `dskDitto --help` for the full, categorized reference (General, Filtering & Scanning, Search Scope, Fuzzy Matching, Duplicate Actions, Output & Export, Backup & Restore); it's colorized by default and falls back to plain text with `--color-safe`, `--no-color`, or `NO_COLOR` (see [Colors](#colors)). Common flags, most with a single-letter shorthand:

| Flag                      | Short | Description                                                                                         |
| ------------------------- | ----- | ---------------------------------------------------------------------------------------------------- |
| `--version`               | `-v`  | Print the current version and exit                                                                  |
| `--completion <shell>`    |       | Print a Bash or Zsh completion script and exit                                                      |
| `--quiet`                 | `-q`  | Don't print the startup banner (the old `--no-banner` still works)                                  |
| `--gui`                   | `-g`  | Review results in the experimental Raylib GUI instead of the default TUI; requires a GUI build      |
| `--profile <file>`        |       | Write a CPU profile to the given file                                                               |
| `--time-only`             |       | Exit immediately after the scan, printing only the elapsed time                                     |
| `--stats`                 |       | Print scan statistics (files scanned and hashed, time taken) to stderr                              |
| `--min-size <bytes>`      |       | Ignore files smaller than the provided size                                                         |
| `--max-size <bytes>`      |       | Skip files larger than the provided size (default 4 GiB; use `0` for no limit)                      |
| `--all-sizes`             |       | Scan files of any size; clearer equivalent to `--max-size 0`                                        |
| `--hidden`                |       | Include dot files and dot-directories                                                               |
| `--exclude <path>`        | `-x`  | Exclude a path from scanning (repeatable; excludes descendants)                                     |
| `--no-symlinks`           |       | Skip symbolic links                                                                                 |
| `--empty`                 |       | Include zero-byte files                                                                             |
| `--include-vfs`           |       | Include virtual filesystem directories such as `/proc` or `/dev`                                    |
| `--one-file-system`       |       | Do not descend into directories on a different filesystem device; `--xdev` is a long alias          |
| `--dir-concurrency <int>` |       | Limit concurrent directory reads; values `<= 0` use automatic tuning                                |
| `--no-cache`              |       | On supported platforms, ask the OS not to populate the filesystem cache while hashing               |
| `--current`               |       | Restrict the scan to only the specified paths (no recursion)                                        |
| `--depth <levels>`        | `-d`  | Limit recursion to `<levels>` directories below the starting paths                                  |
| `--dups <count>`          |       | Only show groups that contain at least `<count>` files                                              |
| `--text`, `--bullet`      | `-t`, `-b` | Render duplicates without launching the TUI                                                    |
| `--remove <keep>`         | `-r`  | Operate on duplicates, keeping the first `<keep>` entries per group (alphabetical by full path; with `--file`, the target is always kept) |
| `--link`                  | `-l`  | With `--remove`, convert extra duplicates to symlinks instead of deleting them                      |
| `--reflink`               | `-R`  | With `--remove`, convert extra duplicates to reflinks (copy-on-write clones) instead of deleting them |
| `--file <path>`           | `-f`  | Only report duplicates of the given file; with `--name-only`, match by that file's exact name       |
| `--name-only`             |       | Shallow mode: group files by exact file name, ignoring content and size                             |
| `--file-shallow <path>`   |       | Shallow mode: only report files with the same exact name as `<path>`                                |
| `--fuzzy`                 | `-F`  | Content-based near-duplicate mode (file similarity, not filename similarity)                         |
| `--fuzzy-threshold <pct>` |       | Minimum similarity percentage in fuzzy mode (default `75`)                                          |
| `--fuzzy-same-ext`        |       | In fuzzy mode, only compare files that share the same extension                                      |
| `--hash <algo>`           | `-H`  | Select hash algorithm: `sha256` (default) or `blake3`                                               |
| `--csv-out <file>`        |       | Write duplicate groups to CSV                                                                       |
| `--json-out <file>`       |       | Write duplicate groups to JSON                                                                      |
| `--fs-detect <path>`      |       | Print the filesystem type that contains `<path>`                                                    |
| `--color-safe`            |       | Use a high-compatibility theme (TUI and `--help`) that avoids custom colors                          |
| `--no-color`              |       | Turn off all colors, like setting `NO_COLOR` (see [Colors](#colors))                                 |
| `--no-confirm`            | `-y`  | Skip interactive confirmation codes for TUI/GUI delete, link, and reflink actions                    |
| `--no-auto-mark`          |       | Start the TUI/GUI with nothing marked instead of all but one copy per group                          |
| `--dry-run`               | `-n`  | With `--restore`, print actions without writing files                                               |

Short and long forms are interchangeable and write to the same option, e.g. `-r 1 -R` is identical to `--remove 1 --reflink`.

Press `q` or `Ctrl+C` at any time to abort a scan; other keys typed while it runs are ignored. When duplicates are removed or converted through the TUI or GUI, a confirmation dialog prevents accidental mass changes unless `--no-confirm` is set.

Apart from the banner, which `-q` hides, a successful run is quiet. The banner, progress, notes, warnings and `--stats` go to stderr, and stdout carries only results (`--text`, `--bullet`, `--version`, `--completion`), so you can pipe or redirect it. The progress spinner is shown only when stderr is a terminal and is erased when the scan ends.

### Duplicate removal, symlink, and reflink conversion

`dskDitto` never deletes or rewrites anything unless you explicitly ask it to with `--remove`.

- **Dry / interactive modes:** by default (or with `--text` / `--bullet`) the tool only reports duplicates.
- **Delete extras:** use `--remove <keep>` to delete all but `<keep>` files in each duplicate group.
- **Convert extras to symlinks:** combine `--remove <keep> --link` to replace extra duplicates with symlinks pointing at one kept file per group.
- **Convert extras to reflinks:** combine `--remove <keep> --reflink` to replace extra duplicates with copy-on-write clones of one kept file per group. `--link` and `--reflink` are mutually exclusive.

In the TUI you can also convert the currently marked files into symlinks or reflinks: mark the duplicates you want to replace, then press `L` (symlink) or `R` (reflink) and enter the confirmation code. Each group's replacements point at (or clone from) one unmarked file in that group. Power users can pass `--no-confirm` to skip the confirmation code in the TUI and GUI.

The TUI and GUI never remove the last copy of a file. Before deleting, linking or reflinking, each group is checked for an unmarked copy that is still a regular file on disk. A group without one (every copy marked, or the kept copy deleted or replaced elsewhere) is skipped, its files are tagged `SKIPPED`, and the result line says how many groups were skipped. The other groups go ahead.

On Unix-like systems, multiple hard links to the same underlying file are treated as a single entry during scanning: `dskDitto` hashes the content once and does not report those hard-link paths as separate space-wasting duplicates.

When using `--link`, the on-disk layout after the operation looks like this for a group of 3 identical files and `--remove 1 --link`:

```text
/path/to/keep/file.txt      # original file kept
/path/to/dup/file-copy.txt  -> /path/to/keep/file.txt  (symlink)
/another/location/file.txt  -> /path/to/keep/file.txt  (symlink)
```

In the TUI, files that are symlinks are annotated with a `[symlink]` suffix so you can see which entries were converted.

#### Reflink (copy-on-write clone) conversion

Unlike a symlink, a reflink stays a real, independent file — the same size and inode-visible content as the original — but shares its underlying disk blocks with the kept file until either copy is modified, at which point the filesystem transparently copies only the changed blocks. This means:

- Deleting or moving the original kept file does not break the reflinked duplicate (no dangling link, unlike a symlink).
- Editing either the kept file or a reflinked duplicate does not affect the other; the shared blocks are copied on first write.
- Disk usage drops immediately after conversion, just like symlinking, but each path remains a fully independent file to every other tool that touches it.

Reflink cloning requires a copy-on-write-capable filesystem: **APFS** (macOS, via `clonefile(2)`) or **Btrfs**/**XFS with `reflink=1`** (Linux, via the `FICLONE` ioctl). It is not supported on ext4, FAT/exFAT, NTFS, or when the kept file and duplicate live on different filesystems/volumes. If cloning isn't possible for a given file, `dskDitto` reports it as an error for that file and leaves it untouched rather than deleting it — reflink conversion never removes a duplicate it failed to clone.

When using `--reflink`, the on-disk layout after the operation looks like this for a group of 3 identical files and `--remove 1 --reflink`:

```text
/path/to/keep/file.txt      # original file kept
/path/to/dup/file-copy.txt  # independent file, COW-cloned from file.txt
/another/location/file.txt  # independent file, COW-cloned from file.txt
```

In the TUI, converted files are marked with a `REFLINK` status tag rather than the `[symlink]` annotation, since they remain regular files on disk.

### Single-file duplicate search

Use `--file /path/to/original.ext` to hash a specific file first, then scan the provided directories for other files with identical content. If no duplicates are found in those directories, `dskDitto` exits cleanly; otherwise, all reporting/removal/export modes are limited to that single duplicate group (with the original file listed first).

### Shallow filename duplicate search

Use `--name-only` to group files by exact final filename without hashing file contents. For example, `dir1/text1` and `dir2/text1` are considered duplicates even when their contents differ. Combine `--name-only --file /path/to/text1`, or use `--file-shallow /path/to/text1`, to limit shallow results to one exact filename. When the shallow target is a dotfile, dskDitto automatically includes hidden files and directories for that scan.

Restore backups are not supported for shallow filename matches because same-name files may contain different data. If `--backup` is combined with `--name-only` or `--file-shallow`, `dskDitto` prints a warning and exits before scanning or changing files.

### Fuzzy content matching (near duplicates)

Use `--fuzzy` to find files with similar content even when they are not byte-for-byte identical. This mode compares file content signatures only; it does not use filename similarity.

By default, fuzzy mode returns groups at `>=75%` similarity:

```bash
dskDitto --fuzzy ~/Downloads
```

Tune the similarity cutoff when needed:

```bash
dskDitto --fuzzy --fuzzy-threshold 90 ~/Downloads
```

Restrict fuzzy comparisons to matching extensions:

```bash
dskDitto --fuzzy --fuzzy-same-ext ~/Downloads
```

`--fuzzy` results are review-only near matches. Automatic mutation flows (`--remove` / `--link`) are disabled in fuzzy mode.

### Hash algorithms

By default, `dskDitto` uses SHA-256 for content hashing:

- **SHA-256 (`--hash sha256`)**: conservative, widely-supported choice with strong collision guarantees.
- **BLAKE3 (`--hash blake3`)**: Under many circumstances this is significantly faster on modern CPUs. However, on macOS `SHA256` is fine tuned and out performs `BLAKE3` most of the time. Thus, we leave `SHA-256` as the default for now.

## Examples

Scan your home directory and interactively review duplicates:

```bash
dskDitto $HOME
```

Use the experimental Raylib windowed UI:

```bash
dskDitto --gui $HOME
```

The default install is CLI/TUI-only. If `--gui` reports that GUI support was not built in, reinstall with `go install -tags gui github.com/jdefrancesco/dskDitto/cmd/dskDitto@latest`.

Exclude a directory (or file) from scanning:

```bash
dskDitto --exclude $HOME/Library/Caches $HOME
```

Exclude multiple paths in one scan (repeat `--exclude`):

```bash
dskDitto \
  --exclude $HOME/Library/Caches \
  --exclude $HOME/.cache \
  --exclude $HOME/Downloads \
  $HOME
```

Stay on the starting filesystem, like `find -xdev` or `ncdu -x`:

```bash
dskDitto --one-file-system /
dskDitto --xdev $HOME
```

List duplicates for scripting or grepping, without launching the TUI:

```bash
dskDitto --text ~/Pictures ~/Movies | grep "\.jpg$"
```

Find files that share the same exact filename, ignoring contents:

```bash
dskDitto --name-only --text ~/Downloads ~/Documents
```

Find and safely delete duplicates larger than 100 MiB, keeping one copy per group:

```bash
dskDitto --min-size 100MiB --remove 1 /mnt/big-disk
```

Shrink a media library by converting duplicates into symlinks instead of deleting them:

```bash
dskDitto --remove 1 --link ~/Media
```

Shrink a media library on an APFS/Btrfs/XFS volume by converting duplicates into copy-on-write reflinks, keeping each file independently addressable:

```bash
dskDitto --remove 1 --reflink ~/Media
```

Export duplicate information to CSV or JSON for offline analysis:

```bash
dskDitto --csv-out dupes.csv  ~/Photos
dskDitto --json-out dupes.json ~/Projects
```

### Recipes

- **Clean a downloads folder but keep one copy of each installer:**

  ```bash
  dskDitto --min-size 10MiB --remove 1 ~/Downloads
  ```

- **Deduplicate a photo drive while preserving directory layout with symlinks:**

  ```bash
  dskDitto --remove 1 --link /Volumes/photo-archive
  ```

- **Deduplicate a photo drive on APFS/Btrfs/XFS while keeping each file independently addressable:**

  ```bash
  dskDitto --remove 1 --reflink /Volumes/photo-archive
  ```

- **Hunt for big redundant media files only:**

  ```bash
  dskDitto --min-size 500MiB --text ~/Movies ~/TV
  ```

- **Use BLAKE3**

  > _NOTE:_ On _macOS_, `Blake3` will actually perform **worse** than `SHA256` hence, we leave it as default for time being. `Blake3's` implementation may improve in the future, possibly out performing `SHA256`.

  ```bash
  dskDitto --hash blake3 --min-size 10MiB --text /mnt/big-disk
  ```

- **Feed duplicate groups into another tool via CSV:**

  ```bash
  dskDitto --csv-out dupes.csv /data
  ```

## Result Display Menus

![Screenshot: interactive TUI](./ss/ss-tui-modern.png)

[Bubble Tea](https://github.com/charmbracelet/bubbletea) was used for TUI

The list fills the screen. One status line at the bottom shows how many files are marked, followed by the most used keys or the result of the last action. Press `?` for the full key list.

When the results open, every group has all but its first copy marked, ready to delete; `--no-auto-mark` starts with nothing marked instead. Groups of similar (not identical) files from `--fuzzy` always start unmarked, and neither `a` nor the group toggle marks them, because those files are not interchangeable. Each group row has its own box: `■` when some of its files are marked, `□` when every copy is kept.

| Key | Action |
| --- | --- |
| `↑` `↓` / `k` `j` | Move; `PgUp` `PgDn` move a page, `Ctrl+U` `Ctrl+D` half a page |
| `Enter`, `←` `→` / `h` `l` | Fold or unfold the group; `c` / `o` fold or unfold every group |
| `m` / `Space` | On a file: mark or unmark it, then move to the next row. On a group row: switch the group between keeping one copy and keeping every copy, then move to the next group |
| `a` | Keep one copy in every group and mark the rest |
| `u` | Clear every mark |
| `r` | Re-check the listed files and drop the ones removed outside dskDitto |
| `d` / `L` / `R` | Delete the marked files / replace them with symlinks / with reflinks |
| `1` / `2` / `3` / `s` | Sort by total size / by number of copies / by each group's first file path, A to Z / next sort order |
| `?` | Show or hide the key help |
| `q` / `Esc` | Quit |

Files you delete or move in another window are picked up too: dskDitto re-checks the listed files in the background every few seconds, and right away when you switch back to the terminal. A long list on a slow disk is re-checked less often, so checking takes up no more than about a tenth of the time. Files that are gone drop out of the list, groups left with a single file disappear, and the status line reports something like `12 files no longer exist; removed 3 groups.` If a group's kept copy was among them, the next copy becomes the one kept. If none of the listed files can be found, say because an external drive was unmounted, the list is left as it is and the status line says so; press `r` to drop them anyway.

### Colors

- **No color:** `--no-color`, or any non-empty `NO_COLOR` ([no-color.org](https://no-color.org)), turns off every color: the banner, status lines, `--help` and the TUI. With `--no-color` the TUI still uses bold, faint and reverse video so the cursor stays easy to spot. With `NO_COLOR` it prints no styling at all.
- **Safe palette:** `--color-safe` drops the built-in colors but still applies the two variables below.
- **Your own TUI colors:** set `DSKDITTO_COLORS` to `element=code` pairs separated by `:`. The codes are the same SGR codes `LS_COLORS` uses: `1` bold, `2` faint, `4` underline, `7` reverse, `30`–`37` and `90`–`97` foreground, `40`–`47` and `100`–`107` background, `38;5;N` for a 256-color index, `38;2;R;G;B` for 24-bit color, and `0` for your terminal's default.

  | Element | What it colors |
  | --- | --- |
  | `title`, `divider`, `footer` | Headings and the rule in the `?` help, the status line at the bottom |
  | `cursor` | The `▸` marker on the selected row |
  | `group` | Group lines (`55e5934 - 2 files - 78.54 KiB`) |
  | `file` | File paths, when `LS_COLORS` doesn't color them |
  | `marked`, `unmarked` | The `■` / `□` boxes and the marked-file count |
  | `done`, `error`, `result`, `info` | DELETED/LINKED/REFLINK tags, errors, action results, notes |
  | `code`, `input`, `border` | Confirmation code, what you type, the dialog border (`border` uses only a foreground color) |

  ```bash
  # Yellow group lines instead of the default dim gray, orange cursor, plain file paths
  export DSKDITTO_COLORS='group=33:cursor=1;38;5;208:file=0'
  ```

  Entries that can't be used are reported as warnings and skipped; the rest still apply.
- **File paths follow `LS_COLORS`:** when the GNU-style `LS_COLORS` is set, paths are colored the way `ls` would: the directory part with `di`, and the file name by `ln` (symlink), `ex` (executable), its extension (`*.jpg=...`, case-insensitive; as in `ls`, the last matching entry wins), or `fi`. Directories, symlinks and executables get `ls`'s default colors when `LS_COLORS` leaves them out, and `ln=target` colors symlinks by their name. The BSD/macOS `LSCOLORS` variable isn't used; it has no per-extension colors. On macOS you can generate `LS_COLORS` with `gdircolors` (from coreutils) or `vivid`.

## GUI Result Display

![Screenshot: Raylib GUI duplicate review](./ss/ss-gui-modern.png)

GUI built with [Raylib](https://github.com/raysan5/raylib)

The GUI follows the same rules as the TUI: `Space` / `M` or the box on a group row switches a whole group, `A` or **Keep one** marks all but one copy per group, `1` / `2` / `3` / `S` or the sort button order the groups by size, by number of copies or by path, and `r` or **Refresh** re-checks the files (`Shift+R` is still reflink). It also re-checks every few seconds, and when its window regains focus.

## Benchmarks

Benchmark directory traversal on your machine before choosing a fixed concurrency value. On fast APFS SSDs, the best range is usually workload-dependent:

```bash
go build -o dskDitto ./cmd/dskDitto
for w in 16 24 32 48 64 96 128; do
  /usr/bin/time -p ./dskDitto --time-only --dir-concurrency "$w" ~
done
```

Use `/usr/bin/time -l ./dskDitto --time-only ~` for a more detailed macOS run. `--no-cache` is also benchmark-only by default; test it with the same workload before keeping it in your normal command.

## Build From Source (Development)

Ensure you have

- `go` (1.22+)
- `gosec` (install via `go install github.com/securego/gosec/v2/cmd/gosec@latest`)

```bash
git clone https://github.com/jdefrancesco/dskDitto
cd dskDitto
make
```

The resulting binary lives in `bin/dskDitto`. Add it to your `$PATH` or run it from the repo root.
The default `make` path builds the CLI/TUI binary. To explicitly build and smoke-run the `Raylib` GUI path, make sure Raylib and CGo are available, then run:

```bash
make build-gui
make run-gui GUI_PATH=$HOME
```

Install the built binary somewhere on your path (defaults to `/usr/local/bin`) with:

```bash
sudo make install PREFIX=/usr/local/bin
```

Override `PREFIX` (for example `make install PREFIX=$HOME/.local/bin`) if you prefer a user-local install and want to skip `sudo`.

```bash
make debug         # Create development build
make build-gui     # Build a GUI-capable binary with -tags gui
make run-gui       # Build and launch the Raylib GUI against GUI_PATH (default ".")
make release-check # Print the tag/push/public-install release checklist
make release-install-check # Verify what go install ...@latest currently installs
make test          # go test ./...
make bench         # run benchmarks (adds -benchmem)
make bench-profile # capture cpu.prof and mem.prof into the repo root
make pprof-web     # launch go tool pprof with HTTP UI for the latest profile
```

## Architecture

See [`DittoDoc`](docs/DittoDoc.md)

## Configuration

- **Log level:** set `DSKDITTO_LOG_LEVEL` to `debug`, `info`, `warn`, etc.
- **Colors:** `NO_COLOR`, `DSKDITTO_COLORS` and `LS_COLORS`; see [Colors](#colors).
- **Default options:** wrap `dskDitto` in a shell alias or script with your favorite defaults.
- **Profiling:** supply `--pprof host:port` to expose Go's `pprof` endpoints while the tool runs.

## Contributing

Issues and PRs are welcome. Open an issue if you have ideas for improvements, new output modes, or performance tweaks. I only
develop this in my spare time which is less and less these days. New contributors are definitely something the project needs.

## License

This project is released under the Apache license. See [`LICENSE`](LICENSE) for details.
