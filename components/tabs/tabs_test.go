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

// page is the backdrop the pixel tests draw on, in daylight.
var page = sty.RGB(200, 210, 220)

// bar is a view with one tab bar of three tabs, for the tests to reach.
func bar(selected *ui.Signal[int], opts ...tabs.Option) func() {
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			tabs.New(selected, []tabs.Item{
				{Label: "Overview"},
				{Label: "Analytics"},
				{Label: "Reports"},
			}, opts...)
		})
	}
}

func TestClickChoosesATab(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 {
		t.Errorf("clicking Analytics chose tab %d", selected.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Analytics"); !ok || !a.Selected {
		t.Errorf("Analytics reads as %+v, found %v; want it selected", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Overview"); !ok || a.Selected {
		t.Errorf("Overview reads as %+v, found %v; want it not selected", a, ok)
	}
}

func TestChangedAndOnChange(t *testing.T) {
	selected, changes, last, reported := ui.NewSignal(0), 0, -1, false
	view := func() {
		t := tabs.New(selected, []tabs.Item{{Label: "One"}, {Label: "Two"}},
			tabs.OnChange(func(i int) { changes++; last = i }))
		t.OnChange(func() { reported = true })
	}
	tt := ui.NewTester(view, 320, 100)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 {
		t.Fatalf("selected = %d; want 1", selected.Peek())
	}
	if changes != 1 || last != 1 {
		t.Errorf("OnChange ran %d times, last %d; want once with 1", changes, last)
	}
	if !reported {
		t.Error("Changed did not report the choice")
	}
}

func TestKeyboard(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.Key(0, ui.KeyTab)
	if selected.Peek() != 0 {
		t.Fatalf("Tab alone chose %d", selected.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 1 {
		t.Errorf("Right chose %d; want 1", selected.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != 2 {
		t.Errorf("End chose %d; want 2", selected.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if selected.Peek() != 0 {
		t.Errorf("Home chose %d; want 0", selected.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Peek() != 2 {
		t.Errorf("Left from the first chose %d; want the last, 2", selected.Peek())
	}
}

func TestDisabledTab(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			tabs.New(selected, []tabs.Item{
				{Label: "Overview"},
				{Label: "Settings", Disabled: true},
			})
		})
	}
	tt := ui.NewTester(view, 420, 100)
	if a, ok := tt.AccessByRole(ui.RoleTab, "Settings"); !ok || !a.Disabled {
		t.Errorf("the disabled tab reads as %+v, found %v", a, ok)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 0 {
		t.Errorf("a disabled tab was chosen: %d", selected.Peek())
	}
	// And the keys step past it, round to the first.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 0 {
		t.Errorf("Right chose the disabled tab: %d", selected.Peek())
	}
}

func TestSizes(t *testing.T) {
	for _, tc := range []struct {
		size tabs.Size
		want float32
	}{{tabs.SM, 28}, {tabs.MD, 32}, {tabs.LG, 36}} {
		selected := ui.NewSignal(0)
		view := func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				tabs.New(selected, tabs.Labels("One", "Two"), tc.size, tabs.Name(tc.size.String()))
			})
		}
		tt := ui.NewTester(view, 320, 100)
		a, ok := tt.AccessByRole(ui.RoleTabList, tc.size.String())
		if !ok {
			t.Fatalf("%v: no tab list", tc.size)
		}
		if math.Abs(float64(a.Bounds.H-tc.want)) > 0.01 {
			t.Errorf("%v: bar is %v tall; want %v", tc.size, a.Bounds.H, tc.want)
		}
		if tab, ok := tt.AccessByRole(ui.RoleTab, "One"); !ok || math.Abs(float64(tab.Bounds.H-(tc.want-6))) > 0.01 {
			t.Errorf("%v: tab is %v tall; want the tray's height less its 3 DIP padding", tc.size, tab.Bounds.H)
		}
	}
}

func TestIconTab(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			tabs.New(selected, []tabs.Item{
				{Label: "Overview", Leading: ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/></svg>`))},
				{Name: "Settings", Leading: ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/></svg>`))},
			})
		})
	}
	tt := ui.NewTester(view, 320, 100)
	if tt.Image() == nil {
		t.Fatal("nothing drawn")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Overview"); !ok {
		t.Error("an icon tab has no accessible name")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Settings"); !ok {
		t.Error("an icon-only tab has no accessible name")
	}
}

