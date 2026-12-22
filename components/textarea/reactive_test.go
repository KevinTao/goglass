package textarea

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveDisabledReadOnlyAndSkinInPlace(t *testing.T) {
	val := ui.NewSignal("notes")
	dis := ui.NewSignal(false)
	ro := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var ta TextArea
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			ta = New(val, Disabled(dis), ReadOnly(ro), Skin(skinSig))
			ta.Style(sty.Width(200))
		})
	}, 260, 140)
	defer tt.Close()

	tt.Frame()
	rootBefore := ta.Element

	ro.Set(true)
	dis.Set(true)
	skinSig.Set(theme.SkinLens)
	tt.Frame()

	if ta.Element != rootBefore {
		t.Fatalf("textarea root element rebuilt on reactive update")
	}
}
