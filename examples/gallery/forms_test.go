package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGallerySettingsForm(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSettingsForm)
	app.skin.Set(skinLens)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	const name = "Service display name (required)"
	const email = "Alert email (required)"
	click("Apply settings")
	if !tt.Focused(name) || app.settingsForm.status.Peek() != "" {
		t.Fatal("invalid page submission did not focus the first error")
	}
	tt.Type("Gateway")
	click("Apply settings")
	if !tt.Focused(email) {
		t.Fatal("invalid page submission did not move to the next error")
	}
	tt.Resize(float32(minWidth), float32(minHeight))
	if !tt.Focused(email) {
		t.Fatal("resize removed focus while editing an error")
	}
	tt.Type("ops@example.com")
	click("Apply settings")
	if got := app.settingsForm.saved; got.service != "Gateway" || got.email != "ops@example.com" {
		t.Fatalf("valid page submission did not save the fields: %+v", got)
	}

	click("Edit in dialog")
	click(email)
	tt.Command("selectAll")
	tt.Type("broken")
	click("Save changes")
	if !app.settingsForm.open.Peek() || !tt.Focused(email) {
		t.Fatal("invalid dialog submission did not keep the dialog open and focus its error")
	}
	click("Cancel")
	if app.settingsForm.open.Peek() || app.settingsForm.saved.email != "ops@example.com" {
		t.Fatal("cancel wrote the dialog draft back")
	}
	click("Edit in dialog")
	contact, ok := tt.AccessByRole(ui.RoleTextField, email)
	if !ok || contact.Value != "ops@example.com" || contact.Invalid {
		t.Fatalf("reopened dialog did not restore the saved value: %+v", contact)
	}
}
