//go:build darwin && !ios

package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const maxPreviewBytes = 20 << 20 // 20 MiB

type itemDetails struct {
	path          string
	name          string
	kind          string
	isDir         bool
	isSymlink     bool
	symlinkTarget string
	size          int64
	sizePending   bool
	directItems   int
	totalItems    int
	created       time.Time
	modified      time.Time
	permissions   string
	isImage       bool
	image         *imageMeta
	preview       []byte
	err           error
}

type imageMeta struct {
	width          int
	height         int
	format         string
	colorModel     string
	colorSpace     string
	colorProfile   string
	bitsPerChannel int
	dpiWidth       float64
	dpiHeight      float64
	hasAlpha       *bool
}

func (d *itemDetails) sizeLabel() string {
	if d == nil {
		return "—"
	}
	if d.isDir {
		if d.sizePending {
			return "Calculating…"
		}
		if d.totalItems == 1 {
			return fmt.Sprintf("%s (1 item)", formatBytes(d.size))
		}
		return fmt.Sprintf("%s (%d items)", formatBytes(d.size), d.totalItems)
	}
	return formatExactBytes(d.size)
}

func (m *imageMeta) colorLabel() string {
	switch {
	case m.colorSpace != "" && m.colorModel != "" && !strings.EqualFold(m.colorSpace, m.colorModel):
		return fmt.Sprintf("%s (%s)", m.colorSpace, m.colorModel)
	case m.colorSpace != "":
		return m.colorSpace
	default:
		return m.colorModel
	}
}

func inspectItemFast(path string) (itemDetails, error) {
	linfo, err := os.Lstat(path)
	if err != nil {
		return itemDetails{path: path, name: filepath.Base(path), err: err}, err
	}

	isSymlink := linfo.Mode()&fs.ModeSymlink != 0
	info := linfo
	var symlinkTarget string
	if isSymlink {
		if target, err := os.Readlink(path); err == nil {
			symlinkTarget = target
		}
		if resolved, err := os.Stat(path); err == nil {
			info = resolved
		}
	}

	name := filepath.Base(path)
	if path == "/" {
		name = "/"
	}
	isDir := info.IsDir()
	details := itemDetails{
		path:          path,
		name:          name,
		kind:          describeKind(name, isDir, isSymlink),
		isDir:         isDir,
		isSymlink:     isSymlink,
		symlinkTarget: symlinkTarget,
		size:          info.Size(),
		sizePending:   isDir,
		created:       birthTime(info),
		modified:      info.ModTime(),
		permissions:   formatPermissions(info.Mode()),
	}

	if isDir {
		if entries, err := os.ReadDir(path); err == nil {
			count := 0
			for _, e := range entries {
				if !strings.HasPrefix(e.Name(), ".") {
					count++
				}
			}
			details.directItems = count
		}
		return details, nil
	}

	if isImageFile(name) {
		details.isImage = true
		meta := readImageMeta(path, name)
		if meta != nil {
			details.image = meta
		}
		if info.Size() > 0 && info.Size() <= maxPreviewBytes {
			if data, err := os.ReadFile(path); err == nil {
				details.preview = data
			}
		}
	}

	return details, nil
}

func measureFolderSize(ctx context.Context, root string) (int64, int, error) {
	var totalBytes int64
	var itemCount int
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			if p == root {
				return walkErr
			}
			return nil
		}
		if p == root {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		itemCount++
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err == nil {
			totalBytes += info.Size()
		}
		return nil
	})
	return totalBytes, itemCount, err
}

func readImageMeta(path, name string) *imageMeta {
	meta := &imageMeta{}

	if f, err := os.Open(path); err == nil {
		cfg, format, decErr := image.DecodeConfig(f)
		_ = f.Close()
		if decErr == nil {
			meta.width = cfg.Width
			meta.height = cfg.Height
			meta.format = strings.ToUpper(format)
			meta.colorModel = describeColorModel(cfg.ColorModel)
		}
	}

	if sipsMeta, err := readSipsMeta(path); err == nil {
		if meta.width == 0 {
			meta.width = sipsMeta.width
		}
		if meta.height == 0 {
			meta.height = sipsMeta.height
		}
		if meta.format == "" {
			meta.format = sipsMeta.format
		}
		if sipsMeta.colorSpace != "" {
			meta.colorSpace = sipsMeta.colorSpace
		}
		if sipsMeta.colorProfile != "" {
			meta.colorProfile = sipsMeta.colorProfile
		}
		if sipsMeta.bitsPerChannel > 0 {
			meta.bitsPerChannel = sipsMeta.bitsPerChannel
		}
		if sipsMeta.dpiWidth > 0 {
			meta.dpiWidth = sipsMeta.dpiWidth
		}
		if sipsMeta.dpiHeight > 0 {
			meta.dpiHeight = sipsMeta.dpiHeight
		}
		if sipsMeta.hasAlpha != nil {
			meta.hasAlpha = sipsMeta.hasAlpha
		}
	}

	if meta.format == "" {
		ext := strings.TrimPrefix(strings.ToUpper(filepath.Ext(name)), ".")
		if ext == "JPG" {
			ext = "JPEG"
		}
		meta.format = ext
	}

	if meta.width == 0 && meta.height == 0 && meta.format == "" {
		return nil
	}
	return meta
}

