# Finder

A small macOS file manager built with NSGo. It focuses on fast path work: browse folders, enter a path directly, create folders, compress and extract ZIP archives, copy paths, open items, and open Terminal at a folder.

## Run

From the repository root:

```sh
go tool nsgo dev ./examples/finder
```

Build the app:

```sh
go tool nsgo build ./examples/finder
```

## First release

- Home, Desktop, Documents, and Downloads shortcuts
- Back, forward, and parent-folder navigation
- Editable address field with `~` expansion
- Grid icon view and sortable multi-column list view (`⌘1` / `⌘2`), with sorting by Name, Kind, Date Modified, and Size (ascending/descending)
- Right-hand details panel showing file/folder metadata (size, path, timestamps, permissions, recursive folder size) and image info (preview, dimensions, format, color profile, resolution)
- Open files and folders
- Drag items out to other macOS apps (such as Blender, macOS Finder, or Terminal) and drop files/folders onto folder items, sidebar favorites, or the folder background to move them safely without overwriting existing items
- New Folder with collision-safe names
- Compress to ZIP and Unzip from the item context menu, without overwriting existing files or folders
- Copy Path
- Open Terminal at the selected or current folder
- Toolbar, context-menu, and keyboard access

Delete, tabs, Quick Look, Spotlight search, and Finder tags are outside the first release. macOS may require Full Disk Access for protected folders; permission failures appear in the status bar. See [SPEC.md](SPEC.md) for the implementation contract.
