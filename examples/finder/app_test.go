//go:build darwin && !ios

package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	}, nsgotest.Size(700, 500), nsgotest.Environment(core.Environment{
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
	app.Type("id:finder-address", root)
	app.Submit("id:finder-address")
	app.WaitFor("id:finder-entry-Project Files", time.Second)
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
