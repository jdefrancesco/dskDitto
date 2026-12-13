package dmap

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jdefrancesco/dskDitto/internal/dfs"
	"github.com/jdefrancesco/dskDitto/internal/dsklog"
)

// setupLogging initializes the logger and other necessary components
func setupLogging() {
	// Initialize the logger to prevent nil pointer dereference
	dsklog.InitializeDlogger("/dev/null")
}

// Test Dmap type.. Eventually I should make these tests far more robust.
// For now, lets just get things working so I can see all the pieces in place.
func TestNewDmap(t *testing.T) {

	setupLogging()

	dmap, err := NewDmap(0)
	if err != nil {
		t.Errorf("Couldn't create new dmap: %s", err)
	}

	var dfiles = []struct {
		fileName string
		fileSize int64
		fileHash string
	}{
		{"test_files/fileOne.bin", 101, "3fa2a6033f2b531361adf2bf300774fd1b75a5db13828e387d6e4c3c03400d61"},
		{"test_files/fileTwo.bin", 3, "f2e0e2beb73c21338a1dc872cd7b900c24c4547b6d9ae882e02bcd4257ac7bd4"},
		{"test_files/fileThree.bin", 0, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"test_files/fileFour.bin", 1, "5ee0dd4d4840229fab4a86438efbcaf1b9571af94f5ace5acc94de19e98ea9ab"},
	}

	for _, f := range dfiles {
		df, dfErr := dfs.NewDfile(f.fileName, f.fileSize, dfs.HashSHA256)
		if dfErr != nil {
			t.Errorf("Failed to read file %s: %v", f.fileName, dfErr)
		}

		dmap.Add(df)
	}

	dmap.PrintDmap()

	size := dmap.MapSize()

	// Size should be four because we have one duplciate entry.
	if size != 4 {
		t.Errorf("Size incorrect got %d\n", size)
	}

	fmt.Println("Testing dmap.Get()")
	hash, hexErr := DigestFromHex("3fa2a6033f2b531361adf2bf300774fd1b75a5db13828e387d6e4c3c03400d61")
	if hexErr != nil {
		t.Errorf("Error converting hex to hash: %v", hexErr)
	}
	files, getErr := dmap.Get(hash)
	if getErr != nil {
		t.Errorf("Error gettings hash from map")
	}

	if len(files) != len(dfiles) {
		fmt.Println(files)
	}

}

func TestNewFileCount(t *testing.T) {

	fmap := NewDFileSizeCache()
	if fmap == nil {
		t.Errorf("Couldn't create object.")
	}

}

func FuzzDmapAdd(f *testing.F) {
	// Add seed inputs for the fuzzer
	f.Add("file.txt", int64(123))
	f.Add("test.bin", int64(0))
	f.Add("large_file.dat", int64(1024*1024))
	f.Add("", int64(0))
	f.Add("very_long_filename_that_might_cause_issues.txt", int64(999999))

	f.Fuzz(func(t *testing.T, name string, size int64) {
		// Skip invalid inputs that would cause issues
		if len(name) > 512 || size < 0 || size > 1024*1024*1024 {
			return
		}

		// Create a new Dmap for each test
		dm, err := NewDmap(0)
		if err != nil {
			t.Fatalf("Failed to create Dmap: %v", err)
		}

		// Create a temporary file for testing if name is not empty
		if name == "" {
			name = "fuzz_temp_file"
		}

		// Test that Add doesn't panic with various inputs
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Dmap operations panicked with input name=%q, size=%d: %v", name, size, r)
			}
		}()

		testHash := Digest{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8,
			0x9, 0xa, 0xb, 0xc, 0xd, 0xe, 0xf, 0x10,
			0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18,
			0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x20}

		// Test adding files to the map
		dm.filesMap[testHash] = append(dm.filesMap[testHash], name)

		// Test Get operation
		files, err := dm.Get(testHash)
		if err != nil {
			t.Errorf("Get failed: %v", err)
		}

		if len(files) == 0 {
			t.Errorf("Expected at least one file, got none")
		}

		// Test MapSize
		mapSize := dm.MapSize()
		if mapSize < 0 {
			t.Errorf("MapSize returned negative value: %d", mapSize)
		}
	})
}

func FuzzDigestFromHex(f *testing.F) {
	f.Add("3fa2a6033f2b531361adf2bf300774fd1b75a5db13828e387d6e4c3c03400d61")
	f.Add("deadbeef1234567890abcdef1234567890abcdef1234567890abcdef12345678")
	f.Add("")
	f.Add("invalid_hex")
	f.Add("too_short")
	f.Add("way_too_long_hex_string_that_exceeds_normal_hash_length_by_far_and_should_be_rejected")

	f.Fuzz(func(t *testing.T, hexStr string) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("DigestFromHex panicked with input %q: %v", hexStr, r)
			}
		}()

		hash, err := DigestFromHex(hexStr)

		// Case 1: Expect valid only when it's a valid 64-char hex string
		isValidHex := len(hexStr) == 64
		if isValidHex {
			for _, c := range hexStr {
				if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
					isValidHex = false
					break
				}
			}
		}

		if isValidHex {
			if err != nil {
				t.Errorf("Expected valid hex %q to succeed, got error: %v", hexStr, err)
			}

			// The digest must hold exactly the bytes spelled out. Zero is valid.
			if got := fmt.Sprintf("%x", hash); got != strings.ToLower(hexStr) {
				t.Errorf("DigestFromHex(%q) = %s, want the same bytes back", hexStr, got)
			}

		} else {
			if err == nil {
				t.Errorf("Expected invalid hex %q to fail, but got success", hexStr)
			}
		}
	})
}

