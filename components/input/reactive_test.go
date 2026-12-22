package input

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveDisabledReadOnlyAndSkinInPlace(t *testing.T) {
	val := ui.NewSignal("hello")
	dis := ui.NewSignal(false)
	ro := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var in Input
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			in = New(val, Disabled(dis), ReadOnly(ro), Skin(skinSig), Clearable(true))
			in.Style(sty.Width(200))
		})
	}, 260, 80)
	defer tt.Close()

	tt.Frame()
	rootBefore := in.Element

	ro.Set(true)
	dis.Set(true)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if in.Element != rootBefore {
		t.Fatalf("input root element rebuilt on reactive update")
	}
}
