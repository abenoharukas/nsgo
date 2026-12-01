//go:build darwin && !ios

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

func TestFinderGridAlignment(t *testing.T) {
	root := t.TempDir()
	names := []string{"A very long folder name that must not widen its grid cell"}
	for i := 0; i < 19; i++ {
		names = append(names, fmt.Sprintf("folder %02d", i))
	}
	for _, name := range names {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(960, 540), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))
	app.WaitFor("id:finder-grid", time.Second)

	items := make([]*nsgotest.View, 0, len(names))
	for _, name := range names {
		views := app.Query("id:finder-entry-" + name)
		if len(views) != 1 {
			t.Fatalf("grid item %q has %d views, want 1", name, len(views))
		}
		items = append(items, views[0])
	}
	first := items[0].Frame
	firstX, firstY := viewPosition(items[0])
	cellWidth, cellHeight := float32(first.Size.Width), float32(first.Size.Height)
	columns := 0
	for _, item := range items {
		_, y := viewPosition(item)
		if !near(y, firstY) {
			break
		}
		columns++
	}
	if columns < 2 || columns >= len(items) {
		t.Fatalf("grid has %d columns, want between 2 and %d", columns, len(items)-1)
	}
	secondX, _ := viewPosition(items[1])
	_, secondRowY := viewPosition(items[columns])
	gapX := secondX - (firstX + cellWidth)
	gapY := secondRowY - (firstY + cellHeight)
	for i, item := range items {
		row, column := i/columns, i%columns
		x, y := viewPosition(item)
		wantX := firstX + float32(column)*(cellWidth+gapX)
		wantY := firstY + float32(row)*(cellHeight+gapY)
		if !near(x, wantX) || !near(y, wantY) || !near(float32(item.Frame.Size.Width), cellWidth) {
			t.Fatalf("grid item %d frame = %v, want x=%v y=%v width=%v", i, item.Frame, wantX, wantY, cellWidth)
		}
	}
}

func viewPosition(view *nsgotest.View) (float32, float32) {
	var x, y float32
	for current := view; current != nil; current = current.Parent {
		x += float32(current.Frame.Origin.X)
		y += float32(current.Frame.Origin.Y)
	}
	return x, y
}

func near(a, b float32) bool {
	difference := a - b
	return difference >= -0.5 && difference <= 0.5
}

