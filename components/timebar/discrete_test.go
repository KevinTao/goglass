package timebar_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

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

func discreteTester(items *[]timebar.Tick, active *string, height int, opts ...timebar.Option) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(pageColor()).Children(func() {
			ui.Box(c).Grow(1)
			timebar.NewDiscrete(c, *items, *active, opts...)
		})
	}, 400, height)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	return tt
}

func TestDiscreteControlled(t *testing.T) {
	ticks := galleryTicks()
	active := ticks[1].ID
	var seeks []string
	var drags []timebar.DragEvent
	legacyScroll := ui.ScrollState{Y: 20, MaxY: 200}
	tt := discreteTester(&ticks, &active, 360,
		timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }),
		timebar.OnDrag(func(event timebar.DragEvent) { drags = append(drags, event) }),
		timebar.Scroll(&legacyScroll),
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
	tt.Move(x, last)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText(ticks[4].Label) {
		t.Fatalf("hover label missing from %v", tt.Texts())
	}
	if len(seeks) != 0 || len(drags) != 0 {
		t.Fatalf("hover reported seeks %v or drags %v", seeks, drags)
	}
	checkAccess(1)
	tt.Move(10, 10)
	tt.Advance(300 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText(ticks[4].Label) || tickLen(t, tt, bar, true, tickAt(bar, true, len(ticks), 1)) < 18 {
		t.Fatal("leaving the rail did not restore the controlled highlight")
	}

	// The click reports the opaque ID, while readback stays where the caller put it.
	tt.Press(x, last)
	tt.Release(x, last)
	if !slices.Equal(seeks, []string{ticks[4].ID}) || len(drags) != 0 {
		t.Fatalf("click reported seeks %v and drags %v", seeks, drags)
	}
	checkAccess(1)
	for _, index := range []int{4, 2, 0} {
		active = ticks[index].ID
		tt.Frame()
		checkAccess(index)
	}
	active = "no matching tick"
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleSlider, "Timeline"); info.Value != "" {
		t.Errorf("missing active ID retained accessible label %q", info.Value)
	}
	if len(seeks) != 1 || len(drags) != 0 || legacyScroll.Y != 20 {
		t.Fatalf("readback reported seeks %v, drags %v, or changed legacy scroll to %g", seeks, drags, legacyScroll.Y)
	}
}

func TestDiscreteHoverAnimatesTickLengths(t *testing.T) {
	ticks := galleryTicks()
	active := ticks[0].ID
	tt := discreteTester(&ticks, &active, 80)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	from := tickAt(bar, true, len(ticks), 1)
	to := tickAt(bar, true, len(ticks), 3)
	tt.Move(x, bar.Y+from)
	tt.Advance(400 * time.Millisecond)
	tt.Move(x, bar.Y+to)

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
	active := ticks[20].ID
	var seeks []string
	tt := discreteTester(&ticks, &active, 120, timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }))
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
	active = ticks[12].ID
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
			active := ticks[1].ID
			var events []timebar.DragEvent
			tt := discreteTester(&ticks, &active, 400,
				timebar.OnDrag(func(event timebar.DragEvent) { events = append(events, event) }),
				timebar.OnSeekID(func(id string) { t.Errorf("drag reported a click on %q", id) }),
			)
			bar := barOf(t, tt)
			x := bar.X + bar.W/2
			y := func(index int) float32 { return bar.Y + tickAt(bar, true, len(ticks), index) }
			tt.Press(x, y(1))
			tt.Move(x, y(4))
			if !tt.HasText(ticks[4].Label) {
				t.Fatalf("drag label missing from %v", tt.Texts())
			}
			active = ticks[2].ID
			tt.Frame()
			outside := x - bar.W
			tt.Move(outside, y(0))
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
				tt.Frame()
			}
			if terminal == timebar.DragCancel {
				tt.Move(outside, y(3))
			}
			tt.Release(outside, y(0))
			tt.Move(x, y(3))
			want = append(want, timebar.DragEvent{Phase: terminal, ID: want[2].ID})
			if !slices.Equal(events, want) {
				t.Fatalf("drag events = %v; want %v", events, want)
			}
		})
	}
}

func TestDiscreteEmptyAndSingle(t *testing.T) {
	var ticks []timebar.Tick
	var active string
	var seeks []string
	tt := discreteTester(&ticks, &active, 240,
		timebar.OnDrag(func(event timebar.DragEvent) { t.Errorf("unexpected drag event: %v", event) }),
		timebar.OnSeekID(func(id string) { seeks = append(seeks, id) }),
	)
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Timeline"); ok {
		t.Fatal("empty rail exposed a slider")
	}
	ticks = galleryTicks()[4:]
	active = ticks[0].ID
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if !ok || info.Max != 0 || info.Now != 0 || info.Value != ticks[0].Label {
		t.Fatalf("single tick exposed %+v", info)
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x, y+80)
	tt.Release(x, y+80)
	if len(seeks) != 0 {
		t.Fatalf("attempted drag emitted seeks %v", seeks)
	}
	tt.Press(x, y)
	tt.Release(x, y)
	if !slices.Equal(seeks, []string{active}) {
		t.Fatalf("single tick click emitted seeks %v; want %q", seeks, active)
	}
}

func TestDiscreteDelegatesWheel(t *testing.T) {
	ticks := galleryTicks()
	var scroll ui.ScrollState
	var wheelCalls int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			ui.Scroll(c).Grow(1).FillHeight().TrackScroll(&scroll).Children(func() {
				ui.Box(c).Width(100).Height(800)
			})
			timebar.NewDiscrete(c, ticks, ticks[0].ID,
				timebar.OnWheel(func(ev ui.InputEvent) bool {
					wheelCalls++
					scroll.Y += ev.DY
					return true
				}),
				timebar.OnSeekID(func(id string) { t.Errorf("wheel sought %q", id) }),
			)
		})
	}, 400, 280)
	bar := barOf(t, tt)
	tt.Scroll(bar.X+bar.W/2, bar.Y+bar.H/2, 0, 60)
	if wheelCalls != 1 || scroll.Y != 60 {
		t.Fatalf("wheel reached the caller %d times and scrolled to %g; want 1 and 60", wheelCalls, scroll.Y)
	}
}
