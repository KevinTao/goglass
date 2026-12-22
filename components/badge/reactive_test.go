package badge

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveDotAndSkinInPlace(t *testing.T) {
	caption := ui.NewSignal("Online")
	dot := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var b Badge
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			b = New(caption, Dot(dot), Skin(skinSig))
		})
	}, 240, 80)
	defer tt.Close()

	tt.Frame()
	rootBefore := b.Element
	if !tt.HasText("Online") {
		t.Fatalf("expected initial badge caption")
	}

	caption.Set("Busy")
	dot.Set(true)
	skinSig.Set(theme.SkinLens)
	tt.Frame()

	if b.Element != rootBefore {
		t.Fatalf("badge root element rebuilt on reactive update")
	}
	if !tt.HasText("Busy") {
		t.Fatalf("expected updated badge caption")
	}
}
