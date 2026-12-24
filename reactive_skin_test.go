package goglass_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/bubble"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/checkbox"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/textarea"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/theme"
)

// A retained root alone doesn't prove that the painter, popover and
// interaction states have all picked up the new skin.
func TestSkinSwitchMatchesFreshMount(t *testing.T) {
	type skinSignal = *ui.Signal[theme.Skin]
	for _, tc := range []struct {
		name  string
		build func(skinSignal)
		click string
	}{
		{"card", func(s skinSignal) {
			card.New(card.Title("Review"), card.Skin(s)).Style(sty.Width(180))
		}, ""},
		{"button", func(s skinSignal) { button.New("Save", button.Skin(s)) }, ""},
		{"checkbox", func(s skinSignal) { checkbox.New(ui.NewSignal(true), checkbox.Skin(s)) }, ""},
		{"toggle", func(s skinSignal) { toggle.New(ui.NewSignal(true), toggle.Skin(s)) }, ""},
		{"progress", func(s skinSignal) { progress.New(.58, progress.Skin(s)) }, ""},
		{"input", func(s skinSignal) { input.New(ui.NewSignal("Hello"), input.Skin(s)) }, ""},
		{"textarea", func(s skinSignal) { textarea.New(ui.NewSignal("Preview"), textarea.Skin(s)) }, ""},
		{"badge", func(s skinSignal) { badge.New("Ready", badge.Skin(s)) }, ""},
		{"gauge", func(s skinSignal) {
			gauge.New(ui.NewSignal(43.), 0, 100, gauge.Frameless(true), gauge.Animated(false), gauge.Skin(s))
		}, ""},
		{"pie", func(s skinSignal) {
			piechart.New([]piechart.Slice{{Label: "A", Value: 35}, {Label: "B", Value: 65}}, piechart.Frameless(true), piechart.Animated(false), piechart.Skin(s))
		}, ""},
		{"pagination", func(s skinSignal) { pagination.New(ui.NewSignal(2), 5, pagination.Skin(s)) }, ""},
		{"pressed slider", func(s skinSignal) { slider.New(ui.NewSignal(50.), 0, 100, slider.Skin(s)).Style(sty.Width(200)) }, ""},
		{"dropdown", func(s skinSignal) {
			dropdown.New(ui.NewSignal(0), []dropdown.Item{{Label: "Small"}, {Label: "Large"}}, dropdown.Name("Size"), dropdown.Skin(s)).Style(sty.Width(200))
		}, "Size"},
		{"menu", func(s skinSignal) { menu.New("Actions", []menu.Item{{Label: "Copy"}}, menu.Skin(s)) }, "Actions"},
		{"bubble", func(s skinSignal) {
			bubble.NewAt(ui.NewSignal(true), 210, 180, func() { ui.Text("Note") }, bubble.Skin(s))
		}, ""},
		{"separator", func(s skinSignal) { separator.New(separator.Length(180), separator.Skin(s)) }, ""},
		{"vertical separator", func(s skinSignal) { separator.New(separator.Vertical(true), separator.Length(90), separator.Skin(s)) }, ""},
		{"tabs", func(s skinSignal) { tabs.New(ui.NewSignal(0), tabs.Labels("A", "B"), tabs.Skin(s)) }, ""},
		{"segmented", func(s skinSignal) { segmented.New(ui.NewSignal(0), segmented.Labels("A", "B"), segmented.Skin(s)) }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			render := func(initial, target theme.Skin, openFirst bool) []byte {
				t.Helper()
				skin := ui.NewSignal(initial)
				mounts := 0
				tt := ui.NewTester(func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Background(sty.RGB(160, 180, 200))).Children(func() {
						ui.Dynamic(func() { mounts++; tc.build(skin) })
					})
				}, 420, 360)
				defer tt.Close()
				interact := func() {
					if tc.click != "" {
						if err := tt.Click(tc.click); err != nil {
							t.Fatal(err)
						}
					}
					if tc.name == "pressed slider" {
						tt.Press(ui.Point{X: 116, Y: 32}, 0)
					}
				}
				tt.Advance(time.Second)
				if openFirst {
					interact()
					tt.Advance(time.Second)
				}
				skin.Set(target)
				tt.Advance(time.Second)
				if !openFirst {
					interact()
					tt.Advance(time.Second)
				}
				if mounts != 1 {
					t.Fatalf("skin change built parent %d times", mounts)
				}
				if tc.click == "Size" && !tt.HasText("Large") || tc.click == "Actions" && !tt.HasText("Copy") {
					t.Fatal("popup not visible")
				}
				return tt.Image().Pix
			}
			solid := render(theme.SkinSolid, theme.SkinSolid, false)
			lens := render(theme.SkinLens, theme.SkinLens, false)
			if bytes.Equal(solid, lens) {
				t.Fatal("fixture does not distinguish Solid and Lens")
			}
			if !bytes.Equal(render(theme.SkinSolid, theme.SkinLens, false), lens) {
				t.Error("switch to Lens differs from fresh Lens")
			}
			if !bytes.Equal(render(theme.SkinLens, theme.SkinSolid, true), solid) {
				t.Error("switch back to Solid differs from fresh Solid")
			}
		})
	}
}
