package segmented

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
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
	active := ui.NewSignal(0)
	var lensX, lensY float32
	var lensOK bool
	progress := ui.NewSignal(float32(0))
	face := func(theme.Theme, sty.Color) (ui.Material, ui.Material) {
		return liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 12, Specular: true, SoftwareLens: true},
			liquid.Material{Style: liquid.Clear, Refraction: 18, Bezel: 10, Specular: true, SoftwareLens: true}
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			ui.Box().Style(sty.Width(300), sty.Height(100), ui.Transforms(func() []sty.Transform {
				v := progress.Get()
				return []sty.Transform{{X: 3 * v, Y: v}, {ScaleX: 1 + .004*v, ScaleY: 1 + .004*v}, {Rotate: v * 2}, {SkewX: v * .5}}
			})).Children(func() {
				seg := New(active, Labels("Alpha", "Beta", "Gamma"), LiquidWith(face),
					OnSelect(func(i int) { active.Set(i) }))
				list := seg.Element
				s := seg.pane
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
	tt.Press(ui.Point{X: beta.Bounds.X + beta.Bounds.W/2, Y: beta.Bounds.Y + beta.Bounds.H/2}, 0)
	tt.Advance(320 * time.Millisecond)

	for i := 1; i <= 12; i++ {
		progress.Set(float32(i))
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
	tt.Release(ui.Point{X: last.X + last.W/2, Y: last.Y + last.H/2})
	tt.Advance(200 * time.Millisecond)
	if active.Peek() != 1 {
		t.Fatalf("released press selected %d; want 1", active.Peek())
	}
}
