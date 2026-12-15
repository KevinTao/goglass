package main

import (
	"net/mail"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/form"
	"github.com/kevintao/goglass/components/input"
)

type alertSettings struct {
	service, email string
}

func (values alertSettings) errors() (service, email string) {
	if strings.TrimSpace(values.service) == "" {
		service = "Enter a service display name so people receiving an alert can identify the affected service."
	}
	address := strings.TrimSpace(values.email)
	if parsed, err := mail.ParseAddress(address); err != nil || parsed.Address != address {
		email = "Enter a single email address, such as alerts@example.com."
	}
	return service, email
}

type alertDraft struct {
	alertSettings
	showErrors, focusError bool
}

func (draft *alertDraft) submit(c *ui.Context) bool {
	service, email := draft.errors()
	draft.showErrors = service != "" || email != ""
	draft.focusError = draft.showErrors
	c.Invalidate()
	return !draft.showErrors
}

type settingsFormDemo struct {
	saved     alertSettings
	page      alertDraft
	dialog    alertDraft
	open      bool
	savedOnce bool
}

func (app *demo) settingsFormPage(c *ui.Context) {
	state := &app.settingsForm
	app.alertFields(c, &state.page, "Alert settings")
	ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
		if app.button(c, "Apply settings", button.Primary, button.SM).Clicked() && state.page.submit(c) {
			state.saved = state.page.alertSettings
			state.savedOnce = true
		}
		if app.button(c, "Edit in dialog", button.Secondary, button.SM).Clicked() {
			state.dialog = alertDraft{alertSettings: state.saved}
			state.open = true
		}
	})
	if state.savedOnce {
		ui.Text(c, "Alerts for "+state.saved.service+" will go to "+state.saved.email+".").Role(ui.RoleStatus)
	}

	dialog.New(c, &state.open, append(app.dialogOptions(),
		dialog.Title("Edit alert settings"),
		dialog.Width(440),
		dialog.Content(func() { app.alertFields(c, &state.dialog, "Alert settings dialog form") }),
		dialog.Footer(func() {
			if app.button(c, "Cancel", button.Secondary, button.SM).Clicked() {
				state.open = false
			}
			if app.button(c, "Save changes", button.Primary, button.SM).Clicked() && state.dialog.submit(c) {
				state.saved = state.dialog.alertSettings
				state.page = alertDraft{alertSettings: state.saved}
				state.savedOnce, state.open = true, false
			}
		}),
	)...)
}

func (app *demo) alertFields(c *ui.Context, draft *alertDraft, label string) {
	var serviceError, emailError string
	if draft.showErrors {
		serviceError, emailError = draft.errors()
	}
	fields := form.New(c, func(f *form.Form) {
		f.Section("Service notifications", func() {
			f.Field("Service display name", func() ui.Element {
				in := app.field(c, &draft.service, input.Invalid(serviceError != ""))
				in.FillWidth()
				return in.Control()
			}, form.ID("service"), form.Required(true), form.Error(serviceError))
			f.Field("Alert email", func() ui.Element {
				in := app.field(c, &draft.email, input.Clearable(true), input.Invalid(emailError != ""))
				in.FillWidth()
				return in.Control()
			}, form.ID("email"), form.Required(true),
				form.Description("Used for deployment alerts and scheduled maintenance notices."), form.Error(emailError))
		})
	}, form.Name(label))
	if draft.focusError {
		fields.FocusFirstInvalid()
		draft.focusError = false
	}
}
