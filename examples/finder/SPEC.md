# Spec: NSGo Finder

## Objective

Build a standalone macOS file manager that makes everyday path work faster than Finder: browse real directories, enter a path directly, create folders, compress and extract ZIP archives, copy paths, open items, and open Terminal at a folder. The first release favors a small, reliable feature set over feature parity.

The app lives in `examples/finder` and uses NSGo's public APIs. It starts at the user's home directory and presents a familiar macOS window with a sidebar, toolbar, editable address field, icon grid and list views with sorting, and a right-hand details inspector panel.

## Commands

Run from the repository root:

```sh
go tool nsgo dev ./examples/finder
go tool nsgo test ./examples/finder
go tool nsgo test -target macos_arm64 ./examples/finder
go tool nsgo check -target macos_arm64,macos_x64 ./examples/finder
go tool nsgo build ./examples/finder
```

## Project Structure

```text
examples/finder/
  main.go           Process entry point
  app.go            Application/window lifecycle
  browser.go        Directory state, selection, loading, and actions
  view.go           Sidebar, toolbar, icon grid/list views, sorting controls, detail panel, and context menus
  metadata.go       File, folder, and image metadata inspection
  history.go        Back/forward folder history
  operations.go     Path normalization and filesystem operations
  archive.go        ZIP compression and extraction
  menus.go          Application menu
  nsgo.yaml         Standalone macOS application configuration
  app_test.go       UI workflow tests
  metadata_test.go  File, folder, and image metadata tests
  operations_test.go Path and filesystem tests
  archive_test.go   ZIP round-trip, collision, and safety tests
  history_test.go   History tests
  SPEC.md           This specification
```

The app may import public NSGo packages and the Go standard library. It does not import `internal/` packages. macOS-only files use `//go:build darwin && !ios`.

## Code Style

Follow the surrounding examples: idiomatic Go, `gofmt`, one responsibility per file, small functions, and comments only where intent is not obvious. Filesystem work runs off the engine goroutine; results return through `cx.Post` or a core resource.

```go
func normalizePath(input, base string) (string, error) {
	if input == "~" || strings.HasPrefix(input, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if input == "~" {
			input = home
		} else {
			input = filepath.Join(home, strings.TrimPrefix(input, "~/"))
		}
	}
	if !filepath.IsAbs(input) {
		input = filepath.Join(base, input)
	}
	return filepath.Clean(input), nil
}
```

## Testing Strategy

- Unit-test path normalization, directory sorting, collision-safe folder and archive naming, ZIP round trips, unsafe archive paths, and error cases against `t.TempDir()` fixtures.
- Use `nsgotest` for UI smoke tests: navigation, folder creation, path copying, opening items, and the Compress to ZIP/Unzip context-menu workflow.
- Verify native behavior with `go tool nsgo test -target macos_arm64 ./examples/finder`.
- Verify compilation and vetting with `go tool nsgo check -target macos_arm64 ./examples/finder`.
- Manually confirm opening files, clipboard contents, and Terminal's working directory in the running app.

## Boundaries

### Always

- Operate on the user's real filesystem only after an explicit action.
- Run blocking filesystem and process work off the engine goroutine.
- Report permission, missing-path, and launch failures visibly.
- Keep paths as data passed directly to process arguments; never build shell command strings from them.
- Follow NSGo's accessibility and package-layer rules. The first release's app copy is English; localization is outside its approved scope.

### Ask First

- Adding destructive operations such as delete or overwrite.
- Adding dependencies, new platform services, or changes outside `examples/finder`, its changelog fragment, and the `ARCHITECTURE.md` example row.
- Expanding to tabs, Quick Look, search, or tags.

### Never

- Silently discard filesystem errors.
- Permanently delete user data.
- Require NSH's checkout for tests.
- Hand-write C or Swift.
- Commit or push without the user's request.

## Success Criteria

- The app launches as a standalone macOS window and starts at the user's home directory.
- Sidebar shortcuts and the address field navigate to real directories; invalid or unreadable paths show an error.
- Back, forward, and up navigate correctly without losing history.
- Files open with their default application; folders navigate into them.
- New Folder creates a uniquely named directory in the current folder and selects it.
- Compress to ZIP creates a uniquely named sibling ZIP for the selected file or folder and selects it.
- Unzip extracts the selected ZIP into a uniquely named sibling folder and selects it, without overwriting existing items or adding a redundant folder layer.
- Copy Path writes the selected item's absolute path, or the current folder path when nothing is selected, to the clipboard.
- Open Terminal launches Terminal.app at the selected folder, or the current folder when nothing is selected.
- Icon grid and list views show the same directory contents and preserve selection across switches.
- Items sort by Name, Kind, Date Modified, or Size (ascending/descending) via toolbar menu, list column headers, context menu, and View menu.
- The right-hand detail panel shows file/folder metadata (size, path, timestamps, permissions, and async folder size) and image preview + image metadata when an image is selected.
- Dragging an item out starts a native file drag session (`View.Desktop.DragFiles`) for cross-app drop (such as Blender, macOS Finder, or Terminal); dropping files/folders onto folder rows, sidebar favorites, or the folder background moves them safely without overwriting existing items.
- Core actions are available from the toolbar, context menu, and keyboard shortcuts.
- Unit/UI tests and the macOS check pass.

## Open Questions

None for the first release. External Terminal launching uses macOS `open -a Terminal <folder>` and ZIP operations use `/usr/bin/ditto`, both through `os/exec`; reusable `desktop` services can be considered later if their behavior proves insufficient.
