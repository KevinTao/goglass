package sidebar_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// page is the backdrop the pixel tests draw on, in daylight.
var page = sty.RGB(200, 210, 220)

// rail is a view with one sidebar of three items, for the tests to reach.
func rail(selected *ui.Signal[int], opts ...sidebar.Option) func() {
	return railOn(page, selected, opts...)
}

// railOn is rail on a page of the given color, for the pixel tests that need
// the pane to stand out from the tray.
func railOn(bg sty.Color, selected *ui.Signal[int], opts ...sidebar.Option) func() {
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "Overview"},
				{Label: "Buttons"},
				{Label: "Cards"},
			}, opts...).Style(sty.Width(200))
		})
	}
}

// treeView is a rail of two sections, the second holding a submenu, for the
// tests of groups and children.
func treeView(selected *ui.Signal[int]) func() {
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.NewSections(selected, []sidebar.Section{
				{Title: "Start", Items: []sidebar.Item{
					{Label: "Overview"},
				}},
				{Title: "Components", Items: []sidebar.Item{
					{Label: "Buttons"},
					{Label: "Surfaces", Children: []sidebar.Item{
						{Label: "Cards"},
						{Label: "Fields"},
					}, DefaultOpen: true},
					{Label: "Trash", Disabled: true},
				}},
			}, sidebar.Name("Nav")).Style(sty.Width(200))
		})
	}
}

func TestSectionsAndSubmenus(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(treeView(selected), 300, 320)
	if !tt.HasText("Start") || !tt.HasText("Components") {
		t.Fatal("the section titles do not show")
	}
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Components"); !ok {
		t.Error("no heading for the Components section")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Surfaces"); !ok {
		t.Fatal("no Surfaces submenu")
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Surfaces"); !ok || !a.Expanded {
		t.Errorf("Surfaces reads as %+v, found %v; want it expanded by default", a, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards"); !ok {
		t.Fatal("Cards is not shown under its open submenu")
	}
	tt.SetScale(1)
	parentRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Surfaces")
	childRow, _ := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	glyphLeft := func(r ui.Rect) int {
		img := tt.Image()
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				if img.RGBAAt(x, y).R < 140 {
					return x
				}
			}
		}
		return -1
	}
	if parent, child := glyphLeft(parentRow.Bounds), glyphLeft(childRow.Bounds); child <= parent {
		t.Errorf("Cards' text starts at %d, Surfaces' at %d; want the child indented", child, parent)
	}
	// The children are numbered with the parent: Overview 0, Buttons 1,
	// Surfaces 2, Cards 3, Fields 4, Trash 5.
	if err := tt.Click("Cards"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 3 {
		t.Errorf("clicking Cards chose item %d; want 3", selected.Peek())
	}
	// Closing the submenu around the choice takes the choice to Surfaces and
	// hides the children.
	if err := tt.Click("Surfaces"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 2 {
		t.Errorf("closing the submenu around Cards chose %d; want its parent, 2", selected.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards"); ok {
		t.Error("Cards is still built after its submenu closed")
	}
}

func TestSubmenuKeyboard(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(treeView(selected), 300, 320)
	tt.Key(0, ui.KeyTab)
	// Overview, Buttons, Surfaces, then Cards within the open submenu.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 2 {
		t.Fatalf("Down twice chose %d; want Surfaces at 2", selected.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 3 {
		t.Errorf("Down into the submenu chose %d; want Cards at 3", selected.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Peek() != 2 {
		t.Errorf("Left from Cards chose %d; want its parent at 2", selected.Peek())
	}
	// Left on the open parent closes it; Right opens it again.
	tt.Key(0, ui.KeyLeft)
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Surfaces"); !ok || a.Expanded {
		t.Errorf("Left on the open submenu reads as %+v; want it closed", a)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards"); ok {
		t.Error("Cards is still built after Left closed the submenu")
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(50 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards"); !ok {
		t.Error("Right did not open the submenu")
	}
}

func TestSubmenuOnToggle(t *testing.T) {
	selected := ui.NewSignal(0)
	var events []string
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.NewSections(selected, []sidebar.Section{
				{Title: "Start", Items: []sidebar.Item{
					{Label: "Overview"},
					{Label: "Surfaces", Children: []sidebar.Item{{Label: "Cards"}}},
				}},
			}, sidebar.Name("Nav"), sidebar.OnToggle(func(i int, open bool) {
				events = append(events, fmt.Sprintf("%d:%v", i, open))
			})).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 300, 220)
	if err := tt.Click("Surfaces"); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0] != "1:true" {
		t.Errorf("opening Surfaces reported %v; want [1:true]", events)
	}
	if err := tt.Click("Surfaces"); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[1] != "1:false" {
		t.Errorf("closing Surfaces reported %v; want [1:true 1:false]", events)
	}
}

func TestClickChoosesAnItem(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 {
		t.Errorf("clicking Buttons chose item %d", selected.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons"); !ok || !a.Selected {
		t.Errorf("Buttons reads as %+v, found %v; want it selected", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview"); !ok || a.Selected {
		t.Errorf("Overview reads as %+v, found %v; want it not selected", a, ok)
	}
}

func TestChangedAndOnChange(t *testing.T) {
	selected, changes, last, reported := ui.NewSignal(0), 0, -1, false
	view := func() {
		s := sidebar.New(selected, []sidebar.Item{{Label: "One"}, {Label: "Two"}},
			sidebar.OnChange(func(i int) { changes++; last = i }))
		s.OnChange(func() { reported = true })
	}
	tt := ui.NewTester(view, 300, 140)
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
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.Key(0, ui.KeyTab)
	if selected.Peek() != 0 {
		t.Fatalf("Tab alone chose %d", selected.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 1 {
		t.Errorf("Down chose %d; want 1", selected.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons"); !ok || !a.Focused {
		t.Errorf("the focus did not follow Down: %+v, found %v", a, ok)
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != 2 {
		t.Errorf("End chose %d; want 2", selected.Peek())
	}
	tt.Key(0, ui.KeyHome)
	if selected.Peek() != 0 {
		t.Errorf("Home chose %d; want 0", selected.Peek())
	}
	tt.Key(0, ui.KeyUp)
	if selected.Peek() != 2 {
		t.Errorf("Up from the first chose %d; want the last, 2", selected.Peek())
	}
}

func TestDisabledItem(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "Overview"},
				{Label: "Settings", Disabled: true},
				{Label: "Cards"},
			})
		})
	}
	tt := ui.NewTester(view, 300, 220)
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Settings"); !ok || !a.Disabled {
		t.Errorf("the disabled item reads as %+v, found %v", a, ok)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 0 {
		t.Errorf("a disabled item was chosen: %d", selected.Peek())
	}
	// And the keys step past it.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 2 {
		t.Errorf("Down chose %d; want the item past the disabled one, 2", selected.Peek())
	}
}

func TestSizes(t *testing.T) {
	for _, tc := range []struct {
		size sidebar.Size
		want float32
	}{{sidebar.SM, 28}, {sidebar.MD, 32}, {sidebar.LG, 36}} {
		selected := ui.NewSignal(0)
		view := func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				sidebar.New(selected, sidebar.Labels("One", "Two"), tc.size, sidebar.Name(tc.size.String())).Style(sty.Width(180))
			})
		}
		tt := ui.NewTester(view, 220, 220)
		a, ok := tt.AccessByRole(ui.RoleTree, tc.size.String())
		if !ok {
			t.Fatalf("%v: no tree", tc.size)
		}
		if math.Abs(float64(a.Bounds.W-180)) > 0.01 {
			t.Errorf("%v: rail is %v wide; want 180", tc.size, a.Bounds.W)
		}
		if item, ok := tt.AccessByRole(ui.RoleTreeItem, "One"); !ok || math.Abs(float64(item.Bounds.H-tc.want)) > 0.01 {
			t.Errorf("%v: item is %v tall; want %v", tc.size, item.Bounds.H, tc.want)
		}
	}
}