func TestRemoveDuplicates(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	tmp := t.TempDir()
	const keep uint = 1
	var dfiles []*dfs.Dfile
	for i := 0; i < 3; i++ {
		path := filepath.Join(tmp, fmt.Sprintf("dup_%d.dat", i))
		if writeErr := os.WriteFile(path, []byte("duplicate"), 0o644); writeErr != nil {
			t.Fatalf("write %s: %v", path, writeErr)
		}
		df, dfErr := dfs.NewDfile(path, int64(len("duplicate")), dfs.HashSHA256)
		if dfErr != nil {
			t.Fatalf("NewDfile(%s): %v", path, dfErr)
		}
		dfiles = append(dfiles, df)
		dm.Add(df)
	}

	removed, removeErr := dm.RemoveDuplicates(keep)
	if removeErr != nil {
		t.Fatalf("RemoveDuplicates returned error: %v", removeErr)
	}
	if len(removed) != 2 {
		t.Fatalf("expected 2 files removed, got %d", len(removed))
	}

	for _, path := range removed {
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("expected %s to be removed, stat err: %v", path, statErr)
		}
	}

	hashKey := Digest(dfiles[0].Hash())
	remaining := dm.GetMap()[hashKey]
	if len(remaining) != int(keep) {
		t.Fatalf("expected %d survivor, got %d", keep, len(remaining))
	}

	if dm.FileCount() != keep {
		t.Fatalf("expected fileCount %d, got %d", keep, dm.FileCount())
	}
}

func TestRemoveDuplicatesZeroKeep(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(0)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	if _, removeErr := dm.RemoveDuplicates(0); removeErr == nil {
		t.Fatalf("expected error when keep is zero")
	}
}

