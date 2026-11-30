//go:build darwin && !ios

package main

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

type viewMode int

const (
	viewIcons viewMode = iota
	viewList
)

type navigationKind int

const (
	navigationPush navigationKind = iota
	navigationBack
	navigationForward
	navigationReload
)

type browser struct {
	cx *core.Scope

	home         string
	path         *core.Signal[string]
	address      *core.Signal[string]
	entries      *core.Signal[*[]fileEntry]
	viewMode     *core.Signal[viewMode]
	sortField    *core.Signal[sortField]
	sortAsc      *core.Signal[bool]
	loading      *core.Signal[bool]
	loadError    *core.Signal[error]
	status       *core.Signal[string]
	revision     *core.Signal[int]
	sidebarOpen  *core.Signal[bool]
	detailOpen   *core.Signal[bool]
	details      *core.Signal[*itemDetails]
	columns      *core.Signal[int]
	selection    *base.Selection
	history      pathHistory
	generation   int
	detailGen    int
	detailCancel context.CancelFunc
	pendingPath  string
	dropTarget   *core.Signal[string]
	terminalOpen func(string) error
}

func newBrowser(cx *core.Scope, initialPath string, terminalOpen func(string) error) *browser {
	if terminalOpen == nil {
		terminalOpen = openTerminal
	}
	entries := []fileEntry(nil)
	return &browser{
		cx:           cx,
		home:         initialPath,
		path:         core.NewSignal(cx, initialPath),
		address:      core.NewSignal(cx, initialPath),
		entries:      core.NewSignal(cx, &entries),
		viewMode:     core.NewSignal(cx, viewIcons),
		sortField:    core.NewSignal(cx, sortByName),
		sortAsc:      core.NewSignal(cx, true),
		loading:      core.NewSignal(cx, false),
		loadError:    core.NewSignal(cx, error(nil)),
		status:       core.NewSignal(cx, ""),
		revision:     core.NewSignal(cx, 0),
		sidebarOpen:  core.NewSignal(cx, true),
		detailOpen:   core.NewSignal(cx, true),
		details:      core.NewSignal(cx, (*itemDetails)(nil)),
		columns:      core.NewSignal(cx, 6),
		selection:    base.NewSelection(cx, false),
		dropTarget:   core.NewSignal(cx, ""),
		terminalOpen: terminalOpen,
	}
}

func (b *browser) navigate(input string) {
	b.load(input, navigationPush)
}

func (b *browser) load(input string, kind navigationKind) {
	b.generation++
	generation := b.generation
	normalized, err := normalizePath(input, b.path.Get())
	if err != nil {
		b.loading.Set(false)
		b.loadError.Set(err)
		b.status.Set(err.Error())
		b.address.Set(b.path.Get())
		b.changed()
		return
	}

	b.loading.Set(true)
	b.loadError.Set(nil)
	b.status.Set("")
	b.address.Set(normalized)

	go func() {
		path, err := resolveDirectory(normalized, normalized)
		var entries []fileEntry
		if err == nil {
			entries, err = readDirectory(path)
		}
		b.cx.Post(func() {
			if generation != b.generation {
				return
			}
			b.loading.Set(false)
			if err != nil {
				b.loadError.Set(err)
				b.status.Set(err.Error())
				b.address.Set(b.path.Get())
				b.inspectSelection()
				b.changed()
				return
			}

			switch kind {
			case navigationPush:
				b.history.push(path)
			case navigationBack:
				b.history.back()
			case navigationForward:
				b.history.forward()
			}

			sortEntries(entries, b.sortField.Get(), b.sortAsc.Get())
			b.path.Set(path)
			b.address.Set(path)
			b.entries.Set(&entries)
			b.restoreSelection()
			b.inspectSelection()
			if len(entries) == 1 {
				b.status.Set("1 item")
			} else {
				b.status.Set(fmt.Sprintf("%d items", len(entries)))
			}
			b.changed()
		})
	}()
}

func (b *browser) setSort(field sortField) {
	if b.sortField.Get() == field {
		b.sortAsc.Set(!b.sortAsc.Get())
	} else {
		b.sortField.Set(field)
		b.sortAsc.Set(field.defaultAsc())
	}
	b.resort()
	b.changed()
}

