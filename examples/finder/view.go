//go:build darwin && !ios

package main

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (b *browser) view() core.Node {
	shell := ui.SidebarShell{
		TestID:       "finder-shell",
		Variant:      ui.SidebarShellPlain,
		Open:         b.sidebarOpen.Get,
		OnOpenChange: b.sidebarOpen.Set,
		ToggleLabel:  "Toggle sidebar",
		ResizeLabel:  "Resize sidebar",
		Sidebar: []core.Node{
			ui.Sidebar{
				TestID:       "finder-sidebar",
				Selected:     b.path.Get,
				OnSelect:     b.navigate,
				SectionsFunc: b.sidebarSections,
			},
		},
		Header: []core.Node{b.toolbar()},
		Content: []core.Node{
			core.View{
				Style: ui.FillRest,
				Children: []core.Node{
					core.View{
						Style: ui.FillRest.Merge(core.Style{Overflow: core.Hidden}),
						Children: []core.Node{
							ui.ResizablePanelGroup{
								Axis:        base.Horizontal,
								HandleLabel: "Resize details panel",
								TestID:      "finder-split",
								Panels: []base.ResizablePanel{
									{
										MinSize:  260,
										TestID:   "finder-main-panel",
										Style:    ui.FillRest,
										Children: []core.Node{b.content()},
									},
									{
										Size:     func() core.Points { return 270 },
										MinSize:  220,
										MaxSize:  440,
										Visible:  b.detailOpen.Get,
										TestID:   "finder-detail-panel",
										Style:    ui.FillRest,
										Children: []core.Node{b.detailPanel()},
									},
								},
							},
						},
					},
					b.statusBar(),
				},
			},
		},
	}

	return core.View{
		StyleFunc: func() core.Style {
			colors := ui.ColorsOf(b.cx)
			return ui.FillRest.Merge(core.Style{
				Background: ui.Chrome(b.cx),
				Color:      colors.Text(),
			})
		},
		Children: []core.Node{shell},
	}
}

func (b *browser) sidebarSections() []ui.SidebarSection {
	colors := ui.ColorsOf(b.cx)
	pinnedPaths := b.pinned.Get()
	pinnedItems := make([]ui.SidebarItem, 0, len(pinnedPaths))
	for _, p := range pinnedPaths {
		label := sidebarFolderLabel(p)
		pinnedItems = append(pinnedItems, b.sidebarDropItem(p, label, "sidebar-pinned-"+label, lucide.Pin, b.sidebarItemMenu(p)))
	}
	pinnedHint := "Drop folder to pin"
	if len(pinnedItems) == 0 {
		pinnedHint = "Drag or right-click a folder to pin it here"
	}
	pinnedSection := ui.SidebarSection{
		Title:       "Pinned",
		Collapsible: true,
		TestID:      "sidebar-section-pinned",
		Items:       pinnedItems,
		Note:        b.sidebarSectionDropZone(dropTargetPinned, pinnedHint, "sidebar-pinned-drop", func(uris []string) { b.dropFolders(uris, "Pinned", b.pinFolder) }),
	}

	recentPaths := b.recent.Get()
	recentItems := make([]ui.SidebarItem, 0, len(recentPaths))
	for _, p := range recentPaths {
		label := sidebarFolderLabel(p)
		recentItems = append(recentItems, b.sidebarDropItem(p, label, "sidebar-recent-"+label, lucide.Clock, b.sidebarItemMenu(p)))
	}
	recentSection := ui.SidebarSection{
		Title:       "Recent",
		Collapsible: true,
		TestID:      "sidebar-section-recent",
		Items:       recentItems,
	}
	if len(recentItems) == 0 {
		recentSection.Note = core.Text{
			Content:   "Folders you visit appear here",
			Style:     ui.TypeCaption,
			StyleFunc: ui.Colored(colors.Muted),
		}
	} else {
		recentSection.Actions = ui.Button{
			Variant: ui.ButtonGhost,
			Text:    "Clear",
			Label:   "Clear recent folders",
			OnPress: b.clearRecent,
			TestID:  "sidebar-recent-clear",
		}
	}

	return []ui.SidebarSection{
		{
			Title:  "Favorites",
			TestID: "sidebar-section-favorites",
			Items:  b.sidebarItems(),
			Note:   b.sidebarSectionDropZone(dropTargetFavorites, "Drop folder to add", "sidebar-favorites-drop", func(uris []string) { b.dropFolders(uris, "Favorites", b.addFavorite) }),
		},
		pinnedSection,
		recentSection,
	}
}

