package accordion_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
	"github.com/kevintao/goglass/theme"
)

func TestAccordionReactiveItemAndSkinPreserveNode(t *testing.T) {
	title := ui.NewSignal("Tool calls")
	badge := ui.NewSignal("3")
	open := ui.NewSignal(false)
	skin := ui.NewSignal(theme.SkinSolid)

	var acc accordion.Accordion
	tester := ui.NewTester(func() {
		acc = accordion.New([]accordion.Item{
			{
				TitleFunc: title.Get,
				BadgeFunc: badge.Get,
				Open:      open,
				Body:      func() { ui.Text("details") },
			},
		}, accordion.Skin(skin))
	}, 360, 220)
	defer tester.Close()

	id := acc.Element.ID()
	open.Set(true)
	tester.Advance(50 * time.Millisecond)
	title.Set("Tool calls (live)")
	badge.Set("4")
	skin.Set(theme.SkinLens)
	tester.Advance(50 * time.Millisecond)

	if acc.Element.ID() != id {
		t.Fatalf("accordion root rebuilt on reactive updates: got %v want %v", acc.Element.ID(), id)
	}
}
