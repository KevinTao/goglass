package skeleton_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/skeleton"
)

func TestSkeletonAndLines(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []skeleton.Option
	}{
		{"solid", []skeleton.Option{skeleton.Lens(true), skeleton.Solid(true)}},
		{"liquid", []skeleton.Option{skeleton.Liquid(true)}},
		{"lens", []skeleton.Option{skeleton.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
					skeleton.New(40, 40, append([]skeleton.Option{skeleton.Circle(true)}, tc.opts...)...)
					skeleton.Lines(3, tc.opts...)
				})
			}, 300, 160)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s skeleton drew nothing", tc.name)
			}
		})
	}
}
