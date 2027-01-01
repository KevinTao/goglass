package main

import (
	"image/png"
	"os"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func TestEtchingPageRenders(t *testing.T) {
	app := newDemo()
	app.softwareLens = true
	app.page.Set(pageEtching)
	if pat := os.Getenv("GOGLASS_ETCHING_PATTERN"); pat != "" {
		for i, preset := range etchingPresets {
			if preset.name == pat {
				app.etching.applyPreset(i)
				break
			}
		}
	}
	app.skin.Set(skinLens)
	app.appearance.Set(appearanceDark)

	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	tt.SetScale(2)
	for _, shot := range []struct {
		appearance int
		env        string
	}{
		{appearanceDark, "GOGLASS_ETCHING_SHOT"},
		{appearanceLight, "GOGLASS_ETCHING_LIGHT_SHOT"},
	} {
		app.appearance.Set(shot.appearance)
		tt.Advance(500 * time.Millisecond)
		img := tt.Image()
		if img == nil || img.Bounds().Empty() {
			t.Fatalf("empty etching page for %s", shot.env)
		}
		if out := os.Getenv(shot.env); out != "" {
			f, err := os.Create(out)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, img)
			if closeErr := f.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkIceCrackleMask(b *testing.B) {
	for b.Loop() {
		makeIceCrackleMask(480, 340)
	}
}

func TestEtchingControls(t *testing.T) {
	app := newDemo()
	app.page.Set(pageEtching)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	st := &app.etching
	st.refraction.Set(0)
	st.specular.Set(0)
	st.lightAngle.Set(0)
	tt.Frame()
	m := app.etchingPreview().(liquid.Material)
	if m.Etching.Refraction >= 0 || m.Etching.Specular >= 0 || m.LightAngle != 360 {
		t.Fatal("zero ticks must disable refraction and specular and select east light")
	}
	if err := tt.Click("宣纸"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.mode.Peek() != int(liquid.EtchingWatermark) || tt.HasText("粗糙度") {
		t.Fatal("watermark should hide relief-only controls")
	}
	if err := tt.Click("阳刻"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.mode.Peek() != int(liquid.EtchingEmbossed) || !tt.HasText("粗糙度") {
		t.Fatal("embossing should restore relief controls")
	}
	if err := tt.Click("重置预设"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.mode.Peek() != int(liquid.EtchingWatermark) || st.lightAngle.Peek() != -135 {
		t.Fatal("reset did not restore the selected preset")
	}
	if issues := tt.Untracked(); len(issues) > 0 {
		t.Errorf("untracked reads: %v", issues)
	}
	if issues := tt.StaticEffects(); len(issues) > 0 {
		t.Errorf("static effects: %v", issues)
	}
	if issues := tt.OwnedWrites(); len(issues) > 0 {
		t.Errorf("writes during reactive updates: %v", issues)
	}
}

// Check the actual alpha channel consumed by the glass shader. A flattened
// PNG, a blank path, or fractures stopping on their own strokes all change
// the coverage substantially, even if the gallery still renders a frame.
func TestEtchingMaskCoverage(t *testing.T) {
	for _, preset := range etchingPresets {
		t.Run(preset.name, func(t *testing.T) {
			mask := preset.mask()
			if mask == nil || mask != preset.mask() {
				t.Fatal("expected a cached mask")
			}
			w, h := mask.Size()
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Hole(r, [4]float32{})
					p.Image(mask, r, ui.Cover)
				})
			}, float32(w), float32(h))
			defer tt.Close()
			img := tt.Image()
			var marked, soft int
			for i := 3; i < len(img.Pix); i += 4 {
				if a := img.Pix[i]; a > 16 {
					marked++
					if a < 240 {
						soft++
					}
				}
			}
			if marked < w*h/50 || soft < marked/8 {
				t.Errorf("mask lacks texture: %d marked, %d intermediate, %d total pixels", marked, soft, w*h)
			}
			if preset.placement != liquid.EtchingFill && marked > w*h*3/4 {
				t.Errorf("expected clear space around the motif, got %d marked pixels", marked)
			}
		})
	}
}

func TestEtchingDynamicIcons(t *testing.T) {
	app := newDemo()
	app.page.Set(pageEtching)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()

	scrollToText(tt, "动态图标蚀刻（PulsoIcon & SF Symbol）")
	tt.Frame()
	if !tt.HasText("PulsoIcon 动态蚀刻") || !tt.HasText("SF Symbol 动态蚀刻") {
		t.Fatal("missing dynamic icon etching cards")
	}
	if err := tt.Click("播放 PulsoIcon"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click("wifi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
