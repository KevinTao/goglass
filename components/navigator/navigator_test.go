package navigator_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/navigator"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// page is the backdrop the pixel tests draw on, in daylight.
var page = sty.RGB(200, 210, 220)

// names are the modules the tests navigate, in order.
var names = []string{"总览", "报表", "设置", "Audit", "帮助"}

// modules are the five modules the tests navigate.
func modules(c *ui.Context) []navigator.Item {
	bodies := []string{"All systems go.", "Weekly numbers.", "Preferences.", "Recent events.", "Ask us anything."}
	items := make([]navigator.Item, 0, len(names))
	for i, name := range names {
		body := bodies[i]
		items = append(items, navigator.Item{
			Label: name,
			Body:  func() { ui.Text(body) },
		})
	}
	return items
}

// view is a page with one navigator on it, 20 DIPs in from the window's edges.
func view(selected *ui.Signal[int], opts ...navigator.Option) func() {
	return func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			navigator.New(selected, modules(c), opts...).Style(sty.Grow(1))
		})
	}
}

// tab returns the accessible tab of the module named name.
func tab(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("no tab %q: %v", name, tt.Texts())
	}
	return a
}

// click clicks the middle of the tab of the module named name.
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a := tab(t, tt, name)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
}

// paneGap is the room between two panes.
const paneGap = 10

// list returns the accessible tab list of the navigator, whose box is the room
// the panes share.
func list(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTabList, "Modules")
	if !ok || a.Bounds.W <= 0 {
		t.Fatalf("no navigator: %v", tt.Texts())
	}
	return a.Bounds
}

// spans returns each module's pane width, read from the tabs' left edges: a tab
// stands at the start of its pane, so the next tab's edge and the gap give the
// width, and the last pane ends at the list's right edge.
func spans(t *testing.T, tt *ui.Tester) []float32 {
	t.Helper()
	box := list(t, tt)
	right := box.X + box.W
	widths := make([]float32, len(names))
	for i, name := range names {
		left := tab(t, tt, name).Bounds.X
		if i+1 < len(names) {
			widths[i] = tab(t, tt, names[i+1]).Bounds.X - left - paneGap
		} else {
			widths[i] = right - left
		}
	}
	return widths
}

// heights returns each module's pane height, read from the tabs' top edges, as
// spans reads their widths.
func heights(t *testing.T, tt *ui.Tester) []float32 {
	t.Helper()
	box := list(t, tt)
	bottom := box.Y + box.H
	tall := make([]float32, len(names))
	for i, name := range names {
		top := tab(t, tt, name).Bounds.Y
		if i+1 < len(names) {
			tall[i] = tab(t, tt, names[i+1]).Bounds.Y - top - paneGap
		} else {
			tall[i] = bottom - top
		}
	}
	return tall
}

func within(got, want, slack float32) bool {
	return math.Abs(float64(got-want)) <= float64(slack)
}

