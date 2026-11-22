package tabs_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/tabs"
	"github.com/kevintao/goglass/theme"
)

// page is the backdrop the pixel tests draw on, in daylight.
var page = ui.RGB(200, 210, 220)

// bar is a view with one tab bar of three tabs, for the tests to reach.
func bar(selected *int, opts ...tabs.Option) func(*ui.Context) {
	return func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			tabs.New(c, selected, []tabs.Item{
				{Label: "Overview"},
				{Label: "Analytics"},
				{Label: "Reports"},
			}, opts...)
		})
	}
}

func TestClickChoosesATab(t *testing.T) {
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("clicking Analytics chose tab %d", selected)
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Analytics"); !ok || !a.Selected {
		t.Errorf("Analytics reads as %+v, found %v; want it selected", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Overview"); !ok || a.Selected {
		t.Errorf("Overview reads as %+v, found %v; want it not selected", a, ok)
	}
}

func TestChangedAndOnChange(t *testing.T) {
	selected, changes, last, reported := 0, 0, -1, false
	view := func(c *ui.Context) {
		t := tabs.New(c, &selected, []tabs.Item{{Label: "One"}, {Label: "Two"}},
			tabs.OnChange(func(i int) { changes++; last = i }))
		reported = reported || t.Changed()
	}
	tt := ui.NewTester(view, 320, 100)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("selected = %d; want 1", selected)
	}
	if changes != 1 || last != 1 {
		t.Errorf("OnChange ran %d times, last %d; want once with 1", changes, last)
	}
	if !reported {
		t.Error("Changed did not report the choice")
	}
}

func TestKeyboard(t *testing.T) {
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
	tt.Key(0, ui.KeyTab)
	if selected != 0 {
		t.Fatalf("Tab alone chose %d", selected)
	}
	tt.Key(0, ui.KeyRight)
	if selected != 1 {
		t.Errorf("Right chose %d; want 1", selected)
	}
	tt.Key(0, ui.KeyEnd)
	if selected != 2 {
		t.Errorf("End chose %d; want 2", selected)
	}
	tt.Key(0, ui.KeyHome)
	if selected != 0 {
		t.Errorf("Home chose %d; want 0", selected)
	}
	tt.Key(0, ui.KeyLeft)
	if selected != 2 {
		t.Errorf("Left from the first chose %d; want the last, 2", selected)
	}
}

func TestDisabledTab(t *testing.T) {
	selected := 0
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			tabs.New(c, &selected, []tabs.Item{
				{Label: "Overview"},
				{Label: "Settings", Disabled: true},
			})
		})
	}
	tt := ui.NewTester(view, 420, 100)
	if a, ok := tt.AccessByRole(ui.RoleTab, "Settings"); !ok || !a.Disabled {
		t.Errorf("the disabled tab reads as %+v, found %v", a, ok)
	}
	tt.Click("Settings")
	if selected != 0 {
		t.Errorf("a disabled tab was chosen: %d", selected)
	}
	// And the keys step past it, round to the first.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected != 0 {
		t.Errorf("Right chose the disabled tab: %d", selected)
	}
}

func TestSizes(t *testing.T) {
	for _, tc := range []struct {
		size tabs.Size
		want float32
	}{{tabs.SM, 28}, {tabs.MD, 32}, {tabs.LG, 36}} {
		selected := 0
		view := func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				tabs.New(c, &selected, tabs.Labels("One", "Two"), tc.size, tabs.Name(tc.size.String()))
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
	selected := 0
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			tabs.New(c, &selected, []tabs.Item{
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
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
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
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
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
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
	tt.SetScale(1)
	tt.Advance(600 * time.Millisecond)
	third, ok := tt.AccessByRole(ui.RoleTab, "Reports")
	if !ok {
		t.Fatal("no Reports tab")
	}
	first, _ := tt.AccessByRole(ui.RoleTab, "Overview")
	selected = 2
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
	selected := 2
	tt := ui.NewTester(bar(&selected), 420, 100)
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
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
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
				selected := 0
				tt := ui.NewTester(bar(&selected, tc.opts...), 420, 100)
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
				if selected != 1 {
					t.Errorf("dark=%v: clicking chose %d", dark, selected)
				}
			}
		})
	}
}

func TestFocusMark(t *testing.T) {
	selected := 0
	tt := ui.NewTester(bar(&selected), 420, 100)
	tt.SetScale(1)
	a, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("no tab")
	}
	at := func() (uint8, uint8, uint8) {
		img := tt.Image()
		i := img.PixOffset(int(a.Bounds.X+a.Bounds.W/2), int(a.Bounds.Y-2))
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	r0, g0, b0 := at()
	tt.Key(0, ui.KeyTab)
	tt.Advance(250 * time.Millisecond)
	r1, g1, b1 := at()
	if r0 == r1 && g0 == g1 && b0 == b1 {
		t.Error("no focus mark is drawn outside the tab")
	}
}

// A page of one colour makes the liquid face's optics plain to read.
func TestLensBarReadsAsGlass(t *testing.T) {
	selected := 0
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			tabs.New(c, &selected, tabs.Labels("One", "Two"),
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
