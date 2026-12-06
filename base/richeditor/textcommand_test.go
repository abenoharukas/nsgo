package richeditor_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestViewEmacsTextCommands(t *testing.T) {
	s := session(t, "hello world\n\nsecond line\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")

	// Start in middle of first paragraph ("hello |world").
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 7, 7)))

	// Ctrl-A moves to beginning of paragraph; Ctrl-E moves to end.
	app.Key("ctrl+a")
	if got := s.State().Selection.Head(); got != 1 {
		t.Fatalf("ctrl+a head = %d, want 1", got)
	}
	app.Key("ctrl+e")
	if got := s.State().Selection.Head(); got != 12 {
		t.Fatalf("ctrl+e head = %d, want 12", got)
	}

	// Ctrl-B / Ctrl-F move backward/forward one grapheme.
	app.Key("ctrl+b")
	if got := s.State().Selection.Head(); got != 11 {
		t.Fatalf("ctrl+b head = %d, want 11", got)
	}
	app.Key("ctrl+f")
	if got := s.State().Selection.Head(); got != 12 {
		t.Fatalf("ctrl+f head = %d, want 12", got)
	}

	// Ctrl-N moves down a line; Ctrl-P moves up a line.
	app.Key("ctrl+n")
	app.Settle()
	if got := s.State().Selection.FromPos().Parent().TextContent(); got != "second line" {
		t.Fatalf("ctrl+n landed in %q, want second line", got)
	}
	app.Key("ctrl+p")
	app.Settle()
	if got := s.State().Selection.FromPos().Parent().TextContent(); got != "hello world" {
		t.Fatalf("ctrl+p landed in %q, want hello world", got)
	}

	// Ctrl-D deletes forward; Ctrl-H deletes backward.
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))
	app.Key("ctrl+d")
	if got := s.State().Doc.Child(0).TextContent(); got != "helloworld" {
		t.Fatalf("ctrl+d paragraph = %q, want helloworld", got)
	}
	app.Key("ctrl+h")
	if got := s.State().Doc.Child(0).TextContent(); got != "hellworld" {
		t.Fatalf("ctrl+h paragraph = %q, want hellworld", got)
	}

	// Ctrl-T transposes characters around caret and at end of paragraph.
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 3, 3)))
	app.Key("ctrl+t")
	if got := s.State().Doc.Child(0).TextContent(); got != "hlelworld" {
		t.Fatalf("ctrl+t middle paragraph = %q, want hlelworld", got)
	}
	// End of paragraph transpose swaps last two characters.
	app.Key("ctrl+e")
	app.Key("ctrl+t")
	if got := s.State().Doc.Child(0).TextContent(); got != "hlelwordl" {
		t.Fatalf("ctrl+t end paragraph = %q, want hlelwordl", got)
	}

	// Ctrl-O opens a line below while leaving the caret before the break.
	// StarterKit binds Shift-Enter to HardBreak, so the break stays inside paragraph 0.
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 5, 5)))
	app.Key("ctrl+o")
	if got := s.State().Doc.Child(0).TextContent(); got != "hlel\nwordl" {
		t.Fatalf("ctrl+o paragraph = %q, want %q", got, "hlel\nwordl")
	}
	if got := s.State().Selection.Head(); got != 5 {
		t.Fatalf("ctrl+o head = %d, want 5 (before the inserted break)", got)
	}
}

func TestViewKillYankAndConsecutiveKillAppend(t *testing.T) {
	s := session(t, "alpha beta\n\ngamma\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")

	// Caret after "alpha" (pos 6). First Ctrl-K kills " beta", second Ctrl-K kills newline.
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))
	app.Key("ctrl+k")
	if got := s.Text(); got != "alpha\n\ngamma" {
		t.Fatalf("first ctrl+k = %q", got)
	}
	app.Key("ctrl+k")
	if got := s.Text(); got != "alphagamma" {
		t.Fatalf("second ctrl+k = %q, want alphagamma", got)
	}

	// Move to beginning and yank: restores " beta\n" before "alphagamma".
	app.Key("ctrl+a")
	app.Key("ctrl+y")
	if got := s.Text(); got != " beta\n\nalphagamma" {
		t.Fatalf("after ctrl+y = %q, want %q", got, " beta\n\nalphagamma")
	}
}

func TestViewKillAtParagraphEndPreservesFollowingBlock(t *testing.T) {
	s := session(t, "alpha\n\n---\n\nbeta\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))
	doc := s.State().Doc
	app.Key("ctrl+k")
	if got := s.State().Doc; !got.Eq(doc) {
		t.Fatalf("ctrl+k changed the document across a horizontal rule: %s", got)
	}
}

func TestViewYankSkipsUnappliedKill(t *testing.T) {
	s := session(t, "alpha beta\n")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))
	s.DispatchTransaction = func(*richeditor.Transaction) {}
	app.Key("ctrl+k")
	s.DispatchTransaction = nil
	app.Key("ctrl+y")
	if got := s.Text(); got != "alpha beta" {
		t.Fatalf("ctrl+y after an unapplied kill = %q, want alpha beta", got)
	}
}

