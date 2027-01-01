package button

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/theme"
)

func TestSurfaceInheritance(t *testing.T) {
	for _, skin := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		t.Run(skin.String(), func(t *testing.T) {
			parent := ui.NewSignal(theme.SurfaceAuto)
			child := ui.NewSignal(theme.SurfaceAuto)
			var inside, deep, outside Button
			var builds, clicks int
			tt := ui.NewTester(func() {
				ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					card.New(card.Surface(parent), card.Skin(skin), card.Content(func() {
						builds++
						inside = New("Inside", Secondary, Skin(skin), Surface(child), OnClick(func() { clicks++ }))
						card.New(card.Surface(theme.SurfaceFlat)).Children(func() {
							deep = New("Deep", Skin(skin))
						})
					}))
					outside = New("Outside", Skin(skin), Surface(theme.SurfaceAuto))
				})
			}, 340, 260)
			defer tt.Close()
			check := func(stage string, wantInside, wantDeep, wantOutside bool) {
				t.Helper()
				tt.Frame()
				got := [3]bool{inside.surface.restore != nil, deep.surface.restore != nil, outside.surface.restore != nil}
				if want := [3]bool{wantInside, wantDeep, wantOutside}; got != want {
					t.Fatalf("%s materials = %v, want %v", stage, got, want)
				}
				if builds != 1 {
					t.Fatalf("%s built the content %d times", stage, builds)
				}
			}
			check("auto", false, false, true)
			if err := tt.Focus("Inside"); err != nil {
				t.Fatal(err)
			}
			before, _ := tt.AccessByRole(ui.RoleButton, "Inside")
			parent.Set(theme.SurfaceFlat)
			check("no glass ancestor", true, true, true)
			child.Set(theme.SurfaceFlat)
			check("explicit flat", false, true, true)
			parent.Set(theme.SurfaceGlass)
			child.Set(theme.SurfaceGlass)
			check("explicit glass", true, false, true)
			after, _ := tt.AccessByRole(ui.RoleButton, "Inside")
			if !tt.Focused("Inside") || before.Bounds != after.Bounds || clicks != 0 {
				t.Fatal("switching surface changed focus, layout, or click count")
			}
			tt.Press(after.Bounds.Center(), 0)
			child.Set(theme.SurfaceAuto)
			check("during press", false, false, true)
			tt.Release(after.Bounds.Center())
			tt.Advance(time.Second)
			if clicks != 1 {
				t.Fatalf("got %d clicks, want 1", clicks)
			}
			child.Set(theme.SurfaceGlass)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			check("reduced transparency", false, false, false)
			tt.SetPreferences(ui.Preferences{HighContrast: true})
			check("high contrast", false, false, false)
			tt.SetPreferences(ui.Preferences{})
			check("preferences restored", true, false, true)
			if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
				t.Fatalf("reactive diagnostics: %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
			}
		})
	}
}

func (b Button) SurfaceRestoreForTest() ui.Material { return b.surface.restore }

type surfaceCounter struct{ paints int }

func (m *surfaceCounter) PaintMaterial(*ui.Painter, ui.Rect, [4]float32) { m.paints++ }

func TestSurfaceCustomMaterial(t *testing.T) {
	mode := ui.NewSignal(theme.SurfaceFlat)
	panel, control := new(surfaceCounter), new(surfaceCounter)
	tt := ui.NewTester(func() {
		card.New(card.LiquidWith(panel), card.Surface(mode), card.Content(func() {
			New("Test", Surface(mode), LiquidWith(func(theme.Theme, Variant, bool) ui.Material { return control }))
		}))
	}, 300, 140)
	defer tt.Close()
	for _, next := range []theme.SurfaceMode{theme.SurfaceFlat, theme.SurfaceGlass, theme.SurfaceFlat, theme.SurfaceAuto, theme.SurfaceFlat} {
		panel.paints, control.paints = 0, 0
		mode.Set(next)
		tt.Frame()
		want := next != theme.SurfaceFlat
		if (panel.paints > 0) != want || (control.paints > 0) != want {
			t.Fatalf("mode %d painted card %d, button %d", next, panel.paints, control.paints)
		}
	}
}

