//go:build darwin && !ios

package main

import (
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectItemFastFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	content := strings.Repeat("hello world\n", 120)
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}

	details, err := inspectItemFast(path)
	if err != nil {
		t.Fatalf("inspectItemFast error: %v", err)
	}
	if details.name != "notes.txt" || details.kind != "Plain Text" {
		t.Fatalf("name=%q kind=%q", details.name, details.kind)
	}
	if details.isDir || details.isImage {
		t.Fatalf("expected regular non-image file: %+v", details)
	}
	if details.size != int64(len(content)) {
		t.Fatalf("size = %d, want %d", details.size, len(content))
	}
	if !strings.Contains(details.sizeLabel(), "1,440 bytes") {
		t.Fatalf("sizeLabel = %q, want exact byte count", details.sizeLabel())
	}
	if details.permissions == "" {
		t.Fatal("permissions should not be empty")
	}
	if details.modified.IsZero() {
		t.Fatal("modified time should not be zero")
	}
}

func TestInspectItemFastFolderAndMeasureSize(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "nested")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.txt"), []byte("1234567890"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".hidden"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	details, err := inspectItemFast(root)
	if err != nil {
		t.Fatalf("inspectItemFast error: %v", err)
	}
	if !details.isDir || !details.sizePending {
		t.Fatalf("expected pending folder details, got %+v", details)
	}
	if details.directItems != 2 {
		t.Fatalf("directItems = %d, want 2", details.directItems)
	}

	totalBytes, totalItems, err := measureFolderSize(context.Background(), root)
	if err != nil {
		t.Fatalf("measureFolderSize error: %v", err)
	}
	if totalBytes != 15 {
		t.Fatalf("totalBytes = %d, want 15", totalBytes)
	}
	if totalItems != 3 {
		t.Fatalf("totalItems = %d, want 3 (nested, a.txt, b.txt)", totalItems)
	}
}

func TestInspectItemFastImages(t *testing.T) {
	dir := t.TempDir()

	pngPath := filepath.Join(dir, "sample.png")
	writeTestPNG(t, pngPath, 64, 48)
	pngDetails, err := inspectItemFast(pngPath)
	if err != nil {
		t.Fatalf("inspectItemFast png error: %v", err)
	}
	if !pngDetails.isImage || pngDetails.image == nil {
		t.Fatalf("expected image metadata for png: %+v", pngDetails)
	}
	if pngDetails.image.width != 64 || pngDetails.image.height != 48 {
		t.Fatalf("png dimensions = %dx%d, want 64x48", pngDetails.image.width, pngDetails.image.height)
	}
	if pngDetails.image.format != "PNG" {
		t.Fatalf("png format = %q, want PNG", pngDetails.image.format)
	}
	if len(pngDetails.preview) == 0 {
		t.Fatal("expected non-empty preview bytes for png")
	}

	jpgPath := filepath.Join(dir, "photo.jpg")
	writeTestJPEG(t, jpgPath, 120, 80)
	jpgDetails, err := inspectItemFast(jpgPath)
	if err != nil {
		t.Fatalf("inspectItemFast jpg error: %v", err)
	}
	if !jpgDetails.isImage || jpgDetails.image == nil {
		t.Fatalf("expected image metadata for jpg: %+v", jpgDetails)
	}
	if jpgDetails.image.width != 120 || jpgDetails.image.height != 80 {
		t.Fatalf("jpg dimensions = %dx%d, want 120x80", jpgDetails.image.width, jpgDetails.image.height)
	}
	if jpgDetails.image.format != "JPEG" {
		t.Fatalf("jpg format = %q, want JPEG", jpgDetails.image.format)
	}
}

func TestParseSipsOutput(t *testing.T) {
	raw := `/tmp/test.png
  pixelWidth: 1920
  pixelHeight: 1080
  format: png
  space: RGB
  profile: Display P3
  bitsPerSample: 8
  hasAlpha: yes
  dpiWidth: 144.000
  dpiHeight: 144.000
`
	meta := parseSipsOutput(raw)
	if meta.width != 1920 || meta.height != 1080 || meta.format != "PNG" {
		t.Fatalf("unexpected basic fields: %+v", meta)
	}
	if meta.colorSpace != "RGB" || meta.colorProfile != "Display P3" || meta.bitsPerChannel != 8 {
		t.Fatalf("unexpected color fields: %+v", meta)
	}
	if meta.hasAlpha == nil || !*meta.hasAlpha {
		t.Fatalf("expected hasAlpha=true, got %v", meta.hasAlpha)
	}
	if got := formatDPI(meta.dpiWidth, meta.dpiHeight); got != "144 DPI" {
		t.Fatalf("formatDPI = %q, want 144 DPI", got)
	}
}

func writeTestPNG(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 3), G: uint8(y * 4), B: 180, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeTestJPEG(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 40, G: 120, B: 200, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
}
