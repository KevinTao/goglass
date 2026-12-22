package dialog_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/theme"
)

func TestOpenAndDismiss(t *testing.T) {
	open := ui.NewSignal(true)
	dismissed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			dialog.New(open,
				dialog.Title("Delete project?"),
				dialog.Description("This action cannot be undone."),
				dialog.Content(func() { ui.Text("Project data will be removed.") }),
				dialog.Footer(func() {
					button.New("Cancel", button.Ghost, button.SM, button.OnClick(func() { open.Set(false) }))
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
	if open.Peek() || dismissed != 1 {
		t.Errorf("after Close: open=%v dismissed=%d; want false, 1", open.Peek(), dismissed)
	}
}

func TestAlertDialogAndEscape(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			dialog.New(open, dialog.Title("Confirm"), dialog.Alert(true), dialog.Lens(true))
		})
	}, 600, 400)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Confirm"); !ok {
		t.Fatal("alert dialog not found")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if open.Peek() {
		t.Error("Escape did not dismiss dialog")
	}
}

func TestFlatPaneReducesTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Blur = 0
	themeUI := tokens.UI()
	backdrop := ui.NewSignal(sty.RGB(0, 0, 0))
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Themed(themeUI).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(backdrop)).Children(func() {
			dialog.New(open, dialog.Closable(false), dialog.Content(func() { ui.Box().Style(sty.Height(100)) }))
		})
	}, 600, 400)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	translucent := tt.Image().RGBAAt(300, 200)
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	onBlack := tt.Image().RGBAAt(300, 200)
	backdrop.Set(sty.RGB(255, 255, 255))
	tt.Frame()
	if onWhite := tt.Image().RGBAAt(300, 200); onBlack != onWhite || onBlack == translucent {
		t.Fatalf("flat dialog should become opaque, got normal %v, reduced on black %v and on white %v", translucent, onBlack, onWhite)
	}
}