func TestViewTextCommandsRespectAtomicInlineNodes(t *testing.T) {
	s := session(t, "hi")
	mentionType := s.State().Schema.Nodes["mention"]
	tr := s.State().Tr().InsertText(" ", 3, 3)
	tr.Insert(4, mentionType.Create(richeditor.Attrs{"id": "u1", "label": "Alice"}, nil, nil))
	tr.InsertText(" ok", 5, 5)
	tr.SetSelection(richeditor.TextSelectionAt(tr.Doc, 4, 4))
	s.Dispatch(tr)

	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 4, 4)))

	// Ctrl-F steps across the entire inline mention atom in one press.
	app.Key("ctrl+f")
	if got := s.State().Selection.Head(); got != 5 {
		t.Fatalf("ctrl+f over atom head = %d, want 5", got)
	}
	// Ctrl-B steps back across the entire atom in one press.
	app.Key("ctrl+b")
	if got := s.State().Selection.Head(); got != 4 {
		t.Fatalf("ctrl+b over atom head = %d, want 4", got)
	}

	// Ctrl-T with caret between ' ' and mention swaps space and atom without splitting the atom.
	app.Key("ctrl+t")
	para := s.State().Doc.Child(0)
	if para.Child(1).Type.Name != "mention" || para.Child(1).AttrStr("id") != "u1" {
		t.Fatalf("ctrl+t corrupted mention atom: %s", para)
	}

	// Ctrl-K kills across the mention atom; Ctrl-Y restores the exact mention node with its id.
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 3, 3)))
	app.Key("ctrl+k")
	if got := s.State().Doc.Child(0).TextContent(); got != "hi" {
		t.Fatalf("ctrl+k text = %q, want hi", got)
	}
	app.Key("ctrl+y")
	foundMention := false
	for _, c := range s.State().Doc.Child(0).Content.Content {
		if c.Type.Name == "mention" && c.AttrStr("id") == "u1" {
			foundMention = true
		}
	}
	if !foundMention {
		t.Fatalf("ctrl+y lost mention atom: %s", s.State().Doc)
	}

	// Custom ~/Library/KeyBindings selector (deleteWordBackward:) works via TextCommand.
	app.Key("ctrl+e")
	app.TextCommand("role:textbox", "deleteWordBackward:")
	if got := s.State().Doc.Child(0).TextContent(); got != "hi@Alice  " {
		t.Fatalf("deleteWordBackward: paragraph = %q, want %q", got, "hi@Alice  ")
	}
}

func TestViewTextCommandsIgnoredWhileComposing(t *testing.T) {
	s := session(t, "hello world")
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 6, 6)))

	app.Compose("role:textbox", "nihao")
	app.Key("ctrl+a")
	app.Key("ctrl+k")
	app.Key("ctrl+d")
	app.Key("ctrl+h")
	app.Key("ctrl+t")
	app.Key("ctrl+o")
	app.TextCommand("role:textbox", "deleteToEndOfParagraph:")

	if got := s.Text(); got != "hello world" {
		t.Fatalf("composition leaked text command edits: %q", got)
	}
	if got := s.State().Selection.Head(); got != 6 {
		t.Fatalf("composition leaked caret move: head = %d, want 6", got)
	}
}

func TestViewTextCommandsOfferArrowKeysToTheKeymapFirst(t *testing.T) {
	var taken []string
	take := func(name string) richeditor.Command {
		return func(*richeditor.State, func(*richeditor.Transaction)) bool {
			taken = append(taken, name)
			return true
		}
	}
	exts := append(richeditor.StarterKit(richeditor.StarterOptions{}), richeditor.Extension{Name: "arrows",
		Keys: func(*richeditor.Schema) map[string]richeditor.Command {
			return map[string]richeditor.Command{"ArrowRight": take("ArrowRight"), "Shift-ArrowDown": take("Shift-ArrowDown"),
				"Alt-Backspace": take("Alt-Backspace")}
		}})
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: exts, Markdown: "hello world\n"})
	if err != nil {
		t.Fatal(err)
	}
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) { v.AutoFocus = true }), desktop())
	app.Press("id:rich-editor-content")
	s.Dispatch(s.State().Tr().SetSelection(richeditor.TextSelectionAt(s.State().Doc, 7, 7)))

	app.Key("ctrl+f")
	app.Key("ctrl+shift+n")
	app.TextCommand("role:textbox", "deleteWordBackward:")
	if want := []string{"ArrowRight", "Shift-ArrowDown", "Alt-Backspace"}; !slices.Equal(taken, want) {
		t.Fatalf("keymap took %v, want %v", taken, want)
	}
	if got := s.State().Selection.Head(); got != 7 {
		t.Fatalf("head = %d after the keymap took the commands, want 7", got)
	}
	if got := s.State().Doc.Child(0).TextContent(); got != "hello world" {
		t.Fatalf("paragraph = %q after the keymap took deleteWordBackward:, want it unchanged", got)
	}
}
