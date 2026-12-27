package dropdown_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// page is the backdrop the pixel tests draw on, in daylight.
var page = sty.RGB(200, 210, 220)

// items are the options every test builds, one of them disabled.
var items = []dropdown.Item{
	{Label: "Small"},
	{Label: "Medium"},
	{Label: "Large"},
	{Label: "Extra large", Disabled: true},
}

// view is a select of items inside a page, for the tests to reach.
func view(selected *ui.Signal[int], opts ...dropdown.Option) func() {
	return viewOn(page, selected, opts...)
}

// viewOn is view on a page of the given color, for the pixel tests.
func viewOn(bg sty.Color, selected *ui.Signal[int], opts ...dropdown.Option) func() {
	return func() {
		opts := append([]dropdown.Option{dropdown.Name("Size")}, opts...)
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(20)).Children(func() {
			dropdown.New(selected, items, opts...).Style(sty.Width(200))
		})
	}
}

// trigger returns the select's trigger and fails the test without one.
func trigger(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RolePopUpButton, "Size")
	if !ok {
		t.Fatal("no trigger named Size")
	}
	return a
}

// open opens the select and lets the popup settle.
func open(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	a := trigger(t, tt)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	return trigger(t, tt)
}

// option returns the box of the option named label, failing the test without
// one.
func option(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleListItem, label)
	if !ok {
		t.Fatalf("no option %q", label)
	}
	return a
}

// choose clicks the option named label.
func choose(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a := option(t, tt, label)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
}

func TestClickChoosesAnOption(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	if a := trigger(t, tt); a.Bounds.W != 200 {
		t.Errorf("trigger is %v wide; want 200", a.Bounds.W)
	}
	open(t, tt)
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList {
			found = true
			break
		}
	}
	if !found {
		t.Error("no list box")
	}
	for _, item := range items {
		if _, ok := tt.AccessByRole(ui.RoleListItem, item.Label); !ok {
			t.Errorf("no option %q", item.Label)
		}
	}
	choose(t, tt, "Large")
	if selected.Peek() != 2 {
		t.Errorf("clicking Large chose %d; want 2", selected.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Large"); ok {
		t.Error("the popup is still open")
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Large") {
		t.Error("the trigger does not show the choice")
	}
}

func TestPlaceholder(t *testing.T) {
	selected := ui.NewSignal(-1)
	tt := ui.NewTester(view(selected, dropdown.Placeholder("Choose a size")), 300, 240)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Choose a size") {
		t.Fatal("the trigger does not show the placeholder")
	}
	open(t, tt)
	choose(t, tt, "Small")
	if selected.Peek() != 0 {
		t.Errorf("choosing Small left %d; want 0", selected.Peek())
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Choose a size") {
		t.Error("the placeholder still shows after a choice")
	}
}

func TestKeyboard(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !trigger(t, tt).Focused {
		t.Fatal("Tab did not focus the trigger")
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(250 * time.Millisecond)
	// Down opens the popup with the choice highlighted; the next Down steps
	// over it, the next past it.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if selected.Peek() != 2 {
		t.Errorf("Down twice then Enter chose %d; want 2", selected.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Large"); ok {
		t.Error("the popup stayed open after Enter")
	}
	// Home and End move the highlight while the popup is open.
	tt.Key(0, ui.KeyDown)
	tt.Advance(150 * time.Millisecond)
	tt.Key(0, ui.KeyEnd)
	if a := option(t, tt, "Large"); !a.Selected {
		t.Errorf("End left the highlight on %+v; want Large", a)
	}
	tt.Key(0, ui.KeyHome)
	if a := option(t, tt, "Small"); !a.Selected {
		t.Errorf("Home left the highlight on %+v; want Small", a)
	}
}

func TestEscapeCloses(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	open(t, tt)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Small"); ok {
		t.Error("Escape did not close the popup")
	}
	if selected.Peek() != 0 {
		t.Errorf("Escape chose %d; want the choice left alone", selected.Peek())
	}
	if !trigger(t, tt).Focused {
		t.Error("Escape took the focus off the trigger")
	}
}

