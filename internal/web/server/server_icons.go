package server

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/TylerDurham/homedeck/internal/web/handlers"
)

// SeedIcons copies default icons from srcDir to dstDir, skipping any files
// that already exist in dstDir. This gives a fresh install working icons
// without overwriting user-supplied or customised ones.
func SeedIcons(app *handlers.App, icoSrcPath string) error {
	icoDestPath := app.Config().Icons().Path()
	if err := os.MkdirAll(icoDestPath, 0o755); err != nil {
		return fmt.Errorf("creating icons directory: %w", err)
	}

	entries, err := os.ReadDir(icoSrcPath)
	if err != nil {
		return fmt.Errorf("reading default icons: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		icoSrc := filepath.Join(icoSrcPath, entry.Name())
		icoDest := filepath.Join(icoDestPath, entry.Name())

		exists, err := fileExists(icoDest)
		if err != nil {
			msg := fmt.Sprintf("WARNING: an error occurred seeding icon '%s' to '%s': %v", icoSrc, icoDest, err) 
			app.Logger().Warn(msg)
			continue
		}

		if !exists {
			// Only copy if the file doesn't already exist in dstDir
			msg := fmt.Sprintf("missing icon! seeding icon from '%s' to '%s'...",  entry.Name(), icoDestPath)
			app.Logger().Warn(msg)
			if err := copyFile(icoSrc, icoDest); err != nil {
				return fmt.Errorf("copying %s: %w", entry.Name(), err)
			}
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func fileExists(src string) (bool, error) {
	_, err := os.Stat(src)

	if err == nil {
		return true, nil
	}

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, err
}
