package dupview

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"
	"unicode"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dmap"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/jdefrancesco/dskDitto/pkg/utils"
)

type FileStatus int

const (
	FileStatusPending FileStatus = iota
	FileStatusDeleted
	FileStatusLinked
	FileStatusReflinked
	FileStatusError
	// FileStatusSkipped marks a file left alone because acting on it would
	// have removed the last copy in its group.
	FileStatusSkipped
)

type Action int

const (
	ActionDelete Action = iota
	ActionLink
	ActionReflink
)

type SortMode int

const (
	SortByTotalSize SortMode = iota
	SortByCount
)

const SortModeCount = 2

type FileEntry struct {
	Path    string
	Size    uint64
	Marked  bool
	Status  FileStatus
	Message string
}

type Group struct {
	Hash      dmap.Digest
	MatchInfo dmap.MatchInfo
	Title     string
	Files     []*FileEntry
	Expanded  bool
	TotalSz   uint64
}

type Model struct {
	Groups        []*Group
	SortMode      SortMode
	MinDuplicates uint
	Result        string
}

// New builds the duplicate groups from dMap. Unless opts.SkipAutoMark is
// set, every group starts with all but one copy marked.
func New(dMap *dmap.Dmap, opts Options) *Model {
	m := &Model{
		SortMode: SortByTotalSize,
	}

	if dMap == nil {
		m.MinDuplicates = 2
		return m
	}

	m.MinDuplicates = dMap.MinDuplicates()
	for hash, files := range dMap.GetMap() {
		if uint(len(files)) < m.MinDuplicates {
			continue
		}

		entries := make([]*FileEntry, len(files))
		var totalSize uint64
		for i, file := range files {
			entries[i] = &FileEntry{Path: file, Size: fileSize(dMap, file)}
			totalSize += entries[i].Size
		}
		matchInfo := dMap.MatchInfo(hash)
		group := &Group{
			Hash:      hash,
			MatchInfo: matchInfo,
			Title:     FormatGroupTitle(hash, matchInfo, len(files), totalSize),
			Expanded:  true,
			TotalSz:   totalSize,
			Files:     entries,
		}

		if !opts.SkipAutoMark {
			AutoMarkGroup(group)
		}
		m.Groups = append(m.Groups, group)
	}

	m.SortGroups()
	return m
}

func (m *Model) SetSortMode(mode SortMode) {
	if m == nil {
		return
	}
	if mode < 0 || int(mode) >= SortModeCount {
		return
	}
	if m.SortMode == mode {
		return
	}
	m.SortMode = mode
	m.SortGroups()
}

func (m *Model) CycleSortMode() {
	if m == nil {
		return
	}
	next := SortMode((int(m.SortMode) + 1) % SortModeCount)
	m.SetSortMode(next)
}

func (m *Model) SortGroups() {
	if m == nil {
		return
	}
	SortGroups(m.Groups, m.SortMode)
}

func SortGroups(groups []*Group, mode SortMode) {
	if len(groups) == 0 {
		return
	}
	switch mode {
	case SortByTotalSize:
		sort.SliceStable(groups, func(i, j int) bool {
			if groups[i].TotalSz == groups[j].TotalSz {
				return len(groups[i].Files) > len(groups[j].Files)
			}
			return groups[i].TotalSz > groups[j].TotalSz
		})
	case SortByCount:
		sort.SliceStable(groups, func(i, j int) bool {
			si := len(groups[i].Files)
			sj := len(groups[j].Files)
			if si == sj {
				return groups[i].TotalSz > groups[j].TotalSz
			}
			return si > sj
		})
	default:
		SortGroups(groups, SortByTotalSize)
	}
}

func MarkedEntries(groups []*Group) []*FileEntry {
	var entries []*FileEntry
	for _, group := range groups {
		for _, entry := range group.Files {
			if entry.Marked {
				entries = append(entries, entry)
			}
		}
	}
	return entries
}

func CountMarked(groups []*Group) int {
	count := 0
	for _, group := range groups {
		for _, entry := range group.Files {
			if entry.Marked {
				count++
			}
		}
	}
	return count
}

func DeleteMarked(groups []*Group) string {
	if len(groups) == 0 {
		return ""
	}

	var deleted, failures int
	for _, entry := range MarkedEntries(groups) {
		err := os.Remove(entry.Path)
		if err != nil {
			entry.Status = FileStatusError
			entry.Message = err.Error()
			if dsklog.Dlogger != nil {
				dsklog.Dlogger.Errorf("Failed to delete file %s: %v", entry.Path, err)
			}
			failures++
		} else {
			entry.Status = FileStatusDeleted
			entry.Message = fmt.Sprintf("deleted (%s)", filepath.Base(entry.Path))
			if dsklog.Dlogger != nil {
				dsklog.Dlogger.Infof("Successfully deleted file: %s", entry.Path)
			}
			deleted++
		}
		entry.Marked = false
	}

	switch {
	case deleted == 0 && failures == 0:
		return "No files were deleted."
	case failures == 0:
		return fmt.Sprintf("Deleted %d file(s).", deleted)
	case deleted == 0:
		return fmt.Sprintf("Failed to delete %d file(s).", failures)
	default:
		return fmt.Sprintf("Deleted %d file(s); %d error(s) occurred.", deleted, failures)
	}
}

