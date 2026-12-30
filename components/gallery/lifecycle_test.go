package gallery

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/theme"
)

func photos(n int) []Item {
	out := make([]Item, n)
	for i := range out {
		out[i] = Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Photo %d", i), AspectRatio: []float32{1, .5, 2, 4}[i%4]}
	}
	return out
}

func check(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestVirtualWindow(t *testing.T) {
	heap := func() uint64 {
		runtime.GC()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		return mem.HeapAlloc
	}
	list := ui.NewSignalFunc(photos(10000), nil)
	active := ui.NewSignal(5000)
	show := ui.NewSignal(true)
	live, peak, built, changes := 0, 0, 0, 0
	var g Gallery
	var reported interval
	start := time.Now()
	tt := ui.NewTester(func() {
		ui.Show(show.Get, func() {
			g = New(active, nil, Items(list), ItemHeight(100), Snap(true), OnVisibleRange(func(a, b int) { reported = interval{a, b} }),
				OnChange(func(i int) {
					changes++
					if i != active.Peek() {
						t.Error("notification before write")
					}
				}),
				Content(func(s Slot) {
					built++
					live++
					peak = max(live, peak)
					ui.OnCleanup(func() { live-- })
					ui.Text(func() string { return s.Item().Label })
				}))
		})
	}, 640, 140)
	defer tt.Close()
	tt.Frame()
	t.Logf("first layout + frame %s, visible %v, mounted %d", time.Since(start), reported, live)
	if reported.first > 5000 || reported.end <= 5000 || live != reported.end-reported.first+4 || built != live {
		t.Fatal(reported, live, built)
	}
	if !g.ScrollToID("9998") || g.ScrollToID("missing") {
		t.Fatal("position")
	}
	tt.Frame()
	if active.Peek() != 9998 || changes != 0 {
		t.Fatal(active.Peek(), changes)
	}
	for range 40 {
		tt.Scroll(ui.Point{X: 200, Y: 40}, -1234, 0)
	}
	tt.Advance(500 * time.Millisecond)
	t.Logf("after 40 scrolls: mounted %d, peak %d, total mounts %d", live, peak, built)
	if peak > 24 || live > 12 || active.Peek() >= 9998 || changes == 0 {
		t.Fatal(live, peak, active.Peek(), changes)
	}
	mountedHeap := heap()
	tt.Scroll(ui.Point{X: 200, Y: 40}, -300, 0)
	list.Set(nil)
	tt.Advance(time.Second)
	if live != 0 || active.Peek() != 0 || reported != (interval{}) {
		t.Fatal("empty", live, active.Peek(), reported)
	}
	t.Logf("live slots after clear %d, process heap after GC %d -> %d bytes", live, mountedHeap, heap())
	list.Set(photos(10))
	tt.Frame()
	show.Set(false)
	tt.Frame()
	if live != 0 || g.ScrollToID("5") {
		t.Fatal("after unmount", live)
	}
	check(t, tt)
}

func TestAnchorAndFilmstrip(t *testing.T) {
	list := ui.NewSignalFunc(photos(8), nil)
	active := ui.NewSignal(1)
	dir := ui.NewSignal(ui.LeftToRight)
	height := ui.NewSignal(float32(100))
	changes, stripChanges := 0, 0
	var g Gallery
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill)).Children(func() {
			g = New(active, nil, Items(list), ItemHeight(height), Direction(dir), OnChange(func(int) { changes++ }))
			filmstrip.New(active, func() int { return len(list.Get()) }, nil, filmstrip.OnChange(func(int) { stripChanges++ }))
		})
	}, 540, 340)
	defer tt.Close()
	tt.Frame()
	centered := func(name string, x, w float32) {
		t.Helper()
		n, ok := tt.AccessNamed(name)
		if !ok || n.UnclippedBounds.W != w || n.UnclippedBounds.Center().X != x {
			t.Fatal(name, ok, n.UnclippedBounds, active.Peek())
		}
	}
	centered("Photo 1", 270, 50)
	tt.ClickAt(ui.Point{X: 350, Y: 40})
	tt.Frame()
	if active.Peek() != 2 || changes != 1 || stripChanges != 0 {
		t.Fatal(active.Peek(), changes, stripChanges)
	}
	updated := slices.Clone(list.Peek())
	updated[2], updated[5] = updated[5], updated[2]
	list.Set(updated)
	tt.Frame()
	centered("Photo 2", 270, 200)
	if active.Peek() != 5 || changes != 1 {
		t.Fatal(active.Peek())
	}
	tt.Resize(360, 340)
	height.Set(80)
	dir.Set(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	centered("Photo 2", 180, 160)
	if err := tt.Focus("Gallery"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if active.Peek() != 6 {
		t.Fatal(active.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	list.Set(slices.Clone(updated[:5]))
	tt.Frame()
	if active.Peek() != 4 {
		t.Fatal("deleted tail", active.Peek())
	}
	if err := tt.Focus("Filmstrip"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	centered("Photo 0", 180, 80)
	if changes != 3 || stripChanges != 1 || !g.Valid() {
		t.Fatal(changes, stripChanges)
	}
	check(t, tt)
}

func TestGeometryAndInvalidItems(t *testing.T) {
	items := photos(6)
	items[4].ID = items[0].ID
	items[4].AspectRatio = float32(math.NaN())
	items[5] = Item{}
	l := measure(items, 100, 10)
	if l.rows[3].right-l.rows[3].left != 400 || l.rows[4].valid || l.rows[5].valid || len(l.index) != 6 || l.nearest(145) != 1 {
		t.Fatal(l)
	}
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		tt := ui.NewTester(func() {
			ui.Themed(th.UI()).Children(func() {
				New(nil, items, nil, SM, Overlay(func(s Slot) { ui.Text(func() string { return s.Item().Label }).AccessHidden(true) }))
				New(nil, nil)
			})
		}, 400, 360)
		tt.Frame()
		tt.Focus("Gallery")
		tt.Key(0, ui.KeyEnd)
		tt.SetScale(2)
		tt.Frame()
		if tt.Image() == nil {
			t.Fatal("render")
		}
		check(t, tt)
		tt.Close()
	}
}

func TestPreciseScrollAndCancel(t *testing.T) {
	active := ui.NewSignal(4)
	items := photos(16)
	for i := range items {
		items[i].AspectRatio = 1
	}
	enabled, disabled := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		New(active, items, ItemHeight(100), ItemGap(0), Snap(true), KeyboardNav(enabled), Disabled(disabled))
	}, 400, 150)
	defer tt.Close()
	tt.Frame()
	point := ui.Point{X: 220, Y: 50}
	middle := func() float32 {
		t.Helper()
		n, ok := tt.AccessNamed(items[active.Peek()].Label)
		if !ok {
			t.Fatal("missing active photo")
		}
		return n.UnclippedBounds.Center().X
	}
	tt.SendScroll(point, ui.ScrollEvent{Phase: ui.ScrollBegan, Precise: true})
	tt.SendScroll(point, ui.ScrollEvent{Phase: ui.ScrollMoved, Precise: true, DX: 65})
	tt.Advance(400 * time.Millisecond)
	if active.Peek() != 5 || middle() != 235 {
		t.Fatal("snapped while moving", active.Peek(), middle())
	}
	tt.SendScroll(point, ui.ScrollEvent{Phase: ui.ScrollEnded, Precise: true})
	tt.Advance(200 * time.Millisecond)
	if x := middle(); x <= 200 || x >= 235 {
		t.Fatal("missing intermediate snap frame", x)
	}
	tt.Advance(300 * time.Millisecond)
	if middle() != 200 {
		t.Fatal("missed snap", middle())
	}
	tt.Drag(point, ui.Point{X: 35, Y: 50})
	tt.Advance(400 * time.Millisecond)
	if active.Peek() != 7 || middle() != 200 {
		t.Fatal("drag", active.Peek(), middle())
	}
	tt.Press(point, 0)
	disabled.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: 35, Y: 50})
	tt.Scroll(point, 0, 200)
	if active.Peek() != 7 {
		t.Fatal("disabled", active.Peek())
	}
	disabled.Set(false)
	enabled.Set(false)
	tt.Frame()
	tt.Focus("Gallery")
	tt.Key(0, ui.KeyEnd)
	if active.Peek() != 7 {
		t.Fatal("keyboard disabled")
	}
	tt.SetReduceMotion(true)
	tt.Scroll(point, 0, 70)
	tt.Advance(140 * time.Millisecond)
	if active.Peek() != 8 || middle() != 200 {
		t.Fatal(active.Peek(), middle())
	}
	check(t, tt)
}
