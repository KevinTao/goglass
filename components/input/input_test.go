package input_test

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/input"
)

func TestTyping(t *testing.T) {
	value := ui.NewSignal("")
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			input.New(value, input.Placeholder("you@example.com"), input.Name("Email"))
		})
	}
	tt := ui.NewTester(view, 360, 100)
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Email"); !ok || a.Placeholder != "you@example.com" {
		t.Fatalf("placeholder is %q, found %v", a.Placeholder, ok)
	}
	if err := tt.Click("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ada@example.com")
	if value.Peek() != "ada@example.com" {
		t.Errorf("the field holds %q", value.Peek())
	}
}

func TestStates(t *testing.T) {
	value := ui.NewSignal("read me")
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
			input.New(value, input.Name("Disabled"), input.Disabled(true))
			input.New(value, input.Name("Wrong"), input.Invalid(true))
			input.New(value, input.Name("Liquid"), input.Liquid(true))
		})
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Advance(200e6)
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Disabled"); !ok || !a.Disabled {
		t.Errorf("the disabled field reads as %+v, found %v", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleTextField, "Wrong"); !ok || !a.Invalid {
		t.Errorf("the invalid field reads as %+v, found %v", a, ok)
	}
	if tt.Image() == nil {
		t.Error("nothing drawn")
	}
}

// TestFieldFace checks the field's pane: the design system's field fill over the
// page, inside a hairline.
func TestFieldFace(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	value := ui.NewSignal("")
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			input.New(value, input.Name("Empty"))
		})
	}
	tt := ui.NewTester(view, 320, 80)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	img := tt.Image()
	at := func(x, y int) (uint8, uint8, uint8) {
		i := img.PixOffset(x, y)
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// Half way along, clear of the caret: 60% white over the page.
	r, _, _ := at(160, 36)
	if want := 0.6*255 + 0.4*200; math.Abs(float64(r)-want) > 3 {
		t.Errorf("field face = %d; want %.0f", r, want)
	}
	// The hairline sits on its edge, over the page (background-clip), and
	// reads against it.
	if r, _, _ := at(20, 36); r > 180 {
		t.Errorf("the field's hairline reads %d over a page of 200; want at least 20 darker", r)
	}
}

func TestClearingPlaceholder(t *testing.T) {
	value, hint := ui.NewSignal(""), ui.NewSignal("Email address")
	tt := ui.NewTester(func() {
		input.New(value, input.Name("email"), input.Placeholder(hint))
	}, 240, 80)
	for _, want := range []string{hint.Peek(), "", "New hint"} {
		hint.Set(want)
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleTextField, "email")
		if !ok || a.Placeholder != want {
			t.Fatalf("got placeholder %q, want %q", a.Placeholder, want)
		}
	}
}

func TestFocusHairline(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		for _, keyboard := range []bool{false, true} {
			value := ui.NewSignal("")
			var shell input.Input
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(200, 210, 220)), sty.Padding(10)).Children(func() {
					shell = input.New(value, input.Name("field"), input.Liquid(liquid))
					input.New(value, input.Name("next"))
				})
			}, 240, 100)
			tt.SetScale(1)
			a, ok := tt.AccessByRole(ui.RoleTextField, "field")
			if !ok {
				t.Fatal("missing field")
			}
			edge := func() uint8 { return tt.Image().RGBAAt(int(shell.LayoutBounds().X), int(a.Bounds.Y+a.Bounds.H/2)).R }
			idle := edge()
			if keyboard {
				tt.Key(0, ui.KeyTab)
			} else if err := tt.Click("field"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if !tt.Focused("field") || edge() >= idle {
				t.Errorf("liquid=%v keyboard=%v: idle edge %d, focused %d", liquid, keyboard, idle, edge())
			}
			if err := tt.Click("next"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if edge() != idle {
				t.Errorf("liquid=%v keyboard=%v: edge after blur %d, want %d", liquid, keyboard, edge(), idle)
			}
		}
	}
}

// TestFollowsThePointer checks that a field pressed and dragged follows the
// pointer just enough to read as glass, and settles back.
func TestFollowsThePointer(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			input.New(value, input.Name("Email"), input.Placeholder("you@example.com"))
		})
	}, 420, 120)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	before, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatal("no field")
	}
	x, y := before.Bounds.X+before.Bounds.W/2, before.Bounds.Y+before.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	after, _ := tt.AccessByRole(ui.RoleTextField, "Email")
	beforeCenter := before.Bounds.X + before.Bounds.W/2
	if center := after.Bounds.X + after.Bounds.W/2; center <= beforeCenter+0.05 {
		t.Errorf("the field's middle is at %v after a 30 DIP drag from %v; want it to follow", center, beforeCenter)
	}
	if after.Bounds.W <= before.Bounds.W+0.2 {
		t.Errorf("the field is %v wide after the drag; want it stretched from %v", after.Bounds.W, before.Bounds.W)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
	tt.Advance(700 * time.Millisecond)
	settled, _ := tt.AccessByRole(ui.RoleTextField, "Email")
	if math.Abs(float64(settled.Bounds.X+settled.Bounds.W/2-beforeCenter)) > 0.75 {
		t.Errorf("the field settled at %v; want its place %v", settled.Bounds.X+settled.Bounds.W/2, beforeCenter)
	}
}

