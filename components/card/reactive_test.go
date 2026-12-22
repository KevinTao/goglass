package card

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveTitleAndSkinInPlace(t *testing.T) {
	title := ui.NewSignal("Initial Title")
	desc := ui.NewSignal("Initial Desc")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var c Card
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			c = New(Title(title), Description(desc), Skin(skinSig))
		})
	}, 360, 180)
	defer tt.Close()

	tt.Frame()
	rootBefore := c.Element
	if !tt.HasText("Initial Title") || !tt.HasText("Initial Desc") {
		t.Fatalf("expected initial title and description")
	}

	title.Set("Updated Title")
	desc.Set("Updated Desc")
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if c.Element != rootBefore {
		t.Fatalf("card root element rebuilt on reactive title/skin update")
	}
	if !tt.HasText("Updated Title") || !tt.HasText("Updated Desc") {
		t.Fatalf("reactive title/description did not update in place")
	}

	skinSig.Set(theme.SkinLens)
	tt.Frame()
	skinSig.Set(theme.SkinSolid)
	tt.Frame()
	if c.Element != rootBefore {
		t.Fatalf("card root element rebuilt on skin switch")
	}
}