func TestDisabledOption(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	open(t, tt)
	if a := option(t, tt, "Extra large"); !a.Disabled {
		t.Errorf("Extra large reads as %+v; want it disabled", a)
	}
	choose(t, tt, "Extra large")
	if selected.Peek() != 0 {
		t.Errorf("a disabled option was chosen: %d", selected.Peek())
	}
	// The keys step over it: End lands on Large, the last enabled option.
	tt.Key(0, ui.KeyEnd)
	if a := option(t, tt, "Large"); !a.Selected {
		t.Errorf("End left the highlight on %+v; want Large, past the disabled option", a)
	}
}

func TestChangedAndOnChange(t *testing.T) {
	selected := ui.NewSignal(0)
	changes, last, reported := 0, -1, false
	view := func() {
		s := dropdown.New(selected, items,
			dropdown.Name("Size"),
			dropdown.OnChange(func(i int) { changes++; last = i }))
		s.OnChange(func() { reported = true })
	}
	tt := ui.NewTester(view, 300, 240)
	tt.Advance(200 * time.Millisecond)
	open(t, tt)
	choose(t, tt, "Medium")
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

func TestExternalChoice(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	selected.Set(2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Large") {
		t.Error("the trigger did not follow the choice the app set")
	}
}

func TestSizes(t *testing.T) {
	for _, tc := range []struct {
		size   dropdown.Size
		height float32
	}{
		{dropdown.SM, 28},
		{dropdown.MD, 32},
		{dropdown.LG, 36},
	} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(view(selected, tc.size), 300, 260)
		tt.Advance(200 * time.Millisecond)
		a := trigger(t, tt)
		if math.Abs(float64(a.Bounds.H-tc.height)) > 0.01 {
			t.Errorf("%v: trigger is %v tall; want %v", tc.size, a.Bounds.H, tc.height)
		}
		open(t, tt)
		if got := option(t, tt, "Small").Bounds.H; math.Abs(float64(got-tc.height)) > 0.01 {
			t.Errorf("%v: option is %v tall; want %v", tc.size, got, tc.height)
		}
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []dropdown.Option
	}{
		{"solid", nil},
		{"liquid", []dropdown.Option{dropdown.Liquid(true)}},
		{"lens", []dropdown.Option{dropdown.LiquidWith(func(th theme.Theme) (ui.Material, ui.Material, ui.Material) {
			return clearMaterial(), glassMaterial(), clearMaterial()
		})}},
		{"lens-default", []dropdown.Option{dropdown.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, dark := range []bool{false, true} {
				selected := ui.NewSignal(0)
				tt := ui.NewTester(view(selected, tc.opts...), 300, 240)
				tt.SetScale(1)
				tt.SetDark(dark)
				tt.Advance(250 * time.Millisecond)
				open(t, tt)
				if tt.Image() == nil {
					t.Fatalf("dark=%v: nothing drawn", dark)
				}
				choose(t, tt, "Medium")
				if selected.Peek() != 1 {
					t.Errorf("dark=%v: choosing Medium left %d", dark, selected.Peek())
				}
			}
		})
	}
}

// clearMaterial and glassMaterial are the lens face's materials, with the full
// optics a tester needs to show them.
func clearMaterial() ui.Material {
	return liquid.Material{Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true, SoftwareLens: true}
}

func glassMaterial() ui.Material {
	return liquid.Material{Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, SoftwareLens: true}
}

// TestFieldFace checks the trigger's face: the field's fill over the page, in
// a hairline, lit along its top edge.
func TestFieldFace(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 320, 120)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	a := trigger(t, tt)
	at := func(x, y int) (uint8, uint8, uint8) {
		img := tt.Image()
		i := img.PixOffset(x, y)
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// Clear of the label, the icon and the chevron: 60% white over the page.
	r, _, _ := at(int(a.Bounds.X+a.Bounds.W/2), int(a.Bounds.Y+4))
	if want := 0.6*255 + 0.4*200; math.Abs(float64(r)-want) > 3 {
		t.Errorf("trigger face = %d; want %.0f", r, want)
	}
	if r, _, _ := at(int(a.Bounds.X), int(a.Bounds.Y+a.Bounds.H/2)); r > 180 {
		t.Errorf("the trigger's hairline reads %d over a page of 200; want it darker", r)
	}
}

