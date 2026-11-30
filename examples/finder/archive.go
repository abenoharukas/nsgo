//go:build darwin && !ios

package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isZIPEntry(entry fileEntry) bool {
	return !entry.isDir && strings.EqualFold(filepath.Ext(entry.name), ".zip")
}

func createZIP(entry fileEntry, parent string) (string, error) {
	archive, err := reserveFile(parent, entry.name+".zip")
	if err != nil {
		return "", err
	}

	args := []string{"-c", "-k", "--sequesterRsrc"}
	if entry.isDir {
		args = append(args, "--keepParent")
	}
	args = append(args, entry.path, archive)
	if err := runDitto(args...); err != nil {
		if removeErr := os.Remove(archive); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			return "", errors.Join(err, fmt.Errorf("remove incomplete archive %s: %w", archive, removeErr))
		}
		return "", err
	}
	return archive, nil
}

func extractZIP(entry fileEntry, parent string) (string, error) {
	if !isZIPEntry(entry) {
		return "", fmt.Errorf("not a ZIP archive: %s", entry.path)
	}
	if err := validateZIP(entry.path); err != nil {
		return "", err
	}

	staging, err := os.MkdirTemp(parent, ".finder-unzip-")
	if err != nil {
		return "", err
	}
	cleanup := func() error {
		if err := os.RemoveAll(staging); err != nil {
			return fmt.Errorf("remove temporary extraction folder %s: %w", staging, err)
		}
		return nil
	}
	if err := runDitto("-x", "-k", entry.path, staging); err != nil {
		return "", errors.Join(err, cleanup())
	}

	baseName := strings.TrimSuffix(entry.name, filepath.Ext(entry.name))
	if baseName == "" {
		baseName = "Archive"
	}
	destination, err := reserveFolder(parent, baseName)
	if err != nil {
		return "", errors.Join(err, cleanup())
	}

	source := staging
	items, err := os.ReadDir(staging)
	if err != nil {
		return "", errors.Join(err, cleanup())
	}
	visible := make([]fs.DirEntry, 0, len(items))
	for _, item := range items {
		if item.Name() != "__MACOSX" {
			visible = append(visible, item)
		}
	}
	if len(visible) == 1 && visible[0].IsDir() {
		source = filepath.Join(staging, visible[0].Name())
		items, err = os.ReadDir(source)
		if err != nil {
			return "", errors.Join(err, cleanup())
		}
	}
	for _, item := range items {
		if err := os.Rename(filepath.Join(source, item.Name()), filepath.Join(destination, item.Name())); err != nil {
			return "", errors.Join(fmt.Errorf("extract %s: %w", item.Name(), err), cleanup())
		}
	}
	if err := cleanup(); err != nil {
		return "", fmt.Errorf("extracted to %s: %w", destination, err)
	}
	return destination, nil
}

func validateZIP(path string) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open ZIP archive %s: %w", path, err)
	}
	defer reader.Close()
	for _, file := range reader.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" {
			continue
		}
		if !fs.ValidPath(name) || strings.Contains(name, `\`) {
			return fmt.Errorf("ZIP archive %s contains an unsafe path: %s", path, file.Name)
		}
	}
	return nil
}

func reserveFile(parent, name string) (string, error) {
	for i := 0; i < 10000; i++ {
		fileName := name
		if i > 0 {
			fileName = fmt.Sprintf("%s %d%s", strings.TrimSuffix(name, ".zip"), i+1, ".zip")
		}
		path := filepath.Join(parent, fileName)
		file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			if err := file.Close(); err != nil {
				return "", errors.Join(fmt.Errorf("close %s: %w", path, err), removeCreatedFile(path))
			}
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("could not find an unused archive name in %s", parent)
}

func reserveFolder(parent, name string) (string, error) {
	for i := 0; i < 10000; i++ {
		folderName := name
		if i > 0 {
			folderName = fmt.Sprintf("%s %d", name, i+1)
		}
		path := filepath.Join(parent, folderName)
		err := os.Mkdir(path, 0o755)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("could not find an unused folder name in %s", parent)
}

func runDitto(args ...string) error {
	output, err := exec.Command("/usr/bin/ditto", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ditto: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func removeCreatedFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