func (b *browser) sidebarSectionDropZone(targetKey, hint, testID string, onDrop func([]string)) core.Node {
	colors := ui.ColorsOf(b.cx)
	return core.View{
		TestID: testID,
		Style: core.Style{
			Padding:      core.Symmetric(4, 6),
			CornerRadius: 6,
		},
		StyleFunc: func() core.Style {
			if b.dropTarget.Get() == targetKey {
				return core.Style{
					Background:  ui.Alpha(colors.Accent(), 0.16),
					BorderWidth: 1,
					BorderColor: colors.Accent(),
				}
			}
			return core.Style{}
		},
		OnFileDragEnter: func() { b.dropTarget.Set(targetKey) },
		OnFileDragLeave: func() {
			if b.dropTarget.Get() == targetKey {
				b.dropTarget.Set("")
			}
		},
		OnFileDrop: onDrop,
		Children: []core.Node{
			core.Text{
				Content:   hint,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
		},
	}
}

func sidebarFolderLabel(path string) string {
	base := filepath.Base(path)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return path
	}
	return base
}

func (b *browser) favoriteItemMenu(path string) []core.Node {
	return []core.Node{
		ui.MenuItem{Text: "Open", OnSelect: func() { b.navigate(path) }, TestID: "sidebar-menu-open"},
		ui.MenuItem{Text: "Remove from Favorites", OnSelect: func() { b.removeFavorite(path) }, TestID: "sidebar-menu-remove-favorite"},
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Copy Path", OnSelect: func() { b.cx.SetClipboard(path); b.status.Set("Copied path: " + path) }, TestID: "sidebar-menu-copy-path"},
		ui.MenuItem{Text: "Open Terminal", OnSelect: func() { b.openTerminal(path) }, TestID: "sidebar-menu-terminal"},
	}
}

func (b *browser) sidebarItemMenu(path string) []core.Node {
	pinLabel := "Pin to Sidebar"
	if b.isPinned(path) {
		pinLabel = "Unpin from Sidebar"
	}
	return []core.Node{
		ui.MenuItem{Text: "Open", OnSelect: func() { b.navigate(path) }, TestID: "sidebar-menu-open"},
		ui.MenuItem{Text: pinLabel, OnSelect: func() { b.togglePin(path) }, TestID: "sidebar-menu-pin"},
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Copy Path", OnSelect: func() { b.cx.SetClipboard(path); b.status.Set("Copied path: " + path) }, TestID: "sidebar-menu-copy-path"},
		ui.MenuItem{Text: "Open Terminal", OnSelect: func() { b.openTerminal(path) }, TestID: "sidebar-menu-terminal"},
	}
}

func (b *browser) sidebarItems() []ui.SidebarItem {
	items := []ui.SidebarItem{
		b.sidebarDropItem(b.home, "Home", "sidebar-home", lucide.House, nil),
		b.sidebarDropItem(filepath.Join(b.home, "Desktop"), "Desktop", "sidebar-desktop", lucide.Monitor, nil),
		b.sidebarDropItem(filepath.Join(b.home, "Documents"), "Documents", "sidebar-documents", lucide.Files, nil),
		b.sidebarDropItem(filepath.Join(b.home, "Downloads"), "Downloads", "sidebar-downloads", lucide.Download, nil),
	}
	for _, p := range b.favorites.Get() {
		label := sidebarFolderLabel(p)
		items = append(items, b.sidebarDropItem(p, label, "sidebar-favorite-"+label, lucide.Folder, b.favoriteItemMenu(p)))
	}
	return items
}

func (b *browser) sidebarDropItem(targetDir, text, testID string, icon func() *core.SVG, menu []core.Node) ui.SidebarItem {
	colors := ui.ColorsOf(b.cx)
	return ui.SidebarItem{
		ID:     targetDir,
		Text:   text,
		Icon:   icon,
		Menu:   menu,
		TestID: testID,
		Content: core.View{
			TestID: testID + "-drop",
			Style: core.Style{
				FlexGrow:     1,
				MinWidth:     core.Pt(0),
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          8,
				CornerRadius: 6,
				Padding:      core.Symmetric(2, 4),
			},
			StyleFunc: func() core.Style {
				if b.dropTarget.Get() == targetDir {
					return core.Style{
						Background:  ui.Alpha(colors.Accent(), 0.16),
						BorderWidth: 1,
						BorderColor: colors.Accent(),
					}
				}
				return core.Style{}
			},
			OnFileDragEnter: func() { b.dropTarget.Set(targetDir) },
			OnFileDragLeave: func() {
				if b.dropTarget.Get() == targetDir {
					b.dropTarget.Set("")
				}
			},
			OnFileDrop: func(uris []string) {
				b.dropFiles(uris, targetDir, false)
			},
			Children: []core.Node{
				ui.Icon(icon, 16, colors.Accent),
				core.Text{
					Content:       text,
					MaxLines:      1,
					EllipsizeMode: core.EllipsizeTail,
					Style:         ui.TypeBody.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}),
					StyleFunc:     ui.Colored(colors.Text),
				},
			},
		},
	}
}

