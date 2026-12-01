package theme

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAppearances(t *testing.T) {
	l, d := Light(), Dark()
	if l.Dark || !d.Dark {
		t.Fatalf("Light().Dark = %v, Dark().Dark = %v", l.Dark, d.Dark)
	}
	// Daylight is a pale page with ink on it; the dark theme turns them over.
	if !(l.Background.R > l.Foreground.R) {
		t.Errorf("light page %v is not paler than its ink %v", l.Background, l.Foreground)
	}
	if !(d.Background.R < d.Foreground.R) {
		t.Errorf("dark page %v is not darker than its ink %v", d.Background, d.Foreground)
	}
	// Clear glass is 55% white in daylight and 7% in the dark; the ink is a
	// solid pane at 88% and 86%.
	if l.Control.A != 140 || d.Control.A != 18 {
		t.Errorf("control alpha: light %d, dark %d; want 140 and 18", l.Control.A, d.Control.A)
	}
	if l.PrimarySolid != 0.88 || d.PrimarySolid != 0.86 {
		t.Errorf("primary solid: %v, %v; want 0.88 and 0.86", l.PrimarySolid, d.PrimarySolid)
	}
	// A control blurs less than a pane.
	if l.ControlBlur != 14 || l.Blur != 26 {
		t.Errorf("blur: control %v, pane %v; want 14 and 26", l.ControlBlur, l.Blur)
	}
	if l.Radius != 14 || l.ControlRadius != 11.2 {
		t.Errorf("radii: %v and %v; want 14 and 11.2", l.Radius, l.ControlRadius)
	}
	// A tray is a groove: a shade under its upper lip and a light along its
	// lower one, in both appearances.
	for name, pair := range map[string][2]ui.Color{
		"light": {l.WellShade, l.WellRim}, "dark": {d.WellShade, d.WellRim},
	} {
		if pair[0].A == 0 || pair[1].A == 0 {
			t.Errorf("%s: well tokens are %v and %v; want a shade and a light", name, pair[0], pair[1])
		}
	}
}

// TestHairline checks the finish's thickness: half a DIP, which a 2x display
// shows as the one device pixel a native hairline is, and which mygo rounds to
// a whole pixel rather than away. A hairline carries more ink than the edge of
// the stylesheet did, so that thinning it does not make the pane's outline
// disappear.
func TestHairline(t *testing.T) {
	for name, tk := range map[string]Theme{"light": Light(), "dark": Dark()} {
		if tk.Hairline != 0.5 {
			t.Errorf("%s: hairline %v DIPs; want 0.5", name, tk.Hairline)
		}
		if a := float32(tk.Edge.A) / 255; a < 0.2 {
			t.Errorf("%s: edge is %.0f%% ink; want at least 20%%", name, a*100)
		}
	}
}

func TestPrimaryFillThinsUnderThePointer(t *testing.T) {
	l := Light()
	rest, hover := l.PrimaryFill(false), l.PrimaryFill(true)
	if rest.A != 224 { // 88% of 255
		t.Errorf("rest alpha %d; want 224", rest.A)
	}
	if hover.A != 199 { // 78%
		t.Errorf("hover alpha %d; want 199", hover.A)
	}
	// The pane thins; it does not change color.
	if rest.R != hover.R || rest.G != hover.G || rest.B != hover.B {
		t.Errorf("hover changed the ink: %v -> %v", rest, hover)
	}
}

func TestPrimaryHairline(t *testing.T) {
	// color-mix(in oklab, primary 55%, primary-edge 45%) where the edge is
	// 30% opaque: 68.5% of the way to opaque.
	if got := Light().PrimaryHairline().A; got != 175 {
		t.Errorf("hairline alpha %d; want 175", got)
	}
}

func TestSolidAndMix(t *testing.T) {
	ink := ui.RGB(10, 20, 30)
	if got := Solid(ink, 50); got.A != 128 || got.R != 10 {
		t.Errorf("Solid = %v; want the ink at half alpha", got)
	}
	// A 12% pane of the ink is the ink, faded.
	faded := Solid(ink, 12)
	if faded.R != 10 || faded.A != 31 {
		t.Errorf("Solid = %v; want the ink at 12%% alpha", faded)
	}
	// Mix halves two colors in Oklab with their alpha: half way in lightness,
	// which is 99 in sRGB, not 128, as CSS's color-mix(in oklab) gives too.
	half := Mix(ui.RGB(0, 0, 0), ui.RGB(255, 255, 255), 50)
	if half.R < 96 || half.R > 102 || half.A != 255 {
		t.Errorf("Mix = %v; want 99 grey", half)
	}
}