// iconView is a rail of two icon items, for the tests of the icon and label
// animations.
func iconView(selected *ui.Signal[int]) func() {
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="7"/></svg>`))
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "One", Leading: icon},
				{Label: "Two", Leading: icon},
			}).Style(sty.Width(200))
		})
	}
}

// TestIconPopsWhenChosen checks that the chosen item's icon grows past the
// others'.
func TestIconPopsWhenChosen(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(iconView(selected), 300, 160)
	tt.SetScale(1)
	tt.Advance(500 * time.Millisecond)
	one, _ := tt.AccessByRole(ui.RoleTreeItem, "One")
	two, _ := tt.AccessByRole(ui.RoleTreeItem, "Two")
	iconPixels := func(r ui.Rect) (w, h int) {
		img := tt.Image()
		x0, y0, x1, y1 := 10000, 10000, -1, -1
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X + 6); x < int(r.X+32); x++ {
				c := img.RGBAAt(x, y)
				if c.R < 200 && c.G < 200 && c.B < 200 {
					x0, y0 = min(x0, x), min(y0, y)
					x1, y1 = max(x1, x), max(y1, y)
				}
			}
		}
		return x1 - x0 + 1, y1 - y0 + 1
	}
	w1, h1 := iconPixels(one.Bounds)
	w2, h2 := iconPixels(two.Bounds)
	if w1 <= w2 || h1 <= h2 {
		t.Errorf("the chosen icon is %dx%d, the other %dx%d; want the chosen one larger", w1, h1, w2, h2)
	}
}

// TestLabelSlidesWhenChosen checks that the chosen item's label slides a little
// toward the right, while the others stay on the shared edge.
func TestLabelSlidesWhenChosen(t *testing.T) {
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "One"}, {Label: "Two"},
			}).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 300, 140)
	tt.SetScale(1)
	tt.Advance(500 * time.Millisecond)
	one, _ := tt.AccessByRole(ui.RoleTreeItem, "One")
	two, _ := tt.AccessByRole(ui.RoleTreeItem, "Two")
	left := func(r ui.Rect) int {
		img := tt.Image()
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				if c := img.RGBAAt(x, y); c.R < 180 && c.G < 180 && c.B < 180 {
					return x
				}
			}
		}
		return -1
	}
	rest := left(two.Bounds)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	one, _ = tt.AccessByRole(ui.RoleTreeItem, "One")
	two, _ = tt.AccessByRole(ui.RoleTreeItem, "Two")
	if chosen, other := left(two.Bounds), left(one.Bounds); chosen <= other {
		t.Errorf("the chosen label starts at %d, the other at %d; want the chosen one shifted right", chosen, other)
	} else if chosen <= rest {
		t.Errorf("the chosen label starts at %d; want it past its rest edge, %d", chosen, rest)
	}
}

// TestLabelsAlignInAColumn checks the rail's layout: every label starts on the
// same left edge, past one shared icon column, however long the label is, and
// none of them is centered in its item.
func TestLabelsAlignInAColumn(t *testing.T) {
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/></svg>`))
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "Inbox", Leading: icon},
				{Label: "Archive of everything", Leading: icon},
				{Label: "Go", Leading: icon},
				{Label: "No icon"},
			}, sidebar.Name("Aligned")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 260, 260)
	want := float32(-1)
	for _, label := range []string{"Inbox", "Archive of everything", "Go", "No icon"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q label", label)
		}
		if want < 0 {
			want = r.X
			continue
		}
		if math.Abs(float64(r.X-want)) > 0.5 {
			t.Errorf("%q starts at %v; want every label on one edge at %v", label, r.X, want)
		}
	}
	// The labels are at the left of their items, not centered in them.
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Go")
	if !ok {
		t.Fatal("no Go item")
	}
	r, _ := tt.Find("Go")
	if r.X-item.Bounds.X > 50 {
		t.Errorf("Go's label starts %v into its %v-wide item; want it on the left, past one icon column", r.X-item.Bounds.X, item.Bounds.W)
	}
}