// TestPopupFace checks the popup: nearly white glass over the page, with the
// option highlighted lying darker on it.
func TestPopupFace(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 320, 260)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	open(t, tt)
	first := option(t, tt, "Small")
	second := option(t, tt, "Medium")
	at := func(x, y float32) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(x), int(y))
		return img.Pix[i]
	}
	// The popup's fill, in its padding above the first option.
	popup := at(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y-2)
	if popup < 230 {
		t.Errorf("the popup's pane reads %d over a page of 200; want the thickest glass", popup)
	}
	// The highlighted option (the choice, on opening) lies darker than the
	// one beside it, clear of the label and the check.
	lit := at(first.Bounds.X+first.Bounds.W-40, first.Bounds.Y+first.Bounds.H/2)
	plain := at(second.Bounds.X+second.Bounds.W-40, second.Bounds.Y+second.Bounds.H/2)
	if lit >= plain {
		t.Errorf("the highlighted option reads %d, the plain one %d; want the highlight darker", lit, plain)
	}
}

// TestCheckMark checks that the option chosen keeps a check, in the column
// every option reserves for it.
func TestCheckMark(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 320, 260)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	open(t, tt)
	// Move the highlight off the choice, so that the check is what shows.
	tt.Key(0, ui.KeyDown)
	tt.Advance(250 * time.Millisecond)
	chosen := option(t, tt, "Small")
	other := option(t, tt, "Medium")
	dark := func(r ui.Rect) int {
		img := tt.Image()
		n := 0
		for y := int(r.Y + 6); y < int(r.Y+r.H-6); y++ {
			for x := int(r.X + r.W - 30); x < int(r.X+r.W-8); x++ {
				if img.RGBAAt(x, y).R < 150 {
					n++
				}
			}
		}
		return n
	}
	if got, want := dark(chosen.Bounds), dark(other.Bounds); got <= want {
		t.Errorf("the chosen option's check column has %d dark pixels, the plain one %d; want the check", got, want)
	}
}

// TestFocusLine checks that the trigger lights its hairline while the keyboard
// is on it, as a field does.
func TestFocusLine(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(view(selected, dropdown.Liquid(liquid)), 320, 120)
		tt.SetScale(1)
		a := trigger(t, tt)
		edge := func() uint8 {
			return tt.Image().RGBAAt(int(a.Bounds.X), int(a.Bounds.Y+a.Bounds.H/2)).R
		}
		idle := edge()
		tt.Key(0, ui.KeyTab)
		tt.Advance(300 * time.Millisecond)
		if !trigger(t, tt).Focused || edge() >= idle {
			t.Errorf("liquid=%v: idle edge %d, focused %d; want it darker", liquid, idle, edge())
		}
	}
}

func TestDisabledTrigger(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected, dropdown.Disabled(true)), 320, 120)
	tt.Advance(200 * time.Millisecond)
	if a := trigger(t, tt); !a.Disabled {
		t.Errorf("the trigger reads as %+v; want it disabled", a)
	}
	tt.ClickAt(ui.Point{X: 110, Y: 40})
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Small"); ok {
		t.Error("a disabled select opened")
	}
}

func TestInvalidTrigger(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected, dropdown.Invalid(true)), 320, 120)
	tt.Advance(250 * time.Millisecond)
	if a := trigger(t, tt); !a.Invalid {
		t.Errorf("the trigger reads as %+v; want it invalid", a)
	}
}

func TestSelected(t *testing.T) {
	if got := (dropdown.Dropdown{}).Selected(); got >= 0 {
		t.Errorf("a zero select reports %d; want no choice", got)
	}
	selected := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		s := dropdown.New(selected, items, dropdown.Name("Size"))
		if s.Selected() != 2 {
			t.Errorf("Selected = %d; want 2", s.Selected())
		}
	}, 300, 120)
	tt.Frame()
}

