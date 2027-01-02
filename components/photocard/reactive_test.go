package photocard

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveTextBadgesAndSkinInPlace(t *testing.T) {
	title := ui.NewSignal("IMG_0001.DNG")
	sub := ui.NewSignal("24mm f/1.4")
	b := ui.NewSignal("RAW")
	meta := ui.NewSignal("0:12")
	sel := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var pc PhotoCard
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			pc = New(nil,
				Title(title),
				Subtitle(sub),
				Layer(AnchorBottomLeft, func(*State) { Pill(b) }),
				Layer(AnchorBottomRight, func(*State) { Pill(meta, PillNumeric(true)) }),
				Selected(sel),
				Skin(skinSig),
			)
			pc.Style(sty.Width(220))
		})
	}, 280, 260)
	defer tt.Close()

	tt.Frame()
	rootBefore := pc.Element
	if !tt.HasText("IMG_0001.DNG") || !tt.HasText("RAW") || !tt.HasText("0:12") {
		t.Fatalf("expected initial photocard text/badges")
	}

	title.Set("IMG_0002.HEIC")
	sub.Set("50mm f/1.2")
	b.Set("HEIC")
	meta.Set("4K")
	sel.Set(true)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if pc.Element != rootBefore {
		t.Fatalf("photocard root element rebuilt on reactive update")
	}
	if !tt.HasText("IMG_0002.HEIC") || !tt.HasText("HEIC") || !tt.HasText("4K") {
		t.Fatalf("photocard reactive props did not update in place")
	}

	skinSig.Set(theme.SkinLens)
	tt.Frame()
	skinSig.Set(theme.SkinSolid)
	tt.Frame()
	if pc.Element != rootBefore {
		t.Fatalf("photocard root element rebuilt on skin switch")
	}
}
