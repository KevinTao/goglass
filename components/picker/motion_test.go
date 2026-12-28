package picker_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/theme"
)

func TestHighlightReversesFromCurrentValue(t *testing.T) {
	for _, rating := range []bool{false, true} {
		v := ui.NewSignal(1)
		var items []picker.Item
		tt := ui.NewTester(func() {
			content := picker.Content(func(item picker.Item) { items = append(items, item) })
			if rating {
				picker.Rating(v, 4, content)
			} else {
				picker.New(v, []string{"A", "B", "C", "D"}, content)
			}
		}, 320, 90)
		tt.Advance(time.Second)
		last := items[3]
		if last.Highlight() != 0 || (items[0].Highlight() == 1) != rating || (items[1].Highlight() == 1) == rating {
			t.Fatal("incorrect initial highlight")
		}
		if rating {
			v.Set(4)
		} else {
			v.Set(3)
		}
		tt.Frame()
		tt.Frame()
		mid := last.Highlight()
		if mid <= 0 || mid >= 1 || !last.Selected() {
			t.Fatalf("selection should precede the fade, got %f", mid)
		}
		v.Set(1)
		tt.Frame()
		if w := last.Highlight(); w <= 0 || w >= 1 {
			t.Fatalf("interruption snapped from %f to %f", mid, w)
		}
		tt.Advance(time.Second)
		if last.Highlight() != 0 {
			t.Fatal("old item stayed highlighted")
		}
		tt.MoveTo(radio(t, tt, last.Label).Bounds.Center())
		tt.Advance(time.Second)
		for i, item := range items {
			if (item.Highlight() == 1) != (rating || i == 3) || item.Active() != (i == 3) || item.Lift() != 0 {
				t.Fatalf("rating=%v item %d: highlight %f active %t lift %f", rating, i, item.Highlight(), item.Active(), item.Lift())
			}
		}
		checkReactive(t, tt)
		tt.Close()
	}
}

func TestSelectionMarkerAndLens(t *testing.T) {
	for _, variant := range []picker.VariantMode{picker.Flat, picker.Glass} {
		for _, th := range []theme.Theme{theme.Dark(), theme.Light()} {
			v := ui.NewSignal(1)
			var items []picker.Item
			tt := ui.NewTester(func() {
				ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Start), sty.Background(th.Background), sty.Padding(12)).Children(func() {
					// Leave each slot empty to isolate the shared marker.
					picker.New(v, []string{"A", "B", "C"}, picker.Variant(variant), picker.Content(func(it picker.Item) { items = append(items, it) }))
				})
			}, 320, 100)
			tt.Advance(time.Second)
			a := radio(t, tt, "A").Bounds.Center()
			b := radio(t, tt, "B").Bounds.Center()
			c := radio(t, tt, "C").Bounds.Center()
			ink := func(pt ui.Point) int { return int(tt.Image().RGBAAt(int(pt.X), int(pt.Y)).R) }
			if delta := ink(b) - ink(a); delta < 12 && delta > -12 {
				t.Fatalf("no resting marker for %v dark=%v", variant, th.Dark)
			}
			tt.Press(b, 0)
			tt.Advance(95 * time.Millisecond)
			if w := items[1].Lift(); w <= 0 || w >= 1 {
				t.Fatalf("missing partial lift %f", w)
			}
			tt.Advance(250 * time.Millisecond)
			tt.MoveTo(c)
			tt.Advance(70 * time.Millisecond)
			tt.MoveTo(a)
			tt.Advance(350 * time.Millisecond)
			if items[0].Lift() < .95 || v.Peek() != 1 {
				t.Fatal("reversing a drag lost the lens or committed early")
			}
			tt.Release(a)
			tt.Advance(40 * time.Millisecond)
			if w := items[0].Lift(); w <= 0 || w >= 1 || v.Peek() != 0 {
				t.Fatalf("missing return transition %f", w)
			}
			tt.Advance(time.Second)
			if delta := ink(a) - ink(b); (delta < 12 && delta > -12) || items[0].Lift() != 0 {
				t.Fatalf("lens did not settle onto the new marker: %v", variant)
			}
			tt.MoveTo(ui.Point{X: 300, Y: 80})
			v.Set(2)
			tt.Advance(time.Second)
			empty := ink(a)
			v.Set(-1)
			tt.Frame()
			tt.Frame()
			if ink(a) != empty || ink(c) == empty {
				t.Fatal("clearing should fade in place, not jump to the first slot")
			}
			tt.Advance(time.Second)
			if d := ink(c) - ink(b); d > 3 || d < -3 {
				t.Fatalf("clear left stale marker, delta %d", d)
			}
			checkReactive(t, tt)
			tt.Close()
		}
	}
}
