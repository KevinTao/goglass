package callout_test

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/callout"
	"github.com/kevintao/goglass/theme"
)

func TestResolvePlacementFlipAndClamp(t *testing.T) {
	// Near the top edge: SideTop should flip to SideBottom.
	pl := callout.ResolvePlacement(
		ui.Rect{X: 200, Y: 20, W: 0, H: 0},
		220, 140,
		800, 600,
		callout.SideTop, callout.SideTop,
		callout.AlignStart,
		4, 20, 9, 14, 10,
	)
	if pl.Side != callout.SideBottom {
		t.Fatalf("expected flip to SideBottom near top edge, got %v", pl.Side)
	}
	if pl.Body.Y < 20 {
		t.Fatalf("expected body below origin, got Y=%v", pl.Body.Y)
	}

	// Near the bottom edge: SideBottom should flip to SideTop.
	pl = callout.ResolvePlacement(
		ui.Rect{X: 200, Y: 580, W: 0, H: 0},
		220, 140,
		800, 600,
		callout.SideBottom, callout.SideBottom,
		callout.AlignCenter,
		4, 20, 9, 14, 10,
	)
	if pl.Side != callout.SideTop {
		t.Fatalf("expected flip to SideTop near bottom edge, got %v", pl.Side)
	}
	if pl.Body.Y+pl.Body.H > 580 {
		t.Fatalf("expected body above origin, got bottom=%v", pl.Body.Y+pl.Body.H)
	}

	// Near right edge: body clamped within viewport, tip stays on panel edge.
	pl = callout.ResolvePlacement(
		ui.Rect{X: 790, Y: 300, W: 0, H: 0},
		220, 120,
		800, 600,
		callout.SideTop, callout.SideTop,
		callout.AlignCenter,
		4, 20, 9, 14, 10,
	)
	if pl.Body.X+pl.Body.W > 790.5 {
		t.Fatalf("body overflows right margin: %+v", pl.Body)
	}
	if pl.TipPos < pl.Body.X+14 || pl.TipPos > pl.Body.X+pl.Body.W-14 {
		t.Fatalf("tipPos %v outside safe edge of body %+v", pl.TipPos, pl.Body)
	}
}

func TestPaintAllSidesSoftwareAndShader(t *testing.T) {
	sides := []callout.Side{callout.SideTop, callout.SideBottom, callout.SideLeft, callout.SideRight}
	for _, side := range sides {
		for _, softLens := range []bool{false, true} {
			s := side
			sl := softLens
			tt := ui.NewTester(func() {
				th := theme.Resolve(ui.Current())
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(40, 60, 80))).Draw(func(p *ui.Painter, _ ui.Rect) {
					body := ui.Rect{X: 80, Y: 80, W: 200, H: 120}
					tip := float32(130)
					if s == callout.SideLeft || s == callout.SideRight {
						tip = 140
					}
					callout.Paint(p, th, s, callout.Frame{
						Body:       body,
						Radius:     14,
						TipPos:     tip,
						ArrowW:     20,
						ArrowH:     9,
						OuterAlpha: 1,
					}, callout.SurfaceOptions{
						Skin:         callout.SkinLens,
						SoftwareLens: sl,
						ShadowAlpha:  1,
						Opacity:      1,
					})
				})
			}, 360, 280)
			if img := tt.Image(); img == nil {
				t.Fatalf("side=%v softwareLens=%v: rendered nil image", s, sl)
			}
		}
	}
}
