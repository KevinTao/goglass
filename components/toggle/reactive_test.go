package toggle

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveDisabledAndSkinInPlace(t *testing.T) {
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	label := ui.NewSignal("Wi-Fi")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var sw Switch
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			sw = New(on, Label(label), Disabled(disabled), Skin(skinSig))
		})
	}, 160, 80)
	defer tt.Close()

	tt.Frame()
	rootBefore := sw.Element

	on.Set(true)
	tt.Advance(50 * time.Millisecond)
	disabled.Set(true)
	label.Set("Airplane")
	skinSig.Set(theme.SkinLiquid)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if sw.Element != rootBefore {
		t.Fatalf("toggle root element rebuilt on reactive update")
	}
}
