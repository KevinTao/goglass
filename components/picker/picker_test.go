package picker_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/theme"
)

func radio(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok || a.Bounds.W <= 0 {
		t.Fatalf("missing radio %q: %+v", label, a)
	}
	return a
}

func TestPresets(t *testing.T) {
	for _, mode := range []picker.VariantMode{picker.Flat, picker.Glass} {
		for _, tc := range []struct {
			name, from, to       string
			initial, want, clear int
			build                func(*ui.Signal[int], ...picker.Option)
		}{
			{"rating", "2 of 5", "5 of 5", 2, 5, 0, func(v *ui.Signal[int], opts ...picker.Option) { picker.Rating(v, 5, opts...) }},
			{"color", "Pink", "Blue", 1, 4, -1, func(v *ui.Signal[int], opts ...picker.Option) { picker.ColorTag(v, nil, opts...) }},
		} {
			t.Run(tc.name+"/"+string(mode), func(t *testing.T) {
				v := ui.NewSignal(tc.initial)
				var changes []int
				tt := ui.NewTester(func() {
					tc.build(v, picker.Variant(mode), picker.Clearable(true), picker.OnChange(func(i int) {
						if i != v.Peek() {
							t.Errorf("signal was not written first")
						}
						changes = append(changes, i)
					}))
				}, 360, 100)
				defer tt.Close()
				tt.Advance(time.Second)
				a, b := radio(t, tt, tc.from).Bounds.Center(), radio(t, tt, tc.to).Bounds.Center()
				tt.Press(a, 0)
				tt.Advance(300 * time.Millisecond)
				tt.MoveTo(b)
				tt.Advance(300 * time.Millisecond)
				if v.Peek() != tc.initial || !radio(t, tt, tc.from).Checked || len(changes) != 0 {
					t.Fatal("drag committed early")
				}
				tt.Release(b)
				tt.Advance(time.Second)
				if v.Peek() != tc.want || !radio(t, tt, tc.to).Checked || !slices.Equal(changes, []int{tc.want}) {
					t.Fatalf("release: %v, callbacks %v", v.Peek(), changes)
				}
				tt.Press(b, 0)
				tt.Release(b)
				tt.Advance(time.Second)
				if v.Peek() != tc.clear || !slices.Equal(changes, []int{tc.want, tc.clear}) {
					t.Fatalf("clear: %v, callbacks %v", v.Peek(), changes)
				}
				tt.Press(a, 0)
				tt.Release(a)
				tt.Advance(time.Second)
				if v.Peek() != tc.initial || len(changes) != 3 {
					t.Fatal("click from empty")
				}
				tt.Press(a, 0)
				tt.MoveTo(b)
				tt.CancelPress()
				tt.Advance(time.Second)
				if v.Peek() != tc.initial || len(changes) != 3 {
					t.Fatal("canceled drag")
				}
				tt.Press(a, 0)
				tt.Release(b)
				tt.Advance(time.Second)
				if v.Peek() != tc.want || len(changes) != 4 {
					t.Fatal("fast drag")
				}
			})
		}
	}
}

func TestCustomContent(t *testing.T) {
	v := ui.NewSignal(1)
	variant := ui.NewSignal(picker.Flat)
	disabled := ui.NewSignal(false)
	var items []picker.Item
	var builds int
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			builds++
			picker.New(v, []string{"X", "Y", "Z"}, picker.Name("Zoom"), picker.Variant(variant), picker.Disabled(disabled), picker.Content(func(item picker.Item) {
				items = append(items, item)
				ui.Text(item.Label)
			}), picker.ValueText(func(i int) string { return []string{"None", "Low", "Medium", "High"}[i+1] }))
		})
	}, 360, 100)
	defer tt.Close()
	tt.Advance(time.Second)
	if len(items) != 3 || !items[1].Selected() || tt.HasText("Medium") {
		t.Fatal("initial content")
	}
	first := radio(t, tt, "X").Bounds.Center()
	tt.MoveTo(first)
	tt.Advance(time.Second)
	if !items[0].Hovered() || !items[0].Active() || items[0].Lift() != 0 || !items[1].Selected() {
		t.Fatal("hover changed selection or lifted")
	}
	tt.MoveTo(ui.Point{X: 320, Y: 80})
	tt.Press(first, 0)
	tt.Advance(400 * time.Millisecond)
	if !items[0].Pressed() || items[0].Lift() < .9 || v.Peek() != 1 {
		t.Fatalf("lift %.2f press %t", items[0].Lift(), items[0].Pressed())
	}
	variant.Set(picker.Glass)
	tt.Advance(300 * time.Millisecond)
	if builds != 1 || len(items) != 3 || !tt.HasText("Low") || !items[0].Glass() {
		t.Fatalf("variant lost state: builds %d, items %d, preview %d", builds, len(items), items[0].Preview())
	}
	tt.Release(radio(t, tt, "Z").Bounds.Center())
	tt.Advance(time.Second)
	if v.Peek() != 2 || !tt.HasText("High") || items[2].Lift() != 0 {
		t.Fatal("lost capture or lens remained")
	}
	disabled.Set(true)
	tt.Frame()
	if !radio(t, tt, "Y").Disabled {
		t.Fatal("missing disabled state")
	}
	tt.Press(first, 0)
	tt.Release(first)
	tt.Advance(time.Second)
	if v.Peek() != 2 {
		t.Fatal("disabled selection changed")
	}
	tt.MoveTo(ui.Point{X: 320, Y: 80})
	disabled.Set(false)
	v.Set(1)
	variant.Set(picker.Flat)
	tt.Advance(time.Second)
	if builds != 1 || len(items) != 3 || !items[1].Active() || tt.HasText("Medium") {
		t.Fatalf("external selection or flat variant builds %d items %d active %d hover %t medium %v", builds, len(items), items[1].Preview(), items[0].Hovered(), tt.HasText("Medium"))
	}
	checkReactive(t, tt)
}

