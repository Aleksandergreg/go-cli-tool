package profile

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func tryLockWriter(file *os.File) error {
	err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return ErrInUse
	}
	return err
}

// A reader of the old snapshot must allow the writer to rename the new
// snapshot over it (and reset to remove it) while the read is in progress.
func openProfile(path string) (*os.File, error) {
	// OpenInRoot shares delete access on Windows. Resolve the path first so
	// existing profiles reached through symlinks retain their usual meaning.
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	return os.OpenInRoot(filepath.Dir(resolved), filepath.Base(resolved))
}

func readProfile(path string) ([]byte, error) {
	file, err := openProfile(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
