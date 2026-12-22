package tabs_test

import (
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/tabs"
)

// dockedBar is a page with one docked bar, its docked edge on the window's own
// edge and its sides inset, so that the wings it spreads along the border have
// room to show.
func dockedBar(side tabs.Side, selected *ui.Signal[int], opts ...tabs.Option) func() {
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(0, 24)).Children(func() {
			if side == tabs.Bottom {
				// A filler pushes the bar onto the window's bottom edge.
				ui.Box().Style(sty.Grow(1))
			}
			all := append([]tabs.Option{side, tabs.Name("Docked")}, opts...)
			tabs.New(selected, tabs.Labels("Overview", "Analytics", "Reports"), all...)
		})
	}
}

// pagePixel is the test page's color as the frame reads it.
var pagePixel = color.RGBA{R: page.R, G: page.G, B: page.B, A: page.A}

// rgb reads the pixel at a DIP position of the last frame.
func rgb(tt *ui.Tester, x, y float32) color.RGBA {
	return tt.Image().RGBAAt(int(x), int(y))
}

// shade reports how far two pixels are apart in their brightest channel, as a
// quick measure of "the same fill".
func shade(a, b color.RGBA) int {
	return max(absInt(int(a.R)-int(b.R)), absInt(int(a.G)-int(b.G)), absInt(int(a.B)-int(b.B)))
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// dockSamples returns the pixels a docked bar's fusion is read from: the tray
// just under the border, the corner on the border, the wing beside the bar, and
// the page past the wing's corner radius.
func dockSamples(tt *ui.Tester, side tabs.Side, b ui.Rect) (tray, corner, wing, past color.RGBA) {
	edge, depth := b.Y, float32(1)
	if side == tabs.Bottom {
		edge, depth = b.Y+b.H, -1
	}
	inside := edge + depth*2 // two DIPs in, clear of the edge's antialiasing
	return rgb(tt, b.X+8, inside), rgb(tt, b.X+1, inside),
		rgb(tt, b.X-2, inside), rgb(tt, b.X-4, edge+depth*20)
}

// TestFloatingBarKeepsItsRoundedCorners checks that nothing fuses when the bar
// is not docked: its corners are rounded, so the page shows through them, and
// nothing spreads beside it.
func TestFloatingBarKeepsItsRoundedCorners(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(dockedBar(tabs.Floating, selected, tabs.Solid(true)), 420, 120)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleTabList, "Docked")
	if !ok {
		t.Fatal("no tab list")
	}
	b := list.Bounds
	tray := rgb(tt, b.X+8, b.Y+1)
	corner := rgb(tt, b.X+1, b.Y+1)
	if d := shade(corner, tray); d < 8 {
		t.Errorf("a floating bar's corner reads %v, %d from the tray %v; want the page behind its rounded corner", corner, d, tray)
	}
	if beside := rgb(tt, b.X-4, b.Y+1); shade(beside, pagePixel) > 6 {
		t.Errorf("a floating bar spreads beside it: %v, %d off the page", beside, shade(beside, pagePixel))
	}
}

// TestDockedPaneBloomStopsAtTheBorder checks that a pressed docked bar's pane
// runs out at the border instead of blooming past it: the page above the bar
// stays the page, while the pane reaches the bar's own edge.
func TestDockedPaneBloomStopsAtTheBorder(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(30)).Children(func() {
			tabs.New(selected, tabs.Labels("Overview", "Analytics", "Reports"),
				tabs.Top, tabs.Solid(true), tabs.Name("Docked"))
		})
	}
	tt := ui.NewTester(view, 420, 140)
	tt.SetScale(1)
	tt.Advance(500 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleTabList, "Docked")
	if !ok {
		t.Fatal("no docked tab list")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no tab")
	}
	cx := tab.Bounds.X + tab.Bounds.W/2
	above := list.Bounds.Y - 2
	if c := rgb(tt, cx, above); shade(c, pagePixel) > 6 {
		t.Errorf("above the bar at rest the pane reads %v; want the page %v", c, page)
	}
	tt.Press(ui.Point{X: cx, Y: tab.Bounds.Y + tab.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	if c := rgb(tt, cx, above); shade(c, pagePixel) > 6 {
		t.Errorf("pressed, the pane blooms above the border too: %v, off the page %v", c, page)
	}
	// The bar grows inward from the border, so a press never lifts its docked
	// edge off the frame: the row just above it stays the page.
	if c := rgb(tt, cx, list.Bounds.Y-1); shade(c, pagePixel) > 6 {
		t.Errorf("pressed, the bar lifts off its border: %v just above it, off the page %v", c, page)
	}
	if r := rgb(tt, cx, list.Bounds.Y+1).R; r < 215 {
		t.Errorf("pressed, the pane reads %d at the border; want it to reach the bar's edge", r)
	}
	tt.Release(ui.Point{X: cx, Y: tab.Bounds.Y + tab.Bounds.H/2})
}

// TestDockedBarEndsAtAVerticalEdge checks the shape a docked bar wears: the
// corner on the border is square, so the bar's side runs straight up to the
// frame, and nothing of the bar spreads beside that side.
func TestDockedBarEndsAtAVerticalEdge(t *testing.T) {
	designs := []struct {
		name string
		opts []tabs.Option
	}{{"tray", []tabs.Option{tabs.Solid(true)}}, {"glass", nil}}
	for _, design := range designs {
		for _, side := range []tabs.Side{tabs.Top, tabs.Bottom} {
			t.Run(design.name+"/"+side.String(), func(t *testing.T) {
				// The middle tab is chosen, so the pane stays off the corners.
				selected := ui.NewSignal(1)
				tt := ui.NewTester(dockedBar(side, selected, design.opts...), 420, 120)
				tt.SetScale(1)
				tt.Advance(400 * time.Millisecond)
				list, ok := tt.AccessByRole(ui.RoleTabList, "Docked")
				if !ok {
					t.Fatal("no docked tab list")
				}
				b := list.Bounds
				edge, depth := b.Y, float32(1)
				if side == tabs.Bottom {
					edge, depth = b.Y+b.H, -1
				}
				at := func(x, y float32) color.RGBA { return rgb(tt, x, y) }
				// A DIP inside the side, on the border: the bar's own fill, where
				// a rounded corner would leave the page.
				corner := at(b.X+1, edge+depth)
				tray := at(b.X+8, edge+depth)
				if d := shade(corner, tray); d > 8 {
					t.Errorf("the corner on the border reads %v, %d off the bar %v; want it square", corner, d, tray)
				}
				// Beside the side: the page, so the side is a vertical edge
				// rather than a wing spreading along the border.
				beside := at(b.X-4, edge+depth)
				if d := shade(beside, pagePixel); d > 8 {
					t.Errorf("beside the bar the border reads %v, %d off the page %v; want nothing spread there", beside, d, page)
				}
			})
		}
	}
}
