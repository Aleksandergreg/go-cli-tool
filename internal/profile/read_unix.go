//go:build !windows

package profile

import "os"

func readProfile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
