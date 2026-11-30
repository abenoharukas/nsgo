//go:build darwin && !ios

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestNormalizePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name  string
		input string
		base  string
		want  string
	}{
		{name: "home", input: "~", base: "/tmp", want: home},
		{name: "home child", input: "~/Documents", base: "/tmp", want: filepath.Join(home, "Documents")},
		{name: "relative", input: "Projects/nsgo", base: home, want: filepath.Join(home, "Projects", "nsgo")},
		{name: "clean", input: "/tmp/a/../b", base: home, want: "/tmp/b"},
		{name: "trim abs", input: "  \t/tmp/a/../b \n ", base: home, want: "/tmp/b"},
		{name: "trim home", input: "  ~  ", base: "/tmp", want: home},
		{name: "trim home child", input: "  ~/Documents\t ", base: "/tmp", want: filepath.Join(home, "Documents")},
		{name: "trim relative", input: "  Projects/nsgo  ", base: home, want: filepath.Join(home, "Projects", "nsgo")},
		{name: "trim empty", input: "   ", base: home, want: home},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := normalizePath(test.input, test.base)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("normalizePath() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveDirectory(t *testing.T) {
	dir := t.TempDir()
	got, err := resolveDirectory(dir, "/")
	if err != nil {
		t.Fatal(err)
	}
	if got != dir {
		t.Fatalf("resolveDirectory() = %q, want %q", got, dir)
	}

	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveDirectory(file, dir); err == nil {
		t.Fatal("resolveDirectory() accepted a file")
	}
	if _, err := resolveDirectory(filepath.Join(dir, "missing"), dir); err == nil {
		t.Fatal("resolveDirectory() accepted a missing path")
	}
}

func TestReadDirectorySortsFoldersFirst(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"beta.txt", "Alpha.txt", "Zoo", "apps", ".hidden"} {
		path := filepath.Join(dir, name)
		if name == "Zoo" || name == "apps" {
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	entries, err := readDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"apps", "Zoo", "Alpha.txt", "beta.txt"}
	for i, entry := range entries {
		if entry.name != want[i] {
			t.Fatalf("entry %d = %q, want %q", i, entry.name, want[i])
		}
	}
}

func TestSortEntriesModes(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	base := []fileEntry{
		{name: "zebra.png", kind: "PNG Image", size: 200, modTime: t0.Add(1 * time.Hour)},
		{name: "alpha.go", kind: "Go Source", size: 900, modTime: t0.Add(3 * time.Hour)},
		{name: "docs", kind: "Folder", isDir: true, modTime: t0.Add(2 * time.Hour)},
		{name: "archive.zip", kind: "ZIP Archive", size: 50, modTime: t0.Add(4 * time.Hour)},
		{name: "assets", kind: "Folder", isDir: true, modTime: t0.Add(5 * time.Hour)},
	}

	names := func(items []fileEntry) []string {
		out := make([]string, len(items))
		for i, e := range items {
			out[i] = e.name
		}
		return out
	}

	// Name ascending
	got := slices.Clone(base)
	sortEntries(got, sortByName, true)
	if want := []string{"assets", "docs", "alpha.go", "archive.zip", "zebra.png"}; !slices.Equal(names(got), want) {
		t.Fatalf("sortByName asc = %v, want %v", names(got), want)
	}

	// Name descending (folders still ahead of files)
	got = slices.Clone(base)
	sortEntries(got, sortByName, false)
	if want := []string{"docs", "assets", "zebra.png", "archive.zip", "alpha.go"}; !slices.Equal(names(got), want) {
		t.Fatalf("sortByName desc = %v, want %v", names(got), want)
	}

	// Kind ascending: Go Source < PNG Image < ZIP Archive
	got = slices.Clone(base)
	sortEntries(got, sortByKind, true)
	if want := []string{"assets", "docs", "alpha.go", "zebra.png", "archive.zip"}; !slices.Equal(names(got), want) {
		t.Fatalf("sortByKind asc = %v, want %v", names(got), want)
	}

	// Date Modified descending (newest first)
	got = slices.Clone(base)
	sortEntries(got, sortByModified, false)
	if want := []string{"assets", "docs", "archive.zip", "alpha.go", "zebra.png"}; !slices.Equal(names(got), want) {
		t.Fatalf("sortByModified desc = %v, want %v", names(got), want)
	}

	// Size descending (largest file first; folders tie-break by name)
	got = slices.Clone(base)
	sortEntries(got, sortBySize, false)
	if want := []string{"assets", "docs", "alpha.go", "zebra.png", "archive.zip"}; !slices.Equal(names(got), want) {
		t.Fatalf("sortBySize desc = %v, want %v", names(got), want)
	}
}

func TestReadDirectoryRecognizesSymlinkFolder(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "broken")); err != nil {
		t.Fatal(err)
	}

	entries, err := readDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("readDirectory() returned %d entries, want 3", len(entries))
	}
	for _, entry := range entries {
		if entry.name == "link" && (!entry.isDir || !entry.isSymlink) {
			t.Fatalf("symlink entry = %#v", entry)
		}
		if entry.name == "broken" && (entry.isDir || !entry.isSymlink) {
			t.Fatalf("broken symlink entry = %#v", entry)
		}
	}
}

func TestTerminalFolder(t *testing.T) {
	folder := fileEntry{path: "/tmp/Project Files", isDir: true}
	if got := terminalFolder(folder); got != folder.path {
		t.Fatalf("terminalFolder(folder) = %q", got)
	}
	file := fileEntry{path: "/tmp/Project Files/hello.txt"}
	if got := terminalFolder(file); got != "/tmp/Project Files" {
		t.Fatalf("terminalFolder(file) = %q", got)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{size: 0, want: "0 B"},
		{size: 512, want: "512 B"},
		{size: 1024, want: "1.0 KiB"},
		{size: 1536, want: "1.5 KiB"},
		{size: 1024 * 1024, want: "1.0 MiB"},
	}
	for _, test := range tests {
		if got := formatBytes(test.size); got != test.want {
			t.Errorf("formatBytes(%d) = %q, want %q", test.size, got, test.want)
		}
	}
}

func TestCreateFolderAvoidsCollisions(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "untitled folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "untitled folder 2"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := createFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "untitled folder 3")
	if got != want {
		t.Fatalf("createFolder() = %q, want %q", got, want)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("createFolder() did not create a directory")
	}
}
