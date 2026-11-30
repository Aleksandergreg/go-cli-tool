//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package profile

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func tryLockWriter(file *os.File) error {
	for {
		err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if errors.Is(err, unix.EWOULDBLOCK) {
			return ErrInUse
		}
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}
