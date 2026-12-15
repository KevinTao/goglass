package segmented

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// TestLiftedLensCenterTracksLabelUnderAnimatedParentTransform presses a
// segment and, while it is held, animates the parent's translation, scale,
// rotation and skew. On every frame the lens box the overlay maps to the window
// must keep the same centre as the "Beta" segment.
func TestLiftedLensCenterTracksLabelUnderAnimatedParentTransform(t *testing.T) {
	active := 0
	var lensX, lensY float32
	var lensOK bool
	var progress float32
	var animated bool
	face := func(theme.Theme, ui.Color) (ui.Material, ui.Material) {
		return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
			liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		var tr ui.Transform
		if animated {
			tr = ui.Translation(3*progress, progress).
				Then(ui.Scaling(1+0.004*progress, 1+0.004*progress)).
				Then(ui.Rotation(progress * 2)).
				Then(ui.Skewing(progress*0.5, 0))
		}
		ui.Column(c).Fill().Padding(20).Children(func() {
			ui.Box(c).Size(300, 100).Transform(tr).Children(func() {
				seg := New(c, active, Labels("Alpha", "Beta", "Gamma"), LiquidWith(face),
					OnSelect(func(i int) { active = i }))
				list := seg.Element
				s := ui.Local[state](list, "gg:seg", func() state { return state{} })
				list.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if s == nil || !s.ready {
						return
					}
					lb := list.LayoutBounds()
					box := paneBox(ui.Rect{W: lb.W, H: lb.H}, s)
					place, ok := lifted.PlacementOf(list, box)
					lensOK = ok
					if ok {
						lensX, lensY = place.CenterX, place.CenterY
					}
				})
			})
		})
	}, 380, 220)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)

	beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("missing Beta segment")
	}
	tt.Press(beta.Bounds.X+beta.Bounds.W/2, beta.Bounds.Y+beta.Bounds.H/2)
	tt.Advance(320 * time.Millisecond)
	animated = true
	for i := 1; i <= 12; i++ {
		progress = float32(i)
		tt.Frame()
		rect, found := tt.Find("Beta")
		if !found {
			t.Fatalf("frame %d: Beta segment not found", i)
		}
		if !lensOK {
			t.Fatalf("frame %d: placement of the lifted lens is invalid", i)
		}
		wantX, wantY := rect.X+rect.W/2, rect.Y+rect.H/2
		if math.Abs(float64(lensX-wantX)) > 1.2 || math.Abs(float64(lensY-wantY)) > 1.2 {
			t.Fatalf("frame %d: lens centre (%.2f, %.2f), label centre (%.2f, %.2f)",
				i, lensX, lensY, wantX, wantY)
		}
	}
	last, _ := tt.Find("Beta")
	tt.Release(last.X+last.W/2, last.Y+last.H/2)
	tt.Advance(200 * time.Millisecond)
	if active != 1 {
		t.Fatalf("released press selected %d; want 1", active)
	}
}