func (b *browser) toolbar() core.Node {
	busy := b.loading.Get
	return ui.Toolbar{
		Axis:   base.Horizontal,
		Label:  "MyFinder toolbar",
		TestID: "finder-toolbar",
		Style:  core.Style{FlexGrow: 1, AlignSelf: core.AlignCenter, Gap: 4, Padding: core.Symmetric(3, 5)},
		Children: []core.Node{
			ui.ToolbarGroup{
				Label: "Navigation",
				Children: []core.Node{
					ui.IconButton{
						Icon:     lucide.ArrowLeft,
						Label:    "Back",
						Size:     28,
						Disabled: func() bool { return busy() || !b.history.canBack() },
						OnPress:  b.goBack,
						TestID:   "finder-back",
					},
					ui.IconButton{
						Icon:     lucide.ArrowRight,
						Label:    "Forward",
						Size:     28,
						Disabled: func() bool { return busy() || !b.history.canForward() },
						OnPress:  b.goForward,
						TestID:   "finder-forward",
					},
					ui.IconButton{
						Icon:  lucide.ArrowUp,
						Label: "Enclosing folder",
						Size:  28,
						Disabled: func() bool {
							return busy() || b.loadError.Get() != nil || filepath.Dir(b.path.Get()) == b.path.Get()
						},
						OnPress: b.goUp,
						TestID:  "finder-up",
					},
				},
			},
			ui.ToolbarSeparator{},
			ui.ToolbarGroup{
				Label: "Actions",
				Children: []core.Node{
					ui.IconButton{
						Icon:     lucide.FolderPlus,
						Label:    "New folder",
						Size:     28,
						Disabled: func() bool { return busy() || b.loadError.Get() != nil },
						OnPress:  b.newFolder,
						TestID:   "finder-new-folder",
					},
					ui.IconButton{
						Icon:     lucide.Copy,
						Label:    "Copy path",
						Size:     28,
						Disabled: func() bool { return busy() },
						OnPress:  b.copyPath,
						TestID:   "finder-copy-path",
					},
					ui.IconButton{
						Icon:     lucide.Terminal,
						Label:    "Open Terminal",
						Size:     28,
						Disabled: func() bool { return busy() || b.loadError.Get() != nil },
						OnPress:  b.openTerminalAtTarget,
						TestID:   "finder-terminal",
					},
					ui.IconButton{
						Icon:  lucide.Trash,
						Label: "Move to Trash",
						Size:  28,
						Disabled: func() bool {
							_, ok := b.selectedEntry()
							return busy() || b.loadError.Get() != nil || !ok
						},
						OnPress: b.trashSelected,
						TestID:  "finder-trash",
					},
				},
			},
			ui.ToolbarSeparator{},
			ui.Input{
				Value:       b.address.Get,
				OnChange:    b.address.Set,
				OnSubmit:    b.navigate,
				Placeholder: "Path",
				Label:       "Address",
				Style:       core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
				TestID:      "finder-address",
			},
			ui.ToolbarSeparator{},
			b.sortMenu(),
			ui.ToolbarSeparator{},
			ui.ToolbarGroup{
				Label: "View",
				Children: []core.Node{
					ui.IconButton{
						Icon:     lucide.LayoutGrid,
						Label:    "Icon view",
						Size:     28,
						Selected: func() bool { return b.viewMode.Get() == viewIcons },
						OnPress:  b.showIcons,
						TestID:   "finder-icons",
					},
					ui.IconButton{
						Icon:     lucide.List,
						Label:    "List view",
						Size:     28,
						Selected: func() bool { return b.viewMode.Get() == viewList },
						OnPress:  b.showList,
						TestID:   "finder-list-view",
					},
					ui.IconButton{
						Icon:     lucide.PanelRight,
						Label:    "Toggle details",
						Size:     28,
						Selected: b.detailOpen.Get,
						OnPress:  b.toggleDetail,
						TestID:   "finder-toggle-detail",
					},
				},
			},
		},
	}
}

func (b *browser) sortMenu() core.Node {
	return ui.Menu{
		Label:     "Sort items",
		Placement: core.PlaceBottom,
		Align:     core.AlignEnd,
		TestID:    "finder-sort",
		Trigger: ui.Button{
			Variant:  ui.ButtonGhost,
			Icon:     lucide.ArrowUpDown,
			TextFunc: func() string { return b.sortField.Get().label() },
			Label:    "Sort by",
		},
		Children: b.sortMenuItems(""),
	}
}