func TestSurfaceSharedMaterialPolicy(t *testing.T) {
	mode := ui.NewSignal(theme.SurfaceFlat)
	editor, track, fill := new(surfaceCounter), new(surfaceCounter), new(surfaceCounter)
	tt := ui.NewTester(func() {
		ui.Themed(theme.WithSurface(theme.Dark().UI(), mode.Get)).Style(sty.Width(sty.Fill)).Children(func() {
			card.New(card.Lens(true), card.Content(func() {
				input.New(ui.NewSignal("Text"), input.LiquidWith(editor)).Style(sty.Width(220))
				progress.New(0.6, progress.LiquidWith(func(theme.Theme) (ui.Material, ui.Material) {
					return track, fill
				})).Style(sty.Width(220))
			}))
		})
	}, 320, 240)
	defer tt.Close()
	for _, next := range []theme.SurfaceMode{theme.SurfaceFlat, theme.SurfaceAuto, theme.SurfaceFlat, theme.SurfaceGlass, theme.SurfaceFlat} {
		editor.paints, track.paints, fill.paints = 0, 0, 0
		mode.Set(next)
		tt.Advance(300 * time.Millisecond)
		want := next != theme.SurfaceFlat
		if (editor.paints > 0) != want || (track.paints > 0) != want || (fill.paints > 0) != want {
			t.Fatalf("mode %d painted input %d, track %d, fill %d", next, editor.paints, track.paints, fill.paints)
		}
	}
}

func TestSurfaceStandaloneCustomPreferences(t *testing.T) {
	panel := new(surfaceCounter)
	tt := ui.NewTester(func() {
		card.New(card.LiquidWith(panel), card.Title("Custom"))
	}, 300, 140)
	defer tt.Close()
	tt.Frame()
	if panel.paints == 0 {
		t.Fatal("missing standalone material")
	}
	panel.paints = 0
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	tt.Frame()
	if panel.paints != 0 {
		t.Fatal("high contrast painted the custom material")
	}
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	if panel.paints == 0 {
		t.Fatal("custom material did not return")
	}
}

func TestSurfaceZeroBlurAndSkinChange(t *testing.T) {
	zero := theme.Light()
	zero.Blur = 0
	appearance := ui.NewSignal(zero.UI())
	skin := ui.NewSignal(theme.SkinSolid)
	var inside, implicit Button
	tt := ui.NewTester(func() {
		ui.Themed(appearance).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			card.New(card.Surface(theme.SurfaceAuto), card.Skin(skin), card.Content(func() {
				inside = New("Inside", Lens(true))
			}))
			card.New(card.Lens(true), card.Content(func() {
				implicit = New("Implicit", Lens(true))
			}))
		})
	}, 320, 200)
	defer tt.Close()
	check := func(wantGlass bool) {
		t.Helper()
		tt.Advance(100 * time.Millisecond)
		if (inside.surface.restore != nil) != wantGlass || implicit.surface.restore != nil {
			t.Fatalf("inside = %T, want glass %v, implicit = %T", inside.surface.restore, wantGlass, implicit.surface.restore)
		}
	}
	check(true)
	skin.Set(theme.SkinLens)
	check(false)
	skin.Set(theme.SkinSolid)
	check(true)
	appearance.Set(theme.Dark().UI())
	check(false)
	appearance.Set(zero.UI())
	check(true)
}

func TestStandaloneSkinsRespectPreferences(t *testing.T) {
	var buttons []Button
	tt := ui.NewTester(func() {
		for _, opt := range []Option{Solid(true), Liquid(true), Lens(true)} {
			buttons = append(buttons, New("Save", Secondary, opt))
		}
	}, 300, 180)
	defer tt.Close()
	for _, prefs := range []ui.Preferences{{}, {HighContrast: true}, {}, {ReduceTransparency: true}, {}} {
		tt.SetPreferences(prefs)
		tt.Frame()
		for i, b := range buttons {
			if (b.surface.restore == nil) != (prefs.HighContrast || prefs.ReduceTransparency) {
				t.Errorf("skin %d contrast=%t reduce transparency=%t material=%T", i, prefs.HighContrast, prefs.ReduceTransparency, b.surface.restore)
			}
		}
	}
}

func TestBuiltInGlassRespectsPressFeedback(t *testing.T) {
	policy := ui.NewSignal(feedback.Full)
	var buttons []Button
	tt := ui.NewTester(func() {
		for _, opt := range []Option{Liquid(true), Lens(true)} {
			buttons = append(buttons, New("Action", Primary, opt, Feedback(policy.Get)))
		}
	}, 300, 180)
	defer tt.Close()
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		for _, b := range buttons {
			if b.surface.restore == nil || isInteractiveMaterial(b.surface.restore) != want {
				t.Fatalf("unexpected interaction for %T, want interactive=%t", b.surface.restore, want)
			}
		}
	}
	check(true)
	policy.Set(feedback.Off)
	check(false)
	policy.Set(feedback.Full)
	check(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	check(false)
	tt.SetPreferences(ui.Preferences{})
	check(true)
}