// TestDraggingStillSelectsText checks that the little follow a field makes does
// not take over the drag: pressing and moving still selects text.
func TestDraggingStillSelectsText(t *testing.T) {
	value := ui.NewSignal("hello world")
	var field input.Input
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			field = input.New(value, input.Name("Email"))
		})
	}
	tt := ui.NewTester(view, 420, 120)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	a, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatal("no field")
	}
	x, y := a.Bounds.X+12, a.Bounds.Y+a.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 3; i++ {
		tt.MoveTo(ui.Point{X: x + 40*float32(i)/3, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	start, end := field.TextSelection()
	if start == end {
		t.Errorf("dragging left the caret at %d; want a selected range", start)
	}
	tt.Release(ui.Point{X: x + 40, Y: y})
	tt.Frame()
}

// TestPressedFieldLightsThePointer checks the highlight on a pressed field.
func TestPressedFieldLightsThePointer(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			input.New(value, input.Name("Email"), input.Placeholder("you@example.com"))
		})
	}, 420, 120)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatal("no field")
	}
	at := func(r ui.Rect) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(r.X+r.W-12), int(r.Y+r.H/2))
		return img.Pix[i]
	}
	rest := at(info.Bounds)
	tt.Press(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}, 0)
	tt.Advance(200 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RoleTextField, "Email")
	if lit := at(pressed.Bounds); lit <= rest+2 {
		t.Errorf("the pressed field is %d at the pointer; want more than %d", lit, rest+2)
	}
}

// TestPressGrowthCarriesTheText checks that a pressed field grows its text with
// it.
func TestPressGrowthCarriesTheText(t *testing.T) {
	value := ui.NewSignal("hello world")
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			input.New(value, input.Name("Email"))
		})
	}, 420, 120)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	info, _ := tt.AccessByRole(ui.RoleTextField, "Email")
	b := info.Bounds
	glyphs := func(r ui.Rect) int {
		img := tt.Image()
		x0, x1 := 10000, -1
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if img.RGBAAt(x, y).R < 80 {
					x0, x1 = min(x0, x), max(x1, x)
				}
			}
		}
		return x1 - x0 + 1
	}
	w0 := glyphs(b)
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleTextField, "Email")
	if w1 := glyphs(info.Bounds); w1 <= w0+1 {
		t.Errorf("the text is %d wide pressed, was %d; want it to grow with the field", w1, w0)
	}
}

// TestFaces checks Solid, Liquid and Lens skins on a text field.
func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []input.Option
	}{
		{"solid", []input.Option{input.Lens(true), input.Solid(true)}},
		{"liquid", []input.Option{input.Liquid(true)}},
		{"lens", []input.Option{input.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal("")
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]input.Option{input.Name("Email"), input.Placeholder("you@example.com")}, tc.opts...)
					input.New(v, opts...)
				})
			}, 320, 100)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s field drew nothing", tc.name)
			}
			if err := tt.Click("Email"); err != nil {
				t.Fatal(err)
			}
			tt.Type("hi")
			if v.Peek() != "hi" {
				t.Errorf("%s field holds %q; want hi", tc.name, v.Peek())
			}
		})
	}
}

// TestAdornmentsAndCallbacks checks Sizes, Clearable, PasswordToggle, OnChange
// and OnSubmit on input.
func TestAdornmentsAndCallbacks(t *testing.T) {
	val := ui.NewSignal("secret")
	var lastChange, lastSubmit string
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8"/></svg>`))
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
			input.New(val,
				input.LG,
				input.Name("Secret"),
				input.Leading(icon),
				input.Password(true),
				input.PasswordToggle(true),
				input.Clearable(true),
				input.OnChange(func(s string) { lastChange = s }),
				input.OnSubmit(func(s string) { lastSubmit = s }),
			)
		})
	}, 360, 120)
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("Show password"); err != nil {
		t.Fatalf("password toggle missing: %v", err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide password"); !ok {
		t.Error("password toggle did not switch to Hide password")
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("clear button missing: %v", err)
	}
	if val.Peek() != "" {
		t.Errorf("value after Clear is %q; want empty", val.Peek())
	}
	if lastChange != "" {
		t.Errorf("OnChange reported %q; want empty", lastChange)
	}
	if err := tt.Click("Secret"); err != nil {
		t.Fatal(err)
	}
	tt.Type("abc")
	tt.Key(0, ui.KeyEnter)
	if lastChange != "abc" {
		t.Errorf("OnChange reported %q; want abc", lastChange)
	}
	if lastSubmit != "abc" {
		t.Errorf("OnSubmit reported %q; want abc", lastSubmit)
	}
}

func TestPill(t *testing.T) {
	val := ui.NewSignal("hello")
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12), sty.Gap(8)).Children(func() {
				input.New(val, input.Name("Plain"), input.Pill(pill), input.LG)
				input.New(val, input.Name("Search"), input.Pill(pill), input.Clearable(true), input.Liquid(true))
				input.New(val, input.Name("Lens"), input.Pill(pill), input.Lens(true))
			})
		}, 320, 180)
		tt.Advance(150 * time.Millisecond)
		if tt.Image() == nil {
			t.Fatalf("pill=%v: nil image", pill)
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Plain"); !ok {
			t.Errorf("pill=%v: missing Plain field", pill)
		}
	}
}
