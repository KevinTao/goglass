package dialog_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/theme"
)

func TestDialogReactiveTitleWidthAndSkinPreservePanel(t *testing.T) {
	open := ui.NewSignal(true)
	title := ui.NewSignal("Confirm")
	width := ui.NewSignal(float32(380))
	skin := ui.NewSignal(theme.SkinSolid)

	var dlg *dialog.Dialog
	tester := ui.NewTester(func() {
		dlg = dialog.New(open,
			dialog.Title(title),
			dialog.Width(width),
			dialog.Skin(skin),
			dialog.Content(func() { ui.Text("Body") }),
		)
	}, 640, 480)
	defer tester.Close()

	panelID := dlg.Element.ID()
	tester.Advance(50 * time.Millisecond)
	title.Set("Confirm Delete")
	width.Set(440)
	skin.Set(theme.SkinLiquid)
	tester.Advance(50 * time.Millisecond)

	if dlg.Element.ID() != panelID {
		t.Fatalf("dialog panel rebuilt on reactive updates: got %v want %v", dlg.Element.ID(), panelID)
	}
}
