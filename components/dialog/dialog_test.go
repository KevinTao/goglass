package dialog_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dialog"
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
