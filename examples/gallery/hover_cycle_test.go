package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHoverSweepAcrossGalleryPages(t *testing.T) {
	for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
		t.Run(skinNames[skin], func(t *testing.T) {
			app := newDemo()
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			defer tt.Close()

			for i, name := range pageNames {
				app.page.Set(i)
				tt.Advance(100 * time.Millisecond)
				for y := float32(70); y < height-60; y += 80 {
					for x := float32(220); x < width-60; x += 120 {
						p := ui.Point{X: x, Y: y}
						tt.MoveTo(p)
						tt.Advance(60 * time.Millisecond)
					}
				}
				// Also press & release on a point and sweep again.
				mid := ui.Point{X: 340, Y: 220}
				tt.Press(mid, 0)
				tt.Advance(60 * time.Millisecond)
				tt.Release(mid)
				tt.Advance(200 * time.Millisecond)
				tt.Scroll(ui.Point{X: width * 0.6, Y: height * 0.5}, 0, 300)
				tt.Advance(100 * time.Millisecond)
				_ = name
			}
		})
	}
}