func TestAccessibleTree(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	a, ok := tt.AccessByRole(ui.RoleTree, "Navigation")
	if !ok {
		t.Fatal("no tree named Navigation")
	}
	if a.Bounds.W <= 0 || a.Bounds.H <= 0 {
		t.Errorf("the tree has no box: %+v", a.Bounds)
	}
	for _, label := range []string{"Overview", "Buttons", "Cards"} {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, label); !ok {
			t.Errorf("no item named %q", label)
		}
	}
}

// TestPane checks the stylesheet's rail and the pane lying in it: the rail is
// the muted fill over the page, the chosen item's pane clear glass over that,
// and the pane moves to the item clicked.
func TestPane(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(600 * time.Millisecond)

	first, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no Overview item")
	}
	second, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	if !ok {
		t.Fatal("no Buttons item")
	}
	at := func(x, y float32) (uint8, uint8, uint8) {
		img := tt.Image()
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// Sample where the pane is and where the rail is not, clear of the label.
	paneR, _, _ := at(first.Bounds.X+first.Bounds.W-8, first.Bounds.Y+6)
	railR, _, _ := at(second.Bounds.X+second.Bounds.W-8, second.Bounds.Y+6)
	if paneR < railR+20 {
		t.Errorf("the chosen item's pane is %d over a rail of %d; want it lighter", paneR, railR)
	}
	// The label paints over the pane and stays sharp.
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

	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(700 * time.Millisecond)
	paneR2, _, _ := at(second.Bounds.X+second.Bounds.W-8, second.Bounds.Y+6)
	railR2, _, _ := at(first.Bounds.X+first.Bounds.W-8, first.Bounds.Y+6)
	if paneR2 < railR2+20 {
		t.Errorf("after the click the pane did not move: second %d, first %d", paneR2, railR2)
	}
}

func TestExternalChoiceMovesThePane(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(600 * time.Millisecond)
	third, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	first, _ := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	selected.Set(2)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	img := tt.Image()
	at := func(x, y float32) uint8 {
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(third.Bounds.X+third.Bounds.W-8, third.Bounds.Y+6) <= at(first.Bounds.X+first.Bounds.W-8, first.Bounds.Y+6) {
		t.Error("setting the choice did not move the pane")
	}
	if got := (sidebar.Sidebar{}).Selected(); got != 0 {
		t.Errorf("a zero rail reports item %d", got)
	}
}

func TestStartsAtTheChosenItem(t *testing.T) {
	selected := ui.NewSignal(2)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(100 * time.Millisecond)
	third, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	first, _ := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	img := tt.Image()
	at := func(x, y float32) uint8 {
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(third.Bounds.X+third.Bounds.W-8, third.Bounds.Y+6) <= at(first.Bounds.X+first.Bounds.W-8, first.Bounds.Y+6) {
		t.Error("the pane did not start on the chosen item")
	}
}

func TestReducedMotion(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(100 * time.Millisecond)
	rest, _ := tt.AccessByRole(ui.RoleTree, "Navigation")
	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if moved, _ := tt.AccessByRole(ui.RoleTree, "Navigation"); math.Abs(float64(moved.Bounds.W-rest.Bounds.W)) > 0.5 {
		t.Errorf("the rail scaled under reduce motion: %v, was %v", moved.Bounds.W, rest.Bounds.W)
	}
	second, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	if !ok {
		t.Fatal("no Buttons item")
	}
	first, _ := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	at := func(x, y float32) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	if at(second.Bounds.X+second.Bounds.W-8, second.Bounds.Y+6) <= at(first.Bounds.X+first.Bounds.W-8, first.Bounds.Y+6) {
		t.Error("the pane did not go to the item at once under reduce motion")
	}
}

func TestLiquidAndLensDraw(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []sidebar.Option
	}{
		{"liquid", []sidebar.Option{sidebar.Liquid(true)}},
		{"lens", []sidebar.Option{sidebar.LiquidWith(func(th theme.Theme) (ui.Material, ui.Material) {
			return liquidRail(), liquidPane()
		})}},
		{"lens-default", []sidebar.Option{sidebar.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, dark := range []bool{false, true} {
				selected := ui.NewSignal(0)
				tt := ui.NewTester(rail(selected, tc.opts...), 300, 220)
				tt.SetScale(1)
				tt.SetDark(dark)
				tt.Advance(300 * time.Millisecond)
				if tt.Image() == nil {
					t.Fatalf("dark=%v: nothing drawn", dark)
				}
				if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview"); !ok {
					t.Fatalf("dark=%v: no item", dark)
				}
				if err := tt.Click("Buttons"); err != nil {
					t.Fatalf("dark=%v: %v", dark, err)
				}
				if selected.Peek() != 1 {
					t.Errorf("dark=%v: clicking chose %d", dark, selected.Peek())
				}
			}
		})
	}
}

