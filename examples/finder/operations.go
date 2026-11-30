//go:build darwin && !ios

package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type sortField int

const (
	sortByName sortField = iota
	sortByKind
	sortByModified
	sortBySize
)

func (f sortField) label() string {
	switch f {
	case sortByKind:
		return "Kind"
	case sortByModified:
		return "Date Modified"
	case sortBySize:
		return "Size"
	default:
		return "Name"
	}
}

func (f sortField) defaultAsc() bool {
	switch f {
	case sortByModified, sortBySize:
		return false
	default:
		return true
	}
}

type fileEntry struct {
	name      string
	path      string
	kind      string
	isDir     bool
	isSymlink bool
	size      int64
	modTime   time.Time
}

func normalizePath(input, base string) (string, error) {
	input = strings.TrimSpace(input)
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
		name := dirEntry.Name()
		entries = append(entries, fileEntry{
			name:      name,
			path:      entryPath,
			kind:      describeKind(name, isDir, isSymlink),
			isDir:     isDir,
			isSymlink: isSymlink,
			size:      info.Size(),
			modTime:   info.ModTime(),
		})
	}
	sortEntries(entries, sortByName, true)
	return entries, nil
}

func sortEntries(entries []fileEntry, field sortField, asc bool) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		// Folders stay grouped ahead of files so directory navigation remains predictable.
		if a.isDir != b.isDir {
			return a.isDir
		}
		cmp := compareEntries(a, b, field)
		if cmp != 0 {
			if asc {
				return cmp < 0
			}
			return cmp > 0
		}
		return compareEntryNames(a.name, b.name) < 0
	})
}

func compareEntries(a, b fileEntry, field sortField) int {
	switch field {
	case sortByKind:
		ka, kb := strings.ToLower(a.kind), strings.ToLower(b.kind)
		if ka != kb {
			if ka < kb {
				return -1
			}
			return 1
		}
		return 0
	case sortByModified:
		if !a.modTime.Equal(b.modTime) {
			if a.modTime.Before(b.modTime) {
				return -1
			}
			return 1
		}
		return 0
	case sortBySize:
		if a.isDir && b.isDir {
			return 0
		}
		if a.size != b.size {
			if a.size < b.size {
				return -1
			}
			return 1
		}
		return 0
	default:
		return compareEntryNames(a.name, b.name)
	}
}

func compareEntryNames(a, b string) int {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		if la < lb {
			return -1
		}
		return 1
	}
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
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

func parseFileDropURIs(uris []string) []string {
	seen := make(map[string]bool, len(uris))
	out := make([]string, 0, len(uris))
	for _, raw := range uris {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var path string
		if strings.HasPrefix(raw, "file://") {
			u, err := url.Parse(raw)
			if err != nil || u.Scheme != "file" {
				continue
			}
			path = u.Path
		} else if strings.HasPrefix(raw, "/") {
			path = raw
		} else {
			continue
		}
		path = filepath.Clean(path)
		if path == "" || path == "." || seen[path] {
			continue
		}
		if _, err := os.Lstat(path); err != nil {
			continue
		}
		seen[path] = true
		out = append(out, path)
	}
	return out
}

func moveOrCopyToFolder(paths []string, targetDir string, copyOnly bool) ([]string, error) {
	targetAbs, err := resolveDirectory(targetDir, ".")
	if err != nil {
		return nil, err
	}
	var moved []string
	for _, src := range paths {
		srcAbs := filepath.Clean(src)
		if srcAbs == targetAbs || strings.HasPrefix(targetAbs, srcAbs+string(filepath.Separator)) {
			continue
		}
		if !copyOnly && filepath.Dir(srcAbs) == targetAbs {
			continue
		}
		dst := uniqueDestPath(targetAbs, filepath.Base(srcAbs))
		if !copyOnly {
			if err := os.Rename(srcAbs, dst); err == nil {
				moved = append(moved, dst)
				continue
			}
		}
		if err := copyEntry(srcAbs, dst); err != nil {
			return moved, err
		}
		if !copyOnly {
			if err := os.RemoveAll(srcAbs); err != nil {
				return moved, err
			}
		}
		moved = append(moved, dst)
	}
	return moved, nil
}

func uniqueDestPath(targetDir, baseName string) string {
	candidate := filepath.Join(targetDir, baseName)
	if _, err := os.Lstat(candidate); errors.Is(err, fs.ErrNotExist) {
		return candidate
	}
	ext := filepath.Ext(baseName)
	stem := strings.TrimSuffix(baseName, ext)
	for i := 1; i < 10000; i++ {
		suffix := " copy"
		if i > 1 {
			suffix = fmt.Sprintf(" copy %d", i)
		}
		name := stem + suffix + ext
		candidate = filepath.Join(targetDir, name)
		if _, err := os.Lstat(candidate); errors.Is(err, fs.ErrNotExist) {
			return candidate
		}
	}
	return filepath.Join(targetDir, fmt.Sprintf("%s-%d%s", stem, time.Now().UnixNano(), ext))
}

func copyEntry(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyEntry(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
