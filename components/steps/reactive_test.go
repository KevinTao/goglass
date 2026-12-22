package steps_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/steps"
	"github.com/kevintao/goglass/theme"
)

func TestStepsReactivePropsAndSkinPreserveNode(t *testing.T) {
	active := ui.NewSignal(0)
	title := ui.NewSignal("Step One")
	disabled := ui.NewSignal(false)
	skin := ui.NewSignal(theme.SkinSolid)

	var built steps.Steps
	tester := ui.NewTester(func() {
		built = steps.New(active, []steps.Item{
			{TitleFunc: title.Get},
			{Title: "Step Two"},
		},
			steps.Clickable(true),
			steps.Disabled(disabled),
			steps.Skin(skin),
		)
	}, 480, 160)
	defer tester.Close()

	nodeID := built.Element.ID()
	active.Set(1)
	tester.Advance(50 * time.Millisecond)
	title.Set("Step One Updated")
	skin.Set(theme.SkinLens)
	disabled.Set(true)
	tester.Advance(50 * time.Millisecond)

	if built.Element.ID() != nodeID {
		t.Fatalf("steps root rebuilt on reactive updates: got %v want %v", built.Element.ID(), nodeID)
	}
}