func (b *browser) sortMenuItems(prefix string) []core.Node {
	id := func(name string) string {
		if prefix == "" {
			return "sort-" + name
		}
		return prefix + "-sort-" + name
	}
	return []core.Node{
		ui.MenuLabel{Text: "Sort By"},
		ui.MenuItem{
			Text:     "Name",
			Checked:  func() bool { return b.sortField.Get() == sortByName },
			OnSelect: func() { b.setSort(sortByName) },
			TestID:   id("name"),
		},
		ui.MenuItem{
			Text:     "Kind",
			Checked:  func() bool { return b.sortField.Get() == sortByKind },
			OnSelect: func() { b.setSort(sortByKind) },
			TestID:   id("kind"),
		},
		ui.MenuItem{
			Text:     "Date Modified",
			Checked:  func() bool { return b.sortField.Get() == sortByModified },
			OnSelect: func() { b.setSort(sortByModified) },
			TestID:   id("modified"),
		},
		ui.MenuItem{
			Text:     "Size",
			Checked:  func() bool { return b.sortField.Get() == sortBySize },
			OnSelect: func() { b.setSort(sortBySize) },
			TestID:   id("size"),
		},
		ui.MenuSeparator{},
		ui.MenuItem{
			Text:     "Ascending",
			Checked:  func() bool { return b.sortAsc.Get() },
			OnSelect: func() { b.setSortDirection(true) },
			TestID:   id("asc"),
		},
		ui.MenuItem{
			Text:     "Descending",
			Checked:  func() bool { return !b.sortAsc.Get() },
			OnSelect: func() { b.setSortDirection(false) },
			TestID:   id("desc"),
		},
	}
}

func (b *browser) content() core.Node {
	colors := ui.ColorsOf(b.cx)
	return core.Dynamic(func(*core.Scope) core.Node {
		if b.loading.Get() {
			return centeredMessage("Loading…")
		}
		if err := b.loadError.Get(); err != nil {
			return centeredMessage(err.Error())
		}
		currentDir := b.path.Get()
		entries := b.currentEntries()
		var inner core.Node
		if len(entries) == 0 {
			inner = ui.ContextMenu{
				Trigger:  centeredMessage("This folder is empty"),
				Style:    ui.FillRest,
				TestID:   "finder-background-menu",
				Children: b.backgroundMenu(),
			}
		} else {
			var items core.Node
			if b.viewMode.Get() == viewList {
				items = b.listView()
			} else {
				items = core.View{
					Style: ui.FillRest,
					OnLayout: func(bounds core.Bounds) {
						columns := int((bounds.Size.Width - 16) / 96)
						if columns < 1 {
							columns = 1
						}
						if columns != b.columns.Get() {
							b.columns.Set(columns)
						}
					},
					Children: []core.Node{b.iconView()},
				}
			}
			inner = ui.ContextMenu{
				Trigger:  items,
				Style:    ui.FillRest,
				TestID:   "finder-background-menu",
				Children: b.backgroundMenu(),
			}
		}
		return core.View{
			TestID: "finder-drop-zone",
			Style:  ui.FillRest,
			StyleFunc: func() core.Style {
				if b.dropTarget.Get() == currentDir {
					return core.Style{
						BorderWidth: 2,
						BorderColor: colors.Accent(),
					}
				}
				return core.Style{}
			},
			OnFileDragEnter: func() { b.dropTarget.Set(currentDir) },
			OnFileDragLeave: func() {
				if b.dropTarget.Get() == currentDir {
					b.dropTarget.Set("")
				}
			},
			OnFileDrop: func(uris []string) {
				b.dropFiles(uris, currentDir, false)
			},
			Children: []core.Node{inner},
		}
	})
}

func (b *browser) listView() core.Node {
	return core.View{
		Style: ui.FillRest,
		Children: []core.Node{
			b.listHeader(),
			ui.List{
				Count:             func() int { return len(b.currentEntries()) },
				Key:               func(i int) any { return b.currentEntries()[i].path },
				Selection:         b.selection,
				OnSelectionChange: b.selectionChanged,
				Columns:           1,
				EstimatedSize:     30,
				Label:             "Files",
				TestID:            "finder-list",
				Style:             ui.FillRest,
				ListStyle:         core.Style{Padding: core.Symmetric(6, 8)},
				RowStyle: core.Style{
					Height:     core.Pt(28),
					Padding:    core.Symmetric(4, 8),
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        8,
				},
				OnActivate: func(i int) {
					entries := b.currentEntries()
					if i >= 0 && i < len(entries) {
						b.activate(entries[i])
					}
				},
				RowLabel: func(i int) string { return b.currentEntries()[i].name },
				Row: func(_ *core.Scope, row core.ListRow) core.Node {
					return core.Dynamic(func(*core.Scope) core.Node {
						i := row.Index()
						entries := b.currentEntries()
						if i < 0 || i >= len(entries) {
							return nil
						}
						return b.listRow(entries[i])
					})
				},
			},
		},
	}
}

func (b *browser) listHeader() core.Node {
	colors := ui.ColorsOf(b.cx)
	return core.View{
		TestID: "finder-list-header",
		Style: core.Style{
			Height:     core.Pt(28),
			Padding:    core.Symmetric(0, 16),
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        8,
			Borders:    core.Edges{Bottom: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  colors.Surface(),
				BorderColor: colors.Border(),
			}
		},
		Children: []core.Node{
			b.sortColumnHeader("Name", sortByName, core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}, false, "finder-col-name"),
			b.sortColumnHeader("Date Modified", sortByModified, core.Style{Width: core.Pt(128)}, false, "finder-col-modified"),
			b.sortColumnHeader("Size", sortBySize, core.Style{Width: core.Pt(76)}, true, "finder-col-size"),
			b.sortColumnHeader("Kind", sortByKind, core.Style{Width: core.Pt(116)}, false, "finder-col-kind"),
		},
	}
}

