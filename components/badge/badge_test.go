package badge_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
)

func TestVariantsSizesAndDismiss(t *testing.T) {
	dismissed := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Wrap().Fill().Padding(20).Gap(8).Children(func() {
			for _, v := range badge.Variants {
				badge.New(c, v.String(), v, badge.Dot(true))
			}
			for _, sz := range badge.Sizes {
				badge.New(c, sz.String(), sz, badge.Pill(false))
			}
			badge.New(c, "Removable", badge.Outline, badge.OnDismiss(func() { dismissed = true }))
		})
	}, 480, 180)
	tt.Advance(150 * time.Millisecond)
	if !tt.HasText("Removable") || !tt.HasText("success") {
		t.Fatalf("missing badge text: %v", tt.Texts())
	}
	if err := tt.Click("Dismiss Removable"); err != nil {
		t.Fatal(err)
	}
	if !dismissed {
		t.Error("OnDismiss did not run")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []badge.Option
	}{
		{"solid", []badge.Option{badge.Lens(true), badge.Solid(true)}},
		{"liquid", []badge.Option{badge.Liquid(true)}},
		{"lens", []badge.Option{badge.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Fill().Padding(20).Children(func() {
					badge.New(c, "Beta", append([]badge.Option{badge.Primary}, tc.opts...)...)
				})
			}, 200, 80)
			tt.Advance(150 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s badge drew nothing", tc.name)
			}
		})
	}
}