func TestFinderViewModesAndSorting(t *testing.T) {
	root := t.TempDir()
	t0 := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)

	files := []struct {
		name    string
		content string
		modTime time.Time
	}{
		{name: "charlie.png", content: "12", modTime: t0.Add(1 * time.Hour)},
		{name: "alpha.txt", content: "1234567890", modTime: t0.Add(2 * time.Hour)},
		{name: "bravo.go", content: "1234", modTime: t0.Add(3 * time.Hour)},
	}
	for _, f := range files {
		p := filepath.Join(root, f.name)
		if err := os.WriteFile(p, []byte(f.content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, f.modTime, f.modTime); err != nil {
			t.Fatal(err)
		}
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	// Default is Grid view sorted by Name ascending: alpha.txt -> bravo.go -> charlie.png
	app.WaitFor("id:finder-grid", time.Second)
	assertVerticalOrGridOrder := func(want []string) {
		t.Helper()
		app.Settle()
		for i := 0; i < len(want)-1; i++ {
			a := app.Query("id:finder-entry-" + want[i])
			b := app.Query("id:finder-entry-" + want[i+1])
			if len(a) != 1 || len(b) != 1 {
				t.Fatalf("missing entries for %q or %q", want[i], want[i+1])
			}
			ax, ay := viewPosition(a[0])
			bx, by := viewPosition(b[0])
			if by < ay-0.5 || (near(ay, by) && bx <= ax) {
				t.Fatalf("order violation: %s (%v,%v) should come before %s (%v,%v)", want[i], ax, ay, want[i+1], bx, by)
			}
		}
	}
	assertVerticalOrGridOrder([]string{"alpha.txt", "bravo.go", "charlie.png"})

	// Switch to List view and verify list header + column sorting
	app.Press("id:finder-list-view")
	app.WaitFor("id:finder-list", time.Second)
	app.WaitFor("id:finder-list-header", time.Second)
	assertVerticalOrGridOrder([]string{"alpha.txt", "bravo.go", "charlie.png"})

	// Click Kind column header: Go Source (bravo.go) -> Plain Text (alpha.txt) -> PNG Image (charlie.png)
	app.Press("id:finder-col-kind")
	app.WaitUntil(time.Second, func() bool {
		st := app.Query("id:finder-sort-status")
		return len(st) == 1 && strings.Contains(st[0].Text, "Kind ↑")
	})
	assertVerticalOrGridOrder([]string{"bravo.go", "alpha.txt", "charlie.png"})

	// Click Date Modified column header (default descending: newest first): bravo.go -> alpha.txt -> charlie.png
	app.Press("id:finder-col-modified")
	app.WaitUntil(time.Second, func() bool {
		st := app.Query("id:finder-sort-status")
		return len(st) == 1 && strings.Contains(st[0].Text, "Date Modified ↓")
	})
	assertVerticalOrGridOrder([]string{"bravo.go", "alpha.txt", "charlie.png"})

	// Click Date Modified again to toggle ascending (oldest first): charlie.png -> alpha.txt -> bravo.go
	app.Press("id:finder-col-modified")
	app.WaitUntil(time.Second, func() bool {
		st := app.Query("id:finder-sort-status")
		return len(st) == 1 && strings.Contains(st[0].Text, "Date Modified ↑")
	})
	assertVerticalOrGridOrder([]string{"charlie.png", "alpha.txt", "bravo.go"})

	// Use toolbar Sort menu to sort by Size (default descending: largest first): alpha.txt -> bravo.go -> charlie.png
	app.Press("id:finder-sort")
	app.WaitFor("id:sort-size", time.Second)
	app.Press("id:sort-size")
	app.WaitUntil(time.Second, func() bool {
		st := app.Query("id:finder-sort-status")
		return len(st) == 1 && strings.Contains(st[0].Text, "Size ↓")
	})
	assertVerticalOrGridOrder([]string{"alpha.txt", "bravo.go", "charlie.png"})

	// Switch back to Grid view and verify sort order persists
	app.Press("id:finder-icons")
	app.WaitFor("id:finder-grid", time.Second)
	assertVerticalOrGridOrder([]string{"alpha.txt", "bravo.go", "charlie.png"})
}

func TestFinderDetailPanel(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "Assets")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "readme.txt"), []byte("1234567890"), 0o600); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(root, "banner.png")
	writeTestPNG(t, imgPath, 64, 48)
	notePath := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(notePath, []byte("hello finder"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-detail", time.Second)
	app.WaitFor("id:finder-entry-Assets", time.Second)

	// Select folder and verify calculated folder size & item count.
	app.Press("id:finder-entry-Assets")
	app.WaitUntil(2*time.Second, func() bool {
		names := app.Query("id:finder-detail-name")
		sizes := app.Query("id:finder-detail-size")
		return len(names) == 1 && names[0].Text == "Assets" &&
			len(sizes) == 1 && strings.Contains(sizes[0].Text, "10 B") && strings.Contains(sizes[0].Text, "1 item")
	})

	// Select regular file and verify size & path.
	app.Press("id:finder-entry-notes.txt")
	app.WaitUntil(2*time.Second, func() bool {
		names := app.Query("id:finder-detail-name")
		sizes := app.Query("id:finder-detail-size")
		paths := app.Query("id:finder-detail-path")
		return len(names) == 1 && names[0].Text == "notes.txt" &&
			len(sizes) == 1 && sizes[0].Text == "12 B" &&
			len(paths) == 1 && paths[0].Text == notePath
	})
	if views := app.Query("id:finder-detail-image-info"); len(views) != 0 {
		t.Fatal("Image Info should not appear for a text file")
	}

	// Select PNG image and verify Image Info section, thumbnail, and dimensions.
	if views := app.Query("id:finder-thumb-banner.png"); len(views) != 1 {
		t.Fatalf("expected 1 thumbnail view for banner.png, got %d", len(views))
	}
	if views := app.Query("id:finder-thumb-notes.txt"); len(views) != 0 {
		t.Fatalf("expected 0 thumbnail views for notes.txt, got %d", len(views))
	}
	app.Press("id:finder-entry-banner.png")
	app.WaitUntil(2*time.Second, func() bool {
		dims := app.Query("id:finder-detail-dimensions")
		formats := app.Query("id:finder-detail-format")
		return len(dims) == 1 && dims[0].Text == "64 × 48 px" &&
			len(formats) == 1 && formats[0].Text == "PNG"
	})
	if views := app.Query("id:finder-detail-image"); len(views) != 1 {
		t.Fatalf("expected 1 preview image view, got %d", len(views))
	}

	// Toggle detail panel closed and back open.
	app.Press("id:finder-toggle-detail")
	app.WaitUntil(time.Second, func() bool {
		panels := app.Query("id:finder-detail-panel")
		return len(panels) == 0 || panels[0].Frame.Size.Width == 0
	})
	app.Press("id:finder-toggle-detail")
	app.WaitUntil(time.Second, func() bool {
		panels := app.Query("id:finder-detail-panel")
		return len(panels) == 1 && panels[0].Frame.Size.Width > 0
	})
}

func TestFinderArchiveWorkflow(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "Project Files")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "hello.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.RightClick("id:finder-entry-Project Files")
	app.WaitFor("text:Compress to ZIP", time.Second)
	if views := app.Query("text:Unzip"); len(views) != 0 {
		t.Fatal("Unzip is offered for a folder")
	}
	app.Press("text:Compress to ZIP")
	app.WaitFor("id:finder-entry-Project Files.zip", time.Second)

	app.RightClick("id:finder-entry-Project Files.zip")
	app.WaitFor("text:Unzip", time.Second)
	app.Press("text:Unzip")
	app.WaitFor("id:finder-entry-Project Files 2", time.Second)

	data, err := os.ReadFile(filepath.Join(root, "Project Files 2", "hello.txt"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("extracted file = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, "Project Files 2", "Project Files")); !os.IsNotExist(err) {
		t.Fatalf("extraction added a redundant folder: %v", err)
	}
}

func TestFinderWorkflow(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Project Files")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "hello.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	documents := filepath.Join(root, "Documents")
	if err := os.Mkdir(documents, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "Empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(documents, "notes.txt"), []byte("notes"), 0o600); err != nil {
		t.Fatal(err)
	}

	terminalOpened := make(chan string, 1)
	var browser *browser
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		browser = startFinder(cx, root, func(path string) error {
			terminalOpened <- path
			return nil
		})
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))
	waitTerminal := func(want string) {
		t.Helper()
		select {
		case path := <-terminalOpened:
			if path != want {
				t.Fatalf("Terminal path = %q, want %q", path, want)
			}
		case <-time.After(time.Second):
			t.Fatal("Terminal was not opened")
		}
	}

	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.Clipboard = ""
	app.Press("id:finder-copy-path")
	app.WaitUntil(time.Second, func() bool { return app.Clipboard == root })
	app.Key("mod+alt+t")
	waitTerminal(root)
	app.Press("id:sidebar-documents")
	app.WaitFor("id:finder-entry-notes.txt", time.Second)
	app.Clear("id:finder-address")
	app.Type("id:finder-address", filepath.Join(root, "missing"))
	app.Submit("id:finder-address")
	app.WaitUntil(time.Second, func() bool {
		views := app.Query("id:finder-back")
		return len(views) == 1 && !views[0].Props.Disabled
	})
	app.Press("id:finder-back")
	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.DoublePress("id:finder-entry-Project Files")
	app.WaitFor("id:finder-entry-hello.txt", time.Second)
	app.Press("id:finder-up")
	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.Clear("id:finder-address")
	app.Type("id:finder-address", child)
	app.Submit("id:finder-address")
	app.WaitFor("id:finder-entry-hello.txt", time.Second)
	app.DoublePress("id:finder-entry-hello.txt")
	app.WaitUntil(time.Second, func() bool {
		return len(app.OpenedFiles) == 1 && app.OpenedFiles[0].Path == filepath.Join(child, "hello.txt")
	})
	app.Key("mod+alt+t")
	waitTerminal(child)

	app.Press("id:finder-back")
	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.Press("id:finder-forward")
	app.WaitFor("id:finder-entry-hello.txt", time.Second)

	app.Clear("id:finder-address")
	app.Type("id:finder-address", "  "+root+"\t ")
	app.Submit("id:finder-address")
	app.WaitFor("id:finder-entry-Project Files", time.Second)
	app.WaitUntil(time.Second, func() bool {
		views := app.Query("id:finder-address")
		return len(views) == 1 && views[0].Text == root
	})
	app.Press("id:finder-new-folder")
	app.WaitFor("id:finder-entry-untitled folder", time.Second)
	newFolderPath := filepath.Join(root, "untitled folder")
	selected := make(chan bool, 1)
	app.Post(func() {
		selected <- browser.selection.Len() == 1 && browser.selection.Has(newFolderPath)
	})
	app.Settle()
	if !<-selected {
		t.Fatal("New Folder did not select the new folder")
	}

	app.Clipboard = ""
	app.Press("id:finder-copy-path")
	app.WaitUntil(time.Second, func() bool { return app.Clipboard == newFolderPath })

	app.Clipboard = ""
	app.RightClick("id:finder-entry-untitled folder")
	app.WaitFor("text:Copy Path", time.Second)
	app.Press("text:Copy Path")
	app.WaitUntil(time.Second, func() bool { return app.Clipboard == newFolderPath })

	app.Clipboard = ""
	app.Key("mod+alt+c")
	app.WaitUntil(time.Second, func() bool { return app.Clipboard == newFolderPath })

	app.Key("mod+alt+t")
	waitTerminal(newFolderPath)
	app.RightClick("id:finder-entry-Project Files")
	app.WaitFor("text:Open Terminal", time.Second)
	app.Press("text:Open Terminal")
	waitTerminal(child)
	app.RightClick("id:finder-background-menu")
	app.WaitFor("text:Open Terminal", time.Second)
	app.Press("text:Open Terminal")
	waitTerminal(root)

	app.Press("id:finder-list-view")
	app.WaitFor("id:finder-list", time.Second)
	app.Press("id:finder-icons")
	app.WaitFor("id:finder-grid", time.Second)

	app.Clear("id:finder-address")
	app.Type("id:finder-address", filepath.Join(root, "Empty"))
	app.Submit("id:finder-address")
	app.WaitFor("text:This folder is empty", time.Second)
	app.RightClick("id:finder-background-menu")
	app.WaitFor("text:New Folder", time.Second)
	app.Press("text:New Folder")
	app.WaitFor("id:finder-entry-untitled folder", time.Second)
}

