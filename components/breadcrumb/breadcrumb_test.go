package breadcrumb_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/breadcrumb"
)

func TestClickAndCustomSeparator(t *testing.T) {
	chosen := -1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(10).Children(func() {
			breadcrumb.New(c, breadcrumb.Labels("Home", "Components", "Breadcrumb"),
				breadcrumb.Separator("/"),
				breadcrumb.OnSelect(func(i int) { chosen = i }))
		})
	}, 400, 120)
	tt.Advance(100 * time.Millisecond)

	if !tt.HasText("/") || !tt.HasText("Breadcrumb") {
		t.Fatalf("missing breadcrumb text: %v", tt.Texts())
	}
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	if chosen != 1 {
		t.Errorf("clicking Components reported %d; want 1", chosen)
	}
}

func TestFacesAndBare(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []breadcrumb.Option
	}{
		{"solid", []breadcrumb.Option{breadcrumb.Lens(true), breadcrumb.Solid(true)}},
		{"liquid", []breadcrumb.Option{breadcrumb.Liquid(true)}},
		{"lens", []breadcrumb.Option{breadcrumb.Lens(true)}},
		{"bare", []breadcrumb.Option{breadcrumb.Pill(false)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					breadcrumb.New(c, breadcrumb.Labels("Root", "Leaf"), tc.opts...)
				})
			}, 300, 80)
			tt.Advance(100 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s breadcrumb drew nothing", tc.name)
			}
		})
	}
}