func TestTheFirstModuleIsOpen(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.Advance(700 * time.Millisecond)

	first := tab(t, tt, "总览")
	if !first.Selected {
		t.Errorf("the first module reads as %+v; want it open", first)
	}
	if !slices.Contains(first.Controls, "总览") {
		t.Errorf("the tab controls %v; want the panel it opens", first.Controls)
	}

	widths := spans(t, tt)
	if widths[0] < 400 {
		t.Errorf("the open module is %v wide; want the room's share, over 400", widths[0])
	}
	total := widths[0]
	for i := 1; i < len(widths); i++ {
		if !within(widths[i], 64, 0.5) {
			t.Errorf("%s is %v wide closed; want a 64 DIP spine", names[i], widths[i])
		}
		if tab(t, tt, names[i]).Selected {
			t.Errorf("%s reads as open too", names[i])
		}
		total += widths[i]
	}
	total += paneGap * float32(len(names)-1)
	if !within(total, 860, 0.5) {
		t.Errorf("the panes and their gaps cover %v; want the navigator's 860", total)
	}

	// What the open module shows is read, and a closed one is not.
	if p, ok := tt.AccessByRole(ui.RoleTabPanel, "总览"); !ok || p.Bounds.W <= 0 {
		t.Errorf("the open panel reads as %+v, found %v; want it read", p, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "报表"); ok {
		t.Error("a closed panel is read")
	}
}

func TestAClickOpensAnother(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.Advance(700 * time.Millisecond)

	click(t, tt, "报表")
	tt.Advance(700 * time.Millisecond)

	if selected.Peek() != 1 {
		t.Errorf("the click chose %d; want 1", selected.Peek())
	}
	if !tab(t, tt, "报表").Selected {
		t.Error("报表 does not read as open")
	}
	widths := spans(t, tt)
	if !within(widths[0], 64, 0.5) {
		t.Errorf("总览 is %v wide after the click; want it folded to its spine", widths[0])
	}
	if widths[1] < 400 {
		t.Errorf("报表 is %v wide; want the open pane", widths[1])
	}
}

func TestTheArrowsChoose(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.Advance(700 * time.Millisecond)

	tt.Key(0, ui.KeyTab)
	tt.Advance(400 * time.Millisecond)
	tt.Key(0, ui.KeyRight)
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 1 {
		t.Errorf("Right chose %d; want 1", selected.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 4 {
		t.Errorf("End chose %d; want the last, 4", selected.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 0 {
		t.Errorf("Home chose %d; want the first, 0", selected.Peek())
	}
}

// TestTheWidthsTrade checks the panes never leave a gap in the navigator on the
// way to another choice: their widths and the gaps always fill its room.
func TestTheWidthsTrade(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.Advance(700 * time.Millisecond)

	before := spans(t, tt)[1]
	click(t, tt, "报表")
	mid := false
	for range 6 {
		tt.Advance(40 * time.Millisecond)
		if box := list(t, tt); !within(box.W, 860, 0.5) {
			t.Fatalf("on the way the list covers %v; want the navigator's 860", box.W)
		}
		widths := spans(t, tt)
		// The choice is on its way: the pane arriving is wider than a spine
		// and narrower than the open pane, the one leaving the other way.
		if widths[1] > 64 && widths[1] < 700 && widths[0] > 64 && widths[0] < 700 {
			mid = true
		}
		total := paneGap * float32(len(names)-1)
		for _, w := range widths {
			total += w
		}
		if !within(total, 860, 0.5) {
			t.Fatalf("on the way the panes and gaps cover %v; want 860", total)
		}
	}
	tt.Advance(700 * time.Millisecond)
	if !mid {
		t.Error("the panes went from one place to the other without a frame in between")
	}
	if widths := spans(t, tt); !within(widths[0], 64, 0.5) {
		t.Errorf("总览 settled %v wide; want its 64 DIP spine", widths[0])
	} else if widths[1] <= before {
		t.Errorf("报表 is %v wide; want it grown from its spine %v", widths[1], before)
	}
}

// TestAModuleWithoutABodyCannotOpen checks that a module with nothing to show
// is disabled, and that the choice starts on one that opens.
func TestAModuleWithoutABodyCannotOpen(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			navigator.New(selected, []navigator.Item{
				{Label: "Broken"},
				{Label: "报表", Body: func() { ui.Text("Weekly numbers.") }},
			}).Style(sty.Grow(1))
		})
	}, 700, 480)
	tt.Advance(400 * time.Millisecond)

	if selected.Peek() != 1 {
		t.Errorf("the choice is %d; want the first module that opens, 1", selected.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Broken"); !ok || !a.Disabled {
		t.Errorf("Broken reads as %+v; want it disabled", a)
	}
}

// TestNarrowKeepsTheIcons checks that a navigator with less room narrows its
// spines, its names gone and its icons kept.
func TestNarrowKeepsTheIcons(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 640, 480)
	tt.Advance(700 * time.Millisecond)

	if w := tab(t, tt, "报表").Bounds.W; !within(w, 56, 0.5) {
		t.Errorf("the closed spine is %v wide; want the narrow 56", w)
	}
	if widths := spans(t, tt); widths[0] < 300 {
		t.Errorf("the open module is %v wide in a 640 DIP window", widths[0])
	}
}

// TestStackedStandsThePanesUp checks that a navigator with little width stands
// its panes in a column, the open one taller and every pane as wide as the
// rest.
func TestStackedStandsThePanesUp(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 460, 600)
	tt.Advance(700 * time.Millisecond)

	open, closed := tab(t, tt, "总览"), tab(t, tt, "报表")
	if !within(open.Bounds.X, closed.Bounds.X, 0.5) {
		t.Errorf("the panes start at %v and %v; want them in one column", open.Bounds.X, closed.Bounds.X)
	}
	if !within(open.Bounds.W, closed.Bounds.W, 0.5) {
		t.Errorf("the panes are %v and %v wide; want one width", open.Bounds.W, closed.Bounds.W)
	}
	tall := heights(t, tt)
	if tall[0] <= tall[1]*2 {
		t.Errorf("the open pane is %v tall beside a closed %v; want it open", tall[0], tall[1])
	}

	click(t, tt, "报表")
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 1 {
		t.Errorf("the click chose %d; want 1", selected.Peek())
	}
	if tall := heights(t, tt); tall[1] <= tall[0] {
		t.Errorf("报表 is %v tall and 总览 %v; want the choice to stand up in the column", tall[1], tall[0])
	}
}

