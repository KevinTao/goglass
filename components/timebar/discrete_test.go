package timebar_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/timebar"
)

func galleryTicks() []timebar.Tick {
	return []timebar.Tick{
		{ID: "2026-12-11", Label: "December 11, 2026"},
		{ID: "2026-10-07", Label: "October 7, 2026", Level: timebar.TickMonth},
		{ID: "2025-08-19", Label: "August 19, 2025", Level: timebar.TickMonth},
		{ID: "2024-03-24", Label: "March 24, 2024"},
		{ID: "undated", Label: "Capture time unavailable"},
	}
}

func discreteTester(items *ui.Signal[[]timebar.Tick], active *ui.Signal[string], height int, opts ...timebar.Option) *ui.Tester {
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageColor())).Children(func() {
			ui.Box().Style(sty.Grow(1))
			ui.Dynamic(func() { timebar.NewDiscrete(items.Get(), active, opts...) })
		})
	}, 400, float32(height))
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	return tt
}

func TestDiscreteControlled(t *testing.T) {
	ticks := galleryTicks()
	active := ui.NewSignal(ticks[1].ID)
	var seeks []string
	var drags []timebar.DragEvent
	legacyScroll := ui.NewScrollState()
	tickList := ui.NewSignalFunc(ticks, nil)
	tt := discreteTester(tickList, active, 360,
		timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }),
		timebar.OnDrag(func(event timebar.DragEvent) { drags = append(drags, event) }),
		timebar.Scroll(legacyScroll),
		timebar.OnSeek(func(time.Time) { t.Error("discrete rail called the range seek handler") }),
	)
	checkAccess := func(index int) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
		if !ok || info.Min != 0 || info.Max != 4 || info.Now != float64(index) || info.Value != ticks[index].Label || !info.Vertical {
			t.Fatalf("slider = %+v; want index %d and label %q", info, index, ticks[index].Label)
		}
	}
	checkAccess(1)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	last := bar.Y + tickAt(bar, true, len(ticks), 4)
	tt.MoveTo(ui.Point{X: x, Y: last})
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText(ticks[4].Label) {
		t.Fatalf("hover label missing from %v", tt.Texts())
	}
	if len(seeks) != 0 || len(drags) != 0 {
		t.Fatalf("hover reported seeks %v or drags %v", seeks, drags)
	}
	checkAccess(1)
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(300 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText(ticks[4].Label) || tickLen(t, tt, bar, true, tickAt(bar, true, len(ticks), 1)) < 18 {
		t.Fatal("leaving the rail did not restore the controlled highlight")
	}

	// The click reports the opaque ID, while readback stays where the caller put it.
	tt.Press(ui.Point{X: x, Y: last}, 0)
	tt.Release(ui.Point{X: x, Y: last})
	if !slices.Equal(seeks, []string{ticks[4].ID}) || len(drags) != 0 {
		t.Fatalf("click reported seeks %v and drags %v", seeks, drags)
	}
	checkAccess(1)
	for _, index := range []int{4, 2, 0} {
		active.Set(ticks[index].ID)
		tt.Frame()
		checkAccess(index)
	}
	active.Set("no matching tick")
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleSlider, "Timeline"); info.Value != "" {
		t.Errorf("missing active ID retained accessible label %q", info.Value)
	}
	if len(seeks) != 1 || len(drags) != 0 || legacyScroll.Y() != 0 {
		t.Fatalf("readback reported seeks %v, drags %v, or changed legacy scroll to %g", seeks, drags, legacyScroll.Y())
	}
}

func TestDiscreteHoverAnimatesTickLengths(t *testing.T) {
	ticks := galleryTicks()
	active := ui.NewSignal(ticks[0].ID)
	tickList := ui.NewSignalFunc(ticks, nil)
	tt := discreteTester(tickList, active, 80)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	from := tickAt(bar, true, len(ticks), 1)
	to := tickAt(bar, true, len(ticks), 3)
	tt.MoveTo(ui.Point{X: x, Y: bar.Y + from})
	tt.Advance(400 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x, Y: bar.Y + to})

	var oldLengths, newLengths []int
	for range 12 {
		oldLengths = append(oldLengths, tickLen(t, tt, bar, true, from))
		newLengths = append(newLengths, tickLen(t, tt, bar, true, to))
		tt.Advance(16 * time.Millisecond)
	}
	last := len(oldLengths) - 1
	if !slices.ContainsFunc(oldLengths[1:last], func(n int) bool { return oldLengths[last] < n && n < oldLengths[0] }) {
		t.Errorf("previous tick did not shrink over intermediate frames: %v", oldLengths)
	}
	if !slices.ContainsFunc(newLengths[1:last], func(n int) bool { return newLengths[0] < n && n < newLengths[last] }) {
		t.Errorf("new tick did not grow over intermediate frames: %v", newLengths)
	}
}