func TestFinderDragAndDrop(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "TargetDir")
	documents := filepath.Join(root, "Documents")
	externalDir := t.TempDir()
	for _, dir := range []string{targetDir, documents} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	blendPath := filepath.Join(root, "model.blend")
	if err := os.WriteFile(blendPath, []byte("BLENDER"), 0o600); err != nil {
		t.Fatal(err)
	}
	objPath := filepath.Join(externalDir, "scene.obj")
	if err := os.WriteFile(objPath, []byte("v 0 0 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-entry-model.blend", time.Second)

	// Dragging an item offers it to another app, as Blender or Finder takes it.
	if paths := app.DragFilesOut("id:finder-entry-model.blend", core.DragCopied); len(paths) != 1 || paths[0] != blendPath {
		t.Fatalf("dragged out %v, want [%s]", paths, blendPath)
	}

	// Dropping onto a folder entry moves the file into that folder.
	app.DropFiles("id:finder-entry-TargetDir", "file://"+blendPath)
	app.WaitUntil(2*time.Second, func() bool {
		_, err := os.Stat(filepath.Join(targetDir, "model.blend"))
		return err == nil && len(app.Query("id:finder-entry-model.blend")) == 0
	})

	// Dropping onto a sidebar favorite moves the file into that destination.
	app.DropFiles("id:sidebar-documents-drop", "file://"+filepath.Join(targetDir, "model.blend"))
	app.WaitUntil(2*time.Second, func() bool {
		_, err := os.Stat(filepath.Join(documents, "model.blend"))
		return err == nil
	})

	// Dropping an external file onto the folder background imports it into the current folder.
	app.DropFiles("id:finder-drop-zone", "file://"+objPath)
	app.WaitFor("id:finder-entry-scene.obj", 2*time.Second)
}

