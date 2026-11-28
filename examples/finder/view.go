//go:build darwin && !ios

package main

import (
	"fmt"
	"path/filepath"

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
				TestID:   "finder-sidebar",
				Selected: b.path.Get,
				OnSelect: b.navigate,
				Sections: []ui.SidebarSection{
					{
						Title: "Favorites",
						Items: b.sidebarItems(),
					},
				},
			},
		},
		Header: []core.Node{b.toolbar()},
		Content: []core.Node{
			core.View{
				Style: ui.FillRest,
				Children: []core.Node{
					core.View{
						Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
						Children: []core.Node{
							b.content(),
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

func (b *browser) sidebarItems() []ui.SidebarItem {
	return []ui.SidebarItem{
		{ID: b.home, Text: "Home", Icon: lucide.House, TestID: "sidebar-home"},
		{ID: filepath.Join(b.home, "Desktop"), Text: "Desktop", Icon: lucide.Monitor, TestID: "sidebar-desktop"},
		{ID: filepath.Join(b.home, "Documents"), Text: "Documents", Icon: lucide.Files, TestID: "sidebar-documents"},
		{ID: filepath.Join(b.home, "Downloads"), Text: "Downloads", Icon: lucide.Download, TestID: "sidebar-downloads"},
	}
}

func (b *browser) toolbar() core.Node {
	busy := b.loading.Get
	return ui.Toolbar{
		Axis:   base.Horizontal,
		Label:  "Finder toolbar",
		TestID: "finder-toolbar",
		Style:  core.Style{FlexGrow: 1},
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
				},
			},
		},
	}
}

func (b *browser) content() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		if b.loading.Get() {
			return centeredMessage("Loading…")
		}
		if err := b.loadError.Get(); err != nil {
			return centeredMessage(err.Error())
		}
		entries := b.currentEntries()
		if len(entries) == 0 {
			return ui.ContextMenu{
				Trigger:  centeredMessage("This folder is empty"),
				Style:    ui.FillRest,
				TestID:   "finder-background-menu",
				Children: b.backgroundMenu(),
			}
		}

		var items core.Node
		if b.viewMode.Get() == viewList {
			items = b.listView()
		} else {
			items = core.View{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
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
		return ui.ContextMenu{
			Trigger:  items,
			Style:    ui.FillRest,
			TestID:   "finder-background-menu",
			Children: b.backgroundMenu(),
		}
	})
}

func (b *browser) listView() core.Node {
	return ui.List{
		Count:             func() int { return len(b.currentEntries()) },
		Key:               func(i int) any { return b.currentEntries()[i].path },
		Selection:         b.selection,
		OnSelectionChange: b.selectionChanged,
		Columns:           1,
		EstimatedSize:     30,
		Label:             "Files",
		TestID:            "finder-list",
		Style:             core.Style{FlexGrow: 1},
		ListStyle:         core.Style{Padding: core.All(4)},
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
			Gap:               8,
			Label:             "Files",
			TestID:            "finder-grid",
			Style:             core.Style{FlexGrow: 1},
			ListStyle:         core.Style{Padding: core.All(4)},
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
	size := "—"
	if !entry.isDir {
		size = formatBytes(entry.size)
	}
	row := core.View{
		TestID: fmt.Sprintf("finder-entry-%s", entry.name),
		Style:  core.Style{FlexGrow: 1, Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
		Children: []core.Node{
			ui.Icon(entryIcon(entry), 16, ui.Inherited),
			core.Text{Content: entry.name, MaxLines: 1, Style: ui.TypeBody.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)})},
			core.Text{Content: size, Style: ui.TypeBody.Merge(core.Style{Width: core.Pt(72), TextAlign: core.TextAlignRight})},
			core.Text{Content: entry.modTime.Format("Jan 2, 2006"), Style: ui.TypeBody.Merge(core.Style{Width: core.Pt(120)})},
		},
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
		},
		Children: []core.Node{
			ui.Icon(entryIcon(entry), 44, ui.Inherited),
			core.Text{Content: entry.name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter, MinWidth: core.Pt(0)})},
		},
	}
	return ui.ContextMenu{
		Trigger:  row,
		Style:    ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)}),
		TestID:   fmt.Sprintf("finder-entry-menu-%s", entry.name),
		Children: b.entryMenu(entry),
	}
}

func entryIcon(entry fileEntry) func() *core.SVG {
	if entry.isDir {
		return lucide.Folder
	}
	return lucide.File
}

func (b *browser) entryMenu(entry fileEntry) []core.Node {
	return []core.Node{
		ui.MenuItem{Text: "Open", Shortcut: "mod+o", OnSelect: func() { b.activate(entry) }, TestID: "menu-open"},
		ui.MenuItem{Text: "Copy Path", Shortcut: "mod+alt+c", OnSelect: func() { b.cx.SetClipboard(entry.path); b.status.Set("Copied path: " + entry.path) }, TestID: "menu-copy-path"},
		ui.MenuItem{Text: "Open Terminal", Shortcut: "mod+alt+t", OnSelect: func() {
			b.openTerminal(terminalFolder(entry))
		}, TestID: "menu-terminal"},
	}
}

func (b *browser) backgroundMenu() []core.Node {
	return []core.Node{
		ui.MenuItem{Text: "New Folder", Shortcut: "mod+shift+n", Disabled: func() bool { return b.loading.Get() || b.loadError.Get() != nil }, OnSelect: b.newFolder, TestID: "menu-new-folder"},
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Copy Path", Shortcut: "mod+alt+c", OnSelect: b.copyPath, TestID: "menu-copy-path"},
		ui.MenuItem{Text: "Open Terminal", Shortcut: "mod+alt+t", Disabled: func() bool { return b.loading.Get() || b.loadError.Get() != nil }, OnSelect: func() { b.openTerminal(b.path.Get()) }, TestID: "menu-terminal"},
	}
}

func (b *browser) statusBar() core.Node {
	return core.View{
		Style: core.Style{
			Height:  core.Pt(26),
			Padding: core.Symmetric(0, 12),
		},
		Children: []core.Node{
			core.Text{ContentFunc: b.status.Get, MaxLines: 1, Style: ui.TypeBody.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)})},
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
