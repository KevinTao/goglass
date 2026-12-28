package liquid_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func TestOpticalGapBounds(t *testing.T) {
	for _, tc := range []struct{ gap, want float32 }{{-1, 0}, {0, 0}, {9.5, 9.5}, {14, 10}} {
		m := liquid.Material{OpticalGap: tc.gap}
		if got := m.ResolveOptics(40, 120, false).OpticalGap; got != tc.want {
			t.Errorf("gap %v resolved to %v, want %v", tc.gap, got, tc.want)
		}
	}
}

func TestResolveOpticsBaseline(t *testing.T) {
	// Zero/default Material on a 40 DIP tall panel: 16/36 DIP defaults are
	// capped to 22%/28% of shortSide (8.8 / 11.2 DIP).
	def := (liquid.Material{Style: liquid.Regular, Specular: true}).ResolveOptics(160, 40, false)
	if math.Abs(float64(def.Bezel-8.8)) > 0.01 || math.Abs(float64(def.Refraction-11.2)) > 0.01 {
		t.Fatalf("40 DIP default bezel/refraction = (%v, %v); want (8.8, 11.2)", def.Bezel, def.Refraction)
	}
	if def.Dispersion != 0.18 || def.DispersionSource != "default (regular)" {
		t.Fatalf("regular zero dispersion = (%v, %q); want (0.18, default (regular))", def.Dispersion, def.DispersionSource)
	}
	if def.Rim != 0.55 || def.Shade != 0.30 || def.Blur <= 0 {
		t.Fatalf("unexpected light regular rim/shade/blur: (%v, %v, %v)", def.Rim, def.Shade, def.Blur)
	}

	// Negative dispersion explicitly disables it.
	off := (liquid.Material{Style: liquid.Clear, Dispersion: -1}).ResolveOptics(160, 80, true)
	if off.Dispersion != 0 || off.DispersionSource != "disabled (<0)" {
		t.Fatalf("negative dispersion = (%v, %q); want (0, disabled (<0))", off.Dispersion, off.DispersionSource)
	}
	if off.Blur != 0 {
		t.Fatalf("Clear blur = %v; want 0", off.Blur)
	}

	// Enhanced and AsNested derived materials.
	enh := (liquid.Material{Style: liquid.Regular, Specular: true}).Enhanced().ResolveOptics(200, 120, true)
	if enh.Dispersion != 0.26 || !enh.AdaptiveRim || enh.Rim != 0.26 {
		t.Fatalf("Enhanced dark resolved = %+v", enh)
	}
	nested := (liquid.Material{Style: liquid.Regular, Specular: true}).AsNested().ResolveOptics(200, 120, false)
	if nested.Rim >= def.Rim*.4 || nested.Rim <= 0 || nested.NestedLift <= 0 || !nested.AdaptiveRim || nested.Blur >= def.Blur {
		t.Fatalf("Nested resolved = %+v", nested)
	}

	// LiftedLens uses lifted short-side caps (18% / 22%) and Magnify > 1.
	lifted := liquid.LiftedLens(liquid.Material{Style: liquid.Clear, Specular: true}, 1).ResolveOptics(120, 40, false)
	if !lifted.Lifted || lifted.Magnify <= 1 || lifted.Dispersion < 0.65 || lifted.Bezel > 40*0.18+0.01 {
		t.Fatalf("LiftedLens resolved = %+v", lifted)
	}

	// Separating Morph: Merge=0.26 uses Morph path, Merge=0.24 delegates to
	// Material, while base rim/bezel/refraction/blur remain identical.
	baseMat := liquid.Material{Style: liquid.Regular, Specular: true, Refraction: 28, Bezel: 14}
	mJoined := liquid.Morph{
		Material:      baseMat,
		From:          ui.Rect{X: 10, Y: 10, W: 40, H: 40},
		To:            ui.Rect{X: 10, Y: 70, W: 160, H: 120},
		Merge:         0.26,
		ExcludeAnchor: true,
		Dispersion:    0.18,
	}.ResolveOptics(true)
	mSplit := liquid.Morph{
		Material:      baseMat,
		From:          ui.Rect{X: 10, Y: 10, W: 40, H: 40},
		To:            ui.Rect{X: 10, Y: 70, W: 160, H: 120},
		Merge:         0.24,
		ExcludeAnchor: true,
		Dispersion:    0.18,
	}.ResolveOptics(true)
	if mJoined.DelegatesToMaterial || !mSplit.DelegatesToMaterial {
		t.Fatalf("expected Merge=0.26 joined (%v) and Merge=0.24 delegated (%v)", mJoined.DelegatesToMaterial, mSplit.DelegatesToMaterial)
	}
	if mJoined.Bezel != mSplit.Bezel || mJoined.Refraction != mSplit.Refraction || mJoined.Rim != mSplit.Rim || mJoined.Shade != mSplit.Shade || mJoined.Blur != mSplit.Blur {
		t.Fatalf("joined vs split base optics diverged: joined=%+v split=%+v", mJoined, mSplit)
	}
}

func TestMagnificationRespectsExplicitOptics(t *testing.T) {
	m := liquid.Material{Magnify: 1.05, Bezel: 2, Refraction: 3}
	o := m.ResolveOptics(150, 100, false)
	if o.Bezel != 2 || o.Refraction != 3 {
		t.Errorf("explicit Bezel=2, Refraction=3 became %v and %v", o.Bezel, o.Refraction)
	}
	m.Bezel, m.Refraction = 50, 50
	if capped := m.ResolveOptics(150, 100, false); capped.Bezel != 18 || capped.Refraction != 22 {
		t.Fatalf("magnification exceeded short-side caps: %+v", capped)
	}
}

func TestBackdropBlurOverride(t *testing.T) {
	m := liquid.Material{Style: liquid.Regular}
	blur := func(m liquid.Material) float32 { return m.ResolveOptics(120, 26, false).Blur }
	if blur(m) != 7.33 || blur(m.WithBackdropBlur(26)) != 26 || blur(m.WithBackdropBlur(0)) != 0 {
		t.Fatal("unexpected Regular glass blur")
	}
	for _, radius := range []float32{-1, float32(math.Inf(1)), float32(math.NaN())} {
		if blur(m.WithBackdropBlur(radius)) != blur(m) {
			t.Errorf("invalid blur %v should use the default", radius)
		}
	}
	if blur(liquid.Material{Style: liquid.Clear}.WithBackdropBlur(26)) != 0 || blur(liquid.LiftedLens(m.WithBackdropBlur(26), 1)) != 0 {
		t.Fatal("clear or lifted glass inherited frost")
	}
}
