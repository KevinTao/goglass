package theme

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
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
	// Clear glass is 55% white in daylight and 10% in the dark; the ink is a
	// solid pane at 88% and 86%.
	if l.Control.A != 140 || d.Control.A != 26 {
		t.Errorf("control alpha: light %d, dark %d; want 140 and 26", l.Control.A, d.Control.A)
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
	for name, pair := range map[string][2]sty.Color{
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
	ink := sty.RGB(10, 20, 30)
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
	half := Mix(sty.RGB(0, 0, 0), sty.RGB(255, 255, 255), 50)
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
	inner.Card = sty.RGB(20, 30, 40)
	u, v := outer.UI(), inner.UI()
	var tokens []Theme
	for _, dark := range []bool{false, true} {
		tokens = tokens[:0]
		tt := ui.NewTesterWith(func() {
			c := ui.Current()

			tokens = append(tokens, Resolve(c))
			ui.Themed(u).Children(func() {
				tokens = append(tokens, Resolve(c))
				ui.Themed(v).Children(func() { tokens = append(tokens, Resolve(c)) })
				tokens = append(tokens, Resolve(c))
			})
			tokens = append(tokens, Resolve(c))
		}, 240, 100, ui.TesterOptions{Dark: dark})
		tt.Close()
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
		changed.Card = sty.Transparent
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
		for token, c := range map[string]sty.Color{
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

func TestTrackScopedAndInactive(t *testing.T) {
	t.Run("FixedScopedIsolatedFromWindow", func(t *testing.T) {
		var read func() Theme
		var painted Theme
		tt := ui.NewTester(func() {
			ui.Themed(Light().UI()).Children(func() {
				read = Track(ui.Current())
				ui.Box().Style(sty.Width(20), sty.Height(20)).Draw(func(p *ui.Painter, _ ui.Rect) {
					painted = FromUI(p.Theme())
				})
			})
		}, 120, 80)
		defer tt.Close()
		tt.Frame()
		tt.SetDark(true)
		tt.Frame()
		if read().Dark || painted.Dark {
			t.Fatalf("fixed light ui.Themed leaked window dark theme: read=%v painted=%v", read().Dark, painted.Dark)
		}
	})

	t.Run("ReactiveScopedSignal", func(t *testing.T) {
		local := ui.NewSignal(Light().UI())
		var read func() Theme
		var painted Theme
		tt := ui.NewTester(func() {
			ui.Themed(local).Children(func() {
				read = Track(ui.Current())
				ui.Box().Style(sty.Width(20), sty.Height(20)).Draw(func(p *ui.Painter, _ ui.Rect) {
					painted = FromUI(p.Theme())
				})
			})
		}, 120, 80)
		defer tt.Close()
		tt.Frame()
		local.Set(Dark().UI())
		tt.Frame()
		if !read().Dark || !painted.Dark {
			t.Fatalf("reactive ui.Themed(signal) did not update reader/paint: read=%v painted=%v", read().Dark, painted.Dark)
		}
	})

	t.Run("CustomThemePreservedOnInactiveWindow", func(t *testing.T) {
		custom := Light()
		custom.Card = sty.RGB(250, 20, 30)
		custom.Radius = 2
		u := custom.UI()
		var read func() Theme
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(u)
			read = Track(ui.Current())
			ui.Box().Style(sty.Width(20), sty.Height(20))
		}, 120, 80)
		defer tt.Close()
		tt.Frame()
		tt.SetWindowActive(false)
		tt.Frame()
		if read().Card != custom.Card || read().Radius != custom.Radius {
			t.Fatalf("tracked custom theme lost on inactive window: read=(%v,%v)", read().Card, read().Radius)
		}
	})

	t.Run("CustomThemeSwitchesBackToDefaultWhenActive", func(t *testing.T) {
		custom := Light()
		custom.ControlRadius = 3
		var ctx *ui.Context
		var read func() Theme
		tt := ui.NewTester(func() {
			ctx = ui.Current()
			ctx.SetTheme(custom.UI())
			read = Track(ctx)
			ui.Box().Style(sty.Width(20), sty.Height(20))
		}, 120, 80)
		defer tt.Close()
		tt.Frame()
		if got := read().ControlRadius; got != 3 {
			t.Fatalf("initial custom ControlRadius = %v, want 3", got)
		}
		ctx.SetTheme(Light().UI())
		tt.Frame()
		if got := read().ControlRadius; got != Light().ControlRadius {
			t.Fatalf("after switching back to default Light while active, ControlRadius = %v, want %v", got, Light().ControlRadius)
		}
	})

	t.Run("DefaultThemeNotPollutedByCustomTheme", func(t *testing.T) {
		custom := Light()
		custom.ControlRadius = 3
		other := custom.UI()
		normal := Light().UI()
		defer func() { _ = other }()
		if got := FromUI(normal); got != Light() {
			t.Fatalf("FromUI(Light().UI()) = ControlRadius %v, want %v", got.ControlRadius, Light().ControlRadius)
		}
	})

	t.Run("TrackNilSafe", func(t *testing.T) {
		read := Track(nil)
		if got := read(); got != Light() {
			t.Fatalf("Track(nil)() = %+v, want Light()", got)
		}
		if got := Snapshot(nil); got != Light() {
			t.Fatalf("Snapshot(nil) = %+v, want Light()", got)
		}
		if got := Resolve(nil); got != Light() {
			t.Fatalf("Resolve(nil) = %+v, want Light()", got)
		}
	})

	t.Run("TrackUIScopedSpacing", func(t *testing.T) {
		a, b := Light().UI(), Light().UI()
		a.Spacing = 4
		b.Spacing = 12
		local := ui.NewSignal(a)
		var readUI func() *ui.Theme
		tt := ui.NewTester(func() {
			ui.Themed(local).Children(func() {
				readUI = TrackUI(ui.Current())
				ui.Box().Style(sty.Width(20), sty.Height(20))
			})
		}, 120, 80)
		defer tt.Close()
		tt.Frame()
		if got := readUI().Space(4); got != 16 {
			t.Fatalf("initial Space(4) = %v, want 16", got)
		}
		local.Set(b)
		tt.Frame()
		if got := readUI().Space(4); got != 48 {
			t.Fatalf("updated Space(4) = %v, want 48", got)
		}
		tt.SetDark(true)
		tt.Frame()
		if got := readUI().Space(4); got != 48 {
			t.Fatalf("window theme switch leaked into scoped TrackUI Space(4) = %v, want 48", got)
		}
	})

	t.Run("ClippedAndDeepScrollTrack", func(t *testing.T) {
		a, b := Light().UI(), Dark().UI()
		a.Spacing = 4
		b.Spacing = 10
		local := ui.NewSignal(a)
		scroll := ui.NewScrollState()
		var readClip, readScroll func() Theme
		var readUIClip, readUIScroll func() *ui.Theme
		tt := ui.NewTester(func() {
			ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Box().Style(sty.Width(100), sty.Height(40), sty.Overflow(sty.Clip)).Children(func() {
					readClip = Track(ui.Current())
					readUIClip = TrackUI(ui.Current())
					ui.Box().Style(sty.Width(80), sty.Height(20))
				})
				ui.ScrollView().TrackScroll(scroll).Style(sty.Width(120), sty.Height(100)).Children(func() {
					readScroll = Track(ui.Current())
					readUIScroll = TrackUI(ui.Current())
					ui.Box().Style(sty.Width(100), sty.Height(1600))
				})
			})
		}, 200, 180)
		defer tt.Close()
		tt.Frame()
		// Deep scroll well past the top of the ScrollView before switching themes.
		scroll.ScrollTo(0, 1020)
		tt.Frame()
		local.Set(b)
		tt.Frame()
		tt.Frame()
		if !readClip().Dark || !readScroll().Dark {
			t.Fatalf("Track failed inside clipped/deep-scrolled container: clip=%v scroll=%v", readClip().Dark, readScroll().Dark)
		}
		if readUIClip().Space(1) != 10 || readUIScroll().Space(1) != 10 {
			t.Fatalf("TrackUI failed inside clipped/deep-scrolled container: clip=%v scroll=%v", readUIClip().Space(1), readUIScroll().Space(1))
		}
		// Fixed isolation: window theme switch must not leak into local ui.Themed.
		tt.SetDark(false)
		tt.Frame()
		if !readClip().Dark || !readScroll().Dark {
			t.Fatalf("window theme leaked into clipped/scrolled local ui.Themed")
		}
	})

	t.Run("ResolveInBindingFollowsTheme", func(t *testing.T) {
		var seen bool
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Box().Style(sty.Width(40), sty.Height(40), sty.Background(func() sty.Color {
				th := Resolve(c)
				seen = th.Dark
				return th.Background
			}))
		}, 80, 80)
		defer tt.Close()
		tt.Frame()
		tt.SetDark(true)
		tt.Frame()
		if !seen {
			t.Fatal("Resolve did not track window theme inside binding")
		}
	})
}

