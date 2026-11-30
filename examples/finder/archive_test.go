//go:build darwin && !ios

package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCreateAndExtractFolderZIP(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "Project Files")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "hello.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "nested", "note.txt"), []byte("note"), 0o600); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(root, "Project Files.zip")
	if err := os.WriteFile(existing, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	archive, err := createZIP(fileEntry{name: "Project Files", path: source, isDir: true}, root)
	if err != nil {
		t.Fatal(err)
	}
	if archive != filepath.Join(root, "Project Files 2.zip") {
		t.Fatalf("createZIP() = %q", archive)
	}
	got, err := readZIPFiles(archive)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Project Files/hello.txt":       "hello",
		"Project Files/nested/note.txt": "note",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ZIP contents = %#v, want %#v", got, want)
	}
	if data, err := os.ReadFile(existing); err != nil || string(data) != "keep" {
		t.Fatalf("existing archive changed: data=%q err=%v", data, err)
	}

	extracted, err := extractZIP(fileEntry{name: filepath.Base(archive), path: archive}, root)
	if err != nil {
		t.Fatal(err)
	}
	if extracted != filepath.Join(root, "Project Files 2") {
		t.Fatalf("extractZIP() = %q", extracted)
	}
	for name, content := range want {
		data, err := os.ReadFile(filepath.Join(extracted, strings.TrimPrefix(name, "Project Files/")))
		if err != nil || string(data) != content {
			t.Fatalf("extracted %s = %q, %v", name, data, err)
		}
	}
	if data, err := os.ReadFile(filepath.Join(source, "hello.txt")); err != nil || string(data) != "hello" {
		t.Fatalf("source changed: data=%q err=%v", data, err)
	}
}

func TestCreateAndExtractFileZIP(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(source, []byte("notes"), 0o600); err != nil {
		t.Fatal(err)
	}

	archive, err := createZIP(fileEntry{name: "notes.txt", path: source}, root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readZIPFiles(archive)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"notes.txt": "notes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ZIP contents = %#v, want %#v", got, want)
	}

	extracted, err := extractZIP(fileEntry{name: "notes.txt.zip", path: archive}, root)
	if err != nil {
		t.Fatal(err)
	}
	if extracted != filepath.Join(root, "notes.txt 2") {
		t.Fatalf("extractZIP() = %q", extracted)
	}
	data, err := os.ReadFile(filepath.Join(extracted, "notes.txt"))
	if err != nil || string(data) != "notes" {
		t.Fatalf("extracted file = %q, %v", data, err)
	}
}

func TestExtractZIPRejectsInvalidAndUnsafeArchives(t *testing.T) {
	tests := []struct {
		name    string
		entries map[string]string
	}{
		{name: "invalid"},
		{name: "unsafe", entries: map[string]string{"../escape.txt": "escape"}},
		{name: "absolute", entries: map[string]string{"/escape.txt": "escape"}},
		{name: "backslash", entries: map[string]string{`..\escape.txt`: "escape"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			archive := filepath.Join(root, "bad.zip")
			if test.entries == nil {
				if err := os.WriteFile(archive, []byte("not a ZIP"), 0o600); err != nil {
					t.Fatal(err)
				}
			} else if err := writeZIP(archive, test.entries); err != nil {
				t.Fatal(err)
			}
			if _, err := extractZIP(fileEntry{name: "bad.zip", path: archive}, root); err == nil {
				t.Fatal("extractZIP() accepted an invalid or unsafe archive")
			}
			entries, err := os.ReadDir(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "bad.zip" {
				t.Fatalf("failed extraction left files behind: %#v", entries)
			}
		})
	}
}

func TestIsZIPEntry(t *testing.T) {
	for _, test := range []struct {
		entry fileEntry
		want  bool
	}{
		{entry: fileEntry{name: "archive.zip"}, want: true},
		{entry: fileEntry{name: "archive.ZIP"}, want: true},
		{entry: fileEntry{name: "archive.txt"}},
		{entry: fileEntry{name: "archive.zip", isDir: true}},
	} {
		if got := isZIPEntry(test.entry); got != test.want {
			t.Errorf("isZIPEntry(%#v) = %v, want %v", test.entry, got, test.want)
		}
	}
}

func readZIPFiles(path string) (map[string]string, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	files := make(map[string]string)
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(reader)
		closeErr := reader.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
		files[file.Name] = string(data)
	}
	return files, nil
}

func writeZIP(path string, files map[string]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	writer := zip.NewWriter(file)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			return err
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			return err
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return file.Close()
}
