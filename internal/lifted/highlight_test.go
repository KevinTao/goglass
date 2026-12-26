package lifted_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/theme"
)

// A shared highlight signal must only repaint the selection. Compare both
// controls independently so a stale binding in one cannot hide behind the other.
func TestHighlightSwitchInPlace(t *testing.T) {
	mode := ui.NewSignal(tabs.Flat)
	skin := ui.NewSignal(theme.SkinDefault)
	selected := ui.NewSignal(0)
	var tab tabs.Tabs
	var seg segmented.Segmented
	calls := 0
	change := func(int) { calls++ }
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(136, 148, 164)), sty.Padding(16), sty.Gap(16)).Children(func() {
			tab = tabs.New(selected, tabs.Labels("One", "Two"), tabs.Highlight(mode), tabs.Skin(skin), tabs.OnChange(change))
			seg = segmented.New(selected, []segmented.Item{{Label: "One", Tint: sty.RGB(30, 180, 120)}, {Label: "Two"}},
				segmented.Skin(skin), segmented.Highlight(mode), segmented.OnSelect(change))
		})
	}, 260, 130)
	defer tt.Close()
	tt.SetScale(1)
	tt.Advance(time.Second)
	items := func() [2]ui.AccessInfo {
		a, ok := tt.AccessByRole(ui.RoleTab, "One")
		b, found := tt.AccessByRole(ui.RoleRadio, "One")
		if !ok || !found {
			t.Fatal("missing selection")
		}
		return [2]ui.AccessInfo{a, b}
	}
	before := items()
	tabID, segID := tab.ID(), seg.ID()
	sample := func(img *image.RGBA, r ui.Rect) []byte {
		var pixels []byte
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			left := img.PixOffset(int(r.X), y)
			pixels = append(pixels, img.Pix[left:left+int(r.W)*4]...)
		}
		return pixels
	}
	for _, sk := range []theme.Skin{theme.SkinDefault, theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
		skin.Set(sk)
		tt.Advance(time.Second)
		flat := tt.Image()
		mode.Set(segmented.Glass)
		tt.Frame()
		glass := tt.Image()
		mode.Set(tabs.Flat)
		tt.Frame()
		rest := tt.Image()
		for i, it := range items() {
			if tab.ID() != tabID || seg.ID() != segID || it.Bounds != before[i].Bounds {
				t.Fatalf("%s: item %d remounted or moved", sk, i)
			}
			want := sample(flat, it.Bounds)
			if bytes.Equal(want, sample(glass, it.Bounds)) || !bytes.Equal(want, sample(rest, it.Bounds)) {
				t.Fatalf("%s: control %d did not switch flat -> glass -> flat", sk, i)
			}
		}
	}
	for _, prefs := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
		tt.SetPreferences(prefs)
		skin.Set(theme.SkinLens)
		tt.Advance(time.Second)
		flat := tt.Image()
		mode.Set(tabs.Glass)
		tt.Frame()
		if !bytes.Equal(flat.Pix, tt.Image().Pix) {
			t.Errorf("glass bypassed accessibility fallback: %+v", prefs)
		}
		mode.Set(tabs.Flat)
	}
	if calls != 0 || selected.Peek() != 0 || len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) != 0 {
		t.Fatalf("mode change affected state: calls=%d selected=%d untracked=%v static=%v writes=%v", calls, selected.Peek(), tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
	}
}

type highlightPane struct{ paints int }

func (p *highlightPane) PaintMaterial(*ui.Painter, ui.Rect, [4]float32) { p.paints++ }

func TestHighlightCustomPane(t *testing.T) {
	mode := ui.NewSignal("flat")
	selected := ui.NewSignal(0)
	var a, b highlightPane
	builds := 0
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			tabs.New(selected, tabs.Labels("One", "Two"), tabs.Highlight(mode),
				tabs.LiquidWith(func(theme.Theme) (ui.Material, ui.Material) {
					builds++
					return nil, &a
				}))
			segmented.New(selected, segmented.Labels("One", "Two"),
				segmented.LiquidWith(func(theme.Theme, sty.Color) (ui.Material, ui.Material) {
					builds++
					return nil, &b
				}), segmented.Highlight(mode.Get))
		})
	}, 240, 110)
	defer tt.Close()
	tt.Advance(time.Second)
	if a.paints != 0 || b.paints != 0 {
		t.Fatal("flat highlight drew a custom pane")
	}
	initial := builds
	for _, value := range []string{"glass", "flat", "unknown", "flat", ""} {
		a.paints, b.paints = 0, 0
		mode.Set(value)
		tt.Frame()
		want := value != "flat" // Unrecognized settings follow LiquidWith.
		if (a.paints > 0) != want || (b.paints > 0) != want || builds != initial {
			t.Fatalf("%q: pane paints = %d/%d, material builds = %d (initial %d)", value, a.paints, b.paints, builds, initial)
		}
	}
}

func TestHighlightSwitchDuringDrag(t *testing.T) {
	for _, role := range []ui.AccessRole{ui.RoleTab, ui.RoleRadio} {
		mode := ui.NewSignal(theme.HighlightGlass)
		selected := ui.NewSignal(0)
		calls := 0
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Padding(24)).Children(func() {
				if role == ui.RoleTab {
					tabs.New(selected, tabs.Labels("One", "Two"), tabs.Lens(true), tabs.Highlight(mode),
						tabs.OnChange(func(int) { calls++ }))
				} else {
					segmented.New(selected, segmented.Labels("One", "Two"), segmented.Lens(true), segmented.Highlight(mode),
						segmented.OnSelect(func(i int) {
							calls++
							selected.Set(i)
						}))
				}
			})
		}, 260, 100)
		defer tt.Close()
		tt.Advance(time.Second)
		first, ok := tt.AccessByRole(role, "One")
		second, found := tt.AccessByRole(role, "Two")
		if !ok || !found {
			t.Fatal("missing drag targets")
		}
		tt.Press(first.Bounds.Center(), 0)
		tt.Advance(300 * time.Millisecond)
		mode.Set(theme.HighlightFlat)
		tt.Frame()
		tt.MoveTo(second.Bounds.Center())
		tt.Advance(300 * time.Millisecond)
		mode.Set(theme.HighlightGlass)
		tt.Frame()
		tt.Release(second.Bounds.Center())
		tt.MoveTo(ui.Point{})
		tt.Advance(2 * time.Second)
		if selected.Peek() != 1 || calls != 1 || tt.FrameRequested() {
			t.Errorf("role %v: selected %d, callbacks %d, pending frame %v", role, selected.Peek(), calls, tt.FrameRequested())
		}
	}
}