// liquidRail and liquidPane are the lens face's materials, with the full optics
// that a tester needs to show them.
func liquidRail() ui.Material {
	return liquid.Material{Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, SoftwareLens: true}
}

func liquidPane() ui.Material {
	return liquid.Material{Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, SoftwareLens: true}
}

func TestFocusMark(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	a, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	at := func() (uint8, uint8, uint8) {
		img := tt.Image()
		i := img.PixOffset(int(a.Bounds.X-2), int(a.Bounds.Y+a.Bounds.H/2))
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	r0, g0, b0 := at()
	tt.Key(0, ui.KeyTab)
	tt.Advance(250 * time.Millisecond)
	r1, g1, b1 := at()
	if r0 == r1 && g0 == g1 && b0 == b1 {
		t.Error("no focus mark is drawn outside the item")
	}
}

// TestDragChoosesTheNearestItem drags the pane between items, as the
// reference's rails do, and leaves the focus on the item it settles on.
func TestDragChoosesTheNearestItem(t *testing.T) {
	for _, tc := range []struct {
		start, end string
		choose     int
	}{
		{"Overview", "Buttons", 1},
		{"Cards", "Overview", 0},
		{"Overview", "Cards", 2},
	} {
		t.Run(tc.start+" to "+tc.end, func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(rail(selected), 300, 220)
			from, ok := tt.AccessByRole(ui.RoleTreeItem, tc.start)
			if !ok {
				t.Fatalf("no %s item", tc.start)
			}
			to, ok := tt.AccessByRole(ui.RoleTreeItem, tc.end)
			if !ok {
				t.Fatalf("no %s item", tc.end)
			}
			x0, y0 := from.Bounds.X+from.Bounds.W/2, from.Bounds.Y+from.Bounds.H/2
			y1 := to.Bounds.Y + to.Bounds.H/2
			tt.Press(ui.Point{X: x0, Y: y0}, 0)
			tt.Frame()
			for i := 1; i <= 8; i++ {
				tt.MoveTo(ui.Point{X: x0, Y: y0 + (y1-y0)*float32(i)/8})
				tt.Advance(16 * time.Millisecond)
			}
			tt.Release(ui.Point{X: x0, Y: y1})
			tt.Frame()
			if selected.Peek() != tc.choose {
				t.Errorf("dragging the pane to %s chose %d; want %d", tc.end, selected.Peek(), tc.choose)
			}
			if a, ok := tt.AccessByRole(ui.RoleTreeItem, tc.end); !ok || !a.Focused {
				t.Errorf("the focus did not follow the drag to %s: %+v, found %v", tc.end, a, ok)
			}
		})
	}
}

// TestDragSkipsDisabledItems checks that a pane dragged over a disabled item
// settles on the enabled one it came from.
func TestDragSkipsDisabledItems(t *testing.T) {
	t.Run("static", func(t *testing.T) { checkDragDisabled(t, sidebar.Item{Label: "Settings", Disabled: true}, nil) })
	t.Run("after mount", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		checkDragDisabled(t, sidebar.Item{Label: "Settings", DisabledFunc: disabled.Get}, disabled)
	})
}
func checkDragDisabled(t *testing.T, item sidebar.Item, disabled *ui.Signal[bool]) {
	t.Helper()
	selected := ui.NewSignal(0)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "Overview"},
				item,
			})
		})
	}
	tt := ui.NewTester(view, 300, 220)
	defer tt.Close()
	tt.Frame()
	if disabled != nil {
		disabled.Set(true)
		tt.Frame()
	}
	from, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no Overview item")
	}
	to, ok := tt.AccessByRole(ui.RoleTreeItem, "Settings")
	if !ok {
		t.Fatal("no Settings item")
	}
	x0, y0 := from.Bounds.X+from.Bounds.W/2, from.Bounds.Y+from.Bounds.H/2
	y1 := to.Bounds.Y + to.Bounds.H/2
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	tt.Frame()
	for i := 1; i <= 5; i++ {
		tt.MoveTo(ui.Point{X: x0, Y: y0 + (y1-y0)*float32(i)/5})
		tt.Frame()
	}
	tt.Release(ui.Point{X: x0, Y: y1})
	tt.Frame()
	if selected.Peek() != 0 {
		t.Errorf("a drag over the disabled item chose %d; want the item it came from, 0", selected.Peek())
	}
}

// TestPaneOnlyMovesWhenSelectionChanges checks that the pane slides to another
// item without growing, squashing or flashing on its way: its size stays the
// item's, and only its place changes.
func TestPaneOnlyMovesWhenSelectionChanges(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	tree, _ := tt.AccessByRole(ui.RoleTree, "Navigation")
	from, _ := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	to, _ := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	// A column clear of the icon and the label, and of the pane's rounded
	// corners.
	x := int(from.Bounds.X + from.Bounds.W - 30)
	at := func(y float32) uint8 {
		return tt.Image().RGBAAt(x, int(y)).R
	}
	base := at(from.Bounds.Y + from.Bounds.H/2)
	run := func() int {
		img := tt.Image()
		best, cur := 0, 0
		for y := int(tree.Bounds.Y); y < int(tree.Bounds.Y+tree.Bounds.H); y++ {
			c := img.RGBAAt(x, y)
			if abs8(c.R, base) < 12 && abs8(c.G, base) < 12 && abs8(c.B, base) < 12 {
				cur++
				best = max(best, cur)
			} else {
				cur = 0
			}
		}
		return best
	}
	rest := run()
	// Programmatic selection change moves the pane without pointer-click bloom.
	selected.Set(1)
	tt.Frame()
	tallest, shortest := rest, rest
	for range 30 {
		tt.Advance(16 * time.Millisecond)
		r := run()
		tallest, shortest = max(tallest, r), min(shortest, r)
	}
	if tallest > rest+2 || shortest < rest-2 {
		t.Errorf("the pane ran from %d to %d pixels tall on its way; want its item's %d, unchanged", shortest, tallest, rest)
	}
	tt.Advance(700 * time.Millisecond)
	if abs8(at(to.Bounds.Y+to.Bounds.H/2), base) > 12 {
		t.Error("the pane did not arrive at Buttons")
	}
	if abs8(at(from.Bounds.Y+from.Bounds.H/2), base) < 12 {
		t.Error("the pane did not leave Overview")
	}
}

