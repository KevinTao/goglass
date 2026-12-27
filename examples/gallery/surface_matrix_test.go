package main

import (
	"image"
	"os"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Compare the page alone, so the picker cannot hide a stale material.
func TestGallerySurfaceMatrix(t *testing.T) {
	if os.Getenv("GOGLASS_RENDER_MATRIX") != "1" {
		t.Skip("set GOGLASS_RENDER_MATRIX=1 to compare surface screenshots")
	}
	for _, skin := range []int{skinLens, skinSolid, skinLiquid} {
		for i, name := range pageNames {
			t.Run(skinNames[skin]+"/"+name, func(t *testing.T) {
				render := func(initial, target theme.SurfaceMode) *image.RGBA {
					app := newDemo()
					app.page.Set(i)
					app.skin.Set(skin)
					app.surface.Set(int(initial))
					tt := ui.NewTesterWith(func() {
						ui.Themed(app.light).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24), sty.Gap(22)).Children(func() {
							c := ui.Current()
							app.diagnostics.update(c)
							app.pageContent(c)
						})
					}, 900, 780, ui.TesterOptions{ReduceMotion: true})
					defer tt.Close()
					tt.SetScale(1)
					tt.Advance(300 * time.Millisecond)
					app.surface.Set(int(target))
					tt.Frame()
					tt.Advance(time.Second)
					return tt.Image()
				}
				for _, mode := range []theme.SurfaceMode{theme.SurfaceFlat, theme.SurfaceGlass} {
					initial := theme.SurfaceGlass
					if mode == theme.SurfaceGlass {
						initial = theme.SurfaceFlat
					}
					a, b := render(mode, mode), render(initial, mode)
					if a.Bounds().Empty() || a.Bounds() != b.Bounds() {
						t.Fatalf("unexpected image bounds %v, %v", a.Bounds(), b.Bounds())
					}
					different := 0
					var bounds image.Rectangle
					var maxDelta int
					for j := range a.Pix {
						delta := int(a.Pix[j]) - int(b.Pix[j])
						// Use the same antialiasing tolerance as the theme matrix.
						if delta > 12 || delta < -12 {
							different++
							x, y := (j%a.Stride)/4, j/a.Stride
							bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
							maxDelta = max(maxDelta, delta, -delta)
						}
					}
					if different > 0 {
						t.Errorf("mode %d differs from fresh mount in %d channels %v max %d", mode, different, bounds, maxDelta)
					}
				}
			})
		}
	}
}
