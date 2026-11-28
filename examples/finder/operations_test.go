//go:build darwin && !ios

package main

import (
	"os"
	"path/filepath"
	"testing"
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
