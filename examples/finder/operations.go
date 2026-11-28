//go:build darwin && !ios

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type fileEntry struct {
	name      string
	path      string
	isDir     bool
	isSymlink bool
	size      int64
	modTime   time.Time
}

func normalizePath(input, base string) (string, error) {
	if input == "~" || strings.HasPrefix(input, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if input == "~" {
			input = home
		} else {
			input = filepath.Join(home, strings.TrimPrefix(input, "~/"))
		}
	}
	if !filepath.IsAbs(input) {
		input = filepath.Join(base, input)
	}
	return filepath.Clean(input), nil
}

func resolveDirectory(input, base string) (string, error) {
	path, err := normalizePath(input, base)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a folder: %s", path)
	}
	return path, nil
}

func readDirectory(path string) ([]fileEntry, error) {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	entries := make([]fileEntry, 0, len(dirEntries))
	for _, dirEntry := range dirEntries {
		if strings.HasPrefix(dirEntry.Name(), ".") {
			continue
		}
		info, err := dirEntry.Info()
		if err != nil {
			return nil, fmt.Errorf("read metadata for %s: %w", dirEntry.Name(), err)
		}
		entryPath := filepath.Join(path, dirEntry.Name())
		isDir := info.IsDir()
		isSymlink := info.Mode()&fs.ModeSymlink != 0
		if isSymlink {
			target, err := os.Stat(entryPath)
			if err != nil {
				if !os.IsNotExist(err) {
					return nil, fmt.Errorf("stat symlink %s: %w", entryPath, err)
				}
			} else {
				isDir = target.IsDir()
			}
		}
		entries = append(entries, fileEntry{
			name:      dirEntry.Name(),
			path:      entryPath,
			isDir:     isDir,
			isSymlink: isSymlink,
			size:      info.Size(),
			modTime:   info.ModTime(),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].isDir != entries[j].isDir {
			return entries[i].isDir
		}
		left := strings.ToLower(entries[i].name)
		right := strings.ToLower(entries[j].name)
		if left == right {
			return entries[i].name < entries[j].name
		}
		return left < right
	})
	return entries, nil
}

func createFolder(parent string) (string, error) {
	const baseName = "untitled folder"
	for i := 0; i < 10000; i++ {
		name := baseName
		if i > 0 {
			name = fmt.Sprintf("%s %d", baseName, i+1)
		}
		path := filepath.Join(parent, name)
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

func terminalFolder(entry fileEntry) string {
	if entry.isDir {
		return entry.path
	}
	return filepath.Dir(entry.path)
}

func openTerminal(folder string) error {
	folder, err := resolveDirectory(folder, ".")
	if err != nil {
		return err
	}
	return exec.Command("/usr/bin/open", "-a", "Terminal", folder).Run()
}
