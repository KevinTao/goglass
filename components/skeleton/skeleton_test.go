package skeleton_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/skeleton"
	"github.com/kevintao/goglass/theme"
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

// A loading placeholder keeps a quiet reflection at both ends of its face.
// The vertical sides should never have a second bright line.
func TestSolidSkeletonRim(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		for _, scale := range []int{1, 2, 3} {
			tt := ui.NewTester(func() {
				ui.Current().SetTheme(th.UI())
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(8), sty.Background(th.Background)).Children(func() {
					skeleton.New(96, 24, skeleton.Solid(true), skeleton.Animated(false))
				})
			}, 112, 40)
			tt.SetScale(float32(scale))
			tt.Frame()
			img := tt.Image()
			at := func(x, y int) int { return int(img.RGBAAt(x, y).R) }
			cx, cy := 56*scale, 20*scale
			fill := at(cx, cy)
			top, bottom := at(cx, 8*scale+1), at(cx, 32*scale-2)
			if min(top, bottom) <= fill+3 || max(top, bottom)-min(top, bottom) > 4 {
				t.Errorf("dark=%v %dx: top=%d bottom=%d fill=%d", th.Dark, scale, top, bottom, fill)
			}
			if at(8*scale+1, cy) > fill+1 || at(104*scale-2, cy) > fill+1 {
				t.Errorf("dark=%v %dx: side reflection crossed the seam", th.Dark, scale)
			}
			tt.Close()
		}
	}
}
