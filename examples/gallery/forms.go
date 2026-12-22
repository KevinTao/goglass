package main

import (
	"net/mail"
	"strings"

	sty "github.com/egoist/mygo/style"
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
	service, email *ui.Signal[string]
	showErrors     *ui.Signal[bool]
	fields         form.Form
}

func newAlertDraft() alertDraft {
	return alertDraft{service: ui.NewSignal(""), email: ui.NewSignal(""), showErrors: ui.NewSignal(false)}
}

func (d *alertDraft) reset(saved alertSettings) {
	d.showErrors.Set(false)
	d.service.Set(saved.service)
	d.email.Set(saved.email)
}

func (d *alertDraft) values() alertSettings { return alertSettings{d.service.Get(), d.email.Get()} }

func (d *alertDraft) submit() bool {
	service, email := d.values().errors()
	failed := service != "" || email != ""
	d.showErrors.Set(failed)
	if failed {
		d.fields.FocusFirstInvalid()
	}
	return !failed
}

type settingsFormDemo struct {
	saved        alertSettings
	page, dialog alertDraft
	open         *ui.Signal[bool]
	status       *ui.Signal[string]
}

func (s *settingsFormDemo) save(values alertSettings) {
	s.saved = values
	s.status.Set("Alerts for " + values.service + " will go to " + values.email + ".")
}

func (app *demo) settingsFormPage(c *ui.Context) {
	state := &app.settingsForm
	if state.open == nil {
		state.page, state.dialog = newAlertDraft(), newAlertDraft()
		state.open = ui.NewSignal(false)
		state.status = ui.NewSignal("")
	}
	app.alertFields(c, &state.page, "Alert settings")
	ui.Row().Style(sty.Width(sty.Fill), sty.Gap(8), sty.Wrap(true)).Children(func() {
		app.button(c, "Apply settings", button.Primary, button.SM).OnClick(func() {
			if state.page.submit() {
				state.save(state.page.values())
			}
		})
		app.button(c, "Edit in dialog", button.Secondary, button.SM).OnClick(func() {
			state.dialog.reset(state.saved)
			state.open.Set(true)
		})
	})
	ui.Show(func() bool { return state.status.Get() != "" }, func() { ui.Text(state.status).Role(ui.RoleStatus) })
	dialog.New(state.open, append(app.dialogOptions(),
		dialog.Title("Edit alert settings"), dialog.Width(440),
		dialog.Content(func() { app.alertFields(c, &state.dialog, "Alert settings dialog form") }),
		dialog.Footer(func() {
			app.button(c, "Cancel", button.Secondary, button.SM).OnClick(func() { state.open.Set(false) })
			app.button(c, "Save changes", button.Primary, button.SM).OnClick(func() {
				if state.dialog.submit() {
					state.save(state.dialog.values())
					state.page.reset(state.saved)
					state.open.Set(false)
				}
			})
		}),
	)...)
}

func (app *demo) alertFields(c *ui.Context, draft *alertDraft, label string) {
	serviceError := func() string {
		if !draft.showErrors.Get() {
			return ""
		}
		message, _ := draft.values().errors()
		return message
	}
	emailError := func() string {
		if !draft.showErrors.Get() {
			return ""
		}
		_, message := draft.values().errors()
		return message
	}
	draft.fields = form.New(func(f *form.Form) {
		f.Section("Service notifications", func() {
			f.Field("Service display name", func() ui.Element {
				in := app.field(c, draft.service, input.Invalid(func() bool { return serviceError() != "" }))
				in.Style(sty.Width(sty.Fill))
				return in.Control()
			}, form.ID("service"), form.Required(true), form.Error(serviceError))
			f.Field("Alert email", func() ui.Element {
				in := app.field(c, draft.email, input.Clearable(true), input.Invalid(func() bool { return emailError() != "" }))
				in.Style(sty.Width(sty.Fill))
				return in.Control()
			}, form.ID("email"), form.Required(true), form.Description("Used for deployment alerts and scheduled maintenance notices."), form.Error(emailError))
		})
	}, form.Name(label))
}
