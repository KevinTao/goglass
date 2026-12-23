package button

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveStrongLoadingLabelAndSkinInPlace(t *testing.T) {
	label := ui.NewSignal("Save")
	loading := ui.NewSignal(false)
	loadingLbl := ui.NewSignal("Saving...")
	strong := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var btn Button
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			btn = New(label, Glass, Strong(strong), Loading(loading), LoadingLabel(loadingLbl), Skin(skinSig))
		})
	}, 260, 100)
	defer tt.Close()

	tt.Frame()
	rootBefore := btn.Element
	if !tt.HasText("Save") {
		t.Fatalf("expected initial label Save")
	}

	strong.Set(true)
	loading.Set(true)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if btn.Element != rootBefore {
		t.Fatalf("button root element rebuilt on Strong/Loading/Skin update")
	}
	if !tt.HasText("Saving...") {
		t.Fatalf("expected reactive loading label Saving...")
	}

	loadingLbl.Set("Almost done...")
	skinSig.Set(theme.SkinLens)
	tt.Frame()
	if !tt.HasText("Almost done...") || btn.Element != rootBefore {
		t.Fatalf("expected updated loading label in place")
	}

	skinSig.Set(theme.SkinSolid)
	loading.Set(false)
	tt.Frame()
	if !tt.HasText("Save") || btn.Element != rootBefore {
		t.Fatalf("expected Save restored in place")
	}
}

func TestLastSkinOptionWins(t *testing.T) {
	cfg := config{}
	custom := LiquidWith(func(theme.Theme, Variant, bool) ui.Material { return nil })
	custom.apply(&cfg)
	Solid(true).apply(&cfg)
	if cfg.resolveSkin() != skinSolid {
		t.Fatal("Solid(true) did not override LiquidWith")
	}
	skin := ui.NewSignal(theme.SkinLens)
	Skin(skin).apply(&cfg)
	if cfg.resolveSkin() != skinLens {
		t.Fatal("reactive skin did not take effect")
	}
	custom.apply(&cfg)
	skin.Set(theme.SkinLiquid)
	if cfg.resolveSkin() != skinCustom {
		t.Fatal("LiquidWith did not override reactive skin")
	}
}
