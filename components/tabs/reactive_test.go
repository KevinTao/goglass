package tabs

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveBadgeAndSkinPreserveSlideSpring(t *testing.T) {
	selected := ui.NewSignal(0)
	badge := ui.NewSignal("2")
	label := ui.NewSignal("All")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var bar Tabs
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			bar = New(selected, []Item{
				{LabelFunc: label.Get, BadgeFunc: badge.Get},
				{Label: "Active"},
				{Label: "Archived"},
			}, Skin(skinSig))
		})
	}, 420, 120)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("All") || !tt.HasText("2") {
		t.Fatalf("initial tabs missing reactive label or badge")
	}
	rootBefore := bar.Element
	startX := bar.pane.x

	selected.Set(2)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	midX := bar.pane.x
	if midX <= startX {
		t.Fatalf("expected slide spring to move right after 50ms: startX=%v midX=%v", startX, midX)
	}

	badge.Set("12")
	label.Set("Everything")
	skinSig.Set(theme.SkinLiquid)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if bar.Element != rootBefore {
		t.Fatalf("tabs root element was rebuilt on reactive update")
	}
	if !tt.HasText("Everything") || !tt.HasText("12") {
		t.Fatalf("reactive label/badge did not update in place")
	}
	if bar.pane.x <= midX {
		t.Fatalf("slide spring interrupted: midX=%v afterX=%v", midX, bar.pane.x)
	}
}
