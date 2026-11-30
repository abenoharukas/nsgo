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
	return []desktop.MenuItem{
		{
			Label: "Finder",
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