func TestFromUIDerivedThemes(t *testing.T) {
	// A library using the same value type still owns an independent key.
	other := ui.NewThemeKey[Theme]()
	for _, base := range []Theme{Light(), Dark()} {
		custom := base
		custom.ControlRadius, custom.Blur = 3, 7
		original := custom.UI()
		copy := *original
		accent := original.WithAccent(sty.RGB(50, 70, 90))
		prefs := accent.WithPreferences(ui.Preferences{HighContrast: true, TextScale: 1.5})
		for _, u := range []*ui.Theme{&copy, accent, prefs, prefs.WithPreferences(ui.Preferences{}), other.With(original, base)} {
			if got := FromUI(u); got != custom {
				t.Fatalf("lost tokens on derived theme: radius %v blur %v", got.ControlRadius, got.Blur)
			}
		}
		if FromUI(other.With(base.UI(), custom)) != base {
			t.Fatal("another key overrode the built-in appearance")
		}
	}
}

func TestInactiveScopeReplacesTokens(t *testing.T) {
	// All three themes have identical built-in fields. Only GoGlass tokens differ.
	a, b := Light(), Light()
	a.ControlRadius, b.ControlRadius = 3, 6
	local := ui.NewSignal(a.UI())
	var read func() Theme
	var painted *ui.Theme
	var mounts int
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			mounts++
			read = Track(ui.Current())
			ui.Box().Style(sty.Width(20), sty.Height(20)).Draw(func(p *ui.Painter, _ ui.Rect) {
				painted = p.Theme()
			})
		})
	}, 120, 80)
	defer tt.Close()
	tt.SetWindowActive(false)
	for _, want := range []Theme{a, b, Light(), a} {
		u := want.UI()
		local.Set(u)
		tt.Frame()
		if painted == nil || painted == u || painted.Accent != u.InactiveAccent {
			t.Fatal("expected the painter to receive a dimmed copy")
		}
		if FromUI(painted) != want || read() != want || mounts != 1 {
			t.Fatalf("inactive radius: painted %v tracked %v want %v, mounts %d",
				FromUI(painted).ControlRadius, read().ControlRadius, want.ControlRadius, mounts)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if FromUI(painted) != a || read() != a || mounts != 1 {
		t.Fatal("lost the last scoped theme on reactivation")
	}
}
