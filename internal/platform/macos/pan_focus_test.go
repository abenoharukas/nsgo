//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestCancelPanClearsPendingAndCancelsActive(t *testing.T) {
	events := make(chan core.PanEvent, 4)
	mounted := make(chan struct{}, 1)
	var (
		window objc.ID
		s      *surface
	)
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		window = objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 200, 100), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s = newSurface(Options{Width: 200, Height: 100}, false)
		s.window = window
		window.Send(sel("setContentView:"), s.native)
		s.engine = engine.Start(s, func(cx *core.Scope) core.Node {
			select {
			case mounted <- struct{}{}:
			default:
			}
			return core.View{
				Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
				OnPan: func(e core.PanEvent) { events <- e },
			}
		}, engine.Options{})
		s.engine.Resize(driver.Size{Width: 200, Height: 100}, driver.Geometry{})
	})
	defer onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s.close()
		delete(views, s.native)
		s.native.Send(selRelease)
		window.Send(sel("close"))
		window.Send(selRelease)
	})

	select {
	case <-mounted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for root view mount")
	}

	onMain(func() {
		v := &view{
			id:      2,
			native:  s.native,
			surface: s,
			events:  1 << driver.EventPan,
		}

		// Inactive pan should clear silently without emitting GestureCancelled.
		s.pan = &panTrack{view: v, start: apple.CGPoint{X: 20, Y: 40}, active: false}
		s.cancelPan()
		if s.pan != nil {
			t.Fatal("cancelPan did not clear inactive panTrack")
		}
		select {
		case ev := <-events:
			t.Fatalf("unexpected event for inactive pan cancel: %+v", ev)
		default:
		}

		// Active pan should clear and emit GestureCancelled with the last translation.
		s.pan = &panTrack{
			view:   v,
			start:  apple.CGPoint{X: 20, Y: 40},
			active: true,
			at:     driver.Point{X: 35, Y: 12},
		}
		s.cancelPan()
		if s.pan != nil {
			t.Fatal("cancelPan did not clear active panTrack")
		}
	})

	select {
	case ev := <-events:
		if ev.Phase != core.GestureCancelled {
			t.Fatalf("cancel phase = %v, want GestureCancelled", ev.Phase)
		}
		if ev.Translation != (core.Point{X: 35, Y: 12}) {
			t.Fatalf("cancel translation = %+v, want {35 12}", ev.Translation)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for GestureCancelled pan event")
	}
}