// TestFaces checks that the navigator draws and opens on each of its faces.
func TestFaces(t *testing.T) {
	for _, tt := range []struct {
		name string
		opts []navigator.Option
	}{
		{"solid", nil},
		{"liquid", []navigator.Option{navigator.Liquid(true)}},
		{"lens", []navigator.Option{navigator.Lens(true)}},
		{"custom", []navigator.Option{navigator.LiquidWith(liquid.Material{Style: liquid.Clear})}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			view := ui.NewTester(view(selected, tt.opts...), 900, 480)
			view.Advance(700 * time.Millisecond)
			if view.Image() == nil {
				t.Fatal("nothing drew")
			}
			click(t, view, "报表")
			view.Advance(700 * time.Millisecond)
			if selected.Peek() != 1 {
				t.Errorf("%s: the click chose %d; want 1", tt.name, selected.Peek())
			}
		})
	}
}

// TestReduceMotion checks that the widths go to their places at once when the
// desktop asks for less motion, and that a module still opens.
func TestReduceMotion(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "报表")
	tt.Advance(32 * time.Millisecond)
	if selected.Peek() != 1 {
		t.Errorf("the click chose %d; want 1", selected.Peek())
	}
	if widths := spans(t, tt); widths[1] < 400 {
		t.Errorf("报表 is %v wide a frame after the click; want it open at once", widths[1])
	}
}

// TestOnChange checks that OnChange and Changed report the module opened.
func TestOnChange(t *testing.T) {
	selected, changes := ui.NewSignal(0), 0
	reported := false
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			nav := navigator.New(selected, modules(c), navigator.OnChange(func(i int) {
				changes++
				if i != 1 {
					t.Errorf("OnChange reported %d; want 1", i)
				}
			}))
			nav.Style(sty.Grow(1))
			nav.OnChange(func() { reported = true })
		})
	}, 900, 480)
	tt.Advance(700 * time.Millisecond)

	click(t, tt, "报表")
	tt.Advance(200 * time.Millisecond)
	if changes != 1 {
		t.Errorf("OnChange ran %d times; want once", changes)
	}
	if !reported {
		t.Error("Changed did not report the module opened")
	}
}

// TestTheSpinesAreGlass checks the panes' face: the card's fill over the page,
// with its hairline outside the edge, and the page showing in the gaps between
// the panes.
func TestTheSpinesAreGlass(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.SetScale(1)
	tt.Advance(700 * time.Millisecond)
	img := tt.Image()

	at := func(x, y int) (uint8, uint8, uint8) {
		i := img.PixOffset(x, y)
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// The open pane, clear of its type: the card fill over the page.
	token := theme.Light().Card
	a := float64(token.A) / 255
	r, g, b := at(600, 380)
	for i, got := range []uint8{r, g, b} {
		want := a*float64([]uint8{token.R, token.G, token.B}[i]) + (1-a)*float64([]uint8{page.R, page.G, page.B}[i])
		if math.Abs(float64(got)-want) > 4 {
			t.Errorf("pane channel %d = %d; want %.0f", i, got, want)
		}
	}
	// A closed spine reads as the same glass.
	if r, _, _ := at(830, 380); r == 0 {
		t.Error("the closed spine drew nothing")
	}
	// The gap between the first pane and the second lets the page show again.
	if r, g, b = at(737, 380); math.Abs(float64(r)-float64(page.R)) > 8 ||
		math.Abs(float64(g)-float64(page.G)) > 8 || math.Abs(float64(b)-float64(page.B)) > 8 {
		t.Errorf("the gap reads %d,%d,%d; want the page %v", r, g, b, page)
	}
}

// TestSmall checks the tight size: 56 DIP spines and a 360 DIP navigator when
// the view gives it no height of its own.
func TestSmall(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			navigator.New(selected, modules(c), navigator.Small(true))
		})
	}, 900, 480)
	tt.Advance(700 * time.Millisecond)

	if h := tab(t, tt, "总览").Bounds.H; !within(h, 360, 0.5) {
		t.Errorf("the navigator is %v tall; want its 360 DIP height", h)
	}
	if w := tab(t, tt, "报表").Bounds.W; !within(w, 56, 0.5) {
		t.Errorf("a closed spine is %v wide; want the small 56", w)
	}
}

