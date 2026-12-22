package sidebar

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveBadgeAndSkinPreserveSlideSpring(t *testing.T) {
	selected := ui.NewSignal(0)
	badge := ui.NewSignal("3")
	label := ui.NewSignal("Inbox")
	skinSig := ui.NewSignal(theme.SkinSolid)

	var sb Sidebar
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			sb = NewSections(selected, []Section{
				{
					Title: "Main",
					Items: []Item{
						{LabelFunc: label.Get, BadgeFunc: badge.Get},
						{Label: "Library"},
						{Label: "Settings"},
					},
				},
			}, Skin(skinSig))
			sb.Style(sty.Width(220))
		})
	}, 320, 260)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("Inbox") || !tt.HasText("3") {
		t.Fatalf("initial sidebar missing reactive label or badge")
	}
	railBefore := sb.Element
	startY := sb.pane.y

	// Trigger slide animation from item 0 to item 2.
	selected.Set(2)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	midY := sb.pane.y
	if midY <= startY {
		t.Fatalf("expected slide spring to move downward after 50ms: startY=%v midY=%v", startY, midY)
	}

	// Mutate reactive badge, label, and skin mid-animation.
	badge.Set("99")
	label.Set("Updated")
	skinSig.Set(theme.SkinLiquid)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()

	if sb.Element != railBefore {
		t.Fatalf("sidebar root element was rebuilt on reactive badge/label/skin update")
	}
	if !tt.HasText("Updated") || !tt.HasText("99") {
		t.Fatalf("reactive label/badge did not update in place")
	}
	// Slide spring should continue advancing smoothly past midY without resetting.
	if sb.pane.y <= midY {
		t.Fatalf("slide spring was interrupted by reactive update: midY=%v afterY=%v", midY, sb.pane.y)
	}

	// Switch to Lens and back to Solid in place.
	skinSig.Set(theme.SkinLens)
	tt.Frame()
	skinSig.Set(theme.SkinSolid)
	tt.Frame()
	if sb.Element != railBefore {
		t.Fatalf("sidebar root element was rebuilt on skin switch")
	}
}