func abs8(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

// TestPaneStylesSwapUnderPress checks that the pane's face at rest and under
// a press are the two styles the other way around: the glass face lies there
// at rest, and the stylesheet's pane takes over while it is held.
func TestPaneStylesSwapUnderPress(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	// The middle of the pane, clear of its label and its rim.
	x, y := int(item.Bounds.X+item.Bounds.W-30), int(item.Bounds.Y+item.Bounds.H/2)
	mean := func() float32 {
		img := tt.Image()
		sum := 0
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				sum += int(img.RGBAAt(x+dx, y+dy).R)
			}
		}
		return float32(sum) / 25
	}
	rest := mean()
	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	pressed := mean()
	if math.Abs(float64(pressed-rest)) < 2 {
		t.Errorf("the pane reads %.1f pressed and %.1f at rest; want its face to change with the press", pressed, rest)
	}
	tt.Release(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
	tt.Advance(700 * time.Millisecond)
	if settled := mean(); math.Abs(float64(settled-rest)) > 2 {
		t.Errorf("the pane settled at %.1f; want its rest face, %.1f", settled, rest)
	}
}

// TestPaneGrowsUnderPress checks that pressing the pane grows it. The page is
// dark so that the pane stands out from the rail on either face.
func TestPaneGrowsUnderPress(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(railOn(sty.RGB(20, 22, 26), selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	other, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	x := int(item.Bounds.X + item.Bounds.W - 40)
	thresh := tt.Image().RGBAAt(x, int(other.Bounds.Y+other.Bounds.H/2)).R + 3
	runAt := func() int {
		img := tt.Image()
		y0 := max(0, int(item.Bounds.Y)-10)
		y1 := min(220, int(item.Bounds.Y+item.Bounds.H)+10)
		first, last := -1, -1
		for y := y0; y < y1; y++ {
			if img.RGBAAt(x, y).R > thresh {
				if first < 0 {
					first = y
				}
				last = y
			}
		}
		if first < 0 {
			return 0
		}
		return last - first + 1
	}
	rest := runAt()
	restMid := tt.Image().RGBAAt(x, int(item.Bounds.Y+item.Bounds.H/2)).R
	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	if pressed := runAt(); pressed <= rest+1 {
		t.Errorf("the pane is %d pixels tall pressed; want more than %d, its size at rest", pressed, rest+1)
	}
	// Pressed and enlarged, the pane becomes more transparent over the dark
	// backdrop than its frosted resting state so labels remain clear.
	if pressedMid := tt.Image().RGBAAt(x, int(item.Bounds.Y+item.Bounds.H/2)).R; pressedMid >= restMid {
		t.Errorf("pressed pane interior (%d) should be more transparent than frosted resting pane (%d)", pressedMid, restMid)
	}
	tt.Release(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
	tt.Advance(700 * time.Millisecond)
	if settled := runAt(); math.Abs(float64(settled-rest)) > 1 {
		t.Errorf("the pane settled %d pixels tall; want %d", settled, rest)
	}
}

// TestPaneShrinksOnRelease checks that pressing any item grows the pane while
// held and releasing immediately begins shrinking it back to rest, matching tabs.
func TestPaneShrinksOnRelease(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(railOn(sty.RGB(20, 22, 26), selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	target, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	x := int(item.Bounds.X + item.Bounds.W - 40)
	thresh := tt.Image().RGBAAt(x, int(target.Bounds.Y+target.Bounds.H/2)).R + 3
	spanIn := func(b ui.Rect) int {
		img := tt.Image()
		y0 := max(0, int(b.Y)-12)
		y1 := min(220, int(b.Y+b.H)+12)
		first, last := -1, -1
		for y := y0; y < y1; y++ {
			if img.RGBAAt(x, y).R > thresh {
				if first < 0 {
					first = y
				}
				last = y
			}
		}
		if first < 0 {
			return 0
		}
		return last - first + 1
	}
	rest := spanIn(item.Bounds)

	// Holding down on another target item grows the pane while sliding to it.
	tx, ty := target.Bounds.X+target.Bounds.W/2, target.Bounds.Y+target.Bounds.H/2
	tt.Press(ui.Point{X: tx, Y: ty}, 0)
	tt.Advance(120 * time.Millisecond)
	held := spanIn(target.Bounds)
	if held <= rest+1 {
		t.Errorf("holding another item left the pane %d pixels tall; want more than %d", held, rest+1)
	}

	// Releasing immediately starts shrinking back to rest.
	tt.Release(ui.Point{X: tx, Y: ty})
	tt.Advance(60 * time.Millisecond)
	shrinking := spanIn(target.Bounds)
	if shrinking >= held {
		t.Errorf("60ms after release the pane is %d pixels tall; want less than held %d", shrinking, held)
	}
	tt.Advance(300 * time.Millisecond)
	if settled := spanIn(target.Bounds); math.Abs(float64(settled-rest)) > 1 {
		t.Errorf("the pane settled %d pixels tall after release; want %d", settled, rest)
	}
}

// TestPaneJelliesWhileDragged checks that a drag stretches the pane like jelly
// along the way, beyond what its press growth alone gives.
func TestPaneJelliesWhileDragged(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	from, _ := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	to, _ := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	x := int(from.Bounds.X + from.Bounds.W - 40)
	thresh := tt.Image().RGBAAt(x, int(to.Bounds.Y+to.Bounds.H/2)).R + 3
	rest, _ := brightRun(tt, x, 0, 220, thresh)
	tt.Press(ui.Point{X: from.Bounds.X + from.Bounds.W/2, Y: from.Bounds.Y + from.Bounds.H/2}, 0)
	tt.Frame()
	most := 0
	for i := 1; i <= 12; i++ {
		tt.MoveTo(ui.Point{X: from.Bounds.X + from.Bounds.W/2, Y: to.Bounds.Y + to.Bounds.H/2 + float32(i)*8})
		tt.Advance(16 * time.Millisecond)
		if run, _ := brightRun(tt, x, 0, 220, thresh); run > most {
			most = run
		}
	}
	if float64(most) <= float64(rest)*1.20 {
		t.Errorf("the pane is %d pixels tall at its most stretched; want more than %v, 20%% past its %d at rest", most, float64(rest)*1.20, rest)
	}
	tt.Release(ui.Point{X: from.Bounds.X + from.Bounds.W/2, Y: to.Bounds.Y + to.Bounds.H/2 + 96})
	tt.Advance(700 * time.Millisecond)
}

// TestPaneFollowsThePointerOutOfItsItem checks that, held, the pane follows the
// pointer past its item's edge with a soft offset, and comes back when let go.
func TestPaneFollowsThePointerOutOfItsItem(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	other, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	x := int(item.Bounds.X + item.Bounds.W - 40)
	thresh := tt.Image().RGBAAt(x, int(other.Bounds.Y+other.Bounds.H/2)).R + 3
	top := func() int {
		_, y := brightRun(tt, x, 0, 220, thresh)
		return y
	}
	rest := top()
	if rest < 0 {
		t.Fatal("no pane at rest")
	}
	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.MoveTo(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: 0})
	tt.Advance(300 * time.Millisecond)
	if up := top(); up >= rest-4 {
		t.Errorf("the pane's top is %d with the pointer out above; want it more than 4 DIPs above its rest top, %d", up, rest)
	}
	tt.Release(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: 0})
	tt.Advance(700 * time.Millisecond)
	if back := top(); math.Abs(float64(back-rest)) > 2 {
		t.Errorf("the pane's top settled at %d; want its rest top, %d", back, rest)
	}
}

// brightRun measures the pane as the longest run of pixels brighter than min
// down column x, from y0 to y1, and returns its length and where it starts.
func brightRun(tt *ui.Tester, x, y0, y1 int, min uint8) (run, top int) {
	img := tt.Image()
	if img == nil {
		return 0, -1
	}
	best, cur, start := 0, 0, -1
	for y := y0; y < y1; y++ {
		if img.RGBAAt(x, y).R > min {
			if cur == 0 {
				start = y
			}
			cur++
			if cur > best {
				best, top = cur, start
			}
		} else {
			cur = 0
		}
	}
	return best, top
}

// TestReducedMotionKeepsThePaneStill checks that with Reduce Motion on, a press
// does not grow, glass or stretch the pane.
func TestReducedMotionKeepsThePaneStill(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(300 * time.Millisecond)
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	x := int(item.Bounds.X + item.Bounds.W - 40)
	run := func() (int, uint8) {
		r, _ := brightRun(tt, x, int(item.Bounds.Y)-6, int(item.Bounds.Y+item.Bounds.H)+6, 210)
		return r, tt.Image().RGBAAt(x, int(item.Bounds.Y+item.Bounds.H/2)).R
	}
	rest, restColor := run()
	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	pressed, pressedColor := run()
	if pressed != rest || pressedColor != restColor {
		t.Errorf("the pane is %d pixels tall and %d bright pressed under Reduce Motion; want its rest %d and %d", pressed, pressedColor, rest, restColor)
	}
}

// TestRailStaysStillUnderPress checks that a press moves only the pane: the
// rail keeps its box, so that the navigation never grows or shifts under the
// pointer.
func TestRailStaysStillUnderPress(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(rail(selected), 300, 220)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	rest, ok := tt.AccessByRole(ui.RoleTree, "Navigation")
	if !ok {
		t.Fatal("no tree")
	}
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no item")
	}
	same := func(state string) {
		a, ok := tt.AccessByRole(ui.RoleTree, "Navigation")
		if !ok {
			t.Fatalf("%s: no tree", state)
		}
		if math.Abs(float64(a.Bounds.X-rest.Bounds.X)) > 0.5 ||
			math.Abs(float64(a.Bounds.Y-rest.Bounds.Y)) > 0.5 ||
			math.Abs(float64(a.Bounds.W-rest.Bounds.W)) > 0.5 ||
			math.Abs(float64(a.Bounds.H-rest.Bounds.H)) > 0.5 {
			t.Errorf("%s: the rail is %+v; want it still at %+v", state, a.Bounds, rest.Bounds)
		}
	}
	x, y := item.Bounds.X+item.Bounds.W/2, item.Bounds.Y+item.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for range 20 {
		tt.Advance(10 * time.Millisecond)
		same("pressed")
	}
	// A drag deforms the pane, not the rail around it.
	tt.MoveTo(ui.Point{X: x, Y: y + 30})
	for range 10 {
		tt.Advance(10 * time.Millisecond)
		same("dragged")
	}
	tt.Release(ui.Point{X: x, Y: y + 30})
	tt.Advance(700 * time.Millisecond)
	same("released")
}

// TestShrinkingItemsDuringPressDoesNotPanic checks that removing rows while an
// item is held does not panic on a stale pressed index.
func TestShrinkingItemsDuringPressDoesNotPanic(t *testing.T) {
	selected := ui.NewSignal(0)
	var rail sidebar.Sidebar
	items := sidebar.Labels("Overview", "Buttons", "Cards")
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			rail = sidebar.New(selected, items)
			rail.Style(sty.Width(200))
		})
	}, 300, 220)
	tt.Advance(200 * time.Millisecond)
	last, ok := tt.AccessByRole(ui.RoleTreeItem, "Cards")
	if !ok {
		t.Fatal("no Cards item")
	}
	tt.Press(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2}, 0)
	tt.Advance(30 * time.Millisecond)
	rail.SetSections([]sidebar.Section{{Items: sidebar.Labels("Overview")}}, nil)
	tt.Advance(50 * time.Millisecond)
	if tt.HasText("Cards") {
		t.Fatal("removed row is still present")
	}
	tt.Release(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2})
	tt.Advance(100 * time.Millisecond)
}