// TestFillsItsRow checks a navigator the view gives no width of its own: it fills
// the row it is in, and still opens a module.
func TestUnsizedWidth(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20), sty.Align(sty.Start)).Children(func() {
			navigator.New(selected, modules(c))
		})
	}, 900, 520)
	tt.Advance(700 * time.Millisecond)

	if box := list(t, tt); !within(box.W, 860, 0.5) {
		t.Errorf("an unsized navigator is %v wide; want the row's 860", box.W)
	}
	click(t, tt, "报表")
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 1 {
		t.Errorf("the click chose %d; want 1", selected.Peek())
	}
}

// viewN is a page with a navigator of n modules, named 模块1 to 模块n.
func viewN(selected *ui.Signal[int], n int, opts ...navigator.Option) func() {
	return func() {
		items := make([]navigator.Item, n)
		for i := range items {
			name := fmt.Sprintf("模块%d", i+1)
			items[i] = navigator.Item{Label: name, Body: func() { ui.Text(name) }}
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			navigator.New(selected, items, opts...).Style(sty.Grow(1))
		})
	}
}

// TestManyModulesStack checks that a navigator with more modules than its room
// holds lays its spines down in a deck: the panes fill the row exactly, the
// open one keeps room for its content, and it stays above the deck, where a
// click on its right edge is its own.
func TestManyModulesStack(t *testing.T) {
	const n = 12
	selected := ui.NewSignal(0)
	tt := ui.NewTester(viewN(selected, n), 900, 480)
	tt.SetScale(1)
	tt.Advance(700 * time.Millisecond)

	box := list(t, tt)
	if !within(box.W, 860, 0.5) {
		t.Fatalf("the navigator is %v wide; want 860", box.W)
	}
	target := clampF(0.40*box.W, 280, 440)
	step := (box.W - 64 - 10 - target) / float32(n-1)
	openW := box.W - 10 - float32(n-2)*step - 64

	first, second := tab(t, tt, "模块1").Bounds, tab(t, tt, "模块2").Bounds
	if d := second.X - first.X; !within(d, openW+10, 0.7) {
		t.Fatalf("the second spine starts %v after the first; want the open pane and a gap, %v", d, openW+10)
	}
	prev := second.X
	for i := 3; i <= n; i++ {
		x := tab(t, tt, fmt.Sprintf("模块%d", i)).Bounds.X
		if d := x - prev; !within(d, step, 0.7) {
			t.Fatalf("spine %d starts %v after its neighbour; want %v", i, d, step)
		}
		prev = x
	}
	last := tab(t, tt, fmt.Sprintf("模块%d", n)).Bounds
	if !within(last.X+last.W, box.X+box.W, 0.7) {
		t.Errorf("the deck ends at %v; want the navigator's %v", last.X+last.W, box.X+box.W)
	}
	if openW < 64+target-40 {
		t.Errorf("the open pane is %v wide; want about %v for its content", openW, 64+target)
	}

	tt.ClickAt(ui.Point{X: first.X + openW - 6, Y: 240})
	tt.Advance(300 * time.Millisecond)
	if selected.Peek() != 0 {
		t.Errorf("a click on the open pane's right edge chose %d; want it to stay 0", selected.Peek())
	}

	// A spine under the deck is its left strip, and opens from there.
	eighth := tab(t, tt, "模块8").Bounds
	tt.ClickAt(ui.Point{X: eighth.X + 20, Y: 240})
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != 7 {
		t.Errorf("a click on the eighth spine chose %d; want 7", selected.Peek())
	}
	if box := list(t, tt); !within(box.W, 860, 0.5) {
		t.Errorf("the navigator is %v wide after the choice; want 860", box.W)
	}
	last = tab(t, tt, fmt.Sprintf("模块%d", n)).Bounds
	if !within(last.X+last.W, 880, 0.7) {
		t.Errorf("the deck ends at %v; want 880", last.X+last.W)
	}

	// The deck fills the row with the open pane at the end of it too: its panel
	// ends on the navigator's edge, and keeps room for its content.
	name := fmt.Sprintf("模块%d", n)
	tt.ClickAt(ui.Point{X: last.X + 20, Y: 240})
	tt.Advance(700 * time.Millisecond)
	if selected.Peek() != n-1 {
		t.Fatalf("a click on the last spine chose %d; want %d", selected.Peek(), n-1)
	}
	panel, ok := tt.AccessByRole(ui.RoleTabPanel, name)
	if !ok {
		t.Fatalf("the last panel is not read")
	}
	if !within(panel.Bounds.X+panel.Bounds.W, box.X+box.W, 0.7) {
		t.Errorf("with the last open the panel ends at %v; want %v",
			panel.Bounds.X+panel.Bounds.W, box.X+box.W)
	}
	if panel.Bounds.W < 280 {
		t.Errorf("with the last open its content is %v wide; want room for it", panel.Bounds.W)
	}
}

