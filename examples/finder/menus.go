//go:build darwin && !ios

package main

import (
	"path/filepath"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func applicationMenu(b *browser) []desktop.MenuItem {
	loading := b.loading.Get()
	busy := loading || b.loadError.Get() != nil
	currentSort := b.sortField.Get()
	asc := b.sortAsc.Get()
	return []desktop.MenuItem{
		{
			Label: "MyFinder",
			Items: []desktop.MenuItem{
				{Role: desktop.MenuAbout},
				{Separator: true},
				{Role: desktop.MenuQuit},
			},
		},
		{
			Label: "File",
			Items: []desktop.MenuItem{
				{
					Label:    "New Folder",
					Shortcut: "mod+shift+n",
					When:     core.MenuAlways,
					Disabled: busy,
					OnSelect: b.newFolder,
				},
				{
					Label:    "Open",
					Shortcut: "mod+o",
					When:     core.MenuNotEditing,
					Disabled: busy || b.selection.Len() == 0,
					OnSelect: b.openSelected,
				},
				{
					Label:    "Move to Trash",
					Shortcut: "mod+backspace",
					When:     core.MenuNotEditing,
					Disabled: busy || b.selection.Len() == 0,
					OnSelect: b.trashSelected,
				},
				{Separator: true},
				{Role: desktop.MenuClose},
			},
		},
		{
			Label: "Edit",
			Items: []desktop.MenuItem{
				{Role: desktop.MenuUndo},
				{Role: desktop.MenuRedo},
				{Separator: true},
				{Role: desktop.MenuCut},
				{Role: desktop.MenuCopy},
				{Role: desktop.MenuPaste},
				{Role: desktop.MenuSelectAll},
				{Separator: true},
				{
					Label:    "Copy Path",
					Shortcut: "mod+alt+c",
					When:     core.MenuNotEditing,
					Disabled: busy,
					OnSelect: b.copyPath,
				},
			},
		},
		{
			Label: "View",
			Items: []desktop.MenuItem{
				{
					Label:     "as Icons",
					Shortcut:  "mod+1",
					When:      core.MenuNotEditing,
					Checkable: true,
					Radio:     true,
					Checked:   b.viewMode.Get() == viewIcons,
					OnSelect:  b.showIcons,
				},
				{
					Label:     "as List",
					Shortcut:  "mod+2",
					When:      core.MenuNotEditing,
					Checkable: true,
					Radio:     true,
					Checked:   b.viewMode.Get() == viewList,
					OnSelect:  b.showList,
				},
				{Separator: true},
				{
					Label: "Sort By",
					Items: []desktop.MenuItem{
						{
							Label:     "Name",
							Shortcut:  "ctrl+alt+mod+1",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   currentSort == sortByName,
							OnSelect:  func() { b.setSort(sortByName) },
						},
						{
							Label:     "Kind",
							Shortcut:  "ctrl+alt+mod+2",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   currentSort == sortByKind,
							OnSelect:  func() { b.setSort(sortByKind) },
						},
						{
							Label:     "Date Modified",
							Shortcut:  "ctrl+alt+mod+3",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   currentSort == sortByModified,
							OnSelect:  func() { b.setSort(sortByModified) },
						},
						{
							Label:     "Size",
							Shortcut:  "ctrl+alt+mod+4",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   currentSort == sortBySize,
							OnSelect:  func() { b.setSort(sortBySize) },
						},
						{Separator: true},
						{
							Label:     "Ascending",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   asc,
							OnSelect:  func() { b.setSortDirection(true) },
						},
						{
							Label:     "Descending",
							When:      core.MenuNotEditing,
							Checkable: true,
							Radio:     true,
							Checked:   !asc,
							OnSelect:  func() { b.setSortDirection(false) },
						},
					},
				},
				{Separator: true},
				{
					Label:     "Show Sidebar",
					Shortcut:  "mod+alt+s",
					When:      core.MenuNotEditing,
					Checkable: true,
					Checked:   b.sidebarOpen.Get(),
					OnSelect:  b.toggleSidebar,
				},
				{
					Label:     "Show Details",
					Shortcut:  "mod+alt+i",
					When:      core.MenuNotEditing,
					Checkable: true,
					Checked:   b.detailOpen.Get(),
					OnSelect:  b.toggleDetail,
				},
			},
		},
		{
			Label: "Go",
			Items: []desktop.MenuItem{
				{
					Label:    "Back",
					Shortcut: "mod+[",
					When:     core.MenuNotEditing,
					Disabled: loading || !b.history.canBack(),
					OnSelect: b.goBack,
				},
				{
					Label:    "Forward",
					Shortcut: "mod+]",
					When:     core.MenuNotEditing,
					Disabled: loading || !b.history.canForward(),
					OnSelect: b.goForward,
				},
				{
					Label:    "Enclosing Folder",
					Shortcut: "mod+up",
					When:     core.MenuNotEditing,
					Disabled: busy || filepath.Dir(b.path.Get()) == b.path.Get(),
					OnSelect: b.goUp,
				},
				{Separator: true},
				{
					Label: func() string {
						if b.isPinned(b.path.Get()) {
							return "Unpin Current Folder"
						}
						return "Pin Current Folder"
					}(),
					Shortcut: "mod+alt+p",
					When:     core.MenuNotEditing,
					Disabled: busy,
					OnSelect: func() { b.togglePin(b.path.Get()) },
				},
				{Separator: true},
				{
					Label:    "Open Terminal",
					Shortcut: "mod+alt+t",
					When:     core.MenuNotEditing,
					Disabled: busy,
					OnSelect: b.openTerminalAtTarget,
				},
			},
		},
		{Label: "Services", Role: desktop.MenuServices},
		{Label: "Window", Role: desktop.MenuWindowMenu},
	}
}