func TestFinderPinnedAndRecentSidebar(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "Workspace")
	assets := filepath.Join(root, "Assets")
	for _, dir := range []string{workspace, assets} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(workspace, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-entry-Workspace", time.Second)
	app.WaitFor("id:sidebar-section-pinned", time.Second)
	app.WaitFor("id:sidebar-section-recent", time.Second)

	// Navigating into a non-favorite folder records it in Recent.
	app.DoublePress("id:finder-entry-Workspace")
	app.WaitFor("id:finder-entry-main.go", time.Second)
	app.WaitFor("id:sidebar-recent-Workspace", time.Second)

	// Clicking Clear removes all recent entries.
	app.Press("id:sidebar-recent-clear")
	app.WaitUntil(time.Second, func() bool {
		return len(app.Query("id:sidebar-recent-Workspace")) == 0
	})

	// Return to root and pin Assets via folder context menu.
	app.Press("id:finder-up")
	app.WaitFor("id:finder-entry-Assets", time.Second)
	app.RightClick("id:finder-entry-Assets")
	app.WaitFor("text:Pin to Sidebar", time.Second)
	app.Press("text:Pin to Sidebar")
	app.WaitFor("id:sidebar-pinned-Assets", time.Second)

	// Verify pinned folder persisted in storage.
	rawPinned, ok := app.Storage().GetItem(storageKeyPinned)
	if !ok || !strings.Contains(rawPinned, assets) {
		t.Fatalf("stored pinned = %q (ok=%v), want path %q", rawPinned, ok, assets)
	}

	// Unpinning removes it from the Pinned section.
	app.RightClick("id:finder-entry-Assets")
	app.WaitFor("text:Unpin from Sidebar", time.Second)
	app.Press("text:Unpin from Sidebar")
	app.WaitUntil(time.Second, func() bool {
		return len(app.Query("id:sidebar-pinned-Assets")) == 0
	})
}

