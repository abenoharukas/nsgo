//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestInputReportsTextCommands runs a live AppKit window and checks that an
// input with OnTextCommand hears the commands AppKit's key bindings give its
// field editor, a real Control-A among them, instead of running them on its
// own text, hears none while an input method composes, and that an input
// without one still runs them itself.
func TestInputReportsTextCommands(t *testing.T) {
	if os.Getenv("NSGO_TEST_TEXT_COMMAND_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_TEXT_COMMAND_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	const title = "nsgo-macos-text-command"
	var (
		mu       sync.Mutex
		commands []string
	)
	heard := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(commands)
	}
	var sinkRef, plainRef core.Ref
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetMainView(func(cx *core.Scope) core.Node {
			cx.SetTitle(title)
			cx.OnKeyWith("mod+1", core.KeyOptions{When: core.KeyAlways}, sinkRef.Focus)
			cx.OnKeyWith("mod+2", core.KeyOptions{When: core.KeyAlways}, plainRef.Focus)
			cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
			return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}, Children: []core.Node{
				core.Input{TestID: "sink", Ref: &sinkRef, DefaultValue: "abc", Style: core.Style{Width: core.Pt(240), Height: core.Pt(30)},
					OnTextCommand: func(c string) {
						mu.Lock()
						commands = append(commands, c)
						mu.Unlock()
					}},
				core.Input{TestID: "plain", Ref: &plainRef, DefaultValue: "xyz", Style: core.Style{Width: core.Pt(240), Height: core.Pt(30)}},
			}}
		})
	})

	done := make(chan error, 1)
	go func() {
		var live *surface
		syncMain := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				fn()
			})
			<-barrier
		}
		waitFor := func(desc string, cond func() bool) error {
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if cond() {
					return nil
				}
			}
			return fmt.Errorf("timed out waiting for %s (commands=%v)", desc, heard())
		}
		// key presses the binding name once the window's keymap holds it.
		key := func(name string) {
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				sent := false
				syncMain(func() {
					if live == nil {
						finish()
						sent = true
						return
					}
					for _, b := range live.keys {
						if b.Key == name {
							live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
							sent = true
						}
					}
				})
				if sent || time.Now().After(deadline) {
					return
				}
			}
		}
		byTestID := func(id string) *input {
			for _, v := range live.views {
				if v != nil && v.props.TestID == id {
					return v.input
				}
			}
			return nil
		}
		focus := func(binding, id string) (editor objc.ID, err error) {
			key(binding)
			err = waitFor(id+" focused", func() bool {
				syncMain(func() {
					if in := byTestID(id); in != nil && in.focused {
						editor = in.editor()
					}
				})
				return editor != 0
			})
			return editor, err
		}
		text := func(id string) (s string) {
			syncMain(func() { s = byTestID(id).text() })
			return s
		}

		check := func() error {
			if err := waitFor("window "+title, func() bool {
				syncMain(func() {
					for s := range surfaces {
						if s.window != 0 && apple.GoString(s.window.Send(sel("title"))) == title {
							live = s
						}
					}
				})
				return live != nil
			}); err != nil {
				return err
			}
			e, err := focus("mod+1", "sink")
			if err != nil {
				return err
			}

			// Control-A, through the field editor's key bindings.
			syncMain(func() {
				ev := apple.KeyEvent(evKeyDown, flagControl, uptime(), objc.Send[int](live.window, sel("windowNumber")), "\x01", "a", false, 0)
				e.Send(sel("keyDown:"), ev)
			})
			if err := waitFor("Control-A's command", func() bool {
				return slices.Equal(heard(), []string{"moveToBeginningOfParagraph:"})
			}); err != nil {
				return err
			}

			// A command the field would run on its own text reaches the app instead.
			syncMain(func() { e.Send(sel("doCommandBySelector:"), sel("deleteBackward:")) })
			if err := waitFor("deleteBackward:", func() bool {
				return slices.Equal(heard(), []string{"moveToBeginningOfParagraph:", "deleteBackward:"})
			}); err != nil {
				return err
			}
			if got := text("sink"); got != "abc" {
				return fmt.Errorf("sink text = %q after a reported deleteBackward:, want abc", got)
			}

			// None while an input method composes.
			syncMain(func() {
				e.Send(sel("setMarkedText:selectedRange:replacementRange:"),
					apple.NSString("ni"), apple.NSRange{Location: 2}, apple.NSRange{Location: nsNotFound})
				e.Send(sel("doCommandBySelector:"), sel("moveForward:"))
				e.Send(sel("unmarkText"))
			})
			time.Sleep(100 * time.Millisecond)
			if got := heard(); len(got) != 2 {
				return fmt.Errorf("commands while composing = %v, want none after the first two", got)
			}

			// An input without OnTextCommand runs the command itself.
			p, err := focus("mod+2", "plain")
			if err != nil {
				return err
			}
			syncMain(func() {
				p.Send(sel("setSelectedRange:"), apple.NSRange{Location: 3})
				p.Send(sel("doCommandBySelector:"), sel("deleteBackward:"))
			})
			if err := waitFor("plain's own deleteBackward:", func() bool { return text("plain") == "xy" }); err != nil {
				return fmt.Errorf("%w: plain text = %q", err, text("plain"))
			}
			if got := heard(); len(got) != 2 {
				return fmt.Errorf("commands = %v, want none from the plain input", got)
			}
			return nil
		}

		done <- check()
		key("mod+q")
	}()

	onMain(func() {
		Run(app, Options{Title: title, Width: 400, Height: 300})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
