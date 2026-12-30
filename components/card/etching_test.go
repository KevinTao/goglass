package card_test

import (
	"image"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/liquid"
)

func TestEtchingFollowsPointerAcrossUpdates(t *testing.T) {
	img := image.NewAlpha(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	mask := ui.NewBitmap(img)
	for _, tc := range []struct {
		name string
		opts []card.Option
	}{
		{"preview", nil},
		{"clickable", []card.Option{card.Interactive(true), card.Animated(false)}},
		{"pointer rim", []card.Option{card.LightPointer}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mounts := 0
			opacity := ui.NewSignal(float32(.8))
			template := &liquid.Material{SoftwareLens: true}
			tt := ui.NewTesterWith(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(30, 30, 30))).Children(func() {
					opts := []card.Option{
						card.LiquidWithFunc(func() ui.Material {
							m := *template
							m.Etching = &liquid.Etching{Mask: mask, PointerReveal: 1, Opacity: opacity.Get(), Color: sty.RGB(255, 255, 255)}
							return &m
						}),
						card.Content(func() { mounts++ }),
					}
					card.New(append(opts, tc.opts...)...).Style(sty.Width(180), sty.Height(96))
				})
			}, 200, 120, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			at := func(x int) int { return int(tt.Image().RGBAAt(x, 48).R) }
			base := at(45)
			tt.MoveTo(ui.Point{X: 45, Y: 48})
			bright := at(45)
			opacity.Set(.4)
			tt.Frame()
			dim := at(45)
			tt.MoveTo(ui.Point{X: 135, Y: 48})
			if bright <= dim+25 || dim <= base+25 || at(135) <= at(45)+25 {
				t.Errorf("pointer reveal failed: base=%d bright=%d dim=%d left=%d right=%d", base, bright, dim, at(45), at(135))
			}
			tt.MoveTo(ui.Point{X: 195, Y: 110})
			if at(135) != base || mounts != 1 {
				t.Errorf("after pointer exit: got %d, want %d; content mounted %d times", at(135), base, mounts)
			}
		})
	}
}