func TestKeyboard(t *testing.T) {
	v := ui.NewSignal(2)
	tt := ui.NewTester(func() { picker.Rating(v, 5, picker.Clearable(true)) }, 360, 100)
	defer tt.Close()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !radio(t, tt, "2 of 5").Focused {
		t.Fatal("tab should focus checked radio")
	}
	for _, step := range []struct {
		k    ui.Key
		want int
	}{{ui.KeyRight, 3}, {ui.KeyLeft, 2}, {ui.KeyHome, 1}, {ui.KeyEnd, 5}, {ui.KeySpace, 0}} {
		tt.Key(0, step.k)
		tt.Frame()
		if v.Peek() != step.want {
			t.Fatalf("key %v: got %d, want %d", step.k, v.Peek(), step.want)
		}
	}
}

func TestPreferences(t *testing.T) {
	for _, prefs := range []ui.Preferences{{ReduceMotion: true}, {ReduceTransparency: true}, {HighContrast: true}} {
		v := ui.NewSignal(0)
		var item picker.Item
		tt := ui.NewTesterWith(func() {
			picker.New(v, []string{"A", "B"}, picker.Content(func(it picker.Item) { item = it; ui.Text(it.Label) }))
		}, 250, 70, ui.TesterOptions{Preferences: prefs})
		tt.Frame()
		pt := radio(t, tt, "B").Bounds.Center()
		tt.Press(pt, 0)
		tt.Advance(time.Second)
		if item.Lift() != 0 || !item.Active() {
			t.Fatal("preference should suppress lift and keep preview")
		}
		tt.Release(pt)
		tt.Advance(time.Second)
		if v.Peek() != 1 {
			t.Fatal("preference blocked selection")
		}
		tt.Close()
	}
}

func TestSkinAndSize(t *testing.T) {
	var last float32
	for _, size := range []picker.Size{picker.SM, picker.MD, picker.LG} {
		skin := ui.NewSignal(theme.SkinSolid)
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Align(sty.Start), sty.Background(sty.Hex("#B9D1EB"))).Children(func() {
				picker.ColorTag(nil, []picker.Color{{Label: "Ocean", Color: sty.Hex("#1870AC")}}, size, picker.Variant(picker.Glass), picker.Skin(skin))
			})
		}, 340, 100)
		tt.Advance(time.Second)
		a := radio(t, tt, "Ocean")
		if a.Bounds.W <= last {
			t.Fatal("size unchanged")
		}
		last = a.Bounds.W
		orig := slices.Clone(tt.Image().Pix)
		for _, next := range []theme.Skin{theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
			skin.Set(next)
			tt.Advance(time.Second)
			if radio(t, tt, "Ocean").Bounds != a.Bounds || bytes.Equal(orig, tt.Image().Pix) != (next == theme.SkinSolid) {
				t.Fatalf("skin %v", next)
			}
		}
		tt.Close()
	}
}

func checkReactive(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactive diagnostics: %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestCancelAndClear(t *testing.T) {
	v := ui.NewSignal(2)
	tt := ui.NewTester(func() { picker.Rating(v, 0, picker.Variant("glass"), picker.Clearable(true)) }, 360, 100)
	defer tt.Close()
	tt.Frame()
	pt := radio(t, tt, "3 of 5").Bounds.Center()
	tt.Press(pt, 0)
	tt.Advance(400 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Release(pt)
	tt.MoveTo(ui.Point{X: 330, Y: 90})
	tt.Advance(time.Second)
	if v.Peek() != 2 || !tt.HasText("2 / 5") {
		t.Fatal("Escape failed to restore the original rating")
	}
	tt.ClickAt(pt)
	tt.ClickAt(pt)
	tt.Advance(time.Second)
	if v.Peek() != 0 || !tt.HasText("0 / 5") {
		t.Fatalf("clear left a preview: %v %v", v.Peek(), tt.Texts())
	}
	checkReactive(t, tt)
}