func LinkMarked(groups []*Group) string {
	if len(groups) == 0 {
		return ""
	}

	var linked, failures int
	for _, group := range groups {
		target := survivorOnDisk(group)
		if target == nil {
			for _, entry := range group.Files {
				if !entry.Marked {
					continue
				}
				entry.Status = FileStatusError
				entry.Message = "no unmarked file to link to"
				entry.Marked = false
				failures++
			}
			continue
		}

		for _, entry := range group.Files {
			if !entry.Marked {
				continue
			}
			if entry.Status == FileStatusDeleted {
				entry.Marked = false
				continue
			}

			if err := os.Remove(entry.Path); err != nil {
				entry.Status = FileStatusError
				entry.Message = err.Error()
				if dsklog.Dlogger != nil {
					dsklog.Dlogger.Errorf("Failed to remove file for relink %s: %v", entry.Path, err)
				}
				failures++
				entry.Marked = false
				continue
			}
			if err := os.Symlink(target.Path, entry.Path); err != nil {
				entry.Status = FileStatusError
				entry.Message = err.Error()
				if dsklog.Dlogger != nil {
					dsklog.Dlogger.Errorf("Failed to create symlink %s -> %s: %v", entry.Path, target.Path, err)
				}
				failures++
				entry.Marked = false
				continue
			}
			entry.Status = FileStatusLinked
			entry.Message = fmt.Sprintf("linked -> %s", filepath.Base(target.Path))
			if dsklog.Dlogger != nil {
				dsklog.Dlogger.Infof("Converted duplicate to symlink: %s -> %s", entry.Path, target.Path)
			}
			linked++
			entry.Marked = false
		}
	}

	switch {
	case linked == 0 && failures == 0:
		return "No files were converted."
	case failures == 0:
		return fmt.Sprintf("Converted %d file(s) to symlinks.", linked)
	case linked == 0:
		return fmt.Sprintf("Failed to convert %d file(s) to symlinks.", failures)
	default:
		return fmt.Sprintf("Converted %d file(s); %d error(s) occurred.", linked, failures)
	}
}

func ReflinkMarked(groups []*Group) string {
	if len(groups) == 0 {
		return ""
	}

	var reflinked, failures int
	for _, group := range groups {
		target := survivorOnDisk(group)
		if target == nil {
			for _, entry := range group.Files {
				if !entry.Marked {
					continue
				}
				entry.Status = FileStatusError
				entry.Message = "no unmarked file to reflink from"
				entry.Marked = false
				failures++
			}
			continue
		}

		for _, entry := range group.Files {
			if !entry.Marked {
				continue
			}
			if entry.Status == FileStatusDeleted {
				entry.Marked = false
				continue
			}

			if err := dfs.ReflinkReplace(entry.Path, target.Path); err != nil {
				entry.Status = FileStatusError
				entry.Message = err.Error()
				if dsklog.Dlogger != nil {
					dsklog.Dlogger.Errorf("Failed to reflink %s -> %s: %v", entry.Path, target.Path, err)
				}
				failures++
				entry.Marked = false
				continue
			}
			entry.Status = FileStatusReflinked
			entry.Message = fmt.Sprintf("reflinked -> %s", filepath.Base(target.Path))
			if dsklog.Dlogger != nil {
				dsklog.Dlogger.Infof("Converted duplicate to reflink: %s -> %s", entry.Path, target.Path)
			}
			reflinked++
			entry.Marked = false
		}
	}

	switch {
	case reflinked == 0 && failures == 0:
		return "No files were converted."
	case failures == 0:
		return fmt.Sprintf("Converted %d file(s) to reflinks.", reflinked)
	case reflinked == 0:
		return fmt.Sprintf("Failed to convert %d file(s) to reflinks.", failures)
	default:
		return fmt.Sprintf("Converted %d file(s); %d error(s) occurred.", reflinked, failures)
	}
}

// EstimateGroupTotalSize sums the sizes of files in a duplicate group. It
// prefers sizes already cached on dMap from scan time, falling back to a
// stat() only for files whose size wasn't recorded during the walk (e.g.
// fuzzy-match groups). This avoids re-stating potentially millions of files
// when building the TUI's view model after a large scan.
func EstimateGroupTotalSize(dMap *dmap.Dmap, files []string) uint64 {
	if len(files) == 0 {
		return 0
	}
	var total uint64
	for _, file := range files {
		total += fileSize(dMap, file)
	}
	return total
}

// fileSize returns the size recorded during the scan, or reads it from disk
// when the scan did not record one.
func fileSize(dMap *dmap.Dmap, path string) uint64 {
	if dMap != nil {
		if size, ok := dMap.SizeOf(path); ok {
			return size
		}
	}
	return dfs.GetFileSize(path)
}

// shortHashLen is how many hex characters of a content digest are shown to
// identify a group on screen.
const shortHashLen = 7

// ShortHash returns the git-style hex prefix used to label a group in the TUI
// and GUI. The full digest is still written by the JSON/CSV exports.
func ShortHash(hash dmap.Digest) string {
	return fmt.Sprintf("%x", hash[:])[:shortHashLen]
}

func FormatGroupTitle(hash dmap.Digest, info dmap.MatchInfo, count int, totalSize uint64) string {
	if count == 0 {
		return "Empty group"
	}

	const tmpl = "%s - %d files - %s"
	if info.Type == dmap.MatchName {
		return fmt.Sprintf(tmpl, "Name: "+info.Key, count, utils.DisplaySize(totalSize))
	}
	if info.Type == dmap.MatchFuzzy {
		return fmt.Sprintf(tmpl, "Similar: "+info.Key, count, utils.DisplaySize(totalSize))
	}
	return fmt.Sprintf(tmpl, ShortHash(hash), count, utils.DisplaySize(totalSize))
}

func IsSymlink(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

func IsAlphaNumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func GenConfirmationCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	// #nosec G404
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	codeLen := r.Intn(4) + 5
	code := make([]byte, codeLen)
	for i := range code {
		code[i] = charset[r.Intn(len(charset))]
	}
	return string(code)
}
