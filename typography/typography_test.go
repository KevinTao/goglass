package typography_test

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/verticaltext"
	"github.com/kevintao/goglass/theme"
	"github.com/kevintao/goglass/typography"
)

func TestRolePrecedenceAndScope(t *testing.T) {
	size := ui.NewSignal(float32(22))
	scope := ui.NewSignal(typography.WithRoles(theme.Light().UI(), func(r typography.Role) sty.Attr {
		if r == typography.Title {
			return sty.FontSize(size.Get())
		}
		return sty.Attr{}
	}))
	var local, themed, original ui.Element
	tt := ui.NewTester(func() {
		ui.Themed(scope).Children(func() {
			style := typography.Track(ui.Current())
			line := func(attrs ...sty.Attr) ui.Element {
				return ui.Text("山水 Album 01").Style(sty.FontSize(10)).Style(attrs...)
			}
			local = line(style(typography.Title, sty.FontSize(14)))
			themed = line(style(typography.Title))
			original = line()
		})
	}, 400, 250)
	defer tt.Close()
	height := func(el ui.Element) float32 { return el.LayoutBounds().H }
	a, b, c := height(local), height(themed), height(original)
	if !(b > a && a > c && c > 0) {
		t.Fatal(a, b, c)
	}
	size.Set(34)
	tt.Frame()
	if height(themed) <= b || height(local) != a || height(original) != c {
		t.Fatal(local.LayoutBounds(), themed.LayoutBounds(), original.LayoutBounds())
	}
	scope.Set(theme.Dark().UI())
	tt.Frame()
	tt.Frame()
	if height(themed) >= b || height(themed) <= a || height(local) != a {
		t.Fatal(themed.LayoutBounds(), local.LayoutBounds())
	}
	check(t, tt)
}

func TestRolesInSlots(t *testing.T) {
	const name = "江南纪行 西湖 2026 Landscape collection · early morning"
	skin := ui.NewSignal(theme.SkinSolid)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(256)).Children(func() {
			verticaltext.New(name, verticaltext.TextStyle(typography.Editorial.Style(sty.Font("missing-test-font"))), verticaltext.MaxGlyphs(4))
			empty.New("No photos", empty.Skin(skin), empty.Framed(true), empty.TitleStyle(typography.Heading.Style()), empty.Description(name), empty.DescriptionStyle(typography.Caption.Style()))
			for _, r := range []typography.Role{typography.Body, typography.Display, typography.Label, typography.Numeric, typography.Monospace, 255} {
				ui.Text("ISO 1600 · 1/125 s").Style(r.Style())
			}
		})
	}, 280, 650)
	defer tt.Close()
	for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		skin.Set(sk)
		for _, scale := range []float32{1, 2} {
			tt.SetScale(scale)
			tt.Frame()
			label, ok := tt.AccessByRole(ui.RoleText, name)
			if !ok || label.Bounds.H <= 0 || !tt.HasText("…") || !tt.HasText("No photos") || tt.Image() == nil {
				t.Fatal(tt.AccessAll())
			}
		}
	}
	check(t, tt)
}

func check(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestMixedLineAtBothScales(t *testing.T) {
	// Use the last row of ink as a baseline check, in logical coordinates.
	const text = "相册 0123456789 · West Lake · 山水之间的漫长夏日"
	var line ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(144), sty.Height(80), sty.Background(sty.RGB(255, 255, 255))).Children(func() {
			line = ui.Text(text).Style(typography.Body.Style(sty.Font("missing-test-font")), sty.TextColor(sty.RGB(0, 0, 0)), sty.SingleLine(true), sty.Width(136))
		})
	}, 144, 80)
	defer tt.Close()
	var first float32
	for _, scale := range []float32{1, 2} {
		tt.SetScale(scale)
		tt.Frame()
		img := tt.Image()
		last := -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				r, _, _, _ := img.At(x, y).RGBA()
				if r < 0x8000 {
					if float32(x) >= 137*scale {
						t.Fatal("text escaped the line width", x, scale)
					}
					last = y
				}
			}
		}
		bottom := float32(last+1) / scale
		if bottom <= 0 || bottom > line.LayoutBounds().H+1 || line.LayoutBounds().H > 25 || !tt.HasText(text) {
			t.Fatal(scale, bottom, line.LayoutBounds())
		}
		if first != 0 && (bottom > first+1 || bottom < first-1) {
			t.Fatal("baseline moved", first, bottom)
		}
		first = bottom
	}
	check(t, tt)
}