func TestAccessibleName(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 300, 240)
	tt.Advance(200 * time.Millisecond)
	a := trigger(t, tt)
	if a.Name != "Size" {
		t.Errorf("the trigger is named %q; want Size", a.Name)
	}
	open(t, tt)
	if a, ok := tt.AccessByRole(ui.RoleListItem, "Medium"); !ok || a.Name != "Medium" {
		t.Errorf("the option reads as %+v, found %v; want it named Medium", a, ok)
	}
}

func TestLabels(t *testing.T) {
	labels := dropdown.Labels("a", "b")
	if len(labels) != 2 || labels[0].Label != "a" || labels[1].Label != "b" {
		t.Errorf("Labels = %+v", labels)
	}
	for _, size := range dropdown.Sizes {
		if size.String() == "" || strings.HasPrefix(size.String(), "size(") {
			t.Errorf("%v has no name", size)
		}
	}
}

// TestOptionIconsAlign checks that every option reserves the same icon column
// when one of them has an icon, so the labels share a left edge.
func TestOptionIconsAlign(t *testing.T) {
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="7"/></svg>`))
	selected := ui.NewSignal(-1)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			dropdown.New(selected, []dropdown.Item{
				{Label: "Inbox", Leading: icon},
				{Label: "Archive of everything"},
				{Label: "Go"},
			}, dropdown.Name("Size"), dropdown.Placeholder("Choose")).Style(sty.Width(220))
		})
	}
	tt := ui.NewTester(view, 320, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	open(t, tt)
	want := float32(-1)
	for _, label := range []string{"Inbox", "Archive of everything", "Go"} {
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
}

// TestFollowsThePointer checks that a trigger pressed and dragged follows the
// pointer just enough to read as glass, and settles back.
func TestFollowsThePointer(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 420, 140)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	before := trigger(t, tt)
	x, y := before.Bounds.X+before.Bounds.W/2, before.Bounds.Y+before.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	after := trigger(t, tt)
	beforeCenter := before.Bounds.X + before.Bounds.W/2
	if center := after.Bounds.X + after.Bounds.W/2; center <= beforeCenter+0.05 {
		t.Errorf("the trigger's middle is at %v after a 30 DIP drag from %v; want it to follow", center, beforeCenter)
	}
	if after.Bounds.W <= before.Bounds.W+0.2 {
		t.Errorf("the trigger is %v wide after the drag; want it stretched from %v", after.Bounds.W, before.Bounds.W)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
	tt.Advance(700 * time.Millisecond)
	settled := trigger(t, tt)
	if math.Abs(float64(settled.Bounds.X+settled.Bounds.W/2-beforeCenter)) > 0.75 {
		t.Errorf("the trigger settled at %v; want its place %v", settled.Bounds.X+settled.Bounds.W/2, beforeCenter)
	}
}

func TestOpenAndSelected(t *testing.T) {
	selected := ui.NewSignal(1)
	opened := false
	tt := ui.NewTester(func() {
		s := dropdown.New(selected, items, dropdown.Name("Size"))
		ui.Effect(func() { opened = s.Open() })
	}, 300, 240)
	tt.Advance(200 * time.Millisecond)
	if opened {
		t.Fatal("the popup starts open")
	}
	open(t, tt)
	if !opened {
		t.Error("Open did not report the popup")
	}
}

// TestLongListScrolls checks that a select with more options than the popup
// holds scrolls to the one the keys move to, and chooses it.
func TestLongListScrolls(t *testing.T) {
	options := make([]dropdown.Item, 40)
	for i := range options {
		options[i].Label = fmt.Sprintf("Option %02d", i)
	}
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			dropdown.New(selected, options, dropdown.Name("Long")).Style(sty.Width(200))
		})
	}, 360, 500)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	a, ok := tt.AccessByRole(ui.RolePopUpButton, "Long")
	if !ok {
		t.Fatal("no trigger")
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	first, ok := tt.AccessByRole(ui.RoleListItem, "Option 00")
	if !ok {
		t.Fatal("no first option")
	}
	// The popup is capped, so the first option sits just below the trigger and
	// the rest is scrolled to.
	if first.Bounds.Y < a.Bounds.Y+a.Bounds.H {
		t.Errorf("the first option starts at %v, above the trigger's foot %v", first.Bounds.Y, a.Bounds.Y+a.Bounds.H)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Advance(300 * time.Millisecond)
	last, ok := tt.AccessByRole(ui.RoleListItem, "Option 39")
	if !ok {
		t.Fatal("no last option")
	}
	if !last.Selected {
		t.Errorf("End left the highlight on %+v; want the last option", last)
	}
	if last.Bounds.Y < 0 || last.Bounds.Y+last.Bounds.H > 500 {
		t.Errorf("the last option is at %v; want it scrolled into the window", last.Bounds)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(200 * time.Millisecond)
	if selected.Peek() != 39 {
		t.Errorf("Enter chose %d; want 39", selected.Peek())
	}
}

// TestPopupUnfolds checks the popup's entrance: it starts transparent and
// grows in to the thickest pane rather than appearing whole.
func TestPopupUnfolds(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 360, 320)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	a := trigger(t, tt)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	var panel ui.Rect
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleList {
			panel = info.Bounds
			break
		}
	}
	if panel.W <= 0 || panel.H <= 0 {
		t.Fatal("no popup")
	}
	// The middle of the second option, clear of the label, the check and the
	// state on the first.
	x, y := int(panel.X+panel.W-40), int(panel.Y+54)
	early := tt.Image().RGBAAt(x, y).R
	tt.Advance(60 * time.Millisecond)
	mid := tt.Image().RGBAAt(x, y).R
	tt.Advance(400 * time.Millisecond)
	settled := tt.Image().RGBAAt(x, y).R
	if early >= mid || mid >= settled {
		t.Errorf("the popup reads %d, %d and %d as it opens; want it to fade in", early, mid, settled)
	}
	if settled < 235 {
		t.Errorf("the open popup's pane reads %d; want the thickest glass over the page", settled)
	}
}

// TestHoverSlidesTheHighlight checks that moving the pointer from one option
// to another slides the one state there on a spring, rather than switching it.
func TestHoverSlidesTheHighlight(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(view(selected), 360, 320)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	open(t, tt)
	tt.Advance(300 * time.Millisecond)
	small := option(t, tt, "Small")
	medium := option(t, tt, "Medium")
	// A column clear of the label and the check.
	x := int(small.Bounds.X + small.Bounds.W - 40)
	at := func(r ui.Rect) uint8 { return tt.Image().RGBAAt(x, int(r.Y+r.H/2)).R }
	before, plain := at(small.Bounds), at(medium.Bounds)
	if before >= plain {
		t.Fatalf("the choice's state reads %d, the plain option %d; want the state darker", before, plain)
	}
	// The pointer moves to Medium: the state starts its slide at Small, so it
	// is still there as the frame begins.
	tt.MoveTo(ui.Point{X: medium.Bounds.X + medium.Bounds.W/2, Y: medium.Bounds.Y + medium.Bounds.H/2})
	tt.Frame()
	if lagging := at(small.Bounds); lagging > before+2 {
		t.Errorf("the state reads %d at Small as the pointer moves; want its %d", lagging, before)
	}
	// It arrives at Medium after the spring settles.
	tt.Advance(500 * time.Millisecond)
	if from, to := at(small.Bounds), at(medium.Bounds); to >= from {
		t.Errorf("the state did not slide: Small reads %d, Medium %d", from, to)
	}
}

// TestGlassHoverSlidesTheHighlight checks the same slide on a glass popup,
// where the state is a pane of the plugin's clear glass.
func TestGlassHoverSlidesTheHighlight(t *testing.T) {
	selected := ui.NewSignal(0)
	// A dark page, so the glass state stands out from the plain option.
	tt := ui.NewTester(viewOn(sty.RGB(20, 22, 26), selected, dropdown.Liquid(true), dropdown.Highlight(dropdown.Glass)), 360, 320)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	open(t, tt)
	tt.Advance(300 * time.Millisecond)
	small := option(t, tt, "Small")
	medium := option(t, tt, "Medium")
	x := int(small.Bounds.X + small.Bounds.W - 40)
	at := func(r ui.Rect) uint8 { return tt.Image().RGBAAt(x, int(r.Y+r.H/2)).R }
	smallBefore, mediumBefore := at(small.Bounds), at(medium.Bounds)
	if smallBefore <= mediumBefore {
		t.Fatalf("the glass state reads %d on the choice, %d on the plain option; want it lighter", smallBefore, mediumBefore)
	}
	tt.MoveTo(ui.Point{X: medium.Bounds.X + medium.Bounds.W/2, Y: medium.Bounds.Y + medium.Bounds.H/2})
	tt.Advance(500 * time.Millisecond)
	smallAfter, mediumAfter := at(small.Bounds), at(medium.Bounds)
	if mediumAfter <= smallAfter {
		t.Errorf("the glass state did not slide: Small reads %d, Medium %d", smallAfter, mediumAfter)
	}
	if smallAfter >= smallBefore {
		t.Errorf("the glass state did not leave Small: %d, was %d", smallAfter, smallBefore)
	}
}

// TestClearableSearchAndGroups checks Clearable, MaxHeight, Searchable, and
// Group/Divider options on dropdown.
func TestClearableSearchAndGroups(t *testing.T) {
	choice := ui.NewSignal(1)
	last := 99
	items := []dropdown.Item{
		{Label: "Apple", Group: "Fruit"},
		{Label: "Banana", Group: "Fruit"},
		{Label: "Carrot", Group: "Vegetable", Divider: true},
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			dropdown.New(choice, items,
				dropdown.Name("Food"),
				dropdown.Placeholder("Pick one"),
				dropdown.Clearable(true),
				dropdown.Searchable(true),
				dropdown.SearchPlaceholder("Filter food"),
				dropdown.MaxHeight(200),
				dropdown.OnChange(func(i int) { last = i }),
			).Style(sty.Width(220))
		})
	}, 320, 320)
	tt.Advance(100 * time.Millisecond)

	// Clear resets selection to -1 and notifies OnChange.
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("clear button missing: %v", err)
	}
	if choice.Peek() != -1 || last != -1 {
		t.Errorf("after Clear choice=%d last=%d; want -1, -1", choice.Peek(), last)
	}

	// Open popup, verify groups render, and filter via Searchable.
	if err := tt.Click("Food"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Fruit") || !tt.HasText("Vegetable") {
		t.Errorf("expected group headings Fruit and Vegetable, got %v", tt.Texts())
	}
	if err := tt.Click("Search options"); err != nil {
		t.Fatalf("search input missing: %v", err)
	}
	tt.Type("car")
	tt.Advance(100 * time.Millisecond)
	if tt.HasText("Apple") {
		t.Error("Apple should be filtered out by query 'car'")
	}
	if !tt.HasText("Carrot") {
		t.Error("Carrot should match query 'car'")
	}
}

func TestPill(t *testing.T) {
	selected := ui.NewSignal(0)
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				dropdown.New(selected, dropdown.Labels("Alpha", "Beta"), dropdown.Name("Pick"), dropdown.Pill(pill))
			})
		}, 320, 220)
		tt.Advance(150 * time.Millisecond)
		if err := tt.Click("Pick"); err != nil {
			t.Fatalf("pill=%v: %v", pill, err)
		}
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil || !tt.HasText("Beta") {
			t.Fatalf("pill=%v: popup did not open cleanly", pill)
		}
	}
}

func TestDisableOpenDropdownBlocksSelection(t *testing.T) {
	value := ui.NewSignal(0)
	off := ui.NewSignal(false)
	tt := ui.NewTester(view(value, dropdown.Disabled(off)), 300, 240)
	defer tt.Close()
	open(t, tt)
	off.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Large"); ok {
		choose(t, tt, "Large")
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Large"); ok {
		t.Fatal("disabled dropdown still open")
	}
	if value.Peek() != 0 {
		t.Fatalf("disabled dropdown changed to %d", value.Peek())
	}
}