func TestFinderSidebarDragFavoritesAndPinned(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "Projects")
	textures := filepath.Join(root, "Textures")
	for _, dir := range []string{projects, textures} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(projects, "scene.blend"), []byte("BLENDER"), 0o600); err != nil {
		t.Fatal(err)
	}
	noteFile := filepath.Join(root, "note.txt")
	if err := os.WriteFile(noteFile, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:sidebar-favorites-drop", time.Second)
	app.WaitFor("id:sidebar-pinned-drop", time.Second)

	// Dropping a regular file onto Favorites does not add it.
	app.DropFiles("id:sidebar-favorites-drop", "file://"+noteFile)
	app.Settle()
	if views := app.Query("id:sidebar-favorite-note.txt"); len(views) != 0 {
		t.Fatal("non-folder file was added to Favorites")
	}

	// Dropping a folder onto Favorites adds it as a sidebar shortcut and persists it.
	app.DropFiles("id:sidebar-favorites-drop", "file://"+projects)
	app.WaitFor("id:sidebar-favorite-Projects", time.Second)
	rawFavs, ok := app.Storage().GetItem(storageKeyFavorites)
	if !ok || !strings.Contains(rawFavs, projects) {
		t.Fatalf("stored favorites = %q (ok=%v), want path %q", rawFavs, ok, projects)
	}

	// Clicking the new Favorite navigates into that folder.
	app.Press("id:sidebar-favorite-Projects")
	app.WaitFor("id:finder-entry-scene.blend", time.Second)

	// Right-clicking the custom Favorite allows removing it.
	app.RightClick("id:sidebar-favorite-Projects")
	app.WaitFor("text:Remove from Favorites", time.Second)
	app.Press("text:Remove from Favorites")
	app.WaitUntil(time.Second, func() bool {
		return len(app.Query("id:sidebar-favorite-Projects")) == 0
	})

	// Dropping a folder onto Pinned adds it to the Pinned section.
	app.DropFiles("id:sidebar-pinned-drop", "file://"+textures)
	app.WaitFor("id:sidebar-pinned-Textures", time.Second)
}