func TestDiscreteKeyboardUsesFullList(t *testing.T) {
	ticks := make([]timebar.Tick, 240)
	for i := range ticks {
		ticks[i] = timebar.Tick{ID: fmt.Sprint(i), Label: fmt.Sprintf("Tick %d", i)}
	}
	ticks[99].Level = timebar.TickMonth
	active := ui.NewSignal(ticks[20].ID)
	var seeks []string
	tickList := ui.NewSignalFunc(ticks, nil)
	tt := discreteTester(tickList, active, 120, timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }))
	bar := barOf(t, tt)
	for _, mark := range []struct{ index, pixels int }{{20, 20}, {99, 10}} {
		if got := tickLen(t, tt, bar, true, tickAt(bar, true, len(ticks), mark.index)); got < mark.pixels {
			t.Errorf("dense rail drew tick %d with %d px of ink; want at least %d", mark.index, got, mark.pixels)
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	// Two requested ticks can land on the same row. Its central tick can
	// change to a third ID while the user is pressing the keys.
	active.Set(ticks[12].ID)
	tt.Frame()
	tt.KeyRepeat(0, ui.KeyDown)
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyPageUp)
	want := []string{"0", "1", "2", "5", "239", "238", "235"}
	if !slices.Equal(seeks, want) {
		t.Fatalf("key targets = %v; want %v", seeks, want)
	}
	info, _ := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if info.Now != 12 || info.Value != ticks[12].Label {
		t.Fatalf("keyboard targets replaced the accessible value: %+v", info)
	}
}

func TestDiscreteDragReversesAndTerminates(t *testing.T) {
	for _, action := range []string{"release", "Escape", "system cancel", "replace list"} {
		t.Run(action, func(t *testing.T) {
			ticks := galleryTicks()
			active := ui.NewSignal(ticks[1].ID)
			var events []timebar.DragEvent
			tickList := ui.NewSignalFunc(ticks, nil)
			tt := discreteTester(tickList, active, 400,
				timebar.OnDrag(func(event timebar.DragEvent) { events = append(events, event) }),
				timebar.OnSeekID(func(id string) { t.Errorf("drag reported a click on %q", id) }),
			)
			bar := barOf(t, tt)
			x := bar.X + bar.W/2
			y := func(index int) float32 { return bar.Y + tickAt(bar, true, len(ticks), index) }
			tt.Press(ui.Point{X: x, Y: y(1)}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y(4)})
			if !tt.HasText(ticks[4].Label) {
				t.Fatalf("drag label missing from %v", tt.Texts())
			}
			active.Set(ticks[2].ID)
			tt.Frame()
			outside := x - bar.W
			tt.MoveTo(ui.Point{X: outside, Y: y(0)})
			if !tt.HasText(ticks[0].Label) || tt.HasText(ticks[4].Label) {
				t.Fatalf("drag label lagged the reverse move: %v", tt.Texts())
			}
			terminal := timebar.DragCancel
			want := []timebar.DragEvent{
				{Phase: timebar.DragStart, ID: ticks[1].ID},
				{Phase: timebar.DragUpdate, ID: ticks[4].ID},
				{Phase: timebar.DragUpdate, ID: ticks[0].ID},
			}
			switch action {
			case "release":
				terminal = timebar.DragEnd
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "system cancel":
				tt.CancelPress()
			case "replace list":
				// Mutate the input in place, keeping the slice and its length.
				ticks[0] = timebar.Tick{ID: "new", Label: "December 12, 2026"}
				tickList.Set(ticks)
				tt.Frame()
			}
			if terminal == timebar.DragCancel {
				tt.MoveTo(ui.Point{X: outside, Y: y(3)})
			}
			tt.Release(ui.Point{X: outside, Y: y(0)})
			tt.MoveTo(ui.Point{X: x, Y: y(3)})
			want = append(want, timebar.DragEvent{Phase: terminal, ID: want[2].ID})
			if !slices.Equal(events, want) {
				t.Fatalf("drag events = %v; want %v", events, want)
			}
		})
	}
}

func TestDiscreteEmptyAndSingle(t *testing.T) {
	var ticks []timebar.Tick
	active := ui.NewSignal("")
	var seeks []string
	tickList := ui.NewSignalFunc(ticks, nil)
	tt := discreteTester(tickList, active, 240,
		timebar.OnDrag(func(event timebar.DragEvent) { t.Errorf("unexpected drag event: %v", event) }),
		timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }),
	)
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Timeline"); ok {
		t.Fatal("empty rail exposed a slider")
	}
	ticks = galleryTicks()[4:]
	tickList.Set(ticks)
	active.Set(ticks[0].ID)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if !ok || info.Max != 0 || info.Now != 0 || info.Value != ticks[0].Label {
		t.Fatalf("single tick exposed %+v", info)
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y + 80})
	tt.Release(ui.Point{X: x, Y: y + 80})
	if len(seeks) != 0 {
		t.Fatalf("attempted drag emitted seeks %v", seeks)
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
	if !slices.Equal(seeks, []string{active.Peek()}) {
		t.Fatalf("single tick click emitted seeks %v; want %q", seeks, active.Peek())
	}
}

func TestDiscreteDelegatesWheel(t *testing.T) {
	ticks := galleryTicks()
	scroll := ui.NewScrollState()
	var wheelCalls int
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.ScrollView().Style(sty.Grow(1), sty.Height(sty.Fill)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(sty.Width(100), sty.Height(800))
			})
			timebar.NewDiscrete(ticks, ui.NewSignal(ticks[0].ID),
				timebar.OnWheel(func(ev ui.ScrollEvent) bool {
					wheelCalls++
					scroll.ScrollTo(0, scroll.Y()+ev.DY)
					return true
				}),
				timebar.OnSeekID(func(id string) { t.Errorf("wheel sought %q", id) }),
			)
		})
	}, 400, 280)
	bar := barOf(t, tt)
	tt.Scroll(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2}, 0, 60)
	if wheelCalls != 1 || scroll.Y() != 60 {
		t.Fatalf("wheel reached the caller %d times and scrolled to %g; want 1 and 60", wheelCalls, scroll.Y())
	}
}
