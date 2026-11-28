//go:build darwin && !ios

package main

import (
	"fmt"
	"path/filepath"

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
)

type browser struct {
	cx *core.Scope

	home         string
	path         *core.Signal[string]
	address      *core.Signal[string]
	entries      *core.Signal[*[]fileEntry]
	viewMode     *core.Signal[viewMode]
	loading      *core.Signal[bool]
	loadError    *core.Signal[error]
	status       *core.Signal[string]
	revision     *core.Signal[int]
	sidebarOpen  *core.Signal[bool]
	columns      *core.Signal[int]
	selection    *base.Selection
	history      pathHistory
	generation   int
	pendingPath  string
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
		loading:      core.NewSignal(cx, false),
		loadError:    core.NewSignal(cx, error(nil)),
		status:       core.NewSignal(cx, ""),
		revision:     core.NewSignal(cx, 0),
		sidebarOpen:  core.NewSignal(cx, true),
		columns:      core.NewSignal(cx, 6),
		selection:    base.NewSelection(cx, false),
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

			b.path.Set(path)
			b.address.Set(path)
			b.entries.Set(&entries)
			b.restoreSelection()
			if len(entries) == 1 {
				b.status.Set("1 item")
			} else {
				b.status.Set(fmt.Sprintf("%d items", len(entries)))
			}
			b.changed()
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
}

func (b *browser) showList() {
	b.viewMode.Set(viewList)
}

func (b *browser) toggleSidebar() {
	b.sidebarOpen.Set(!b.sidebarOpen.Get())
}

func (b *browser) selectionChanged(*base.Selection) {
	b.changed()
}

func (b *browser) changed() {
	b.revision.Set(b.revision.Get() + 1)
}
