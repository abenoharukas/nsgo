//go:build darwin && !ios

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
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

const (
	maxRecentFolders    = 8
	storageKeyFavorites = "finder.favorites"
	storageKeyPinned    = "finder.pinned"
	storageKeyRecent    = "finder.recent"
	dropTargetFavorites = "sidebar://favorites"
	dropTargetPinned    = "sidebar://pinned"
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
	favorites    *core.Signal[[]string]
	pinned       *core.Signal[[]string]
	recent       *core.Signal[[]string]
	watcher      *dirWatcher
	terminalOpen func(string) error
}

func newBrowser(cx *core.Scope, initialPath string, terminalOpen func(string) error) *browser {
	if terminalOpen == nil {
		terminalOpen = openTerminal
	}
	entries := []fileEntry(nil)
	b := &browser{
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
		favorites:    core.NewSignalFunc(cx, loadPathList(cx, storageKeyFavorites), slices.Equal[[]string]),
		pinned:       core.NewSignalFunc(cx, loadPathList(cx, storageKeyPinned), slices.Equal[[]string]),
		recent:       core.NewSignalFunc(cx, loadPathList(cx, storageKeyRecent), slices.Equal[[]string]),
		terminalOpen: terminalOpen,
	}
	b.watcher = newDirWatcher(func(watchedPath string) {
		cx.Post(func() {
			if b.path.Get() == watchedPath && !b.loading.Get() {
				b.load(watchedPath, navigationReload)
			}
		})
	})
	cx.Cleanup(func() { b.watcher.close() })
	return b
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
	if kind != navigationReload {
		b.address.Set(normalized)
	}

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
			if kind != navigationReload {
				b.address.Set(path)
			}
			b.entries.Set(&entries)
			b.watcher.watch(path)
			if kind != navigationReload {
				b.recordRecent(path)
			}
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

func (b *browser) trashSelected() {
	if entry, ok := b.selectedEntry(); ok {
		b.trashEntry(entry)
	}
}

func (b *browser) trashEntry(entry fileEntry) {
	if b.loading.Get() || b.loadError.Get() != nil {
		return
	}
	parent := b.path.Get()
	desktop.TrashFile(b.cx, entry.path, func(_ string, err error) {
		if err != nil {
			b.status.Set(err.Error())
			b.changed()
			return
		}
		if b.selection.Has(entry.path) {
			b.selection.Clear()
		}
		b.status.Set("Moved " + entry.name + " to Trash")
		if b.path.Get() == parent {
			b.load(parent, navigationReload)
			return
		}
		b.changed()
	})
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

func loadPathList(cx *core.Scope, key string) []string {
	raw, ok := cx.Storage().GetItem(key)
	if !ok || raw == "" {
		return nil
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	return cleanPathList(list)
}

func savePathList(cx *core.Scope, key string, list []string) {
	data, err := json.Marshal(list)
	if err != nil {
		return
	}
	_ = cx.Storage().SetItem(key, string(data))
}

func cleanPathList(list []string) []string {
	seen := make(map[string]bool, len(list))
	out := make([]string, 0, len(list))
	for _, item := range list {
		if item == "" {
			continue
		}
		p := filepath.Clean(item)
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

func (b *browser) isDefaultFavorite(path string) bool {
	p := filepath.Clean(path)
	for _, fav := range []string{
		filepath.Clean(b.home),
		filepath.Clean(filepath.Join(b.home, "Desktop")),
		filepath.Clean(filepath.Join(b.home, "Documents")),
		filepath.Clean(filepath.Join(b.home, "Downloads")),
	} {
		if p == fav {
			return true
		}
	}
	return false
}

func (b *browser) isFavorite(path string) bool {
	p := filepath.Clean(path)
	return b.isDefaultFavorite(p) || slices.Contains(b.favorites.Get(), p)
}

func (b *browser) addFavorite(path string) {
	p := filepath.Clean(path)
	if p == "" {
		return
	}
	if b.isFavorite(p) {
		b.status.Set(filepath.Base(p) + " is already in Favorites")
		return
	}
	next := append(slices.Clone(b.favorites.Get()), p)
	b.favorites.Set(next)
	savePathList(b.cx, storageKeyFavorites, next)
	b.status.Set("Added " + filepath.Base(p) + " to Favorites")
	b.changed()
}

func (b *browser) removeFavorite(path string) {
	p := filepath.Clean(path)
	current := b.favorites.Get()
	if !slices.Contains(current, p) {
		return
	}
	next := slices.DeleteFunc(slices.Clone(current), func(item string) bool { return item == p })
	b.favorites.Set(next)
	savePathList(b.cx, storageKeyFavorites, next)
	b.status.Set("Removed " + filepath.Base(p) + " from Favorites")
	b.changed()
}

func (b *browser) dropFolders(uris []string, sectionName string, addFn func(string)) {
	b.dropTarget.Set("")
	paths := parseFileDropURIs(uris)
	if len(paths) == 0 {
		return
	}
	added := 0
	for _, raw := range paths {
		p := filepath.Clean(raw)
		info, err := os.Stat(p)
		if err != nil || !info.IsDir() {
			continue
		}
		addFn(p)
		added++
	}
	if added == 0 {
		b.status.Set("Only folders can be added to " + sectionName)
		b.changed()
	}
}

func (b *browser) isPinned(path string) bool {
	return slices.Contains(b.pinned.Get(), filepath.Clean(path))
}

func (b *browser) pinFolder(path string) {
	p := filepath.Clean(path)
	if p == "" || b.isPinned(p) {
		return
	}
	next := append(slices.Clone(b.pinned.Get()), p)
	b.pinned.Set(next)
	savePathList(b.cx, storageKeyPinned, next)
	b.status.Set("Pinned " + filepath.Base(p))
	b.changed()
}

func (b *browser) unpinFolder(path string) {
	p := filepath.Clean(path)
	current := b.pinned.Get()
	if !slices.Contains(current, p) {
		return
	}
	next := slices.DeleteFunc(slices.Clone(current), func(item string) bool { return item == p })
	b.pinned.Set(next)
	savePathList(b.cx, storageKeyPinned, next)
	b.status.Set("Unpinned " + filepath.Base(p))
	b.changed()
}

func (b *browser) togglePin(path string) {
	if b.isPinned(path) {
		b.unpinFolder(path)
		return
	}
	b.pinFolder(path)
}

func (b *browser) recordRecent(path string) {
	p := filepath.Clean(path)
	if p == "" || b.isFavorite(p) {
		return
	}
	current := b.recent.Get()
	next := make([]string, 0, min(len(current)+1, maxRecentFolders))
	next = append(next, p)
	for _, item := range current {
		if item == p {
			continue
		}
		next = append(next, item)
		if len(next) >= maxRecentFolders {
			break
		}
	}
	b.recent.Set(next)
	savePathList(b.cx, storageKeyRecent, next)
}

func (b *browser) clearRecent() {
	if len(b.recent.Get()) == 0 {
		return
	}
	b.recent.Set(nil)
	savePathList(b.cx, storageKeyRecent, nil)
	b.status.Set("Cleared recent folders")
	b.changed()
}