// TestStackOption checks a navigator asked to stack with room to spare: the
// spines lie closer than their gaps, and the panes still fill the row.
func TestStackOption(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected, navigator.Stack(true)), 900, 480)
	tt.Advance(700 * time.Millisecond)

	first := tab(t, tt, "总览").Bounds
	openW := float32(860 - 10 - 3*48 - 64)
	second := tab(t, tt, "报表").Bounds
	if d := second.X - first.X; !within(d, openW+10, 0.7) {
		t.Errorf("the second spine starts %v after the first; want the open pane and a gap, %v", d, openW+10)
	}
	third := tab(t, tt, "设置").Bounds
	if step := third.X - second.X; !within(step, 48, 0.7) {
		t.Errorf("the third spine starts %v after the second; want 48", step)
	}
	last := tab(t, tt, "帮助").Bounds
	if !within(last.X+last.W, 880, 0.7) {
		t.Errorf("the panes end at %v; want 880", last.X+last.W)
	}
}

// clampF limits v to the range lo through hi, as the navigator's own does.
func clampF(v, lo, hi float32) float32 { return max(lo, min(v, hi)) }

// TestKeyboardFocusRingsThePane checks the keyboard's mark: a line inside the
// open pane, not a ring round the spine, which would run down the card as a
// pair of vertical lines, and none at all after a pointer's choice.
func TestKeyboardFocusRingsThePane(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 900, 480)
	tt.SetScale(1)
	tt.Advance(700 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	tt.Advance(400 * time.Millisecond)

	img := tt.Image()
	lum := func(x, y int) int {
		r, _, _, _ := img.At(x, y).RGBA()
		return int(r >> 8)
	}
	box := list(t, tt)
	inner, fill := lum(int(box.X)+4, 240), lum(int(box.X)+300, 240)
	if fill-inner < 40 {
		t.Errorf("the keyboard's mark reads %d over a fill of %d; want a line inside the pane", inner, fill)
	}
	if edge := lum(int(box.X)+64, 240); edge < fill-20 {
		t.Errorf("a line reads %d at the spine's edge; want the pane's fill, %d", edge, fill)
	}

	// A pointer's choice leaves no mark.
	click(t, tt, "报表")
	tt.Advance(700 * time.Millisecond)
	img = tt.Image()
	box = list(t, tt)
	if got, fill := lum(int(box.X)+4, 240), lum(int(box.X)+300, 240); got < fill-20 {
		t.Errorf("the pointer left a mark, %d over a fill of %d", got, fill)
	}
}

// TestLazyAndHeight checks that Lazy(true) skips building closed modules' Body
// and Height(h) overrides the default navigator height.
func TestLazyAndHeight(t *testing.T) {
	selected := ui.NewSignal(0)
	built := [2]int{}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			navigator.New(selected, []navigator.Item{
				{Label: "One", Body: func() { built[0]++; ui.Text("Body One") }},
				{Label: "Two", Body: func() { built[1]++; ui.Text("Body Two") }},
			}, navigator.Lazy(true), navigator.Height(300))
		})
	}, 800, 400)
	tt.Advance(300 * time.Millisecond)
	if built[0] == 0 {
		t.Error("open module Body was not built")
	}
	if built[1] != 0 {
		t.Errorf("closed module Body was built %d times under Lazy(true); want 0", built[1])
	}
	if h := tab(t, tt, "One").Bounds.H; !within(h, 300, 0.5) {
		t.Errorf("navigator height is %v; want 300", h)
	}
}
