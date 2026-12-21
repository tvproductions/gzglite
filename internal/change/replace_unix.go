//go:build darwin || linux

package change

import (
	"fmt"
	"os"
	"path/filepath"
)

func replace(src, dst string) error {
	return replaceWithSync(src, dst, syncDir)
}

func replaceWithSync(src, dst string, syncDirectory func(string) error) error {
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	if err := syncDirectory(filepath.Dir(dst)); err != nil {
		return postPublicationError{fmt.Errorf("sync destination directory: %w", err)}
	}
	return nil
}

func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// Link publishes complete bytes atomically without replacing a file
// initialized by another writer between verification and commit.
func publish(src, dst string, syncDirectory func(string) error) error {
	if err := os.Link(src, dst); err != nil {
		return err
	}
	if err := os.Remove(src); err != nil {
		return postPublicationError{fmt.Errorf("remove staged link: %w", err)}
	}
	if err := syncDirectory(filepath.Dir(dst)); err != nil {
		return postPublicationError{fmt.Errorf("sync destination directory: %w", err)}
	}
	return nil
}
