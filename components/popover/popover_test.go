package popover_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popover"
)

func TestOpenAndDismiss(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			btn := button.New(c, "Details", button.Outline)
			if btn.Clicked() {
				open = !open
			}
			popover.New(c, btn.Element, &open, func() {
				ui.Text(c, "Popover body content")
			}, popover.Title("Details"), popover.Width(240))
		})
	}, 400, 260)

	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open || !tt.HasText("Popover body content") {
		t.Fatalf("popover did not open: open=%v texts=%v", open, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if open {
		t.Error("Escape did not dismiss popover")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []popover.Option
	}{
		{"solid", []popover.Option{popover.Lens(true), popover.Solid(true)}},
		{"liquid", []popover.Option{popover.Liquid(true)}},
		{"lens", []popover.Option{popover.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					btn := button.New(c, "Open", button.Outline)
					popover.New(c, btn.Element, &open, func() {
						ui.Text(c, "Hello")
					}, append([]popover.Option{popover.Width(180)}, tc.opts...)...)
				})
			}, 300, 200)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s popover drew nothing", tc.name)
			}
		})
	}
}

func TestPlacementUsesBothAnchorAxes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		side    popover.Placement
		matches func(anchor, panel ui.Rect) bool
	}{
		{"bottom start", popover.BottomStart, func(a, p ui.Rect) bool { return p.X == a.X && p.Y > a.Y+a.H }},
		{"bottom end", popover.BottomEnd, func(a, p ui.Rect) bool { return p.X+p.W == a.X+a.W && p.Y > a.Y+a.H }},
		{"top start", popover.TopStart, func(a, p ui.Rect) bool { return p.X == a.X && p.Y+p.H < a.Y }},
		{"top end", popover.TopEnd, func(a, p ui.Rect) bool { return p.X+p.W == a.X+a.W && p.Y+p.H < a.Y }},
		{"right start", popover.RightStart, func(a, p ui.Rect) bool { return p.X > a.X+a.W && p.Y == a.Y }},
		{"left start", popover.LeftStart, func(a, p ui.Rect) bool { return p.X+p.W < a.X && p.Y == a.Y }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(140, 200, 0, 200).Children(func() {
					anchor := button.New(c, "Anchor").Width(100)
					popover.New(c, anchor, &open, nil, tc.side, popover.Width(180), popover.Title("Preview"))
				})
			}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Anchor")
			panel, panelOK := tt.AccessByRole(ui.RolePopup, "Preview")
			if !anchorOK || !panelOK || !tc.matches(anchor.Bounds, panel.Bounds) {
				t.Fatalf("wrong panel position: anchor=%v panel=%v", anchor.Bounds, panel.Bounds)
			}
		})
	}
}
