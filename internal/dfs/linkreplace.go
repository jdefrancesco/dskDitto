package dfs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// LinkReplace atomically replaces the file at path with a symlink to target.
// It creates the link under a temporary name in path's directory and renames
// it over path, so a failed link never leaves path missing.
func LinkReplace(path, target string) error {
	if path == "" || target == "" {
		return errors.New("link path and target must not be empty")
	}
	if err := requireFile(path); err != nil {
		return err
	}
	tmpPath, err := reserveTempName(filepath.Dir(path), ".dskditto-link-*")
	if err != nil {
		return err
	}
	if err := os.Symlink(target, tmpPath); err != nil {
		return fmt.Errorf("symlink %s -> %s: %w", path, target, syscallCause(err))
	}
	return renameOver(tmpPath, path)
}

// RemoveFile deletes the file or symlink at path. Unlike os.Remove it refuses
// a directory, even an empty one.
func RemoveFile(path string) error {
	if err := requireFile(path); err != nil {
		return err
	}
	return os.Remove(path)
}

// requireFile checks that path still names a file or a symlink, so acting on
// it can neither bring back a file removed since the scan nor touch a
// directory or device.
func requireFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%s is not a file (mode %v)", path, info.Mode())
	}
	return nil
}

// reserveTempName returns an unused name in dir matching pattern. Nothing is
// left at that name: callers create the file or link there themselves.
func reserveTempName(dir, pattern string) (string, error) {
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		return "", discardTemp(tmpPath, fmt.Errorf("close temp file %s: %w", tmpPath, err))
	}
	if err := os.Remove(tmpPath); err != nil {
		return "", fmt.Errorf("prepare temp file %s: %w", tmpPath, err)
	}
	return tmpPath, nil
}

// renameOver moves tmpPath onto path, removing tmpPath if that fails.
func renameOver(tmpPath, path string) error {
	if err := os.Rename(tmpPath, path); err != nil {
		return discardTemp(tmpPath, fmt.Errorf("rename %s -> %s: %w", tmpPath, path, err))
	}
	return nil
}

// discardTemp removes tmpPath after cause made it useless, and reports a
// failed removal alongside cause.
func discardTemp(tmpPath string, cause error) error {
	if err := os.Remove(tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.Join(cause, fmt.Errorf("remove temp file %s: %w", tmpPath, err))
	}
	return cause
}

// syscallCause drops the wrapper os adds around a syscall error, which names
// the temporary path rather than the one the caller asked about.
func syscallCause(err error) error {
	if inner := errors.Unwrap(err); inner != nil {
		return inner
	}
	return err
}
