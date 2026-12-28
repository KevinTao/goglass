package choicecard_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/choicecard"
	"github.com/kevintao/goglass/theme"
)

func TestReactiveItemsAndContentAPI(t *testing.T) {
	sel := ui.NewSignal(0)
	titleSig := ui.NewSignal("导入方式")
	statusSig := ui.NewSignal("在线")
	dynLabel := ui.NewSignal("动态标题")
	dynDesc := ui.NewSignal("初始说明")
	itemsSig := ui.NewSignalFunc([]choicecard.Item{
		{ID: "a", LabelFunc: dynLabel.Get, DescriptionFunc: dynDesc.Get},
		{ID: "b", Label: "选项二", Description: "第二项说明"},
	}, func(a, b []choicecard.Item) bool { return false })

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			choicecard.New(sel, nil,
				choicecard.Title(titleSig),
				choicecard.Status(statusSig),
				choicecard.Items(itemsSig),
				choicecard.Lens(true),
			).Style(sty.Width(420))
		})
	}, 480, 420)

	tt.Advance(50 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleRadio, "动态标题"); !ok {
		t.Fatalf("expected initial dynamic radio label")
	}

	// Update reactive text in place.
	titleSig.Set("同步策略")
	statusSig.Set("离线 · 本地模式")
	dynLabel.Set("已更新标题")
	dynDesc.Set("已更新说明")
	tt.Advance(50 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleRadio, "已更新标题"); !ok {
		t.Fatalf("expected updated dynamic radio label")
	}

	// Grow option count dynamically to 4 and select the 4th option.
	itemsSig.Set([]choicecard.Item{
		{ID: "a", Label: "一"},
		{ID: "b", Label: "二"},
		{ID: "c", Label: "三"},
		{ID: "d", Label: "四"},
	})
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("四"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 3 {
		t.Fatalf("sel=%d after selecting 4th item; want 3", sel.Peek())
	}

	// Shrink option count to 2; selection must clamp to 1.
	itemsSig.Set([]choicecard.Item{
		{ID: "a", Label: "一"},
		{ID: "b", Label: "二"},
	})
	tt.Advance(100 * time.Millisecond)
	if sel.Peek() != 1 {
		t.Fatalf("sel=%d after shrinking to 2 items; want 1", sel.Peek())
	}
}

func TestSetItemsImperativeAPI(t *testing.T) {
	sel := ui.NewSignal(0)
	var cc choicecard.ChoiceCard

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			cc = choicecard.New(sel, choicecard.Labels("A", "B"))
			cc.Style(sty.Width(360))
		})
	}, 420, 320)

	tt.Advance(50 * time.Millisecond)
	cc.SetItems([]choicecard.Item{
		{Label: "X", Description: "First"},
		{Label: "Y", Description: "Second"},
		{Label: "Z", Description: "Third"},
	})
	tt.Advance(80 * time.Millisecond)

	if err := tt.Click("Z"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if cc.Selected() != 2 {
		t.Fatalf("Selected()=%d; want 2", cc.Selected())
	}
}

func TestReactiveSkinHighlightAndSurface(t *testing.T) {
	sel := ui.NewSignal(0)
	skinSig := ui.NewSignal(theme.SkinSolid)
	hlSig := ui.NewSignal(choicecard.Glass)
	surfSig := ui.NewSignal(theme.SurfaceAuto)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			choicecard.New(sel, sampleItems(),
				choicecard.Skin(skinSig),
				choicecard.Highlight(hlSig),
				choicecard.Surface(surfSig),
			).Style(sty.Width(420))
		})
	}, 480, 360)

	tt.Advance(50 * time.Millisecond)
	skinSig.Set(theme.SkinLiquid)
	tt.Advance(50 * time.Millisecond)
	skinSig.Set(theme.SkinLens)
	tt.Advance(50 * time.Millisecond)
	hlSig.Set(choicecard.Flat)
	tt.Advance(50 * time.Millisecond)
	surfSig.Set(theme.SurfaceFlat)
	tt.Advance(50 * time.Millisecond)
	surfSig.Set(theme.SurfaceGlass)
	hlSig.Set(choicecard.Glass)
	tt.Advance(50 * time.Millisecond)

	if tt.Image() == nil {
		t.Fatalf("expected rendered image after reactive skin/highlight/surface switches")
	}
}
