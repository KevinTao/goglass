package tabs_test

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// TestPaneStretchesOnClick checks that clicking another tab deforms the pane
// for the whole slide, not only while a drag moves it.
func TestPaneStretchesOnClick(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	from, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	top := int(from.Bounds.Y + 2)
	bottom := int(from.Bounds.Y + 10)
	// A pane is brighter than the tray; the threshold leaves room for the
	// pressed highlight, which lightens both.
	runAt := func(y int) int {
		img := tt.Image()
		best, cur := 0, 0
		for x := 0; x < 420; x++ {
			if img.RGBAAt(x, y).R > 215 {
				cur++
				best = max(best, cur)
			} else {
				cur = 0
			}
		}
		return best
	}
	run := func() int {
		best := 0
		for y := top; y <= bottom; y++ {
			best = max(best, runAt(y))
		}
		return best
	}
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	stretched := 0
	for range 8 {
		tt.Advance(16 * time.Millisecond)
		stretched = max(stretched, run())
	}
	if float64(stretched) < float64(from.Bounds.W)*1.3 {
		t.Errorf("the pane's run is %d wide on a click; want more than %v, its tab's width", stretched, from.Bounds.W*1.3)
	}
}

// TestPaneLeansOnClick checks that the pane's outline leans along its way: the
// middle of its top edge and its bottom edge part, then meet again as it lands.
func TestPaneLeansOnClick(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	from, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	topY := int(from.Bounds.Y + 4)
	botY := int(from.Bounds.Y + 22)
	center := func(y int) (float32, bool) {
		img := tt.Image()
		lo, bestLo, bestHi := -1, -1, -1
		for x := 0; x < 420; x++ {
			// The pane of clear glass is the brightest thing on the frosted
			// bar, which stays well under this; on the stylesheet's tray the
			// pane is the only light run too.
			light := img.RGBAAt(x, y).R > 246
			if light && lo < 0 {
				lo = x
			} else if !light && lo >= 0 {
				if bestHi < 0 || x-lo > bestHi-bestLo {
					bestLo, bestHi = lo, x-1
				}
				lo = -1
			}
		}
		if lo >= 0 && (bestHi < 0 || 420-lo > bestHi-bestLo) {
			bestLo, bestHi = lo, 419
		}
		if bestLo < 0 {
			return 0, false
		}
		return float32(bestLo+bestHi) / 2, true
	}
	if top, a := center(topY); !a {
		t.Fatal("no pane at rest")
	} else if bot, b := center(botY); !b || math.Abs(float64(top-bot)) > 1 {
		t.Errorf("the pane leans at rest: top %v, bottom %v", top, bot)
	}
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	lean := float32(0)
	for range 8 {
		tt.Advance(16 * time.Millisecond)
		top, a := center(topY)
		bot, b := center(botY)
		if a && b {
			lean = max(lean, float32(math.Abs(float64(top-bot))))
		}
	}
	if lean < 1.5 {
		t.Errorf("the pane's edges part by %v at most; want a lean of more than 1.5 DIPs", lean)
	}
}

// TestGlowFollowsThePointer checks that the bar's highlight sits where the tab
// is pressed and follows the pointer as it is dragged across the bar.
func TestGlowFollowsThePointer(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	first, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	last, _ := tt.AccessByRole(ui.RoleTab, "Reports")
	barBounds := func() ui.Rect {
		a, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
		return a.Bounds
	}
	at := func(tab ui.Rect, bar ui.Rect) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(tab.X+tab.W/2), int(bar.Y+2))
		return img.Pix[i]
	}
	x, y := first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+first.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(200 * time.Millisecond)
	first, _ = tt.AccessByRole(ui.RoleTab, "Overview")
	last, _ = tt.AccessByRole(ui.RoleTab, "Reports")
	bar := barBounds()
	// The bar's glass is already bright in daylight, so the light at the
	// pointer shows as a small lift: anywhere brighter will do.
	if near, far := at(first.Bounds, bar), at(last.Bounds, bar); near <= far {
		t.Errorf("pressed at the left, the bar is %d there and %d at the right; want the light on the left", near, far)
	}
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + (last.Bounds.X+last.Bounds.W/2-x)*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	first, _ = tt.AccessByRole(ui.RoleTab, "Overview")
	last, _ = tt.AccessByRole(ui.RoleTab, "Reports")
	bar = barBounds()
	if near, far := at(last.Bounds, bar), at(first.Bounds, bar); near <= far {
		t.Errorf("dragged to the right, the bar is %d there and %d at the left; want the light on the right", near, far)
	}
	tt.Release(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: y})
}

