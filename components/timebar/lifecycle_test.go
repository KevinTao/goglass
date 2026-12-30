package timebar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestTickAppearanceLifecycle(t *testing.T) {
	ticks := ui.NewSignalFunc([]Tick(nil), nil)
	active := ui.NewSignal("undated")
	skin := ui.NewSignal(theme.SkinSolid)
	var b TimeBar
	var events []DragEvent
	var dragged bool
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			items := ticks.Get()
			b = NewDiscrete(items, active, Skin(skin), OnDrag(func(ev DragEvent) { events = append(events, ev) }), TickAppearance(func(v TickContext) TickOverride {
				if v.Dragging {
					dragged = true
				}
				return TickOverride{Description: v.Tick.ID, Marker: true}
			}))
		})
	}, 80, 280)
	defer tt.Close()
	if b.st.discrete.styles != nil {
		t.Fatal("empty grid")
	}
	a, z := Tick{ID: "undated", Label: "Undated"}, Tick{ID: "last", Label: "Last"}
	for _, items := range [][]Tick{{a}, {a, z}, {z, a}} {
		ticks.Set(items)
		tt.Advance(time.Second)
		for _, s := range []theme.Skin{theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
			skin.Set(s)
			tt.Frame()
			if b.st.discrete.styles.Peek().at(len(items)-1).Description != items[len(items)-1].ID || tt.Image() == nil {
				t.Fatal(items)
			}
		}
	}
	tt.Press(ui.Point{X: 12, Y: 16}, 0)
	tt.MoveTo(ui.Point{X: 12, Y: 255})
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: 12, Y: 255})
	if !dragged || len(events) != 3 || events[2] != (DragEvent{Phase: DragCancel, ID: "undated"}) {
		t.Fatal(dragged, events)
	}
	ticks.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessNamed("Timeline"); ok {
		t.Fatal("stale slider")
	}
}
