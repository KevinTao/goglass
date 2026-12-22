package capsule

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveCaptionValueTextAndSkinInPlace(t *testing.T) {
	val := ui.NewSignal(0.4)
	capSig := ui.NewSignal("CPU")
	valTxt := ui.NewSignal("40%")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var cap Capsule
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			cap = New(val, Caption(capSig), ValueText(valTxt), Skin(skinSig))
		})
	}, 160, 160)
	defer tt.Close()

	tt.Frame()
	rootBefore := cap.Element
	if !tt.HasText("CPU") || !tt.HasText("40%") {
		t.Fatalf("expected initial caption and value text")
	}

	val.Set(0.85)
	tt.Advance(50 * time.Millisecond)
	capSig.Set("GPU")
	valTxt.Set("85%")
	skinSig.Set(theme.SkinLiquid)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if cap.Element != rootBefore {
		t.Fatalf("capsule root element rebuilt on reactive update")
	}
	if !tt.HasText("GPU") || !tt.HasText("85%") {
		t.Fatalf("expected updated caption and value text in place")
	}
}
