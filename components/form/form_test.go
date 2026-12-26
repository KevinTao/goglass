package form_test

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/form"
	"github.com/kevintao/goglass/components/input"
)

func TestFormLabelsErrorsAndResponsiveLayout(t *testing.T) {
	const caption = "Service label (required)"
	const hint = "Appears in deployment notices."
	const message = "Enter a distinctive label for the service so the people receiving an alert can identify which deployment it refers to."
	value, second := ui.NewSignal(""), ui.NewSignal("")
	var built form.Form

	tt := ui.NewTesterWith(func() {
		built = form.New(func(f *form.Form) {
			f.Section("Notifications", func() {
				f.Field("Service label", func() ui.Element {
					in := input.New(value, input.Clearable(true), input.Invalid(true))
					in.Style(sty.Width(sty.Fill))
					return in.Control()
				}, form.ID("service"), form.Required(true), form.Description(hint), form.Error(message))
				f.Field("Contact", func() ui.Element {
					in := input.New(second)
					in.Style(sty.Width(sty.Fill))
					return in.Control()
				}, form.ID("contact"), form.Error("Enter a contact address."))
			})
		}, form.Name("Alert form"))

	}, 680, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	if _, ok := tt.AccessByRole(ui.RoleGroup, "Notifications"); !ok {
		t.Fatal("section has no accessible name")
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, caption)
	if !ok || !field.Invalid || !slices.Contains(field.DescribedBy, hint) || !slices.Contains(field.ErrorMessage, message) {
		t.Fatalf("field relations are missing: %+v", field)
	}
	label, ok := tt.AccessByRole(ui.RoleText, caption)
	if !ok || label.Bounds.X >= field.Bounds.X {
		t.Fatalf("wide layout did not put the label beside the control: label=%+v field=%+v", label.Bounds, field.Bounds)
	}
	if err := tt.Click(caption); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused(caption) {
		t.Fatal("clicking the label did not focus the input")
	}
	tt.Type("gateway")
	tt.Resize(float32(330), float32(420))
	field, ok = tt.AccessByRole(ui.RoleTextField, caption)
	label, labelOK := tt.AccessByRole(ui.RoleText, caption)
	if !ok || !labelOK || label.Bounds.Y >= field.Bounds.Y || !field.Focused || field.Value != "gateway" {
		t.Fatalf("resize lost layout, focus or value: label=%+v field=%+v", label.Bounds, field)
	}
	errorText, ok := tt.AccessByRole(ui.RoleText, message)
	if !ok || errorText.Bounds.H <= 20 || errorText.Bounds.X+errorText.Bounds.W > 330 {
		t.Fatalf("error should wrap inside the narrow form: %+v", errorText.Bounds)
	}
	if err := tt.Click("Contact"); err != nil {
		t.Fatal(err)
	}
	built.FocusFirstInvalid()
	tt.Frame()
	if !tt.Focused(caption) {
		t.Fatal("failed submission should focus the first invalid field")
	}
}

func TestFocusFirstInvalidSkipsDisabledControl(t *testing.T) {
	unavailable, email := ui.NewSignal(""), ui.NewSignal("")
	focused := false
	tt := ui.NewTester(func() {
		fields := form.New(func(f *form.Form) {
			f.Field("Unavailable", func() ui.Element {
				return ui.TextInput(unavailable).Disabled(true)
			}, form.Error("Unavailable."))
			f.Field("Email", func() ui.Element {
				return ui.TextInput(email).Element
			}, form.Error("Required."))
		})
		focused = fields.FocusFirstInvalid()
	}, 360, 220)
	if !focused || !tt.Focused("Email") {
		t.Fatal("the first enabled invalid control was not focused")
	}
}

func TestDynamicFieldFocusAndUnmount(t *testing.T) {
	show := ui.NewSignal(false)
	v := ui.NewSignal("")
	var built form.Form
	tt := ui.NewTester(func() {
		built = form.New(func(f *form.Form) {
			ui.Show(show.Get, func() {
				f.Field("Name", func() ui.Element { return ui.TextInput(v).Element }, form.ID("name"), form.Error("Required"))
			})
		})
	}, 500, 250)
	defer tt.Close()
	show.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Name"); !ok {
		t.Fatal("mount")
	}
	if !built.FocusFirstInvalid() {
		t.Errorf("not focused: %v", tt.Texts())
	}
	show.Set(false)
	tt.Frame()
	if built.FocusFirstInvalid() {
		t.Error("unmounted field retained")
	}
}