func TestReflinkDuplicates(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	tmp := t.TempDir()
	const keep uint = 1
	var dfiles []*dfs.Dfile
	for i := 0; i < 3; i++ {
		path := filepath.Join(tmp, fmt.Sprintf("dup_%d.dat", i))
		if writeErr := os.WriteFile(path, []byte("duplicate"), 0o644); writeErr != nil {
			t.Fatalf("write %s: %v", path, writeErr)
		}
		df, dfErr := dfs.NewDfile(path, int64(len("duplicate")), dfs.HashSHA256)
		if dfErr != nil {
			t.Fatalf("NewDfile(%s): %v", path, dfErr)
		}
		dfiles = append(dfiles, df)
		dm.Add(df)
	}

	reflinked, reflinkErr := dm.ReflinkDuplicates(keep)
	if reflinkErr != nil {
		if errors.Is(reflinkErr, dfs.ErrReflinkUnsupported) {
			t.Skipf("reflink not supported on this filesystem/platform: %v", reflinkErr)
		}
		t.Fatalf("ReflinkDuplicates returned error: %v", reflinkErr)
	}
	if len(reflinked) != 2 {
		t.Fatalf("expected 2 files reflinked, got %d", len(reflinked))
	}

	for _, path := range reflinked {
		info, statErr := os.Lstat(path)
		if statErr != nil {
			t.Fatalf("expected %s to survive as a regular file: %v", path, statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("expected %s to remain a regular file, not a symlink", path)
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("read %s: %v", path, readErr)
		}
		if string(content) != "duplicate" {
			t.Fatalf("unexpected content for %s: got %q", path, content)
		}
	}

	hashKey := Digest(dfiles[0].Hash())
	remaining := dm.GetMap()[hashKey]
	if len(remaining) != int(keep) {
		t.Fatalf("expected %d survivor, got %d", keep, len(remaining))
	}
}

func TestReflinkDuplicatesZeroKeep(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(0)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	if _, reflinkErr := dm.ReflinkDuplicates(0); reflinkErr == nil {
		t.Fatalf("expected error when keep is zero")
	}
}

func TestExportJSONAndCSV(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	tmp := t.TempDir()
	fileA := filepath.Join(tmp, "dupA.txt")
	fileB := filepath.Join(tmp, "dupB.txt")

	if writeErr := os.WriteFile(fileA, []byte("hello"), 0o644); writeErr != nil {
		t.Fatalf("write %s: %v", fileA, writeErr)
	}
	if writeErr := os.WriteFile(fileB, []byte("greetings"), 0o644); writeErr != nil {
		t.Fatalf("write %s: %v", fileB, writeErr)
	}

	var digest Digest
	digest[0] = 0x1
	dm.filesMap[digest] = []string{fileA, fileB}

	jsonPath := filepath.Join(tmp, "dups.json")
	if err := dm.WriteJSON(jsonPath); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("ReadFile JSON: %v", err)
	}

	var summary exportSummary
	if err := json.Unmarshal(jsonData, &summary); err != nil {
		t.Fatalf("Unmarshal JSON: %v", err)
	}

	if summary.GroupCount != 1 {
		t.Fatalf("expected 1 group, got %d", summary.GroupCount)
	}
	if len(summary.Groups) != 1 {
		t.Fatalf("expected 1 group entry, got %d", len(summary.Groups))
	}
	group := summary.Groups[0]
	if group.MatchType != string(MatchContent) {
		t.Fatalf("unexpected match type: %s", group.MatchType)
	}
	if group.MatchKey != fmt.Sprintf("%x", digest) {
		t.Fatalf("unexpected match key: %s", group.MatchKey)
	}
	if group.Hash != fmt.Sprintf("%x", digest) {
		t.Fatalf("unexpected hash: %s", group.Hash)
	}
	if group.DuplicateCount != 2 {
		t.Fatalf("expected duplicate count 2, got %d", group.DuplicateCount)
	}
	if len(group.Files) != 2 {
		t.Fatalf("expected 2 file entries, got %d", len(group.Files))
	}

	filesSeen := make(map[string]uint64)
	for _, f := range group.Files {
		filesSeen[f.Path] = f.Size
	}
	if filesSeen[fileA] != 5 {
		t.Fatalf("expected size 5 for %s, got %d", fileA, filesSeen[fileA])
	}
	if filesSeen[fileB] != 9 {
		t.Fatalf("expected size 9 for %s, got %d", fileB, filesSeen[fileB])
	}

	csvPath := filepath.Join(tmp, "dups.csv")
	if err := dm.WriteCSV(csvPath); err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	csvFile, err := os.Open(csvPath)
	if err != nil {
		t.Fatalf("Open CSV: %v", err)
	}
	defer func() {
		if err := csvFile.Close(); err != nil {
			t.Errorf("close CSV: %v", err)
		}
	}()

	reader := csv.NewReader(csvFile)
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("ReadAll CSV: %v", err)
	}

	if len(rows) != 3 { // header + 2 rows
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}

	header := rows[0]
	expectedHeader := []string{"match_type", "match_key", "hash", "duplicate_count", "path", "size_bytes"}
	for i, col := range expectedHeader {
		if header[i] != col {
			t.Fatalf("unexpected header column %d: %s", i, header[i])
		}
	}

	expectedHash := fmt.Sprintf("%x", digest)
	for _, row := range rows[1:] {
		if row[0] != string(MatchContent) {
			t.Fatalf("unexpected match type in CSV row: %s", row[0])
		}
		if row[1] != expectedHash {
			t.Fatalf("unexpected match key in CSV row: %s", row[1])
		}
		if row[2] != expectedHash {
			t.Fatalf("unexpected hash in CSV row: %s", row[2])
		}
		if row[3] != "2" {
			t.Fatalf("unexpected duplicate count in CSV row: %s", row[3])
		}
		path := row[4]
		size, err := strconv.ParseUint(row[5], 10, 64)
		if err != nil {
			t.Fatalf("parse size: %v", err)
		}
		if filesSeen[path] != size {
			t.Fatalf("CSV size mismatch for %s: got %d want %d", path, size, filesSeen[path])
		}
	}
}

func TestAddNamePathRecordsNameMatch(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	dm.AddNamePath("same.txt", "/tmp/one/same.txt")
	dm.AddNamePath("same.txt", "/tmp/two/same.txt")

	digest := NameDigest("same.txt")
	files, err := dm.Get(digest)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}

	info := dm.MatchInfo(digest)
	if info.Type != MatchName {
		t.Fatalf("expected name match type, got %s", info.Type)
	}
	if info.Key != "same.txt" {
		t.Fatalf("expected name match key, got %s", info.Key)
	}
}

func TestAddFuzzyPathRecordsFuzzyMatch(t *testing.T) {
	setupLogging()

	dm, err := NewDmap(2)
	if err != nil {
		t.Fatalf("NewDmap failed: %v", err)
	}

	key := "near-content >=85% (sig deadbeef)"
	dm.AddFuzzyPath(key, "/tmp/one/file.bin")
	dm.AddFuzzyPath(key, "/tmp/two/file.bin")

	digest := FuzzyDigest(key)
	files, err := dm.Get(digest)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}

	info := dm.MatchInfo(digest)
	if info.Type != MatchFuzzy {
		t.Fatalf("expected fuzzy match type, got %s", info.Type)
	}
	if info.Key != key {
		t.Fatalf("expected fuzzy match key, got %s", info.Key)
	}
}
