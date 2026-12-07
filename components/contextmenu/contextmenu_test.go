package contextmenu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/contextmenu"
)

func TestRightClickTriggerAndSelect(t *testing.T) {
	open := false
	checked := true
	hid := false
	quit := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(30, 40, 50)).Padding(40).Children(func() {
			zone := ui.Box(c).Size(320, 220).Background(ui.RGB(50, 60, 75)).Radius(12).Children(func() {
				ui.Text(c, "Right click area")
			})
			contextmenu.New(c, zone, &open, []contextmenu.Item{
				{Label: "Active window", Checked: &checked},
				{Label: "Options", Divider: true, Children: []contextmenu.Item{
					{Label: "Keep in Dock"},
				}},
				{Label: "Hide", Divider: true, OnSelect: func() { hid = true }},
				{Label: "Quit", Destructive: true, OnSelect: func() { quit = true }},
			}, contextmenu.Top, contextmenu.AlignStart)
		})
	}, 640, 480)

	if open {
		t.Fatal("menu should start closed")
	}
	tt.RightClickAt(180, 200)
	tt.Advance(600 * time.Millisecond)
	if !open {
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
	if open {
		t.Fatal("selecting an item should close the menu")
	}
}

func TestNewAtPositionAndEscapeDismiss(t *testing.T) {
	open := true
	dismissed := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(20, 26, 36)).Children(func() {
			contextmenu.NewAt(c, &open, 240, 320, []contextmenu.Item{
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
	if open {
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
		open := true
		picked := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.RGB(24, 32, 44)).Children(func() {
				contextmenu.NewAt(c, &open, 200, 260, []contextmenu.Item{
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
		if !picked || open {
			t.Fatalf("expected submenu item activated and menu closed (picked=%v open=%v)", picked, open)
		}
	}
}

func TestHoverHighlightFollowsPointerImmediately(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(20, 26, 36)).Padding(40).Children(func() {
			zone := ui.Box(c).Size(360, 260).Background(ui.RGB(35, 44, 58)).Radius(12)
			contextmenu.New(c, zone, &open, []contextmenu.Item{
				{Label: "First Item"},
				{Label: "Second Item"},
				{Label: "Third Item"},
			}, contextmenu.Top, contextmenu.AlignStart, contextmenu.Solid(true))
		})
	}, 640, 480)
	tt.SetScale(1)

	tt.RightClickAt(200, 240)
	tt.Advance(600 * time.Millisecond)
	if !open {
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
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
