package avatar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/avatar"
)

func TestInitialsSizesStatusAndGroup(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			ui.Row(c).Gap(8).Children(func() {
				for _, sz := range avatar.Sizes {
					avatar.New(c, "Ada Lovelace", sz, avatar.Status(avatar.Online))
				}
			})
			avatar.Group(c, []avatar.Member{
				{Name: "Ada Lovelace"},
				{Name: "Grace Hopper"},
				{Name: "Linus Torvalds"},
				{Name: "Ken Thompson"},
			}, 3, avatar.SM)
		})
	}, 360, 180)
	tt.Advance(150 * time.Millisecond)

	if !tt.HasText("AL") || !tt.HasText("GH") || !tt.HasText("+1") {
		t.Fatalf("missing avatar initials/overflow: %v", tt.Texts())
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []avatar.Option
	}{
		{"solid", []avatar.Option{avatar.Lens(true), avatar.Solid(true)}},
		{"liquid", []avatar.Option{avatar.Liquid(true)}},
		{"lens", []avatar.Option{avatar.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Fill().Padding(20).Children(func() {
					avatar.New(c, "Ada", append([]avatar.Option{avatar.Square(true)}, tc.opts...)...)
				})
			}, 120, 100)
			tt.Advance(150 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s avatar drew nothing", tc.name)
			}
		})
	}
}