func readSipsMeta(path string) (*imageMeta, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(
		ctx,
		"/usr/bin/sips",
		"-g", "pixelWidth",
		"-g", "pixelHeight",
		"-g", "format",
		"-g", "space",
		"-g", "profile",
		"-g", "bitsPerSample",
		"-g", "hasAlpha",
		"-g", "dpiWidth",
		"-g", "dpiHeight",
		path,
	).Output()
	if err != nil {
		return nil, err
	}
	return parseSipsOutput(string(out)), nil
}

func parseSipsOutput(output string) *imageMeta {
	meta := &imageMeta{}
	for _, line := range strings.Split(output, "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if val == "" || val == "<nil>" || strings.EqualFold(val, "none") {
			continue
		}
		switch key {
		case "pixelWidth":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				meta.width = n
			}
		case "pixelHeight":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				meta.height = n
			}
		case "format":
			meta.format = strings.ToUpper(val)
		case "space":
			meta.colorSpace = val
		case "profile":
			meta.colorProfile = val
		case "bitsPerSample":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				meta.bitsPerChannel = n
			}
		case "hasAlpha":
			if strings.EqualFold(val, "yes") {
				yes := true
				meta.hasAlpha = &yes
			} else if strings.EqualFold(val, "no") {
				no := false
				meta.hasAlpha = &no
			}
		case "dpiWidth":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 {
				meta.dpiWidth = f
			}
		case "dpiHeight":
			if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 {
				meta.dpiHeight = f
			}
		}
	}
	return meta
}

func describeColorModel(model color.Model) string {
	switch model {
	case color.RGBAModel:
		return "RGBA"
	case color.RGBA64Model:
		return "RGBA64"
	case color.NRGBAModel:
		return "NRGBA"
	case color.NRGBA64Model:
		return "NRGBA64"
	case color.AlphaModel:
		return "Alpha"
	case color.Alpha16Model:
		return "Alpha16"
	case color.GrayModel:
		return "Grayscale"
	case color.Gray16Model:
		return "Grayscale16"
	case color.YCbCrModel:
		return "YCbCr"
	case color.NYCbCrAModel:
		return "NYCbCrA"
	case color.CMYKModel:
		return "CMYK"
	default:
		if _, ok := model.(color.Palette); ok {
			return "Indexed"
		}
		return ""
	}
}

func isImageFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".heic", ".heif", ".svg", ".ico", ".avif":
		return true
	default:
		return false
	}
}

func describeKind(name string, isDir, isSymlink bool) string {
	if isSymlink && isDir {
		return "Symbolic Link (Folder)"
	}
	if isSymlink {
		return "Symbolic Link"
	}
	if isDir {
		return "Folder"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		return "PNG Image"
	case ".jpg", ".jpeg":
		return "JPEG Image"
	case ".gif":
		return "GIF Image"
	case ".webp":
		return "WebP Image"
	case ".heic", ".heif":
		return "HEIF Image"
	case ".tif", ".tiff":
		return "TIFF Image"
	case ".bmp":
		return "BMP Image"
	case ".svg":
		return "SVG Image"
	case ".zip":
		return "ZIP Archive"
	case ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar":
		return "Archive"
	case ".pdf":
		return "PDF Document"
	case ".txt":
		return "Plain Text"
	case ".md", ".markdown":
		return "Markdown Document"
	case ".json":
		return "JSON Document"
	case ".yaml", ".yml":
		return "YAML Document"
	case ".go":
		return "Go Source"
	case ".ts", ".tsx":
		return "TypeScript Source"
	case ".js", ".jsx":
		return "JavaScript Source"
	case ".py":
		return "Python Script"
	case ".rs":
		return "Rust Source"
	case ".swift":
		return "Swift Source"
	case ".html", ".htm":
		return "HTML Document"
	case ".css":
		return "CSS Stylesheet"
	case ".mp3", ".wav", ".flac", ".aac", ".m4a":
		return "Audio File"
	case ".mp4", ".mov", ".mkv", ".webm", ".avi":
		return "Video File"
	default:
		ext := strings.TrimPrefix(strings.ToUpper(filepath.Ext(name)), ".")
		if ext != "" {
			return ext + " File"
		}
		return "Document"
	}
}

func birthTime(info os.FileInfo) time.Time {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}
	}
	if stat.Birthtimespec.Sec == 0 && stat.Birthtimespec.Nsec == 0 {
		return time.Time{}
	}
	return time.Unix(stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec)
}

func formatPermissions(mode fs.FileMode) string {
	return fmt.Sprintf("%s (%04o)", mode.Perm().String()[1:], mode.Perm())
}

func formatExactBytes(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	return fmt.Sprintf("%s (%s bytes)", formatBytes(size), formatIntCommas(size))
}

func formatIntCommas(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if out.Len() > 0 {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

func formatDimensions(w, h int) string {
	if w <= 0 || h <= 0 {
		return "—"
	}
	px := float64(w) * float64(h)
	if px >= 100000 {
		return fmt.Sprintf("%d × %d px (%.1f MP)", w, h, px/1_000_000)
	}
	return fmt.Sprintf("%d × %d px", w, h)
}

func formatDPI(w, h float64) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	rw, rh := math.Round(w), math.Round(h)
	if rw == rh {
		return fmt.Sprintf("%.0f DPI", rw)
	}
	return fmt.Sprintf("%.0f × %.0f DPI", rw, rh)
}

func formatTimestamp(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("Jan 2, 2006, 15:04")
}
