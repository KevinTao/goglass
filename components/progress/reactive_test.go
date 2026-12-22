package progress

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveReverseLabelAndSkinInPlace(t *testing.T) {
	val := ui.NewSignal(0.2)
	rev := ui.NewSignal(false)
	lbl := ui.NewSignal("Downloading")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var bar Bar
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			bar = New(val, Label(lbl), Reverse(rev), Animated(true), Skin(skinSig))
			bar.Style(sty.Width(200))
		})
	}, 260, 60)
	defer tt.Close()

	tt.Frame()
	rootBefore := bar.Element

	val.Set(0.8)
	tt.Advance(50 * time.Millisecond)
	rev.Set(true)
	lbl.Set("Uploading")
	skinSig.Set(theme.SkinLens)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if bar.Element != rootBefore {
		t.Fatalf("progress root element rebuilt on reactive update")
	}
}