func (b *browser) sortColumnHeader(title string, field sortField, colStyle core.Style, alignEnd bool, testID string) core.Node {
	colors := ui.ColorsOf(b.cx)
	justify := core.JustifyStart
	if alignEnd {
		justify = core.JustifyEnd
	}
	return core.View{
		TestID:  testID,
		Label:   "Sort by " + title,
		OnPress: func(core.PressEvent) { b.setSort(field) },
		Style: colStyle.Merge(core.Style{
			Height:         core.Pct(100),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: justify,
			Gap:            4,
		}),
		Children: []core.Node{
			core.Text{
				Content:  title,
				MaxLines: 1,
				Style:    ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}),
				StyleFunc: func() core.Style {
					if b.sortField.Get() == field {
						return core.Style{Color: colors.Text()}
					}
					return core.Style{Color: colors.Muted()}
				},
			},
			core.Show{
				When: func() bool { return b.sortField.Get() == field },
				Then: func(*core.Scope) core.Node {
					return ui.IconOf(func() *core.SVG {
						if b.sortAsc.Get() {
							return lucide.ArrowUp()
						}
						return lucide.ArrowDown()
					}, 12, colors.Muted)
				},
			},
		},
	}
}

func (b *browser) iconView() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		return ui.List{
			Count:             func() int { return len(b.currentEntries()) },
			Key:               func(i int) any { return b.currentEntries()[i].path },
			Selection:         b.selection,
			OnSelectionChange: b.selectionChanged,
			Columns:           b.columns.Get(),
			EstimatedSize:     88,
			Gap:               10,
			Label:             "Files",
			TestID:            "finder-grid",
			Style:             ui.FillRest,
			ListStyle:         core.Style{Padding: core.Symmetric(10, 14)},
			RowStyle: core.Style{
				Height:     core.Pt(88),
				Padding:    core.All(4),
				FlexGrow:   1,
				MinWidth:   core.Pt(0),
				AlignItems: core.AlignCenter,
				Gap:        4,
			},
			OnActivate: func(i int) {
				entries := b.currentEntries()
				if i >= 0 && i < len(entries) {
					b.activate(entries[i])
				}
			},
			RowLabel: func(i int) string { return b.currentEntries()[i].name },
			Row: func(_ *core.Scope, row core.ListRow) core.Node {
				return core.Dynamic(func(*core.Scope) core.Node {
					i := row.Index()
					entries := b.currentEntries()
					if i < 0 || i >= len(entries) {
						return nil
					}
					return b.iconRow(entries[i])
				})
			},
		}
	})
}

func (b *browser) listRow(entry fileEntry) core.Node {
	colors := ui.ColorsOf(b.cx)
	size := "—"
	if !entry.isDir {
		size = formatBytes(entry.size)
	}
	sizeText := ui.Tabular(core.Text{
		Content:   size,
		MaxLines:  1,
		Style:     ui.TypeCaption.Merge(core.Style{Width: core.Pt(76), FlexShrink: core.NoShrink, TextAlign: core.TextAlignRight}),
		StyleFunc: ui.Colored(colors.Muted),
	})
	modText := ui.Tabular(core.Text{
		Content:   entry.modTime.Format("Jan 2, 2006 15:04"),
		MaxLines:  1,
		Style:     ui.TypeCaption.Merge(core.Style{Width: core.Pt(128), FlexShrink: core.NoShrink}),
		StyleFunc: ui.Colored(colors.Muted),
	})
	kindText := core.Text{
		Content:       entry.kind,
		MaxLines:      1,
		EllipsizeMode: core.EllipsizeTail,
		Style:         ui.TypeCaption.Merge(core.Style{Width: core.Pt(116), FlexShrink: core.NoShrink}),
		StyleFunc:     ui.Colored(colors.Muted),
	}
	row := core.View{
		TestID: fmt.Sprintf("finder-entry-%s", entry.name),
		Style:  ui.FillRest.Merge(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, CornerRadius: 4}),
		Desktop: core.DesktopViewProps{
			DragFiles:     func() []string { return []string{entry.path} },
			DragFilesMove: true,
		},
		Children: []core.Node{
			b.entryThumbnail(entry, 16, 16, 3),
			core.Text{Content: entry.name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeBody.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)})},
			modText,
			sizeText,
			kindText,
		},
	}
	if entry.isDir {
		row.StyleFunc = b.folderDropStyle(entry.path)
		row.OnFileDragEnter = func() { b.dropTarget.Set(entry.path) }
		row.OnFileDragLeave = func() {
			if b.dropTarget.Get() == entry.path {
				b.dropTarget.Set("")
			}
		}
		row.OnFileDrop = func(uris []string) { b.dropFiles(uris, entry.path, false) }
	}
	return ui.ContextMenu{
		Trigger:  row,
		Style:    ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)}),
		TestID:   fmt.Sprintf("finder-entry-menu-%s", entry.name),
		Children: b.entryMenu(entry),
	}
}

