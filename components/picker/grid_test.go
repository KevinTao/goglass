package picker_test

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/theme"
)

func TestColorGrid(t *testing.T) {
	red := sty.Hex("#E87A72")
	data := []picker.Color{{Label: "None", Color: sty.Transparent}, {Label: "Red", Color: red}, {Label: "Vermilion", Color: red}, {Label: "Gold", Color: sty.Hex("#E2B06B")}, {Label: "Green", Color: sty.Hex("#7EBD9C")}, {Label: "Blue", Color: sty.Hex("#7CA6E8")}}
	colors := ui.NewSignalFunc(data, nil)
	value, cols := ui.NewSignal(-1), ui.NewSignal(3)
	size, gap := ui.NewSignal(float32(20)), ui.NewSignal(float32(4))
	show, disabled := ui.NewSignal(true), ui.NewSignal(false)
	var changes []int
	tt := ui.NewTester(func() {
		picker.ColorTag(value, nil, picker.Columns(cols), picker.Palette(colors), picker.Clearable(true), picker.Disabled(disabled),
			picker.SwatchSize(size), picker.RowGap(gap), picker.ShowLabel(show), picker.ShowHex(show),
			picker.Group(func(i int) string {
				if i < 4 {
					return "Warm"
				}
				return "Cool"
			}),
			picker.OnChange(func(i int) {
				if value.Peek() != i {
					t.Fatal("writeback")
				}
				changes = append(changes, i)
			}))
	}, 400, 420)
	defer tt.Close()
	if !tt.HasText("#E87A72") || !tt.HasText("Cool") || radio(t, tt, "Gold").Bounds.Y <= radio(t, tt, "Vermilion").Bounds.Y {
		t.Fatal(tt.Texts())
	}
	if err := tt.Focus("Vermilion"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Gold") || value.Peek() != -1 {
		t.Fatal("short row", value.Peek(), tt.AccessAll())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != 5 || !radio(t, tt, "Blue").Checked {
		t.Fatal("enter", value.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if value.Peek() != 0 {
		t.Fatal("none is index 0", value.Peek())
	}
	if err := tt.Click("None"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []int{5, 0, -1}) {
		t.Fatal(changes)
	}
	cols.Set(2)
	size.Set(28)
	gap.Set(10)
	show.Set(false)
	tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	if radio(t, tt, "Vermilion").Bounds.Y != radio(t, tt, "Gold").Bounds.Y || tt.HasText("#E87A72") {
		t.Fatal("reflow")
	}
	if err := tt.Click("Vermilion"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != 2 || !tt.HasText("Vermilion") || radio(t, tt, "Red").Checked {
		t.Fatal("same RGB", tt.Texts())
	}
	colors.Set(slices.Clone(data[4:]))
	tt.Frame()
	if value.Peek() != 2 || tt.HasText("Cool") || tt.HasText("Vermilion") {
		t.Fatal("filtered", tt.Texts())
	}
	disabled.Set(true)
	tt.Frame()
	btn := radio(t, tt, "Blue")
	tt.ClickAt(btn.Bounds.Center())
	if value.Peek() != 2 || !btn.Disabled {
		t.Fatal(btn, value.Peek())
	}
	colors.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadio, ""); ok || len(changes) != 4 {
		t.Fatal("empty", tt.AccessAll())
	}
	checkReactive(t, tt)
}

func TestGridRetainsCells(t *testing.T) {
	cols := ui.NewSignal(4)
	skin := ui.NewSignal(theme.SkinSolid)
	v := ui.NewSignal(0)
	mounts := 0
	tt := ui.NewTester(func() {
		picker.ColorTag(v, nil, picker.Skin(skin), picker.Variant(picker.Glass), picker.Columns(cols), picker.SelectedIndicator(picker.Ring),
			picker.Content(func(it picker.Item) { mounts++; ui.Text(it.Label) }))
	}, 400, 420)
	defer tt.Close()
	tt.Focus("Amber")
	for i, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		cols.Set(i + 1)
		skin.Set(sk)
		tt.Frame()
		if mounts != 5 || !tt.Focused("Amber") || tt.Image() == nil {
			t.Fatal(mounts, tt.AccessAll())
		}
	}
	checkReactive(t, tt)
}

type trayPaints struct{ count int }

func (m *trayPaints) PaintMaterial(*ui.Painter, ui.Rect, [4]float32) { m.count++ }

func TestGridSurfaceAndLongName(t *testing.T) {
	mode := ui.NewSignal(theme.SurfaceAuto)
	m := new(trayPaints)
	const name = "竹青 Bamboo green · a long accessible color name"
	tt := ui.NewTester(func() {
		ui.Themed(theme.WithSurface(theme.Dark().UI(), mode.Get)).Children(func() {
			picker.ColorTag(ui.NewSignal(0), []picker.Color{{Label: name, Color: sty.Hex("#7EBD9C")}},
				picker.Columns(0), picker.ShowLabel(true), picker.Variant(picker.Glass), picker.LiquidWith(m))
		})
	}, 220, 200)
	defer tt.Close()
	for _, tc := range []struct {
		mode  theme.SurfaceMode
		prefs ui.Preferences
		want  bool
	}{
		{theme.SurfaceAuto, ui.Preferences{}, true},
		{theme.SurfaceFlat, ui.Preferences{}, false},
		{theme.SurfaceGlass, ui.Preferences{ReduceMotion: true}, true},
		{theme.SurfaceGlass, ui.Preferences{HighContrast: true}, false},
		{theme.SurfaceAuto, ui.Preferences{ReduceTransparency: true}, false},
		{theme.SurfaceAuto, ui.Preferences{}, true},
	} {
		m.count = 0
		mode.Set(tc.mode)
		tt.SetPreferences(tc.prefs)
		tt.SetScale(2)
		tt.Frame()
		if (m.count > 0) != tc.want || !radio(t, tt, name).Checked {
			t.Fatalf("surface %+v: %d paints", tc, m.count)
		}
	}
	checkReactive(t, tt)
}