func TestUI(t *testing.T) {
	d := Dark()
	u := d.UI()
	if !u.Dark {
		t.Error("UI() is light for the dark tokens")
	}
	if u.Background != d.Background || u.Text != d.Foreground {
		t.Errorf("UI() background and text do not follow the tokens")
	}
	if u.FocusRingWidth != 2 || u.FocusRingOffset != 1 {
		t.Errorf("focus ring %v at %v; want 2 at 1, as the design system draws it",
			u.FocusRingWidth, u.FocusRingOffset)
	}
	if u.Focus != d.FocusLine {
		t.Errorf("focus ring color %v; want the focus line", u.Focus)
	}
}

func TestResolveCustomThemeInNestedScopes(t *testing.T) {
	outer, inner := Light(), Light()
	outer.ControlBlur = 0
	inner.Card = ui.RGB(20, 30, 40)
	u, v := outer.UI(), inner.UI()
	var tokens []Theme
	tt := ui.NewTester(func(c *ui.Context) {
		tokens = tokens[:0]
		tokens = append(tokens, Resolve(c))
		ui.Themed(c, u).Children(func() {
			tokens = append(tokens, Resolve(c))
			ui.Themed(c, v).Children(func() { tokens = append(tokens, Resolve(c)) })
			tokens = append(tokens, Resolve(c))
		})
		tokens = append(tokens, Resolve(c))
	}, 240, 100)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		base := Light()
		if dark {
			base = Dark()
		}
		want := []Theme{base, outer, inner, outer, base}
		if !slices.Equal(tokens, want) {
			t.Fatalf("dark=%v: scoped themes did not resolve independently", dark)
		}
	}
}

func TestCachedDefaultsAreIndependent(t *testing.T) {
	for _, get := range []func() Theme{Light, Dark} {
		original := get()
		changed := get()
		changed.Card = ui.Transparent
		changed.ControlBlur = 0
		if get() != original || changed == original {
			t.Fatal("customizing one theme changed the cached default")
		}
	}
}

func BenchmarkLight(b *testing.B) {
	var got Theme
	for b.Loop() {
		got = Light()
	}
	if got.ControlBlur != 14 {
		b.Fatal(got.ControlBlur)
	}
}

// TestProgressColor checks the progress bar's fill: a bright azure in both
// appearances, and not the ink the panes are drawn in.
func TestProgressColor(t *testing.T) {
	for name, tk := range map[string]Theme{"light": Light(), "dark": Dark()} {
		p := tk.Progress
		if p.A != 255 {
			t.Errorf("%s: progress color is %v; want it opaque", name, p)
		}
		if !(p.B > p.G && p.G > p.R) {
			t.Errorf("%s: progress color %v is not azure: want blue over green over red", name, p)
		}
		if p == tk.Primary {
			t.Errorf("%s: progress color is the ink; want a bright azure of its own", name)
		}
		if sum := int(p.R) + int(p.G) + int(p.B); sum < 300 {
			t.Errorf("%s: progress color sums %d; want a bright fill", name, sum)
		}
	}
}

// TestPopoverAndStateTokens checks the tokens the select composes from: the
// thickest pane's firmer hairline and shade, and the one state's fill, light and
// hairline.
func TestPopoverAndStateTokens(t *testing.T) {
	for name, tk := range map[string]Theme{"light": Light(), "dark": Dark()} {
		for token, c := range map[string]ui.Color{
			"popover-edge": tk.PopoverEdge,
			"glass-state":  tk.State,
			"state-rim":    tk.StateRim,
			"state-edge":   tk.StateEdge,
		} {
			if c.A == 0 {
				t.Errorf("%s: %s is transparent; want a line or a fill", name, token)
			}
		}
	}
	// The shade along the popover's foot is the light theme's; the dark theme
	// leaves it out, as a dark page needs no second shade.
	if Light().PopoverUnder.A == 0 {
		t.Error("light: popover-under is transparent; want a shade")
	}
	if Dark().PopoverUnder.A != 0 {
		t.Errorf("dark: popover-under is %v; want no shade", Dark().PopoverUnder)
	}
}
