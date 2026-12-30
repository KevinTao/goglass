package empty_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/theme"
)

func TestEmptyRendersTitleDescriptionAndAction(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			empty.New("No results",
				empty.Description("Try adjusting your search filters."),
				empty.Action(func() {
					btn := ui.ButtonBase().Label("Reset").Children(func() { ui.Text("Reset") })
					btn.OnClick(func() { clicked = true })
				}),
			)
		})
	}, 500, 300)

	if !tt.HasText("No results") || !tt.HasText("Try adjusting your search filters.") {
		t.Fatalf("missing empty state text: %v", tt.Texts())
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("expected action callback")
	}
}

func TestVariantsAndSkins(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			empty.New("Solid Empty", empty.Small(true), empty.Solid(true))
			empty.New("Liquid Empty", empty.Liquid(true))
			empty.New("Lens Empty", empty.Lens(true))
			empty.New("Unframed Empty", empty.Framed(false), empty.Icon(nil))
		})
	}, 600, 600)

	for _, title := range []string{"Solid Empty", "Liquid Empty", "Lens Empty", "Unframed Empty"} {
		if !tt.HasText(title) {
			t.Fatalf("expected %q in %v", title, tt.Texts())
		}
	}
}

func TestIllustrationAndTypography(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		title, desc := ui.NewSignal(""), ui.NewSignal("")
		skin := ui.NewSignal(theme.SkinSolid)
		var art ui.Element
		var panel empty.Empty
		count, actions := 0, 0
		tt := ui.NewTester(func() {
			ui.Themed(th.UI()).Style(sty.Width(sty.Fill)).Children(func() {
				panel = empty.New(title, empty.Small(true), empty.Framed(!th.Dark), empty.Skin(skin),
					empty.Illustration(func() {
						count++
						art = ui.Box().Role(ui.RoleGroup).Label("landscape").Style(sty.Width(156), sty.Height(64), sty.Background(sty.RGB(255, 0, 0)))
					}), empty.Icon(nil), empty.Description(desc),
					empty.TitleStyle(sty.FontSize(20)), empty.DescriptionStyle(sty.FontSize(16)),
					empty.Action(func() { ui.ButtonBase().Label("Add").OnClick(func() { actions++ }).Children(func() { ui.Text("Add") }) }))
			})
		}, 280, 520)
		tt.Advance(time.Second)
		root := panel.Element
		emptyHeight := panel.LayoutBounds().H
		if _, ok := tt.AccessNamed("landscape"); ok || art.LayoutBounds().W != 156 {
			t.Fatal(tt.AccessAll(), art.LayoutBounds())
		}
		title.Set("此卷尚空，待入光影")
		desc.Set("Try importing a few more photos.")
		tt.Resize(158, 520)
		tt.Key(0, ui.KeyTab)
		for _, s := range []theme.Skin{theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
			skin.Set(s)
			tt.Frame()
			tt.Frame()
			img := tt.Image()
			var width, height int
			for y := 0; y < img.Bounds().Dy(); y++ {
				row := 0
				for x := 0; x < img.Bounds().Dx(); x++ {
					if px := img.RGBAAt(x, y); px.R > 240 && px.G < 20 && px.B < 20 {
						row++
					}
				}
				if row > 0 {
					height++
					width = max(width, row)
				}
			}
			if width < 116 || width > 119 || height < 46 || height > 50 {
				t.Fatalf("scaled art %dx%d: %+v", width, height, art.LayoutBounds())
			}
			if panel.Element != root || count != 1 || tt.Image() == nil {
				t.Fatal("slot remounted")
			}
			for _, text := range []string{title.Peek(), desc.Peek()} {
				n, ok := tt.AccessNamed(text)
				if !ok || n.Bounds.H < 36 || n.Bounds.W > 119 {
					t.Fatalf("expected wrapped %q: %+v", text, n)
				}
			}
		}
		tt.Key(0, ui.KeyEnter)
		if actions != 1 {
			t.Fatal("action lost focus")
		}
		title.Set("")
		desc.Set("")
		tt.Resize(280, 520)
		tt.Frame()
		tt.Frame()
		if panel.LayoutBounds().H != emptyHeight {
			t.Fatal("empty lines reserved", panel.LayoutBounds(), emptyHeight)
		}
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
			t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}
}

func TestIllustrationNilRestoresIcon(t *testing.T) {
	var with, without empty.Empty
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			with = empty.New("", empty.Illustration(func() { t.Fatal("replaced") }), empty.Illustration(nil))
			without = empty.New("", empty.Icon(nil), empty.Illustration(nil))
		})
	}, 300, 400)
	defer tt.Close()
	if with.LayoutBounds().H-without.LayoutBounds().H != 44 {
		t.Fatal(with.LayoutBounds(), without.LayoutBounds())
	}
}

type illustrationMaterial struct{ paints int }

func (m *illustrationMaterial) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.paints++
	p.FillRadii(r, radii, sty.RGB(32, 44, 66))
}

func TestIllustratedSurfacePreferences(t *testing.T) {
	mat := &illustrationMaterial{}
	mode := ui.NewSignal(theme.SurfaceAuto)
	builds := 0
	tt := ui.NewTester(func() {
		empty.New("Album", empty.LiquidWith(mat), empty.Surface(mode), empty.Illustration(func() {
			builds++
			ui.Box().Style(sty.Width(120), sty.Height(42))
		}))
	}, 240, 230)
	defer tt.Close()
	tt.Advance(time.Second)
	if mat.paints == 0 {
		t.Fatal("missing custom material")
	}
	for _, pref := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}, {ReduceMotion: true}} {
		before := mat.paints
		tt.SetPreferences(pref)
		tt.Frame()
		if !pref.ReduceMotion && mat.paints != before {
			t.Fatal("painted glass during fallback", pref)
		}
		tt.SetPreferences(ui.Preferences{})
		tt.Frame()
		if mat.paints == before {
			t.Fatal("did not restore glass")
		}
	}
	before := mat.paints
	mode.Set(theme.SurfaceFlat)
	tt.Frame()
	if mat.paints != before || builds != 1 {
		t.Fatal("flat policy or retained slot failed")
	}
}
