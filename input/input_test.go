package input_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/input"
)

func TestTyping(t *testing.T) {
	value := ""
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			input.New(c, &value, input.Placeholder("you@example.com"), input.Name("Email"))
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
	if value != "ada@example.com" {
		t.Errorf("the field holds %q", value)
	}
}

func TestStates(t *testing.T) {
	value := "read me"
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			input.New(c, &value, input.Name("Disabled"), input.Disabled(true))
			input.New(c, &value, input.Name("Wrong"), input.Invalid(true))
			input.New(c, &value, input.Name("Liquid"), input.Liquid(true))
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
	page := ui.RGB(200, 210, 220)
	value := ""
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			input.New(c, &value, input.Name("Empty"))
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
	// The hairline sits on its edge, over the page (background-clip).
	if r, _, _ := at(20, 36); r > 210 {
		t.Errorf("no hairline at the field's edge: %d", r)
	}
}

func TestClearingPlaceholder(t *testing.T) {
	value, hint := "", "Email address"
	tt := ui.NewTester(func(c *ui.Context) {
		input.New(c, &value, input.Name("email"), input.Placeholder(hint))
	}, 240, 80)
	for _, want := range []string{hint, "", "New hint"} {
		hint = want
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
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Background(ui.RGB(200, 210, 220)).Padding(10).Children(func() {
					input.New(c, &value, input.Name("field"), input.Liquid(liquid))
					input.New(c, &value, input.Name("next"))
				})
			}, 240, 100)
			tt.SetScale(1)
			a, ok := tt.AccessByRole(ui.RoleTextField, "field")
			if !ok {
				t.Fatal("missing field")
			}
			edge := func() uint8 { return tt.Image().RGBAAt(int(a.Bounds.X), int(a.Bounds.Y+a.Bounds.H/2)).R }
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
