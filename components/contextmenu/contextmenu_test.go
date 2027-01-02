package contextmenu_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/contextmenu"
	"github.com/kevintao/goglass/theme"
)

func TestRightClickTriggerAndSelect(t *testing.T) {
	open := ui.NewSignal(false)
	checked := ui.NewSignal(true)
	hid := false
	quit := false

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(30, 40, 50)), sty.Padding(40)).Children(func() {
			zone := ui.Box().Style(sty.Width(320), sty.Height(220), sty.Background(sty.RGB(50, 60, 75)), sty.Radius(12)).Children(func() {
				ui.Text("Right click area")
			})
			contextmenu.New(zone, open, []contextmenu.Item{
				{Label: "Active window", Checked: checked},
				{Label: "Options", Divider: true, Children: []contextmenu.Item{
					{Label: "Keep in Dock"},
				}},
				{Label: "Hide", Divider: true, OnSelect: func() { hid = true }},
				{Label: "Quit", Destructive: true, OnSelect: func() { quit = true }},
			}, contextmenu.Top, contextmenu.AlignStart)
		})
	}, 640, 480)

	if open.Peek() {
		t.Fatal("menu should start closed")
	}
	tt.RightClickAt(ui.Point{X: 180, Y: 200})
	tt.Advance(600 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("right-clicking target should open context menu")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Context menu"); !ok {
		t.Fatal("expected RoleMenu in accessibility tree")
	}
	if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Active window"); !ok || !a.Checked {
		t.Fatalf("expected checked menu item, got %+v ok=%v", a, ok)
	}

	if err := tt.Click("Hide"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !hid || quit {
		t.Fatalf("expected Hide clicked (hid=%v quit=%v)", hid, quit)
	}
	if open.Peek() {
		t.Fatal("selecting an item should close the menu")
	}
}

func TestNewAtPositionAndEscapeDismiss(t *testing.T) {
	open := ui.NewSignal(true)
	dismissed := 0

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(20, 26, 36))).Children(func() {
			contextmenu.NewAt(open, 240, 320, []contextmenu.Item{
				{Label: "Copy", Shortcut: "⌘C"},
				{Label: "Paste", Shortcut: "⌘V", Disabled: true},
				{Label: "Delete", Divider: true, Destructive: true},
			},
				contextmenu.Top,
				contextmenu.AlignStart,
				contextmenu.Lens(true),
				contextmenu.SoftwareLens(true),
				contextmenu.OnDismiss(func() { dismissed++ }),
			)
		})
	}, 640, 480)

	tt.Advance(600 * time.Millisecond)
	if img := tt.Image(); img == nil {
		t.Fatal("expected rendered menu frame")
	}
	if a, ok := tt.AccessByRole(ui.RoleMenuItem, "Paste"); !ok || !a.Disabled {
		t.Fatalf("expected disabled Paste item, got %+v ok=%v", a, ok)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if open.Peek() {
		t.Fatal("Escape should close the menu")
	}
	if dismissed != 1 {
		t.Fatalf("OnDismiss count = %d, want 1", dismissed)
	}
}

func TestSubmenuKeyboardAndSkins(t *testing.T) {
	skins := []contextmenu.Option{
		contextmenu.Solid(true),
		contextmenu.Liquid(true),
		contextmenu.Lens(true),
	}
	for _, sk := range skins {
		open := ui.NewSignal(true)
		picked := false
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(24, 32, 44))).Children(func() {
				contextmenu.NewAt(open, 200, 260, []contextmenu.Item{
					{Label: "Options", Children: []contextmenu.Item{
						{Label: "Keep in Dock", OnSelect: func() { picked = true }},
					}},
					{Label: "Quit"},
				}, sk, contextmenu.Bottom)
			})
		}, 640, 480)
		tt.Advance(600 * time.Millisecond)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyRight)
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText("Keep in Dock") {
			t.Fatal("expected submenu item to appear after Right key")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Advance(350 * time.Millisecond)
		if !picked || open.Peek() {
			t.Fatalf("expected submenu item activated and menu closed (picked=%v open=%v)", picked, open.Peek())
		}
	}
}

