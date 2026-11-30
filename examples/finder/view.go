//go:build darwin && !ios

package main

import (
	"fmt"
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
						Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), MinWidth: core.Pt(0)},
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
			ui.IconButton{
				Icon:     lucide.PanelRight,
				Label:    "Toggle details",
				Size:     28,
				Selected: b.detailOpen.Get,
				OnPress:  b.toggleDetail,
				TestID:   "finder-toggle-detail",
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

		items := core.View{
			Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), MinWidth: core.Pt(0)},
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
		return ui.ContextMenu{
			Trigger:  items,
			Style:    ui.FillRest,
			TestID:   "finder-background-menu",
			Children: b.backgroundMenu(),
		}
	})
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
					ContentStyle: core.Style{Padding: core.All(16), Gap: 14},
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
	if isZIPEntry(entry) {
		items = append(items, ui.MenuItem{Text: "Unzip", Disabled: func() bool { return b.loading.Get() }, OnSelect: func() { b.unzip(entry) }, TestID: "menu-unzip"})
	}
	return append(items,
		ui.MenuSeparator{},
		ui.MenuItem{Text: "Open Terminal", Shortcut: "mod+alt+t", OnSelect: func() {
			b.openTerminal(terminalFolder(entry))
		}, TestID: "menu-terminal"},
	)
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
