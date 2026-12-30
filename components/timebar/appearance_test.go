package timebar

import (
	"fmt"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTickAppearanceDensityAndCost(t *testing.T) {
	items := make([]Tick, 10000)
	for i := range items {
		items[i] = Tick{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %d", i)}
		if i%10 == 0 {
			items[i].Level = TickMonth
		}
	}
	active := ui.NewSignal("undated")
	accent := ui.NewSignal(sty.RGB(210, 0, 0))
	var bar TimeBar
	calls := 0
	tt := ui.NewTester(func() {
		bar = NewDiscrete(items, active, TickStyle{Length: 5, MonthLength: 8}, TickAppearance(func(v TickContext) TickOverride {
			calls++
			if v.Length != 5 && v.Length != 8 || v.Color.A == 0 {
				t.Errorf("unresolved defaults: %+v", v)
			}
			o := TickOverride{Color: accent.Get(), Description: "ID " + v.Tick.ID}
			if v.Index%10 == 3 {
				o.Emphasis = 2
				o.Marker = true
			}
			if v.Active {
				o.Length = 100
			}
			return o
		}))
	}, 80, 360)
	defer tt.Close()
	tt.Advance(time.Second)
	d := bar.st.discrete
	s := d.styles.Peek()
	if len(s.slots) != 83 {
		t.Fatal(len(s.slots))
	}
	if s.slots[0].index != 0 || !s.slots[0].month || s.slots[1].month || s.slots[1].index != 63 {
		t.Fatal("slot conflict", len(s.slots), s.slots[:2])
	}
	t.Log("resting callbacks", calls)
	if calls != len(items) {
		t.Fatal(calls)
	}
	calls = 0
	active.Set("3")
	tt.Advance(time.Second)
	s = d.styles.Peek()
	if s.at(0).Description != "ID 3" {
		t.Fatal(s.at(0))
	}
	if n, ok := tt.AccessByRole(ui.RoleSlider, "Timeline"); !ok || n.Description != "ID 3" || n.Value != "Item 3" {
		t.Fatal(n)
	}
	active.Set("9999")
	tt.Advance(time.Second)
	if calls != 2 {
		t.Fatal("two animated seeks", calls)
	}
	t.Log("callbacks for two seeks", calls)
	accent.Set(sty.RGB(0, 150, 0))
	tt.Frame()
	if d.styles.Peek().at(0).Color != accent.Peek() {
		t.Fatal("missed palette change")
	}
	calls = 0
	tt.Advance(time.Second)
	if calls != 0 {
		t.Fatal("idle calls", calls)
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestTickAppearancePaintAndTheme(t *testing.T) {
	var base sty.Color
	var bar TimeBar
	length := ui.NewSignal(float32(9))
	tt := ui.NewTester(func() {
		bar = NewDiscrete([]Tick{{ID: "A", Label: "No date"}}, nil, TickAppearance(func(v TickContext) TickOverride {
			base = v.Color
			return TickOverride{Color: sty.RGB(240, 20, 25), Length: length.Get()}
		}))
	}, 60, 180)
	defer tt.Close()
	tt.SetScale(2)
	tt.Advance(time.Second)
	width := func() int {
		n := 0
		img := tt.Image()
		for y := 0; y < img.Bounds().Dy(); y++ {
			pixels := 0
			for x := 0; x < img.Bounds().Dx(); x++ {
				if px := img.RGBAAt(x, y); px.R > 160 && px.G < 90 {
					pixels++
				}
			}
			n = max(n, pixels)
		}
		return n
	}
	if n := width(); n < 16 || n > 19 {
		t.Fatal("length", n)
	}
	start := base
	tt.SetDark(true)
	tt.Advance(time.Second)
	if base == start {
		t.Fatal("theme did not update")
	}
	for _, v := range []float32{0, -1, float32(math.Inf(1)), float32(math.NaN())} {
		length.Set(v)
		tt.Frame()
		if n := width(); n < 6 || n > 9 {
			t.Fatal("invalid length", v, n)
		}
	}
	length.Set(999)
	tt.Frame()
	if n := width(); n > 22 || n < 20 {
		t.Fatal("active length not protected", n)
	}
	if bar.Days() != 1 {
		t.Fatal("singleton lost")
	}
}

func TestTickContextUsesScopedPalette(t *testing.T) {
	local := ui.NewSignal(ui.DarkTheme())
	var got sty.Color
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Height(sty.Fill)).Children(func() {
			NewDiscrete([]Tick{{ID: "one"}}, nil, TickStyle{Color: sty.Palette.Text}, TickAppearance(func(v TickContext) TickOverride {
				got = v.Color
				return TickOverride{}
			}))
		})
	}, 70, 120)
	defer tt.Close()
	for _, palette := range []*ui.Theme{ui.DarkTheme(), ui.LightTheme(), ui.DarkTheme()} {
		local.Set(palette)
		tt.Advance(time.Second)
		if want := palette.Resolve(sty.Palette.Text); got != want {
			t.Fatalf("color %v, want %v", got, want)
		}
	}
}
