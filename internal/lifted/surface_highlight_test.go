package lifted_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/capsule"
	"github.com/kevintao/goglass/components/command"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/listbox"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/theme"
)

// Exercise the same signal with open popups, virtual cells and clipped fills.
// Ignore the independently blinking text caret above the command list.
func TestSurfaceHighlight(t *testing.T) {
	for _, name := range []string{"dropdown", "command", "listbox", "progress", "capsule"} {
		t.Run(name, func(t *testing.T) {
			mode := ui.NewSignal(theme.HighlightDefault)
			skin := ui.NewSignal(theme.SkinLens)
			index := ui.NewSignal(0)
			open := ui.NewSignal(true)
			calls := 0
			change := func(int) { calls++ }
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(132, 158, 173))).Children(func() {
					switch name {
					case "dropdown":
						dropdown.New(index, []dropdown.Item{{Label: "One"}, {Label: "Two"}}, dropdown.Name("Options"), dropdown.Skin(skin), dropdown.Highlight(mode), dropdown.OnChange(change)).Style(sty.Width(200))
					case "command":
						command.New(open, []command.Item{{Label: "One"}, {Label: "Two"}}, command.Skin(skin), command.Highlight(mode), command.OnSelect(change))
					case "listbox":
						listbox.New(index, []listbox.Item{{Label: "One", Section: "Group"}, {Label: "Two", Section: "Group"}}, listbox.Skin(skin), listbox.SelectionHighlight(mode.Get), listbox.OnSelect(change))
					case "progress":
						progress.New(.6, progress.Skin(skin), progress.Highlight(mode)).Style(sty.Width(200))
					case "capsule":
						capsule.New(.6, capsule.Skin(skin), capsule.Highlight(mode), capsule.Animated(false))
					}
				})
			}, 420, 260)
			defer tt.Close()
			tt.SetScale(1)
			tt.Advance(time.Second)
			if name == "dropdown" {
				a, ok := tt.AccessByRole(ui.RolePopUpButton, "Options")
				if !ok {
					t.Fatal("missing trigger")
				}
				tt.ClickAt(a.Bounds.Center())
				tt.MoveTo(ui.Point{X: 405, Y: 245})
			}
			pixels := func() []byte {
				img := tt.Image()
				if name == "command" {
					row, ok := tt.AccessByRole(ui.RoleButton, "One")
					if !ok {
						t.Fatal("no command row")
					}
					return img.Pix[img.PixOffset(0, int(row.Bounds.Y)):]
				}
				return img.Pix
			}
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				for _, sk := range []theme.Skin{theme.SkinLens, theme.SkinLiquid, theme.SkinSolid} {
					skin.Set(sk)
					mode.Set(theme.HighlightDefault)
					tt.Advance(time.Second)
					original := pixels()
					made := tt.Stats().Made
					mode.Set(theme.HighlightFlat)
					tt.Frame()
					flat := pixels()
					if bytes.Equal(original, flat) != (sk != theme.SkinSolid) {
						t.Fatalf("unexpected default on %v, dark=%t", sk, dark)
					}
					mode.Set(theme.HighlightGlass)
					tt.Frame()
					glass := pixels()
					mode.Set(theme.HighlightFlat)
					tt.Frame()
					if bytes.Equal(flat, glass) || !bytes.Equal(flat, pixels()) {
						t.Fatalf("mode round trip failed on %v, dark=%t", sk, dark)
					}
					if tt.Stats().Made != made || calls != 0 || index.Peek() != 0 || !open.Peek() {
						t.Fatal("highlight switch rebuilt or committed the control")
					}
				}
			}
			skin.Set(theme.SkinLens)
			for _, pref := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
				tt.SetPreferences(pref)
				mode.Set(theme.HighlightFlat)
				tt.Advance(time.Second)
				flat := pixels()
				mode.Set(theme.HighlightGlass)
				tt.Frame()
				if !bytes.Equal(flat, pixels()) {
					t.Errorf("ignored %+v", pref)
				}
			}
			if name == "command" || name == "dropdown" {
				tt.Key(0, ui.KeyDown)
				tt.Advance(60 * time.Millisecond)
				mode.Set(theme.HighlightFlat)
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				tt.Advance(time.Second)
				if calls != 1 {
					t.Errorf("expected one keyboard submission, got %d", calls)
				}
			}
			tt.Advance(time.Second)
			if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) != 0 {
				t.Errorf("untracked=%v static=%v writes=%v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
			}
		})
	}
}

func TestFlatSkipsInnerMaterial(t *testing.T) {
	for _, name := range []string{"dropdown", "progress"} {
		t.Run(name, func(t *testing.T) {
			var inner highlightPane
			mode := ui.NewSignal("flat")
			index := ui.NewSignal(0)
			builds := 0
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					if name == "dropdown" {
						dropdown.New(index, []dropdown.Item{{Label: "One"}, {Label: "Two"}}, dropdown.Name("Options"), dropdown.Highlight(mode), dropdown.LiquidWith(func(theme.Theme) (ui.Material, ui.Material, ui.Material) {
							builds++
							return nil, nil, &inner
						})).Style(sty.Width(200))
					} else {
						progress.New(.5, progress.Highlight(mode), progress.LiquidWith(func(theme.Theme) (ui.Material, ui.Material) {
							builds++
							return nil, &inner
						})).Style(sty.Width(200))
					}
				})
			}, 320, 240)
			defer tt.Close()
			if name == "dropdown" {
				a, ok := tt.AccessByRole(ui.RolePopUpButton, "Options")
				if !ok {
					t.Fatal("no trigger")
				}
				tt.ClickAt(a.Bounds.Center())
				tt.Key(0, ui.KeyDown)
			}
			tt.Advance(time.Second)
			if inner.paints != 0 {
				t.Fatal("flat painted an inner material")
			}
			before := builds
			for _, v := range []string{"glass", "flat", "unknown"} {
				inner.paints = 0
				mode.Set(v)
				tt.Frame()
				tt.Image()
				if (inner.paints > 0) != (v != "flat") || builds != before {
					t.Errorf("%s: paints=%d, material builds=%d, want %d", v, inner.paints, builds, before)
				}
			}
		})
	}
}
