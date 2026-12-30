package verticaltext

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/theme"
)

func TestClusters(t *testing.T) {
	for _, test := range []struct {
		text  string
		limit int
		mode  OverflowMode
		latin Latin
		want  []string
	}{
		{"", 0, 0, 0, nil},
		{"江南纪行长卷", 4, 0, 0, []string{"江", "南", "纪", "…"}},
		{"江南", 1, 0, 0, []string{"…"}},
		{"e\u0301👩🏽‍💻X", 2, Truncate, Upright, []string{"e\u0301", "👩🏽‍💻"}},
		{"西湖 2026", -2, 99, 99, []string{"西", "湖", "\u00a0", "2", "0", "2", "6"}},
		{"西湖 2026", 7, 0, Pairs, []string{"西", "湖", "\u00a0", "20", "26"}},
	} {
		if got := split(test.text, test.limit, test.mode, test.latin); !slices.Equal(got, test.want) {
			t.Errorf("%q: got %q, want %q", test.text, got, test.want)
		}
	}
}

func TestLabelOnSurfaces(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		name, limit, gap := ui.NewSignal("江南纪行"), ui.NewSignal(3), ui.NewSignal(float32(-1))
		skin := ui.NewSignal(theme.SkinSolid)
		var label VerticalText
		tt := ui.NewTester(func() {
			ui.Themed(th.UI()).Children(func() {
				card.New(card.Skin(skin), card.Content(func() {
					label = New(name, nil, MaxGlyphs(limit), GlyphGap(gap), Align(sty.End), TextStyle(sty.Font("missing-test-font"), sty.FontSize(15)))
					label.Style(sty.Width(26))
				}))
			})
		}, 220, 240)
		node, ok := tt.AccessByRole(ui.RoleText, name.Peek())
		if !ok || node.Focusable || !tt.HasText("…") {
			t.Fatalf("label %v, text %v", tt.AccessAll(), tt.Texts())
		}
		if _, ok := tt.AccessNamed("江"); ok {
			t.Fatal("glyph exposed separately")
		}
		root := label.Element
		initial := label.LayoutBounds()
		gap.Set(3)
		name.Set("西湖 2026")
		skin.Set(theme.SkinLiquid)
		tt.SetScale(2)
		tt.Frame()
		next, _ := tt.AccessNamed(name.Peek())
		if label.Element != root || next.Name != name.Peek() || !tt.HasText("湖") || label.LayoutBounds().H < initial.H+5 {
			t.Fatalf("renamed label %v, initial %v", next, initial)
		}
		skin.Set(theme.SkinLens)
		limit.Set(0)
		tt.Frame()
		if !tt.HasText("6") || tt.Image() == nil {
			t.Fatal(tt.Texts())
		}
		name.Set("")
		tt.Frame()
		if tt.HasText("6") || label.LayoutBounds().H != 0 {
			t.Fatal(label.LayoutBounds())
		}
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
			t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}
}

func TestDecorative(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.ButtonBase().Label("Open album").OnClick(func() { clicks++ }).Children(func() {
			New("江南纪行", Decorative(true)).Style(sty.Width(26), sty.Height(30))
		})
	}, 120, 120)
	defer tt.Close()
	if _, ok := tt.AccessNamed("江南纪行"); ok {
		t.Fatal(tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if clicks != 1 || len(tt.StaticEffects()) > 0 {
		t.Fatal(clicks, tt.StaticEffects())
	}
}