func (b *browser) iconRow(entry fileEntry) core.Node {
	row := core.View{
		TestID: fmt.Sprintf("finder-entry-%s", entry.name),
		Style: core.Style{
			FlexGrow:       1,
			MinWidth:       core.Pt(0),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            4,
			CornerRadius:   6,
		},
		Desktop: core.DesktopViewProps{
			DragFiles:     func() []string { return []string{entry.path} },
			DragFilesMove: true,
		},
		Children: []core.Node{
			b.entryThumbnail(entry, 48, 44, 6),
			core.Text{Content: entry.name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter, MinWidth: core.Pt(0)})},
		},
	}
	if entry.isDir {
		row.StyleFunc = b.folderDropStyle(entry.path)
		row.OnFileDragEnter = func() { b.dropTarget.Set(entry.path) }
		row.OnFileDragLeave = func() {
			if b.dropTarget.Get() == entry.path {
				b.dropTarget.Set("")
			}
		}
		row.OnFileDrop = func(uris []string) { b.dropFiles(uris, entry.path, false) }
	}
	return ui.ContextMenu{
		Trigger:  row,
		Style:    ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)}),
		TestID:   fmt.Sprintf("finder-entry-menu-%s", entry.name),
		Children: b.entryMenu(entry),
	}
}

func (b *browser) folderDropStyle(targetDir string) func() core.Style {
	colors := ui.ColorsOf(b.cx)
	return func() core.Style {
		if b.dropTarget.Get() == targetDir {
			return core.Style{
				Background:  ui.Alpha(colors.Accent(), 0.16),
				BorderWidth: 1,
				BorderColor: colors.Accent(),
			}
		}
		return core.Style{}
	}
}

func (b *browser) detailPanel() core.Node {
	colors := ui.ColorsOf(b.cx)
	return core.View{
		TestID: "finder-detail",
		Style:  ui.FillRest,
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Surface()}
		},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				d := b.details.Get()
				if d == nil {
					return centeredMessage("No item selected")
				}
				if d.err != nil {
					return centeredMessage(d.err.Error())
				}
				return ui.ScrollView{
					EdgeColor:    colors.Surface,
					Style:        ui.FillRest,
					ContentStyle: core.Style{Padding: core.Symmetric(12, 16), Gap: 14},
					Children:     b.detailContent(d),
				}
			}),
		},
	}
}

func (b *browser) detailContent(d *itemDetails) []core.Node {
	colors := ui.ColorsOf(b.cx)
	nodes := []core.Node{
		b.detailPreview(d),
		core.View{
			Style: core.Style{Gap: 2},
			Children: []core.Node{
				core.Text{
					Content:       d.name,
					MaxLines:      2,
					EllipsizeMode: core.EllipsizeTail,
					Selectable:    core.SelectableOn,
					Style:         ui.TypeTitle,
					TestID:        "finder-detail-name",
				},
				core.Text{
					Content:   d.kind,
					MaxLines:  1,
					Style:     ui.TypeCaption,
					StyleFunc: ui.Colored(colors.Muted),
					TestID:    "finder-detail-kind",
				},
			},
		},
		detailDivider(colors),
	}

	infoRows := []core.Node{
		detailSectionTitle("Information", colors),
		detailRow("Size", d.sizeLabel(), "finder-detail-size", true, colors),
	}
	if d.isDir {
		label := fmt.Sprintf("%d items", d.directItems)
		if d.directItems == 1 {
			label = "1 item"
		}
		infoRows = append(infoRows, detailRow("Contains", label, "finder-detail-items", true, colors))
	}
	infoRows = append(infoRows, detailPathRow("Path", d.path, "finder-detail-path", colors))
	if !d.created.IsZero() {
		infoRows = append(infoRows, detailRow("Created", formatTimestamp(d.created), "finder-detail-created", true, colors))
	}
	if !d.modified.IsZero() {
		infoRows = append(infoRows, detailRow("Modified", formatTimestamp(d.modified), "finder-detail-modified", true, colors))
	}
	if d.permissions != "" {
		infoRows = append(infoRows, detailRow("Permissions", d.permissions, "finder-detail-permissions", false, colors))
	}
	if d.isSymlink && d.symlinkTarget != "" {
		infoRows = append(infoRows, detailPathRow("Target", d.symlinkTarget, "finder-detail-target", colors))
	}
	nodes = append(nodes, core.View{
		Style:    core.Style{Gap: 8},
		Children: infoRows,
	})

	if d.isImage && d.image != nil {
		img := d.image
		imgRows := []core.Node{
			detailSectionTitle("Image Info", colors),
		}
		if img.width > 0 && img.height > 0 {
			imgRows = append(imgRows, detailRow("Dimensions", formatDimensions(img.width, img.height), "finder-detail-dimensions", true, colors))
		}
		if img.format != "" {
			imgRows = append(imgRows, detailRow("Format", img.format, "finder-detail-format", false, colors))
		}
		if colorLabel := img.colorLabel(); colorLabel != "" {
			imgRows = append(imgRows, detailRow("Color Model", colorLabel, "finder-detail-color", false, colors))
		}
		if img.colorProfile != "" {
			imgRows = append(imgRows, detailRow("Color Profile", img.colorProfile, "finder-detail-profile", false, colors))
		}
		if img.bitsPerChannel > 0 {
			imgRows = append(imgRows, detailRow("Bit Depth", fmt.Sprintf("%d bits/channel", img.bitsPerChannel), "finder-detail-depth", true, colors))
		}
		if img.hasAlpha != nil {
			alphaText := "No"
			if *img.hasAlpha {
				alphaText = "Yes"
			}
			imgRows = append(imgRows, detailRow("Alpha Channel", alphaText, "finder-detail-alpha", false, colors))
		}
		if dpi := formatDPI(img.dpiWidth, img.dpiHeight); dpi != "" {
			imgRows = append(imgRows, detailRow("Resolution", dpi, "finder-detail-dpi", true, colors))
		}
		nodes = append(nodes,
			detailDivider(colors),
			core.View{
				TestID:   "finder-detail-image-info",
				Style:    core.Style{Gap: 8},
				Children: imgRows,
			},
		)
	}

	return nodes
}