func TestAccessibleTabList(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	a, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
	if !ok {
		t.Fatal("no tab list named Sections")
	}
	if a.Bounds.W <= 0 || a.Bounds.H <= 0 {
		t.Errorf("the tab list has no box: %+v", a.Bounds)
	}
	for _, label := range []string{"Overview", "Analytics", "Reports"} {
		if _, ok := tt.AccessByRole(ui.RoleTab, label); !ok {
			t.Errorf("no tab named %q", label)
		}
	}
}

// TestPane checks the stylesheet's tray and the pane lying in it: the tray is
// the muted fill over the page, the chosen tab's pane clear glass over that,
// and the pane moves to the tab clicked.
func TestPane(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(600 * time.Millisecond)

	first, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no Overview tab")
	}
	second, ok := tt.AccessByRole(ui.RoleTab, "Analytics")
	if !ok {
		t.Fatal("no Analytics tab")
	}
	at := func(x, y float32) (uint8, uint8, uint8) {
		img := tt.Image()
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// Clear glass is 55% white over the tray; the tray is the muted fill over
	// the page. Sample above the type, inside the pane.
	paneR, _, _ := at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+3)
	trayR, _, _ := at(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+3)
	if paneR < trayR+20 {
		t.Errorf("the chosen tab's pane is %d over a tray of %d; want it lighter", paneR, trayR)
	}
	// The label paints over the pane and stays sharp: the bug a layer above
	// the content would cause.
	darkest := uint8(255)
	for y := int(first.Bounds.Y); y < int(first.Bounds.Y+first.Bounds.H); y++ {
		for x := int(first.Bounds.X); x < int(first.Bounds.X+first.Bounds.W); x++ {
			if r, _, _ := at(float32(x), float32(y)); r < darkest {
				darkest = r
			}
		}
	}
	if darkest > 60 {
		t.Errorf("the label's darkest pixel is %d; the ink is 13, so the text is washed out", darkest)
	}

	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	paneR2, _, _ := at(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+3)
	trayR2, _, _ := at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+3)
	if paneR2 < trayR2+20 {
		t.Errorf("after the click the pane did not move: second %d, first %d", paneR2, trayR2)
	}
}

func TestExternalChoiceMovesThePane(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(600 * time.Millisecond)
	third, ok := tt.AccessByRole(ui.RoleTab, "Reports")
	if !ok {
		t.Fatal("no Reports tab")
	}
	first, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	selected.Set(2)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	img := tt.Image()
	at := func(x, y float32) uint8 {
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(third.Bounds.X+third.Bounds.W/2, third.Bounds.Y+3) <= at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+3) {
		t.Error("setting the choice did not move the pane")
	}
	if got := (tabs.Tabs{}).Selected(); got != 0 {
		t.Errorf("a zero bar reports tab %d", got)
	}
}

func TestStartsAtTheChosenTab(t *testing.T) {
	selected := ui.NewSignal(2)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(100 * time.Millisecond)
	third, ok := tt.AccessByRole(ui.RoleTab, "Reports")
	if !ok {
		t.Fatal("no Reports tab")
	}
	first, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	img := tt.Image()
	at := func(x, y float32) uint8 {
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(third.Bounds.X+third.Bounds.W/2, third.Bounds.Y+3) <= at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+3) {
		t.Error("the pane did not start on the chosen tab")
	}
}

func TestReducedMotion(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(100 * time.Millisecond)
	rest, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if moved, _ := tt.AccessByRole(ui.RoleTabList, "Sections"); math.Abs(float64(moved.Bounds.W-rest.Bounds.W)) > 0.5 {
		t.Errorf("the bar scaled under reduce motion: %v, was %v", moved.Bounds.W, rest.Bounds.W)
	}
	second, ok := tt.AccessByRole(ui.RoleTab, "Analytics")
	if !ok {
		t.Fatal("no Analytics tab")
	}
	first, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	at := func(x, y float32) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+3) <= at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+3) {
		t.Error("the pane did not go to the tab at once under reduce motion")
	}
}

