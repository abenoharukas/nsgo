# Finder

A small macOS file manager built with NSGo. It focuses on fast path work: browse folders, enter a path directly, create folders, copy paths, open items, and open Terminal at a folder.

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
- Icon and list views
- Open files and folders
- New Folder with collision-safe names
- Copy Path
- Open Terminal at the selected or current folder
- Toolbar, context-menu, and keyboard access

Delete, move, copy/paste, tabs, Quick Look, drag-out, Spotlight search, and Finder tags are outside the first release. macOS may require Full Disk Access for protected folders; permission failures appear in the status bar. See [SPEC.md](SPEC.md) for the implementation contract.