func (b *browser) detailPreview(d *itemDetails) core.Node {
	colors := ui.ColorsOf(b.cx)
	if d.isImage && len(d.preview) > 0 {
		return ui.Image{
			Source:      core.ImageSource{Data: d.preview},
			Label:       d.name,
			ResizeMode:  core.Contain,
			AspectRatio: 4.0 / 3,
			TestID:      "finder-detail-image",
			Style: core.Style{
				Width:     core.Pct(100),
				MaxHeight: core.Pt(180),
			},
		}
	}
	return core.View{
		Style: core.Style{
			Width:          core.Pct(100),
			Height:         core.Pt(112),
			CornerRadius:   ui.RadiusControl,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: ui.Filled(colors.Inset),
		Children: []core.Node{
			ui.Icon(detailIcon(d), 48, colors.Muted),
		},
	}
}

func detailDivider(colors ui.Colors) core.Node {
	return core.View{
		Style:     core.Style{Height: core.Pt(1), Width: core.Pct(100)},
		StyleFunc: ui.Filled(colors.Border),
	}
}

func detailSectionTitle(title string, colors ui.Colors) core.Node {
	return core.Text{
		Content:   title,
		Style:     ui.TypeCaption.Merge(core.Style{FontWeight: ui.Semibold}),
		StyleFunc: ui.Colored(colors.Muted),
	}
}

func detailRow(label, value, testID string, tabular bool, colors ui.Colors) core.Node {
	valueText := core.Text{
		Content:    value,
		Selectable: core.SelectableOn,
		Style:      ui.TypeCaption.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0), TextAlign: core.TextAlignRight}),
		TestID:     testID,
	}
	if tabular {
		valueText = ui.Tabular(valueText)
	}
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignStart,
			Gap:        8,
		},
		Children: []core.Node{
			core.Text{
				Content:   label,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
			valueText,
		},
	}
}