func TestFinderListScrollAndTruncation(t *testing.T) {
	root := t.TempDir()
	longName := "lumixraku - Binance - Full Stack Engineer (Identity & Security).pdf"
	if err := os.WriteFile(filepath.Join(root, longName), []byte("pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("file-%02d.txt", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(960, 540), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-grid", time.Second)
	app.Settle()
	gridViews := app.Query("id:finder-grid")
	if len(gridViews) != 1 {
		t.Fatalf("expected 1 finder-grid, got %d", len(gridViews))
	}
	_, gridY := viewPosition(gridViews[0])
	if gridBottom := gridY + float32(gridViews[0].Frame.Size.Height); gridBottom > 540 {
		t.Fatalf("finder-grid bottom = %v, exceeds window height 540 (no scroll constraint)", gridBottom)
	}

	app.Press("id:finder-list-view")
	app.WaitFor("id:finder-list", time.Second)
	app.Settle()

	listViews := app.Query("id:finder-list")
	if len(listViews) != 1 {
		t.Fatalf("expected 1 finder-list, got %d", len(listViews))
	}
	_, listY := viewPosition(listViews[0])
	listBottom := listY + float32(listViews[0].Frame.Size.Height)
	if listBottom > 540 {
		t.Fatalf("finder-list bottom = %v, exceeds window height 540 (no scroll constraint)", listBottom)
	}

	statusViews := app.Query("id:finder-sort-status")
	if len(statusViews) != 1 {
		t.Fatalf("expected 1 finder-sort-status, got %d", len(statusViews))
	}
	_, statusY := viewPosition(statusViews[0])
	statusBottom := statusY + float32(statusViews[0].Frame.Size.Height)
	if statusBottom > 540.5 {
		t.Fatalf("status bar bottom = %v, pushed outside window", statusBottom)
	}

	longRow := app.Query("id:finder-entry-" + longName)
	if len(longRow) == 1 && float32(longRow[0].Frame.Size.Width) > float32(listViews[0].Frame.Size.Width) {
		t.Fatalf("long filename row width %v exceeds list width %v", longRow[0].Frame.Size.Width, listViews[0].Frame.Size.Width)
	}
}

func TestFinderExternalDirectoryWatch(t *testing.T) {
	root := t.TempDir()
	initial := filepath.Join(root, "initial.txt")
	if err := os.WriteFile(initial, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.WaitFor("id:finder-entry-initial.txt", time.Second)

	// External creation (e.g. from Terminal) automatically refreshes the directory.
	created := filepath.Join(root, "from-terminal.txt")
	if err := os.WriteFile(created, []byte("created"), 0o600); err != nil {
		t.Fatal(err)
	}
	app.WaitFor("id:finder-entry-from-terminal.txt", 2*time.Second)

	// External deletion (e.g. rm in Terminal) automatically removes the item from view.
	if err := os.Remove(initial); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(2*time.Second, func() bool {
		return len(app.Query("id:finder-entry-initial.txt")) == 0
	})
}

func TestFinderTrashButton(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "delete-me.txt")
	if err := os.WriteFile(target, []byte("bye"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		startFinder(cx, root, nil)
	}, nsgotest.Size(1100, 720), nsgotest.Environment(core.Environment{
		OS:     core.OSMacOS,
		Idiom:  core.IdiomDesktop,
		Locale: "en-US",
	}))

	app.TrashFile = func(path string) (string, error) {
		if err := os.RemoveAll(path); err != nil {
			return "", err
		}
		return "", nil
	}

	app.WaitFor("id:finder-entry-delete-me.txt", time.Second)

	// Trash button is disabled while nothing is selected.
	app.WaitUntil(time.Second, func() bool {
		views := app.Query("id:finder-trash")
		return len(views) == 1 && views[0].Props.Disabled
	})

	// Selecting the item enables Trash, and pressing it moves the item to Trash.
	app.Press("id:finder-entry-delete-me.txt")
	app.WaitUntil(time.Second, func() bool {
		views := app.Query("id:finder-trash")
		return len(views) == 1 && !views[0].Props.Disabled
	})
	app.Press("id:finder-trash")
	app.WaitUntil(2*time.Second, func() bool {
		_, err := os.Stat(target)
		return os.IsNotExist(err) && len(app.Query("id:finder-entry-delete-me.txt")) == 0
	})
}
