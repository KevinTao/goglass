package sfsymbol

import (
	"image"
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/theme"
)

var testFallbackSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`))

func hasNonZeroAlpha(img *image.RGBA) bool {
	if img == nil {
		return false
	}
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 0 {
			return true
		}
	}
	return false
}

func TestSizes(t *testing.T) {
	if len(Sizes) != 4 {
		t.Fatalf("expected 4 preset sizes, got %d", len(Sizes))
	}
	for _, s := range Sizes {
		if s.String() == "" || s.dips() <= 0 {
			t.Fatalf("invalid preset size %v: string=%q dips=%v", s, s.String(), s.dips())
		}
	}
}

func TestNativeRenderingModes(t *testing.T) {
	if !Supported() {
		t.Skip("native SF Symbols not supported on this build target")
	}
	ClearCache()
	defer ClearCache()

	cases := []struct {
		label string
		key   cacheKey
	}{
		{
			label: "monochrome",
			key:   cacheKey{name: "gearshape.fill", pxSize: 36, weight: WeightSemibold, scale: ScaleMedium, mode: Monochrome},
		},
		{
			label: "hierarchical",
			key: cacheKey{
				name: "bell.badge.fill", pxSize: 36, weight: WeightRegular, scale: ScaleMedium,
				mode: Hierarchical, colorCount: 1, colors: [3][4]uint8{{0, 122, 255, 255}},
			},
		},
		{
			label: "palette",
			key: cacheKey{
				name: "person.crop.circle.badge.checkmark", pxSize: 36, weight: WeightMedium, scale: ScaleLarge,
				mode: Palette, colorCount: 2, colors: [3][4]uint8{{52, 199, 89, 255}, {0, 122, 255, 255}},
			},
		},
		{
			label: "multicolor",
			key:   cacheKey{name: "cloud.sun.rain.fill", pxSize: 48, weight: WeightRegular, scale: ScaleMedium, mode: Multicolor},
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			img := renderNative(tc.key, 18, 2)
			if !hasNonZeroAlpha(img) {
				t.Fatalf("expected non-empty rendered pixels for %s (%s)", tc.label, tc.key.name)
			}
		})
	}

	missing := renderNative(cacheKey{name: "nonexistent.symbol.goglass.test", pxSize: 36, varBucket: -1}, 18, 2)
	if missing != nil {
		t.Fatalf("expected nil image for unknown symbol name")
	}

	// Native variableValue rendering (iOS 16+ / macOS 13+).
	low := renderNative(cacheKey{name: "wifi", pxSize: 48, varBucket: 4}, 24, 2)
	full := renderNative(cacheKey{name: "wifi", pxSize: 48, varBucket: 20}, 24, 2)
	if !hasNonZeroAlpha(low) || !hasNonZeroAlpha(full) {
		t.Fatalf("expected non-empty pixels for variableValue wifi symbol")
	}
}

func TestMonochromeColorChangeHitsCache(t *testing.T) {
	ClearCache()
	orig := rasterizeFn
	calls := 0
	rasterizeFn = func(key cacheKey, pointSize, dpr float32) *image.RGBA {
		calls++
		img := image.NewRGBA(image.Rect(0, 0, 24, 24))
		for y := 4; y < 20; y++ {
			for x := 4; x < 20; x++ {
				img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
		return img
	}
	defer func() {
		rasterizeFn = orig
		ClearCache()
	}()

	tint := ui.NewSignal(sty.RGB(255, 0, 0))
	tt := ui.NewTester(func() {
		ui.Themed(theme.Light().UI()).Children(func() {
			New("star.fill", LG, Color(tint))
		})
	}, 120, 120)
	defer tt.Close()

	if calls != 1 {
		t.Fatalf("expected 1 rasterize call after mount, got %d", calls)
	}

	// Changing tint color in Monochrome mode must reuse the cached white mask.
	tint.Set(sty.RGB(0, 128, 255))
	tt.Frame()
	if calls != 1 {
		t.Fatalf("expected cache hit on monochrome color change, got %d calls", calls)
	}

	// Changing display scale should trigger a fresh rasterization at the new DPR.
	tt.SetScale(2)
	tt.Frame()
	if calls != 2 {
		t.Fatalf("expected 2 rasterize calls after DPR change, got %d", calls)
	}
}

func TestFallbackWhenMissing(t *testing.T) {
	ClearCache()
	orig := rasterizeFn
	rasterizeFn = func(cacheKey, float32, float32) *image.RGBA { return nil }
	defer func() {
		rasterizeFn = orig
		ClearCache()
	}()

	tt := ui.NewTester(func() {
		ui.Themed(theme.Light().UI()).Children(func() {
			New("unknown.symbol", LG, Fallback(testFallbackSVG), Label("Fallback icon"))
		})
	}, 120, 120)
	defer tt.Close()

	node, ok := tt.AccessByRole(ui.RoleImage, "Fallback icon")
	if !ok || node.Focusable {
		t.Fatalf("unexpected accessibility node: %v", tt.AccessAll())
	}
	if tt.Image() == nil {
		t.Fatal("expected rendered frame with fallback SVG")
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestReactiveOnSurfaces(t *testing.T) {
	ClearCache()
	defer ClearCache()

	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		name := ui.NewSignal("play.fill")
		size := ui.NewSignal(float32(18))
		tint := ui.NewSignal(th.Foreground)
		skin := ui.NewSignal(theme.SkinSolid)
		label := ui.NewSignal("Play")

		var sym SFSymbol
		tt := ui.NewTester(func() {
			ui.Themed(th.UI()).Children(func() {
				card.New(card.Skin(skin), card.Content(func() {
					sym = New(
						name,
						PointSize(size),
						Weight(WeightSemibold),
						Scale(ScaleMedium),
						Color(tint),
						Fallback(testFallbackSVG),
						Label(label),
					)
				}))
			})
		}, 180, 160)

		node, ok := tt.AccessByRole(ui.RoleImage, "Play")
		if !ok || node.Focusable {
			t.Fatalf("expected image role with label Play, got %v", tt.AccessAll())
		}
		initial := sym.LayoutBounds()
		if initial.W != 18 || initial.H != 18 {
			t.Fatalf("unexpected initial bounds: %+v", initial)
		}

		name.Set("pause.fill")
		size.Set(28)
		tint.Set(th.Primary)
		label.Set("Pause")
		skin.Set(theme.SkinLiquid)
		tt.SetScale(2)
		tt.Frame()

		next, ok := tt.AccessByRole(ui.RoleImage, "Pause")
		if !ok || next.Name != "Pause" {
			t.Fatalf("expected updated label Pause, got %v", tt.AccessAll())
		}
		updated := sym.LayoutBounds()
		if updated.W != 28 || updated.H != 28 {
			t.Fatalf("unexpected updated bounds: %+v", updated)
		}

		skin.Set(theme.SkinLens)
		tt.Frame()
		if tt.Image() == nil {
			t.Fatal("expected rendered image on lens surface")
		}

		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
			t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
				tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}
}

func TestDecorativePassesClicksToParent(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.ButtonBase().Label("Favorite").OnClick(func() { clicks++ }).Children(func() {
			New("heart.fill", LG, Decorative(true), Fallback(testFallbackSVG))
		})
	}, 120, 120)
	defer tt.Close()

	if _, ok := tt.AccessByRole(ui.RoleImage, ""); ok {
		t.Fatalf("decorative symbol should not expose an image accessibility node: %v", tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: 12, Y: 12})
	if clicks != 1 {
		t.Fatalf("expected click to pass through to parent button, got %d", clicks)
	}
	if len(tt.StaticEffects()) > 0 {
		t.Fatalf("unexpected static effects: %v", tt.StaticEffects())
	}
}

func TestSymbolEffectsAndReplace(t *testing.T) {
	ClearCache()
	defer ClearCache()

	name := ui.NewSignal("play.fill")
	bounce := ui.NewSignal(0)
	wiggle := ui.NewSignal(0)
	active := ui.NewSignal(true)
	varLevel := ui.NewSignal(float32(0.4))

	tt := ui.NewTester(func() {
		ui.Themed(theme.Light().UI()).Children(func() {
			ui.Row().Style(sty.Gap(8)).Children(func() {
				New(name, LG, Replace(true), Fallback(testFallbackSVG))
				New("heart.fill", LG, Animate(EffectBounce), Trigger(bounce), Fallback(testFallbackSVG))
				New("bell.badge.fill", LG, Animate(EffectWiggle), Trigger(wiggle), Fallback(testFallbackSVG))
				New("wifi", LG, Animate(EffectVariableColor), Active(active), Fallback(testFallbackSVG))
				New("speaker.wave.3.fill", LG, VariableValue(varLevel), Fallback(testFallbackSVG))
				New("gearshape.fill", LG, Animate(EffectRotate), Active(active), Fallback(testFallbackSVG))
				New("waveform", LG, Animate(EffectPulse), Active(active), Fallback(testFallbackSVG))
				New("heart.circle.fill", LG, Animate(EffectBreathe), Active(active), Fallback(testFallbackSVG))
			})
		})
	}, 320, 80)
	defer tt.Close()

	// Trigger discrete effects and replace transition.
	name.Set("pause.fill")
	bounce.Set(1)
	wiggle.Set(1)
	varLevel.Set(0.9)
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("expected frame during active animations")
	}

	// Advance past discrete durations so one-shot animations settle cleanly.
	tt.Advance(700 * time.Millisecond)

	// Toggle ReduceMotion and pause continuous effects.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(200 * time.Millisecond)
	active.Set(false)
	tt.Frame()

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestBuiltinFallbacksValidAndAutoResolved(t *testing.T) {
	// Every built-in fallback SVG must parse cleanly.
	for name := range builtinFallbackSVGs {
		if svg := resolveFallback(name, nil); svg == nil {
			t.Fatalf("built-in fallback SVG for %q failed to parse", name)
		}
	}

	// Common SF Symbol variants must automatically match without explicit Fallback().
	for _, variant := range []string{
		"gearshape.fill",
		"bell.badge.fill",
		"person.crop.circle.badge.checkmark",
		"cloud.sun.rain.fill",
		"battery.100.bolt",
		"speaker.wave.3.fill",
		"folder.fill.badge.plus",
		"heart.circle.fill",
		"lock.shield.fill",
		"calendar.badge.clock",
	} {
		if svg := resolveFallback(variant, nil); svg == nil {
			t.Fatalf("expected automatic built-in fallback for variant %q", variant)
		}
	}

	// Custom RegisterFallback takes precedence over built-in, and explicit Fallback wins over both.
	customSVG := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16"/></svg>`))
	RegisterFallback("custom.demo.icon", customSVG)
	defer RegisterFallback("custom.demo.icon", nil)

	if got := resolveFallback("custom.demo.icon", nil); got != customSVG {
		t.Fatal("expected registered custom fallback")
	}
	if got := resolveFallback("custom.demo.icon", testFallbackSVG); got != testFallbackSVG {
		t.Fatal("expected explicit Fallback() to override registered fallback")
	}

	// Render without Fallback() when native rendering is unavailable.
	ClearCache()
	orig := rasterizeFn
	rasterizeFn = func(cacheKey, float32, float32) *image.RGBA { return nil }
	defer func() {
		rasterizeFn = orig
		ClearCache()
	}()

	tt := ui.NewTester(func() {
		ui.Themed(theme.Light().UI()).Children(func() {
			New("gearshape.fill", LG, Label("Settings"))
		})
	}, 100, 100)
	defer tt.Close()
	if tt.Image() == nil {
		t.Fatal("expected automatic built-in fallback render on non-Apple platform")
	}
}