// TestKeyRightSkipsDisabledChild checks that pressing Right on an open submenu
// skips a disabled first child and selects the first enabled child.
func TestKeyRightSkipsDisabledChild(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{
					Label:       "Surfaces",
					DefaultOpen: true,
					Children: []sidebar.Item{
						{Label: "DisabledChild", Disabled: true},
						{Label: "EnabledChild"},
					},
				},
			}).Style(sty.Width(200))
		})
	}, 300, 220)
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Advance(100 * time.Millisecond)
	if selected.Peek() != 2 {
		t.Errorf("KeyRight chose %d; want 2 (EnabledChild)", selected.Peek())
	}
}

// TestBadgeCollapsedAndControlledOpen checks Badge, Collapsed mode, and
// externally controlled Item.Open.
func TestBadgeCollapsedAndControlledOpen(t *testing.T) {
	selected := ui.NewSignal(0)
	open := ui.NewSignal(false)
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			ui.Dynamic(func() {
				sidebar.NewSections(selected, []sidebar.Section{
					{Title: "Main", Items: []sidebar.Item{
						{Label: "Inbox", Badge: "9"},
						{Label: "Docs", Open: open, Children: []sidebar.Item{
							{Label: "Guide"},
						}},
					}},
				}, sidebar.Collapsed(collapsed.Get())).Style(sty.Width(200))
			})
		})
	}, 300, 220)
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("9") {
		t.Errorf("expected badge 9, got %v", tt.Texts())
	}
	if tt.HasText("Guide") {
		t.Error("Guide should be hidden while controlled open=false")
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("Guide") {
		t.Error("Guide should be visible after controlled open=true")
	}
	collapsed.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if tt.HasText("Main") || tt.HasText("9") {
		t.Errorf("collapsed sidebar should hide section titles and badges, got %v", tt.Texts())
	}
}