func TestHoverHighlightFollowsPointerImmediately(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(20, 26, 36)), sty.Padding(40)).Children(func() {
			zone := ui.Box().Style(sty.Width(360), sty.Height(260), sty.Background(sty.RGB(35, 44, 58)), sty.Radius(12))
			contextmenu.New(zone, open, []contextmenu.Item{
				{Label: "First Item"},
				{Label: "Second Item"},
				{Label: "Third Item"},
			}, contextmenu.Top, contextmenu.AlignStart, contextmenu.Solid(true))
		})
	}, 640, 480)
	tt.SetScale(1)

	tt.RightClickAt(ui.Point{X: 200, Y: 240})
	tt.Advance(600 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("menu should open on right click")
	}

	labels := []string{"First Item", "Second Item", "Third Item"}
	rects := make([]ui.Rect, len(labels))
	for i, lbl := range labels {
		a, ok := tt.AccessByRole(ui.RoleMenuItem, lbl)
		if !ok {
			t.Fatalf("missing menu item %q", lbl)
		}
		rects[i] = a.Bounds
	}

	// Sample the right side of each row (empty background area, no text glyph)
	// to verify which row has the hover highlight fill.
	rowLuma := func(r ui.Rect) int {
		img := tt.Image()
		x := int(r.X + r.W - 14)
		y := int(r.Y + r.H/2)
		px := img.RGBAAt(x, y)
		return int(px.R) + int(px.G) + int(px.B)
	}

	for target := range labels {
		r := rects[target]
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(300 * time.Millisecond)
		targetL := rowLuma(rects[target])
		for other := range labels {
			if other == target {
				continue
			}
			otherL := rowLuma(rects[other])
			if targetL == otherL {
				t.Fatalf("hovering %q (luma=%d) produced same background as non-hovered %q (luma=%d)",
					labels[target], targetL, labels[other], otherL)
			}
		}
	}
}

func TestReactiveSkinSwitchesInPlace(t *testing.T) {
	open := ui.NewSignal(true)
	skin := ui.NewSignal(theme.SkinSolid)
	var builds int
	var menu *contextmenu.ContextMenu

	tt := ui.NewTester(func() {
		builds++
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(28, 36, 48))).Children(func() {
			menu = contextmenu.NewAt(open, 80, 60, []contextmenu.Item{
				{Label: "Copy"},
				{Label: "Paste"},
			}, contextmenu.Skin(skin), contextmenu.SoftwareLens(true))
		})
	}, 360, 260)
	defer tt.Close()

	tt.Advance(500 * time.Millisecond)
	if menu == nil || !menu.Element.Valid() {
		t.Fatal("contextmenu panel not mounted")
	}
	panelBefore := menu.Element

	skin.Set(theme.SkinLiquid)
	tt.Frame()
	skin.Set(theme.SkinLens)
	tt.Frame()
	skin.Set(theme.SkinSolid)
	tt.Frame()

	if builds != 1 {
		t.Fatalf("contextmenu rebuilt %d times on skin change, want 1", builds)
	}
	if menu.Element != panelBefore {
		t.Fatal("contextmenu panel was recreated when switching skin")
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}

func TestMountInitiallyOpenIsInteractive(t *testing.T) {
	open := ui.NewSignal(true)
	clicked := false
	var menu *contextmenu.ContextMenu

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(28, 36, 48))).Children(func() {
			menu = contextmenu.NewAt(open, 80, 60, []contextmenu.Item{
				{Label: "Copy", OnSelect: func() { clicked = true }},
			})
		})
	}, 360, 260)
	defer tt.Close()

	tt.Advance(600 * time.Millisecond)
	if menu == nil || menu.Progress() < 0.9 {
		t.Fatalf("initially open contextmenu did not animate open: progress=%v", menu.Progress())
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("initially open contextmenu item not clickable: %v", err)
	}
	if !clicked || open.Peek() {
		t.Fatalf("expected Copy click to fire and close menu: clicked=%v open=%v", clicked, open.Peek())
	}
}