// tabIcon is a square outline, plain enough to read at any size.
var tabIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="18" height="18" rx="3"/></svg>`))

// inkRows returns the rows of r that draw dark ink, for reading whether an
// icon and a label stand one above the other or side by side.
func inkRows(tt *ui.Tester, r ui.Rect) []int {
	img := tt.Image()
	var rows []int
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i] < 100 && img.Pix[i+1] < 100 && img.Pix[i+2] < 100 {
				rows = append(rows, y)
				break
			}
		}
	}
	return rows
}

// widestGap returns the first row after the widest run of rows without ink,
// and the run's length.
func widestGap(rows []int) (after, size int) {
	for i := 1; i < len(rows); i++ {
		if d := rows[i] - rows[i-1] - 1; d > size {
			after, size = i, d
		}
	}
	return after, size
}

// TestStackedTab checks the stacked mode: the bar grows to hold an icon above
// its label, the label falls below the middle of its tab, and the tabs still
// choose and name themselves as they do laid out in a row.
func TestStackedTab(t *testing.T) {
	for _, tc := range []struct {
		name    string
		stacked bool
	}{
		{"row", false},
		{"stacked", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			view := func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
					tabs.New(selected, []tabs.Item{
						{Label: "Overview", Leading: tabIcon},
						{Label: "Analytics", Leading: tabIcon},
						{Name: "Settings", Leading: tabIcon},
					}, tabs.Name(tc.name), tabs.Stacked(tc.stacked))
				})
			}
			tt := ui.NewTester(view, 420, 160)
			tt.SetScale(1)
			tt.Advance(500 * time.Millisecond)
			list, ok := tt.AccessByRole(ui.RoleTabList, tc.name)
			if !ok {
				t.Fatal("no tab list")
			}
			tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
			if !ok {
				t.Fatal("no Overview tab")
			}
			if tc.stacked && list.Bounds.H <= 32 {
				t.Errorf("the stacked bar is %v tall; want it taller than the row's 32", list.Bounds.H)
			}
			if !tc.stacked && math.Abs(float64(list.Bounds.H-32)) > 0.01 {
				t.Errorf("the row bar is %v tall; want 32", list.Bounds.H)
			}
			// The icon and the label are two bands of ink, the label below
			// the middle, where a row draws them side by side in one band.
			rows := inkRows(tt, tab.Bounds)
			if len(rows) == 0 {
				t.Fatal("nothing is drawn in the tab")
			}
			split, gap := widestGap(rows)
			if tc.stacked {
				if gap < 2 {
					t.Errorf("the icon and the label are one band of ink; want the icon above the label")
				} else if mid := tab.Bounds.Y + tab.Bounds.H/2; float32(rows[split]) < mid {
					t.Errorf("the label starts at %v, above the tab's middle %v", rows[split], mid)
				}
			} else if gap > 0 {
				t.Errorf("the text is %d rows below the icon; want them beside each other", gap)
			}
			if _, ok := tt.AccessByRole(ui.RoleTab, "Settings"); !ok {
				t.Error("the icon-only tab has no accessible name")
			}
			if err := tt.Click("Analytics"); err != nil {
				t.Fatal(err)
			}
			if selected.Peek() != 1 {
				t.Errorf("clicking Analytics chose %d; want 1", selected.Peek())
			}
		})
	}
}

// TestStackedSizes checks the heights a bar takes when its icon stands above
// its label, tab and tray alike.
func TestStackedSizes(t *testing.T) {
	for _, tc := range []struct {
		size       tabs.Size
		bar, tabHt float32
	}{{tabs.SM, 40, 34}, {tabs.MD, 46, 40}, {tabs.LG, 52, 46}} {
		selected := ui.NewSignal(0)
		view := func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				tabs.New(selected, []tabs.Item{
					{Label: "One", Leading: tabIcon},
					{Label: "Two", Leading: tabIcon},
				}, tc.size, tabs.Stacked(true), tabs.Name(tc.size.String()))
			})
		}
		tt := ui.NewTester(view, 320, 160)
		list, ok := tt.AccessByRole(ui.RoleTabList, tc.size.String())
		if !ok {
			t.Fatalf("%v: no tab list", tc.size)
		}
		if math.Abs(float64(list.Bounds.H-tc.bar)) > 0.01 {
			t.Errorf("%v: the bar is %v tall; want %v", tc.size, list.Bounds.H, tc.bar)
		}
		if tab, ok := tt.AccessByRole(ui.RoleTab, "One"); !ok || math.Abs(float64(tab.Bounds.H-tc.tabHt)) > 0.01 {
			t.Errorf("%v: the tab is %v tall; want %v", tc.size, tab.Bounds.H, tc.tabHt)
		}
	}
}

func TestLiquidAndLensDraw(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []tabs.Option
	}{
		{"liquid", []tabs.Option{tabs.Liquid(true)}},
		{"lens", []tabs.Option{tabs.LiquidWith(func(th theme.Theme) (ui.Material, ui.Material) {
			return liquidBar(), liquidPane()
		})}},
		{"lens-default", []tabs.Option{tabs.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, dark := range []bool{false, true} {
				selected := ui.NewSignal(0)
				tt := ui.NewTester(bar(selected, tc.opts...), 420, 100)
				tt.SetScale(1)
				tt.SetDark(dark)
				tt.Advance(300 * time.Millisecond)
				if tt.Image() == nil {
					t.Fatalf("dark=%v: nothing drawn", dark)
				}
				if _, ok := tt.AccessByRole(ui.RoleTab, "Overview"); !ok {
					t.Fatalf("dark=%v: no tab", dark)
				}
				if err := tt.Click("Analytics"); err != nil {
					t.Fatalf("dark=%v: %v", dark, err)
				}
				if selected.Peek() != 1 {
					t.Errorf("dark=%v: clicking chose %d", dark, selected.Peek())
				}
			}
		})
	}
}

// TestFocusMark checks the keyboard's mark on both faces: the quiet tint of the
// tab under it on glass, and the crisp line a DIP off the tab in the tray.
func TestFocusMark(t *testing.T) {
	for _, tc := range []struct {
		name    string
		opts    []tabs.Option
		outside bool // the mark stands off the tab, as the stylesheet draws it
	}{
		{"glass", nil, false},
		{"tray", []tabs.Option{tabs.Solid(true)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(bar(selected, tc.opts...), 420, 100)
			tt.SetScale(1)
			tt.Advance(200 * time.Millisecond)
			a, ok := tt.AccessByRole(ui.RoleTab, "Overview")
			if !ok {
				t.Fatal("no tab")
			}
			// Inside the tab's left padding, clear of its type, for the
			// glass's tint; above the tab, for the tray's line.
			x, y := a.Bounds.X+3, a.Bounds.Y+a.Bounds.H/2
			if tc.outside {
				x, y = a.Bounds.X+a.Bounds.W/2, a.Bounds.Y-2
			}
			at := func() (uint8, uint8, uint8) {
				img := tt.Image()
				i := img.PixOffset(int(x), int(y))
				return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
			}
			r0, g0, b0 := at()
			tt.Key(0, ui.KeyTab)
			tt.Advance(250 * time.Millisecond)
			r1, g1, b1 := at()
			if r0 == r1 && g0 == g1 && b0 == b1 {
				t.Errorf("no focus mark is drawn %s the tab", map[bool]string{true: "outside", false: "inside"}[tc.outside])
			}
		})
	}
}

// A page of one colour makes the liquid face's optics plain to read.
func TestLensBarReadsAsGlass(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			tabs.New(selected, tabs.Labels("One", "Two"),
				tabs.LiquidWith(func(th theme.Theme) (ui.Material, ui.Material) {
					return liquidBar(), liquidPane()
				}))
		})
	}
	tt := ui.NewTester(view, 320, 100)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	a, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	img := tt.Image()
	i := img.PixOffset(int(a.Bounds.X+a.Bounds.W/2), int(a.Bounds.Y+2))
	if img.Pix[i] == page.R {
		t.Error("the lens bar does not paint over the page")
	}
}

// liquidBar and liquidPane are the lens face's materials, with the full optics
// that a tester needs to show them.
func liquidBar() ui.Material {
	return liquid.Material{Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, SoftwareLens: true}
}

func liquidPane() ui.Material {
	return liquid.Material{Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, SoftwareLens: true}
}

// TestDragChoosesTheNearestTab drags the pane between tabs, as the reference's
// tab bars do, and leaves the focus on the tab it settles on.
func TestDragChoosesTheNearestTab(t *testing.T) {
	for _, tc := range []struct {
		start, end string
		choose     int
	}{
		{"Overview", "Analytics", 1},
		{"Reports", "Overview", 0},
		{"Overview", "Reports", 2},
	} {
		t.Run(tc.start+" to "+tc.end, func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(bar(selected), 420, 100)
			from, ok := tt.AccessByRole(ui.RoleTab, tc.start)
			if !ok {
				t.Fatalf("no %s tab", tc.start)
			}
			to, ok := tt.AccessByRole(ui.RoleTab, tc.end)
			if !ok {
				t.Fatalf("no %s tab", tc.end)
			}
			x0, y0 := from.Bounds.X+from.Bounds.W/2, from.Bounds.Y+from.Bounds.H/2
			x1 := to.Bounds.X + to.Bounds.W/2
			tt.Press(ui.Point{X: x0, Y: y0}, 0)
			tt.Frame()
			for i := 1; i <= 8; i++ {
				tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/8, Y: y0})
				tt.Advance(16 * time.Millisecond)
			}
			tt.Release(ui.Point{X: x1, Y: y0})
			tt.Frame()
			if selected.Peek() != tc.choose {
				t.Errorf("dragging the pane to %s chose %d; want %d", tc.end, selected.Peek(), tc.choose)
			}
			if a, ok := tt.AccessByRole(ui.RoleTab, tc.end); !ok || !a.Focused {
				t.Errorf("the focus did not follow the drag to %s: %+v, found %v", tc.end, a, ok)
			}
		})
	}
}

// TestDragSkipsDisabledTabs checks that a pane dragged over a disabled tab
// settles on the enabled one it came from.
func TestDragSkipsDisabledTabs(t *testing.T) {
	t.Run("static", func(t *testing.T) { checkDragDisabled(t, tabs.Item{Label: "Settings", Disabled: true}, nil) })
	t.Run("after mount", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		checkDragDisabled(t, tabs.Item{Label: "Settings", DisabledFunc: disabled.Get}, disabled)
	})
}
func checkDragDisabled(t *testing.T, item tabs.Item, disabled *ui.Signal[bool]) {
	t.Helper()
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			tabs.New(selected, []tabs.Item{
				{Label: "Overview"},
				item,
			})
		})
	}
	tt := ui.NewTester(view, 420, 100)
	defer tt.Close()
	tt.Frame()
	if disabled != nil {
		disabled.Set(true)
		tt.Frame()
	}
	from, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no Overview tab")
	}
	to, ok := tt.AccessByRole(ui.RoleTab, "Settings")
	if !ok {
		t.Fatal("no Settings tab")
	}
	x0, y0 := from.Bounds.X+from.Bounds.W/2, from.Bounds.Y+from.Bounds.H/2
	x1 := to.Bounds.X + to.Bounds.W/2
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	tt.Frame()
	for i := 1; i <= 5; i++ {
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*float32(i)/5, Y: y0})
		tt.Frame()
	}
	tt.Release(ui.Point{X: x1, Y: y0})
	tt.Frame()
	if selected.Peek() != 0 {
		t.Errorf("a drag over the disabled tab chose %d; want the tab it came from, 0", selected.Peek())
	}
}

// TestPaneStretchesWhileDragging checks that the pane visibly stretches on its
// way, rather than only sliding: its flat run grows past the tab's width.
func TestPaneStretchesWhileDragging(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	list, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	from, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	to, _ := tt.AccessByRole(ui.RoleTab, "Analytics")
	// A row clear of the line of light along the top edge and of the label.
	y := int(from.Bounds.Y + 6)
	base := tt.Image().RGBAAt(int(from.Bounds.X+from.Bounds.W/2), y)
	run := func() int {
		img := tt.Image()
		best, cur := 0, 0
		for x := int(list.Bounds.X); x < int(list.Bounds.X+list.Bounds.W); x++ {
			c := img.RGBAAt(x, y)
			if abs8(c.R, base.R) < 12 && abs8(c.G, base.G) < 12 && abs8(c.B, base.B) < 12 {
				cur++
				best = max(best, cur)
			} else {
				cur = 0
			}
		}
		return best
	}
	tt.Press(ui.Point{X: from.Bounds.X + from.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: to.Bounds.X + to.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2})
	stretched := 0
	for range 8 {
		tt.Advance(16 * time.Millisecond)
		stretched = max(stretched, run())
	}
	if float64(stretched) < float64(from.Bounds.W)*1.15 {
		t.Errorf("the pane's run is %d wide at its most stretched; want more than %v, its tab's width", stretched, from.Bounds.W*1.15)
	}
}

func abs8(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

// TestBarGrowsUnderPress checks that the whole bar grows under a press, and
// settles back without overshooting: no bounce.
func TestBarGrowsUnderPress(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	rest, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
	if !ok {
		t.Fatal("no tab list")
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no tab")
	}
	x, y := tab.Bounds.X+tab.Bounds.W/2, tab.Bounds.Y+tab.Bounds.H/2
	restR := tt.Image().RGBAAt(int(rest.Bounds.X+rest.Bounds.W/2), int(rest.Bounds.Y+2)).R
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(120 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if pressed.Bounds.W <= rest.Bounds.W {
		t.Errorf("the bar is %v wide pressed; want more than %v at rest", pressed.Bounds.W, rest.Bounds.W)
	}
	pressedR := tt.Image().RGBAAt(int(pressed.Bounds.X+pressed.Bounds.W/2), int(pressed.Bounds.Y+2)).R
	if pressedR <= restR+2 {
		t.Errorf("the grown bar's top is %d bright; want more than %d, its highlight", pressedR, restR+2)
	}
	grown := pressed.Bounds.W
	for range 30 {
		tt.Advance(10 * time.Millisecond)
		a, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
		grown = max(grown, a.Bounds.W)
	}
	if limit := rest.Bounds.W*1.05 + 0.5; grown > limit {
		t.Errorf("the bar grew to %v; want at most %v, its press growth with no bounce", grown, limit)
	}
	tt.Release(ui.Point{X: x, Y: y})
	tt.Advance(700 * time.Millisecond)
	settled, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if math.Abs(float64(settled.Bounds.W-rest.Bounds.W)) > 0.5 {
		t.Errorf("the bar settled %v wide; want %v", settled.Bounds.W, rest.Bounds.W)
	}
}

// TestClickGrowsTheBar checks that a quick click still grows the bar, and that
// it settles without a bounce.
func TestClickGrowsTheBar(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	rest, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	grown := float32(0)
	for range 12 {
		tt.Advance(20 * time.Millisecond)
		a, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
		grown = max(grown, a.Bounds.W)
	}
	if grown <= rest.Bounds.W {
		t.Errorf("a click left the bar %v wide; want more than %v", grown, rest.Bounds.W)
	}
	if limit := rest.Bounds.W*1.05 + 0.5; grown > limit {
		t.Errorf("the bar grew to %v on a click; want at most %v", grown, limit)
	}
	tt.Advance(700 * time.Millisecond)
	settled, _ := tt.AccessByRole(ui.RoleTabList, "Sections")
	if math.Abs(float64(settled.Bounds.W-rest.Bounds.W)) > 0.5 {
		t.Errorf("the bar settled %v wide after a click; want %v", settled.Bounds.W, rest.Bounds.W)
	}
}

// TestPressGrowthCarriesTheLabels checks that the bar's press grows its labels
// with it.
func TestPressGrowthCarriesTheLabels(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(bar(selected), 420, 100)
	// The 1.05 label zoom, 1.012 tray scale and 0.96 central lens scale
	// give about 2% net growth, less than a pixel on a 10 DIP glyph.
	// Measure the spread of the ink on each axis including antialiased
	// pixels, independent of the movement of the label centre.
	const scale = 4
	tt.SetScale(scale)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	tab, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	glyphs := func(r ui.Rect) (float64, float64) {
		img := tt.Image()
		var weight, sx, sy, xx, yy float64
		for y := int(r.Y * scale); y < int((r.Y+r.H)*scale); y++ {
			for x := int(r.X * scale); x < int((r.X+r.W)*scale); x++ {
				w := math.Max(0, 180-float64(img.RGBAAt(x, y).R))
				weight += w
				sx += w * float64(x)
				sy += w * float64(y)
				xx += w * float64(x*x)
				yy += w * float64(y*y)
			}
		}
		if weight == 0 {
			t.Fatal("missing tab label")
		}
		return math.Sqrt(xx/weight - (sx/weight)*(sx/weight)), math.Sqrt(yy/weight - (sy/weight)*(sy/weight))
	}
	w0, h0 := glyphs(tab.Bounds)
	tt.Press(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	tab, _ = tt.AccessByRole(ui.RoleTab, "Overview")
	w1, h1 := glyphs(tab.Bounds)
	for axis, ratio := range map[string]float64{"width": w1 / w0, "height": h1 / h0} {
		if !(ratio > 1.005 && ratio < 1.04) {
			t.Errorf("label %s scale %.4f, want about 1.02", axis, ratio)
		}
	}
}

// TestShrinkingItemsDuringPressDoesNotPanic checks that removing tabs while a
// tab is held does not panic on a stale pressed index.
func TestShrinkingItemsDuringPressDoesNotPanic(t *testing.T) {
	selected := ui.NewSignal(0)
	items := ui.NewSignalFunc(tabs.Labels("Overview", "Analytics", "Reports"), func(a, b []tabs.Item) bool { return false })
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			ui.Dynamic(func() { tabs.New(selected, items.Get()) })
		})
	}, 420, 100)
	tt.Advance(200 * time.Millisecond)
	last, ok := tt.AccessByRole(ui.RoleTab, "Reports")
	if !ok {
		t.Fatal("no Reports tab")
	}
	tt.Press(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2}, 0)
	tt.Advance(30 * time.Millisecond)
	items.Set(tabs.Labels("Overview"))
	tt.Advance(50 * time.Millisecond)
	if tt.HasText("Reports") {
		t.Fatal("removed tab is still present")
	}
	tt.Release(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2})
	tt.Advance(100 * time.Millisecond)
}

// TestBadgeAndEqual checks tab badges and Equal width distribution.
func TestBadgeAndEqual(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			tabs.New(selected, []tabs.Item{
				{Label: "Inbox", Badge: "3"},
				{Label: "Sent"},
			}, tabs.Equal(true)).Style(sty.Width(300))
		})
	}, 360, 100)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("3") {
		t.Errorf("expected badge 3, got %v", tt.Texts())
	}
	t1, _ := tt.AccessByRole(ui.RoleTab, "Inbox")
	t2, _ := tt.AccessByRole(ui.RoleTab, "Sent")
	if t1.Bounds.W < 100 || t2.Bounds.W < 100 {
		t.Errorf("Equal tabs are %v and %v wide; want them to fill the 300 DIP bar", t1.Bounds.W, t2.Bounds.W)
	}
}

func TestPill(t *testing.T) {
	for _, pill := range []bool{true, false} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
				tabs.New(selected, tabs.Labels("Overview", "Reports"), tabs.Solid(true), tabs.Pill(pill))
				tabs.New(selected, tabs.Labels("Overview", "Reports"), tabs.Lens(true), tabs.Pill(pill))
			})
		}, 340, 140)
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil || !tt.HasText("Overview") {
			t.Fatalf("pill=%v: tabs did not render cleanly", pill)
		}
	}
}
