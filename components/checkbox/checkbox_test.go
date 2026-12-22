package checkbox_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/checkbox"
	"github.com/kevintao/goglass/theme"
)

func TestClickAndOnChange(t *testing.T) {
	checked := ui.NewSignal(false)
	changes := 0
	last := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			checkbox.New(checked, checkbox.Label("Accept terms"),
				checkbox.Description("Required to continue."),
				checkbox.OnChange(func(v bool) {
					changes++
					last = v
				}))
		})
	}, 280, 100)

	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	if !ok {
		t.Fatal("no checkbox")
	}
	if info.Checked {
		t.Error("checkbox should start unchecked")
	}
	if err := tt.Click("Accept terms"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !checked.Peek() || !last || changes != 1 {
		t.Errorf("checked=%v last=%v changes=%d; want true, true, 1", checked.Peek(), last, changes)
	}
}

func TestKeyboardAndDisabled(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
			checkbox.New(a, checkbox.Label("Active"))
			checkbox.New(b, checkbox.Label("Locked"), checkbox.Disabled(true))
		})
	}, 240, 120)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !a.Peek() {
		t.Error("Space did not check active checkbox")
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "Locked"); !ok || !info.Disabled {
		t.Fatalf("expected disabled checkbox, got %+v", info)
	} else {
		tt.ClickAt(ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + 8})
	}
	if b.Peek() {
		t.Error("disabled checkbox toggled on click")
	}
}

func TestFacesSizesAndIndeterminate(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []checkbox.Option
	}{
		{"solid", []checkbox.Option{checkbox.Lens(true), checkbox.Solid(true)}},
		{"liquid", []checkbox.Option{checkbox.Liquid(true)}},
		{"lens", []checkbox.Option{checkbox.Lens(true)}},
		{"custom", []checkbox.Option{checkbox.LiquidWith(func(t theme.Theme, active bool) ui.Material { return nil })}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(8)).Children(func() {
					for _, sz := range checkbox.Sizes {
						opts := append([]checkbox.Option{sz, checkbox.Label(tc.name), checkbox.Indeterminate(true)}, tc.opts...)
						checkbox.New(v, opts...)
					}
				})
			}, 240, 160)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s checkbox drew nothing", tc.name)
			}
		})
	}
}
