package slider

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveDisabledLabelAndSkinInPlace(t *testing.T) {
	val := ui.NewSignal(25.0)
	dis := ui.NewSignal(false)
	lbl := ui.NewSignal("Volume")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var sl Slider
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			sl = New(val, 0, 100, Label(lbl), Disabled(dis), Skin(skinSig))
			sl.Style(sty.Width(200))
		})
	}, 260, 80)
	defer tt.Close()

	tt.Frame()
	rootBefore := sl.Element

	val.Set(80)
	tt.Advance(50 * time.Millisecond)
	dis.Set(true)
	lbl.Set("Muted")
	skinSig.Set(theme.SkinLens)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if sl.Element != rootBefore {
		t.Fatalf("slider root element rebuilt on reactive update")
	}
}