func (b *browser) toggleSortDirection() {
	b.sortAsc.Set(!b.sortAsc.Get())
	b.resort()
	b.changed()
}

func (b *browser) setSortDirection(asc bool) {
	if b.sortAsc.Get() == asc {
		return
	}
	b.sortAsc.Set(asc)
	b.resort()
	b.changed()
}

func (b *browser) resort() {
	current := b.currentEntries()
	if len(current) == 0 {
		return
	}
	next := slices.Clone(current)
	sortEntries(next, b.sortField.Get(), b.sortAsc.Get())
	b.entries.Set(&next)
}

func (b *browser) inspectSelection() {
	if b.detailCancel != nil {
		b.detailCancel()
		b.detailCancel = nil
	}
	b.detailGen++
	gen := b.detailGen

	if b.loadError.Get() != nil {
		b.details.Set(nil)
		return
	}

	target := b.path.Get()
	if entry, ok := b.selectedEntry(); ok {
		target = entry.path
	}
	if target == "" {
		b.details.Set(nil)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	b.detailCancel = cancel

	go func() {
		d, err := inspectItemFast(target)
		if ctx.Err() != nil {
			return
		}
		b.cx.Post(func() {
			if gen != b.detailGen {
				return
			}
			snapshot := d
			b.details.Set(&snapshot)
		})
		if err != nil || !d.isDir {
			return
		}
		totalBytes, totalItems, walkErr := measureFolderSize(ctx, target)
		if ctx.Err() != nil {
			return
		}
		b.cx.Post(func() {
			if gen != b.detailGen {
				return
			}
			updated := d
			updated.sizePending = false
			if walkErr == nil {
				updated.size = totalBytes
				updated.totalItems = totalItems
			}
			b.details.Set(&updated)
		})
	}()
}

func (b *browser) restoreSelection() {
	selected, hasSelection := b.selection.Cursor().(string)
	if b.pendingPath != "" {
		selected = b.pendingPath
		hasSelection = true
		b.pendingPath = ""
	}
	if hasSelection && b.hasEntry(selected) {
		b.selection.Set(selected)
		return
	}
	b.selection.Clear()
}

func (b *browser) currentEntries() []fileEntry {
	return *b.entries.Get()
}

func (b *browser) hasEntry(path string) bool {
	for _, entry := range b.currentEntries() {
		if entry.path == path {
			return true
		}
	}
	return false
}

func (b *browser) selectedEntry() (fileEntry, bool) {
	path, ok := b.selection.Cursor().(string)
	if !ok {
		return fileEntry{}, false
	}
	for _, entry := range b.currentEntries() {
		if entry.path == path {
			return entry, true
		}
	}
	return fileEntry{}, false
}

func (b *browser) activate(entry fileEntry) {
	if entry.isDir {
		b.navigate(entry.path)
		return
	}
	b.cx.OpenFile(core.SharedFile{Path: entry.path}, func(opened bool, err error) {
		if err != nil {
			b.status.Set(err.Error())
			return
		}
		if !opened {
			b.status.Set("No application opens this file")
		}
	})
}

func (b *browser) openSelected() {
	if entry, ok := b.selectedEntry(); ok {
		b.activate(entry)
	}
}

func (b *browser) copyPath() {
	path := b.path.Get()
	if entry, ok := b.selectedEntry(); ok {
		path = entry.path
	}
	b.cx.SetClipboard(path)
	b.status.Set("Copied path: " + path)
}

func (b *browser) newFolder() {
	if b.loading.Get() || b.loadError.Get() != nil {
		return
	}
	parent := b.path.Get()
	generation := b.generation
	b.loading.Set(true)
	b.status.Set("Creating folder…")
	go func() {
		path, err := createFolder(parent)
		b.cx.Post(func() {
			if generation != b.generation {
				return
			}
			if err != nil {
				b.loading.Set(false)
				b.status.Set(err.Error())
				b.changed()
				return
			}
			b.pendingPath = path
			b.load(parent, navigationPush)
		})
	}()
}

func (b *browser) compress(entry fileEntry) {
	b.runArchive(entry, "Compressing to ZIP…", func(parent string) (string, error) {
		return createZIP(entry, parent)
	})
}

func (b *browser) unzip(entry fileEntry) {
	b.runArchive(entry, "Extracting ZIP…", func(parent string) (string, error) {
		return extractZIP(entry, parent)
	})
}

func (b *browser) runArchive(entry fileEntry, progress string, operation func(string) (string, error)) {
	if b.loading.Get() || b.loadError.Get() != nil {
		return
	}
	parent := filepath.Dir(entry.path)
	generation := b.generation
	b.loading.Set(true)
	b.status.Set(progress)
	go func() {
		path, err := operation(parent)
		b.cx.Post(func() {
			if generation != b.generation {
				return
			}
			if err != nil {
				b.loading.Set(false)
				b.status.Set(err.Error())
				b.changed()
				return
			}
			b.pendingPath = path
			b.load(parent, navigationPush)
		})
	}()
}

func (b *browser) openTerminalAtTarget() {
	if b.loading.Get() || b.loadError.Get() != nil {
		return
	}
	folder := b.path.Get()
	if entry, ok := b.selectedEntry(); ok {
		folder = terminalFolder(entry)
	}
	b.openTerminal(folder)
}

func (b *browser) openTerminal(folder string) {
	b.status.Set("Opening Terminal…")
	go func() {
		err := b.terminalOpen(folder)
		b.cx.Post(func() {
			if err != nil {
				b.status.Set(err.Error())
				return
			}
			b.status.Set("Terminal opened at " + folder)
		})
	}()
}

func (b *browser) goBack() {
	if b.loading.Get() {
		return
	}
	if path, ok := b.history.peekBack(); ok {
		b.load(path, navigationBack)
	}
}

func (b *browser) goForward() {
	if b.loading.Get() {
		return
	}
	if path, ok := b.history.peekForward(); ok {
		b.load(path, navigationForward)
	}
}

func (b *browser) goUp() {
	if b.loading.Get() || b.loadError.Get() != nil {
		return
	}
	parent := filepath.Dir(b.path.Get())
	if parent != b.path.Get() {
		b.navigate(parent)
	}
}

func (b *browser) showIcons() {
	b.viewMode.Set(viewIcons)
	b.changed()
}

func (b *browser) showList() {
	b.viewMode.Set(viewList)
	b.changed()
}

func (b *browser) toggleSidebar() {
	b.sidebarOpen.Set(!b.sidebarOpen.Get())
	b.changed()
}

func (b *browser) toggleDetail() {
	b.detailOpen.Set(!b.detailOpen.Get())
	b.changed()
}

func (b *browser) selectionChanged(*base.Selection) {
	b.inspectSelection()
	b.changed()
}

func (b *browser) changed() {
	b.revision.Set(b.revision.Get() + 1)
}

func (b *browser) dropFiles(uris []string, targetDir string, copyOnly bool) {
	b.dropTarget.Set("")
	paths := parseFileDropURIs(uris)
	if len(paths) == 0 || targetDir == "" || b.loading.Get() {
		return
	}
	currentDir := b.path.Get()
	generation := b.generation
	go func() {
		moved, err := moveOrCopyToFolder(paths, targetDir, copyOnly)
		b.cx.Post(func() {
			if generation != b.generation {
				return
			}
			if err != nil {
				b.status.Set(err.Error())
				b.changed()
				return
			}
			if len(moved) == 0 {
				return
			}
			verb := "Moved"
			if copyOnly {
				verb = "Copied"
			}
			label := "item"
			if len(moved) != 1 {
				label = "items"
			}
			b.status.Set(fmt.Sprintf("%s %d %s to %s", verb, len(moved), label, filepath.Base(targetDir)))
			affectsCurrent := targetDir == currentDir
			if !affectsCurrent {
				for _, src := range paths {
					if filepath.Dir(filepath.Clean(src)) == currentDir {
						affectsCurrent = true
						break
					}
				}
			}
			if affectsCurrent {
				if targetDir == currentDir {
					b.pendingPath = moved[0]
				}
				b.load(currentDir, navigationReload)
			}
			b.changed()
		})
	}()
}
