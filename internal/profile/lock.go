package profile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var ErrInUse = errors.New("profile is in use")

// LockWriter guards the entire load-modify-save cycle. Keep the sidecar in
// place across saves and resets so every writer locks the same file even as
// profile.json is replaced. Closing the handle or exiting releases the lock.
func (s Store) LockWriter() (io.Closer, error) {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return nil, fmt.Errorf("create profile directory: %w", err)
	}
	file, err := os.OpenFile(s.path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open profile lock: %w", err)
	}
	if err := tryLockWriter(file); err != nil {
		file.Close()
		if errors.Is(err, ErrInUse) {
			return nil, fmt.Errorf("%w at %s. Finish the other OpsQuest command and retry", ErrInUse, s.path)
		}
		return nil, fmt.Errorf("lock profile %s: %w", s.path, err)
	}
	return file, nil
}