func detailPathRow(label, path, testID string, colors ui.Colors) core.Node {
	return core.View{
		Style: core.Style{Gap: 2},
		Children: []core.Node{
			core.Text{
				Content:   label,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
			core.Text{
				Content:    path,
				Selectable: core.SelectableOn,
				Style:      ui.TypeCode.Merge(core.Style{MinWidth: core.Pt(0)}),
				TestID:     testID,
			},
		},
	}
}

func (b *browser) entryThumbnail(entry fileEntry, thumbSize, iconSize, radius core.Points) core.Node {
	if !entry.isDir && isImageFile(entry.name) {
		colors := ui.ColorsOf(b.cx)
		return ui.Image{
			Source:      core.ImageSource{URI: fileURI(entry.path)},
			ResizeMode:  core.Contain,
			AspectRatio: 1,
			Placeholder: ui.Icon(lucide.FileImage, iconSize*0.75, colors.Muted),
			TestID:      fmt.Sprintf("finder-thumb-%s", entry.name),
			Style: core.Style{
				Width:        core.Pt(thumbSize),
				Height:       core.Pt(thumbSize),
				CornerRadius: radius,
			},
		}
	}
	return core.View{
		Style: core.Style{
			Width:          core.Pt(thumbSize),
			Height:         core.Pt(thumbSize),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			ui.Icon(entryIcon(entry), iconSize, ui.Inherited),
		},
	}
}

func fileURI(path string) string {
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func entryIcon(entry fileEntry) func() *core.SVG {
	return iconForName(entry.name, entry.isDir)
}

func detailIcon(d *itemDetails) func() *core.SVG {
	return iconForName(d.name, d.isDir)
}

func iconForName(name string, isDir bool) func() *core.SVG {
	if isDir {
		return lucide.Folder
	}
	if isImageFile(name) {
		return lucide.FileImage
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar":
		return lucide.FileArchive
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs", ".swift", ".c", ".h", ".cpp", ".java", ".json", ".yaml", ".yml", ".html", ".css", ".sh":
		return lucide.FileCode
	case ".txt", ".md", ".markdown", ".pdf", ".rtf", ".csv", ".log":
		return lucide.FileText
	default:
		return lucide.File
	}
}

func (b *browser) entryMenu(entry fileEntry) []core.Node {
	items := []core.Node{
		ui.MenuItem{Text: "Open", Shortcut: "mod+o", OnSelect: func() { b.activate(entry) }, TestID: "menu-open"},
		ui.MenuItem{Text: "Copy Path", Shortcut: "mod+alt+c", OnSelect: func() { b.cx.SetClipboard(entry.path); b.status.Set("Copied path: " + entry.path) }, TestID: "menu-copy-path"},
		ui.MenuItem{Text: "Compress to ZIP", Disabled: func() bool { return b.loading.Get() }, OnSelect: func() { b.compress(entry) }, TestID: "menu-compress"},
	}
	if entry.isDir {
		pinLabel := "Pin to Sidebar"
		if b.isPinned(entry.path) {
			pinLabel = "Unpin from Sidebar"
		}
		items = append(items, ui.MenuItem{Text: pinLabel, OnSelect: func() { b.togglePin(entry.path) }, TestID: "menu-pin"})
	}
	if isZIPEntry(entry) {
		items = append(items, ui.MenuItem{Text: "Unzip", Disabled: func() bool { return b.loading.Get() }, OnSelect: func() { b.unzip(entry) }, TestID: "menu-unzip"})
	}
	return append(items,
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Open Terminal", Shortcut: "mod+alt+t", OnSelect: func() {
			b.openTerminal(terminalFolder(entry))
		}, TestID: "menu-terminal"},
		ui.MenuItem{Text: "Move to Trash", Shortcut: "mod+backspace", Disabled: func() bool { return b.loading.Get() }, OnSelect: func() {
			b.trashEntry(entry)
		}, TestID: "menu-trash"},
	)
}

func (b *browser) backgroundMenu() []core.Node {
	pinLabel := "Pin Current Folder"
	if b.isPinned(b.path.Get()) {
		pinLabel = "Unpin Current Folder"
	}
	return []core.Node{
		ui.MenuItem{Text: "New Folder", Shortcut: "mod+shift+n", Disabled: func() bool { return b.loading.Get() || b.loadError.Get() != nil }, OnSelect: b.newFolder, TestID: "menu-new-folder"},
		ui.MenuItem{Text: pinLabel, Shortcut: "mod+alt+p", Disabled: func() bool { return b.loading.Get() || b.loadError.Get() != nil }, OnSelect: func() { b.togglePin(b.path.Get()) }, TestID: "menu-pin-current"},
		ui.MenuSeparator{},
		ui.Submenu{
			Text:     "Sort By",
			Back:     "Back",
			Children: b.sortMenuItems("ctx"),
			TestID:   "menu-sort-by",
		},
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Copy Path", Shortcut: "mod+alt+c", OnSelect: b.copyPath, TestID: "menu-copy-path"},
		ui.MenuItem{Text: "Open Terminal", Shortcut: "mod+alt+t", Disabled: func() bool { return b.loading.Get() || b.loadError.Get() != nil }, OnSelect: func() { b.openTerminal(b.path.Get()) }, TestID: "menu-terminal"},
	}
}

func (b *browser) statusBar() core.Node {
	colors := ui.ColorsOf(b.cx)
	return core.View{
		Style: core.Style{
			Height:     core.Pt(28),
			Padding:    core.Symmetric(0, 16),
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        12,
			Borders:    core.Edges{Top: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColor: colors.Border()}
		},
		Children: []core.Node{
			core.Text{ContentFunc: b.status.Get, MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(colors.Muted)},
			core.Text{
				ContentFunc: func() string {
					dir := "↑"
					if !b.sortAsc.Get() {
						dir = "↓"
					}
					return fmt.Sprintf("Sorted by %s %s", b.sortField.Get().label(), dir)
				},
				MaxLines:  1,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
				TestID:    "finder-sort-status",
			},
		},
	}
}

func centeredMessage(message string) core.Node {
	return core.View{
		Style: core.Style{
			FlexGrow:       1,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(24),
		},
		Children: []core.Node{
			core.Text{Content: message, Style: ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter})},
		},
	}
}

func formatBytes(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}
