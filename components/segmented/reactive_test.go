package segmented

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveBadgeDisabledAndSkinPreserveSlideSpring(t *testing.T) {
	selected := ui.NewSignal(0)
	badge := ui.NewSignal("1")
	disabled := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var seg Segmented
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			seg = New(selected, []Item{
				{Label: "Off", BadgeFunc: badge.Get},
				{Label: "Proxy"},
				{Label: "TUN"},
			}, Disabled(disabled), Skin(skinSig), OnSelect(func(i int) { selected.Set(i) }))
		})
	}, 420, 120)
	defer tt.Close()

	tt.Frame()
	rootBefore := seg.Element
	startX := seg.pane.x

	selected.Set(2)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	midX := seg.pane.x
	if midX <= startX {
		t.Fatalf("expected capsule spring to move right after 50ms: startX=%v midX=%v", startX, midX)
	}

	badge.Set("7")
	disabled.Set(true)
	skinSig.Set(theme.SkinLens)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if seg.Element != rootBefore {
		t.Fatalf("segmented root element was rebuilt on reactive update")
	}
	if !tt.HasText("7") {
		t.Fatalf("reactive badge did not update in place")
	}
	if seg.pane.x <= midX {
		t.Fatalf("capsule spring interrupted: midX=%v afterX=%v", midX, seg.pane.x)
	}
}
