package dialog_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/theme"
)

func TestOpenAndDismiss(t *testing.T) {
	open := true
	dismissed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			dialog.New(c, &open,
				dialog.Title("Delete project?"),
				dialog.Description("This action cannot be undone."),
				dialog.Content(func() { ui.Text(c, "Project data will be removed.") }),
				dialog.Footer(func() {
					button.New(c, "Cancel", button.Ghost, button.SM, button.OnClick(func() { open = false }))
				}),
				dialog.OnDismiss(func() { dismissed++ }),
			)
		})
	}, 600, 400)
	tt.Advance(250 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleDialog, "Delete project?"); !ok {
		t.Fatalf("dialog not found: %v", tt.Texts())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if open || dismissed != 1 {
		t.Errorf("after Close: open=%v dismissed=%d; want false, 1", open, dismissed)
	}
}

func TestAlertDialogAndEscape(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			dialog.New(c, &open, dialog.Title("Confirm"), dialog.Alert(true), dialog.Lens(true))
		})
	}, 600, 400)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Confirm"); !ok {
		t.Fatal("alert dialog not found")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if open {
		t.Error("Escape did not dismiss dialog")
	}
}

func TestFlatPaneReducesTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Blur = 0
	themeUI := tokens.UI()
	backdrop := ui.RGB(0, 0, 0)
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Themed(c, themeUI).Fill().Background(backdrop).Children(func() {
			dialog.New(c, &open, dialog.Closable(false), dialog.Content(func() { ui.Box(c).Height(100) }))
		})
	}, 600, 400)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	translucent := tt.Image().RGBAAt(300, 200)
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	onBlack := tt.Image().RGBAAt(300, 200)
	backdrop = ui.RGB(255, 255, 255)
	tt.Frame()
	if onWhite := tt.Image().RGBAAt(300, 200); onBlack != onWhite || onBlack == translucent {
		t.Fatalf("flat dialog should become opaque, got normal %v, reduced on black %v and on white %v", translucent, onBlack, onWhite)
	}
}
