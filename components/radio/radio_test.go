package radio_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/radio"
	"github.com/kevintao/goglass/theme"
)

func TestClickAndOnChange(t *testing.T) {
	choice := ui.NewSignal(0)
	changes := 0
	last := -1
	reported := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			g := radio.New(choice, []radio.Item{
				{Label: "Starter", Description: "For solo projects."},
				{Label: "Pro", Description: "For small teams."},
				{Label: "Enterprise", Disabled: true},
			}, radio.Name("Plan"), radio.OnChange(func(i int) {
				changes++
				last = i
			}))
			g.OnChange(func() { reported = true })
		})
	}, 300, 200)

	if err := tt.Click("Pro"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if choice.Peek() != 1 || last != 1 || changes != 1 || !reported {
		t.Errorf("choice=%d last=%d changes=%d reported=%v; want 1, 1, 1, true", choice.Peek(), last, changes, reported)
	}
	// Disabled option does not change selection.
	if info, ok := tt.AccessByRole(ui.RoleRadio, "Enterprise"); !ok || !info.Disabled {
		t.Fatalf("expected disabled Enterprise radio, got %+v", info)
	} else {
		tt.ClickAt(ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + 8})
	}
	if choice.Peek() != 1 {
		t.Errorf("clicking disabled option changed choice to %d", choice.Peek())
	}
}

func TestFacesAndHorizontal(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []radio.Option
	}{
		{"solid", []radio.Option{radio.Lens(true), radio.Solid(true)}},
		{"liquid", []radio.Option{radio.Liquid(true)}},
		{"lens", []radio.Option{radio.Lens(true)}},
		{"custom", []radio.Option{radio.LiquidWith(func(t theme.Theme, chosen bool) ui.Material { return nil })}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			choice := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]radio.Option{radio.Horizontal(true), radio.LG}, tc.opts...)
					radio.New(choice, radio.Labels("A", "B", "C"), opts...)
				})
			}, 300, 100)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s radio drew nothing", tc.name)
			}
		})
	}
}
