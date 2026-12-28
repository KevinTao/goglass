package filmstrip_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/theme"
)

func TestLifecycleDynamicCountAndReactiveSkin(t *testing.T) {
	thumb := sampleThumb(55, 95, 135)
	active := ui.NewSignal(15)
	count := ui.NewSignal(20)
	skin := ui.NewSignal(theme.SkinLens)
	disabled := ui.NewSignal(false)
	autoHide := ui.NewSignal(false)
	frameless := ui.NewSignal(false)
	clearGlass := ui.NewSignal(true)
	visible := ui.NewSignal(true)

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			ui.Show(visible.Get, func() {
				filmstrip.New(active, count, func(i int) filmstrip.Item {
					return filmstrip.Item{Image: thumb}
				},
					filmstrip.Skin(skin),
					filmstrip.Frameless(frameless),
					filmstrip.ClearGlass(clearGlass),
					filmstrip.Disabled(disabled),
					filmstrip.AutoHide(autoHide),
				).Style(sty.Width(520))
			})
		})
	}
	tt := ui.NewTester(view, 560, 140)
	tt.Frame()

	// Shrink count below active: active must clamp cleanly.
	count.Set(5)
	tt.Frame()
	if active.Peek() != 4 {
		t.Fatalf("expected active to clamp to 4 when count=5, got %d", active.Peek())
	}

	// Shrink count to 0: active resets to 0 and renders cleanly without panic.
	count.Set(0)
	tt.Frame()
	if active.Peek() != 0 {
		t.Fatalf("expected active=0 when count=0, got %d", active.Peek())
	}
	if tt.Image() == nil {
		t.Fatal("nil image when count=0")
	}

	// Repopulate to 2400 and switch skins in place.
	count.Set(2400)
	active.Set(500)
	for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		skin.Set(sk)
		tt.Advance(50 * time.Millisecond)
		if tt.Image() == nil {
			t.Fatalf("nil image after switching skin to %v", sk)
		}
	}

	// Toggle Frameless, ClearGlass, AutoHide and Disabled reactively.
	frameless.Set(true)
	clearGlass.Set(false)
	tt.Advance(50 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image in frameless frosted mode")
	}
	clearGlass.Set(true)
	frameless.Set(false)
	autoHide.Set(true)
	disabled.Set(true)
	tt.Advance(100 * time.Millisecond)
	disabled.Set(false)
	autoHide.Set(false)
	tt.Advance(100 * time.Millisecond)

	// Unmount and remount cleanly.
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("nil image after remount")
	}
}