// TestBarStaysPutOnADrag checks that the bar itself does not follow the
// pointer: only its pane does. The bar keeps its place while a tab is dragged,
// and is still there when the press is let go.
func TestBarStaysPutOnADrag(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	rest, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	tab, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	x, y := tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2
	restCenter := rest.Bounds.X + rest.Bounds.W/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 40*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	moved, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	movedCenter := moved.Bounds.X + moved.Bounds.W/2
	if math.Abs(float64(movedCenter-restCenter)) > 0.75 {
		t.Errorf("the bar's middle is at %v after a drag from %v; want it to stay", movedCenter, restCenter)
	}
	tt.Release(ui.Point{X: x + 40, Y: y})
	tt.Advance(700 * time.Millisecond)
	settled, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if math.Abs(float64(settled.Bounds.X+settled.Bounds.W/2-restCenter)) > 0.75 {
		t.Errorf("the bar settled at %v; want its place %v", settled.Bounds.X+settled.Bounds.W/2, restCenter)
	}
}

// TestPaneBloomsPastTheBar checks the pane's size: at rest it is the tab's own
// size and lies inside the tray, and only a press blooms it a few DIPs past the
// tray's edge. Let go, it settles back inside.
func TestPaneBloomsPastTheBar(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(500 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
	if !ok {
		t.Fatal("no tab list")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no tab")
	}
	at := func(x, y int) uint8 {
		return tt.Image().RGBAAt(x, y).R
	}
	cx := int(tab.Bounds.X + tab.Bounds.W/2)
	cy := int(tab.Bounds.Y + tab.Bounds.H/2)
	above, left := int(list.Bounds.Y)-2, int(list.Bounds.X)-2
	// At rest the pane is inside the tray, so the page shows past its edge.
	if r := at(cx, above); r > page.R+8 {
		t.Errorf("above the bar at rest the pane reads %d; want the page %d", r, page.R)
	}
	if r := at(left, cy); r > page.R+8 {
		t.Errorf("left of the bar at rest the pane reads %d; want the page %d", r, page.R)
	}
	// Held down, it blooms past the tray on every side after a short delay;
	// a quick tap does not grow it at once.
	tt.Press(ui.Point{X: float32(cx), Y: float32(cy)}, 0)
	tt.Advance(20 * time.Millisecond)
	if r := at(cx, above); r > page.R+8 {
		t.Errorf("20ms into the press the pane already reads %d above the bar; want the page %d until the bloom starts", r, page.R)
	}
	tt.Advance(280 * time.Millisecond)
	if r := at(cx, above); r <= page.R+8 {
		t.Errorf("above the pressed bar the pane reads %d; want it brighter than the page %d", r, page.R)
	}
	if r := at(left, cy); r <= page.R+8 {
		t.Errorf("left of the pressed bar the pane reads %d; want it brighter than the page %d", r, page.R)
	}
	// Let go: it shrinks back inside.
	tt.Release(ui.Point{X: float32(cx), Y: float32(cy)})
	tt.Advance(700 * time.Millisecond)
	if r := at(cx, above); r > page.R+8 {
		t.Errorf("after the press the pane still reads %d above the bar; want the page %d", r, page.R)
	}
}

// TestPaneFollowsThePointer checks that the pane, unlike the bar, follows the
// pointer while a press is dragged, and stretches on its way.
func TestPaneFollowsThePointer(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	from, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	to, _ := tt.AccessByRole(ui.RoleTab, "Analytics")
	y := int(from.Bounds.Y + 1)
	base := tt.Image().RGBAAt(int(from.Bounds.X+from.Bounds.W/2), y)
	run := func() (lo, hi int) {
		lo, hi = -1, -1
		img := tt.Image()
		start := -1
		for x := 0; x < 420; x++ {
			c := img.RGBAAt(x, y)
			// Exclude the slightly darker glass of the unselected track.
			if abs8(c.R, base.R) < 6 && abs8(c.G, base.G) < 6 && abs8(c.B, base.B) < 6 {
				if start < 0 {
					start = x
				}
			} else if start >= 0 {
				if hi < 0 || x-start > hi-lo {
					lo, hi = start, x-1
				}
				start = -1
			}
		}
		if start >= 0 && (hi < 0 || 420-start > hi-lo) {
			lo, hi = start, 419
		}
		return lo, hi
	}
	lo, hi := run()
	if lo < 0 {
		t.Fatal("no pane at rest")
	}
	baseCenter := (lo + hi) / 2
	tt.Press(ui.Point{X: from.Bounds.X + from.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	bloomLo, bloomHi := run()
	if bloomLo < 0 {
		t.Fatal("no pane after the press")
	}
	heldWidth := bloomHi - bloomLo + 1
	tt.MoveTo(ui.Point{X: to.Bounds.X + to.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2})
	moved, widened := baseCenter, heldWidth
	for range 8 {
		tt.Advance(16 * time.Millisecond)
		if l, h := run(); l >= 0 {
			moved = (l + h) / 2
			widened = max(widened, h-l+1)
		}
	}
	if want := baseCenter + int((to.Bounds.X+to.Bounds.W/2-float32(baseCenter))/2); moved < want {
		t.Errorf("the pane's middle is at %d after dragging to %v; want it past %d", moved, to.Bounds.X+to.Bounds.W/2, want)
	}
	if widened <= heldWidth+3 {
		t.Errorf("the pane is %d wide at its most stretched, was %d held; want it to deform with the pointer", widened, heldWidth)
	}
	tt.Release(ui.Point{X: to.Bounds.X + to.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2})
}

// TestKeyboardChoiceDoesNotBloomThePane checks that the keys move the pane
// without the press's growth: the bloom belongs to the pointer being held down,
// not to the choice itself.
func TestKeyboardChoiceDoesNotBloomThePane(t *testing.T) {
	area := func(choose func(*ui.Tester)) int {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(bar(selected), 420, 100)
		tt.SetScale(1)
		tt.Advance(500 * time.Millisecond)
		list, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
		if !ok {
			t.Fatal("no tab list")
		}
		choose(tt)
		tt.Advance(64 * time.Millisecond)
		img := tt.Image()
		n := 0
		for y := int(list.Bounds.Y) - 8; y < int(list.Bounds.Y+list.Bounds.H)+8; y++ {
			for x := int(list.Bounds.X) - 8; x < int(list.Bounds.X+list.Bounds.W)+8; x++ {
				if img.RGBAAt(x, y).R > 215 {
					n++
				}
			}
		}
		return n
	}
	focused := area(func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) })
	chosen := area(func(tt *ui.Tester) {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
	})
	if chosen > focused+focused/10 {
		t.Errorf("the pane covers %d bright pixels under the keys' choice, %d when only focused; want no bloom", chosen, focused)
	}
}

// TestLiftedLensRefractsElementsBelow checks that pressing and blooming a Lens
// tab pane lifts it into an overlay above the tabs and sibling elements so it
// actually refracts a sibling element placed directly below the bar.
func TestLiftedLensRefractsElementsBelow(t *testing.T) {
	selected := ui.NewSignal(0)
	face := func(theme.Theme) (ui.Material, ui.Material) {
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, SoftwareLens: true,
		}, liquid.Material{
			Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, SoftwareLens: true,
		}
	}
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(240, 240, 240)), sty.Padding(20), sty.Gap(2)).Children(func() {
			tabs.New(selected, tabs.Labels("Overview", "Analytics", "Reports"), tabs.LiquidWith(face))
			// A vivid red bar sitting immediately below the tabs, within the
			// 6 DIP bloom overhang of the pressed lens.
			ui.Box().Style(sty.Width(320), sty.Height(24), sty.Background(sty.RGB(220, 20, 20)))
		})
	}
	tt := ui.NewTester(view, 420, 120)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)

	list, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
	if !ok {
		t.Fatal("no tab list")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no tab")
	}

	// Sample the red sibling strip directly below the first tab before press.
	sampleX := int(tab.Bounds.X + tab.Bounds.W/2)
	sampleY := int(list.Bounds.Y + list.Bounds.H + 3)
	before := tt.Image().RGBAAt(sampleX, sampleY)
	if before.R < 200 || before.G > 40 {
		t.Fatalf("expected vivid red sibling below tab at (%d,%d), got %v", sampleX, sampleY, before)
	}

	// Hold down on the first tab until the lens blooms over the red strip.
	tt.Press(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	after := tt.Image().RGBAAt(sampleX, sampleY)
	if after == before {
		t.Errorf("sibling below the bloomed lens at (%d,%d) stayed %v; want lifted lens refraction over it", sampleX, sampleY, after)
	}
	tt.Release(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
}