// TestLiftedLensRefractsItemLabel checks that pressing a Lens sidebar item
// lifts the glass pane into an overlay above the items so it refracts and
// magnifies the item's label underneath it.
func TestLiftedLensRefractsItemLabel(t *testing.T) {
	selected := ui.NewSignal(0)
	face := func(theme.Theme) (ui.Material, ui.Material) {
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, SoftwareLens: true,
		}, liquid.Material{
			Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, SoftwareLens: true,
		}
	}
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(240, 240, 240)), sty.Padding(20)).Children(func() {
			sidebar.New(selected, []sidebar.Item{
				{Label: "Overview"},
				{Label: "Buttons"},
				{Label: "Cards"},
			}, sidebar.LiquidWith(face)).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 200)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)

	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no Overview item")
	}

	// Capture the label region at rest, then hold down to lift the lens over it.
	labelRect := item.Bounds
	snapshot := func() []uint8 {
		img := tt.Image()
		var out []uint8
		for y := int(labelRect.Y) + 4; y < int(labelRect.Y+labelRect.H)-4; y++ {
			for x := int(labelRect.X) + 8; x < int(labelRect.X)+90; x++ {
				out = append(out, img.RGBAAt(x, y).R)
			}
		}
		return out
	}
	before := snapshot()

	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	after := snapshot()
	changed := 0
	for i := range before {
		if abs8(before[i], after[i]) > 10 {
			changed++
		}
	}
	if changed < 20 {
		t.Errorf("only %d label pixels changed under lifted lens; want refraction/magnification over the label", changed)
	}
	tt.Release(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
}

func TestPill(t *testing.T) {
	// Compare the outer corner pixel of the active highlight pane between Pill(true)
	// and default rounded-rect: a capsule cap leaves the outer corner on the tray,
	// whereas a rounded-rect highlight covers (x+4, y+4). At 1x the
	// preceding pixel lies on the contact shadow, outside the fill.
	cornerDiff := func(pill bool) (cornerR, centerR uint8) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(rail(selected, sidebar.LG, sidebar.Pill(pill)), 300, 220)
		tt.SetScale(1)
		tt.Advance(300 * time.Millisecond)
		item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
		if !ok {
			t.Fatalf("pill=%v: no Overview item", pill)
		}
		img := tt.Image()
		return img.RGBAAt(int(item.Bounds.X+4), int(item.Bounds.Y+4)).R,
			img.RGBAAt(int(item.Bounds.X+item.Bounds.W-12), int(item.Bounds.Y+item.Bounds.H/2)).R
	}

	pillCorner, pillMid := cornerDiff(true)
	rectCorner, _ := cornerDiff(false)
	if pillCorner >= rectCorner {
		t.Errorf("pill corner (%d) should be darker/tray-colored compared to rounded-rect highlight corner (%d)", pillCorner, rectCorner)
	}
	if pillMid <= pillCorner {
		t.Errorf("pill highlight interior (%d) should be brighter than its outer corner (%d)", pillMid, pillCorner)
	}

	// The outer rail's corner radius grows concentrically (itemRadius + pad = 26
	// for LG), so a point at (rail.X+6, rail.Y+6) falls outside the pill rail's
	// corner (page backdrop) while remaining inside the default rail (radius 14).
	railCorner := func(pill bool) uint8 {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(rail(selected, sidebar.LG, sidebar.Pill(pill)), 300, 220)
		tt.SetScale(1)
		tt.Advance(300 * time.Millisecond)
		tree, ok := tt.AccessByRole(ui.RoleTree, "Navigation")
		if !ok {
			t.Fatalf("pill=%v: no Navigation tree", pill)
		}
		return tt.Image().RGBAAt(int(tree.Bounds.X+6), int(tree.Bounds.Y+6)).R
	}
	if pillOuter, rectOuter := railCorner(true), railCorner(false); pillOuter == rectOuter {
		t.Errorf("pill rail outer corner (%d) matches default rail (%d); want concentric outer radius", pillOuter, rectOuter)
	}

	// Pill works across all skins and sizes, including press-lift and selection.
	for _, tc := range []struct {
		name string
		opts []sidebar.Option
	}{
		{"solid", []sidebar.Option{sidebar.Solid(true), sidebar.Pill(true)}},
		{"liquid", []sidebar.Option{sidebar.Liquid(true), sidebar.Pill(true)}},
		{"lens", []sidebar.Option{sidebar.Lens(true), sidebar.Pill(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(rail(selected, tc.opts...), 300, 220)
			tt.SetScale(1)
			tt.Advance(300 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatal("nil image")
			}
			if err := tt.Click("Buttons"); err != nil {
				t.Fatal(err)
			}
			if selected.Peek() != 1 {
				t.Errorf("clicked Buttons, selected = %d; want 1", selected.Peek())
			}
		})
	}
}

// TestSolidOverhangNotClippedInScroll checks that pressing a Solid sidebar
// inside a clipping ui.ScrollView container preserves the full horizontal overhang
// at both ends without clipping while keeping the label sharp.
func TestSolidOverhangNotClippedInScroll(t *testing.T) {
	testScrollOverhang(t, sidebar.Solid(true))
}

// The software renderer has no lifted lens for the plugin. The flat pane
// still needs its full width when the rail is clipped by an ancestor.
func TestSidebarHighlightLiquidOverhang(t *testing.T) {
	testScrollOverhang(t, sidebar.Liquid(true))
}

func testScrollOverhang(t *testing.T, opt sidebar.Option) {
	selected := ui.NewSignal(0)
	bg := sty.RGB(20, 22, 26)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(24)).Children(func() {
			ui.ScrollView().Style(sty.Height(180), sty.Shrink(0)).ScrollbarAxes(false, true).Children(func() {
				sidebar.New(selected, []sidebar.Item{
					{Label: "Overview"},
					{Label: "Buttons"},
					{Label: "Cards"},
				}, opt).Style(sty.Width(196))
			})
		})
	}
	tt := ui.NewTester(view, 280, 240)
	defer tt.Close()
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)

	tree, ok := tt.AccessByRole(ui.RoleTree, "Navigation")
	if !ok {
		t.Fatal("no Navigation tree")
	}
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Overview")
	if !ok {
		t.Fatal("no Overview item")
	}
	midY := int(item.Bounds.Y + item.Bounds.H/2)
	leftX := int(tree.Bounds.X - 3)
	rightX := int(tree.Bounds.X + tree.Bounds.W + 3)

	// At rest, pixels outside the rail show the dark page background.
	restImg := tt.Image()
	if r := restImg.RGBAAt(leftX, midY).R; r > 30 {
		t.Fatalf("rest left outside pixel = %d; want dark bg ~20", r)
	}
	if r := restImg.RGBAAt(rightX, midY).R; r > 30 {
		t.Fatalf("rest right outside pixel = %d; want dark bg ~20", r)
	}

	// Pressed, both overhanging capsule ends must paint past the Scroll clip.
	restLeftR := restImg.RGBAAt(leftX, midY).R
	restRightR := restImg.RGBAAt(rightX, midY).R
	tt.Press(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}, 0)
	tt.Advance(250 * time.Millisecond)
	pressedImg := tt.Image()
	leftR := pressedImg.RGBAAt(leftX, midY).R
	rightR := pressedImg.RGBAAt(rightX, midY).R
	if leftR <= restLeftR+3 {
		t.Errorf("pressed left overhang pixel at x=%d is %d; want > %d (clipped by Scroll)", leftX, leftR, restLeftR+3)
	}
	if rightR <= restRightR+3 {
		t.Errorf("pressed right overhang pixel at x=%d is %d; want > %d (clipped by Scroll)", rightX, rightR, restRightR+3)
	}

	// The label stays beneath no opaque overlay and remains sharp.
	darkest := uint8(255)
	for y := int(item.Bounds.Y); y < int(item.Bounds.Y+item.Bounds.H); y++ {
		for x := int(item.Bounds.X); x < int(item.Bounds.X+item.Bounds.W); x++ {
			if r := pressedImg.RGBAAt(x, y).R; r < darkest {
				darkest = r
			}
		}
	}
	if darkest > 60 {
		t.Errorf("pressed label darkest pixel = %d; want <= 60 so text stays crisp", darkest)
	}

	tt.Release(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
	tt.Advance(500 * time.Millisecond)
}
