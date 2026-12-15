// Package form lays out configurable field sections and associates labels,
// help and errors with their controls. The caller owns values and validation.
//
//	fields := form.New(c, func(f *form.Form) {
//		f.Field("Email address", func() ui.Element {
//			in := input.New(c, &email, input.Invalid(emailError != ""))
//			in.FillWidth()
//			return in.Control()
//		}, form.Required(true), form.Error(emailError))
//	})
//	if invalidSubmission {
//		fields.FocusFirstInvalid()
//	}
package form

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Form is a layout container and the focus targets of the fields it built.
type Form struct {
	ui.Element
	c            *ui.Context
	theme        theme.Theme
	wide         bool
	firstInvalid ui.Element
}

// Option configures a Form.
type Option interface{ apply(*config) }

type config struct {
	name       string
	stackBelow float32
}

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Name sets the accessible name of the form group.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// StackBelow stacks labels above controls when the form is narrower than
// width DIPs. A nonpositive width always stacks the fields.
func StackBelow(width float32) Option {
	return optionFunc(func(cfg *config) { cfg.stackBelow = width })
}

// New builds a responsive form. Call Field and Section within build.
// A form uses its own available width, including when it is inside a dialog.
func New(c *ui.Context, build func(*Form), opts ...Option) Form {
	cfg := config{name: "Form", stackBelow: 520}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	f := Form{
		Element: ui.Column(c).FillWidth().MinWidth(0).Gap(c.Theme().Space(4)).Role(ui.RoleGroup).Label(cfg.name),
		c:       c,
		theme:   theme.Resolve(c),
	}
	f.wide = cfg.stackBelow > 0 && f.LayoutBounds().W >= cfg.stackBelow
	if build != nil {
		f.Element.Children(func() { build(&f) })
	}
	if cfg.stackBelow > 0 {
		wide := f.wide
		f.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W > 0 && (r.W >= cfg.stackBelow) != wide {
				c.Invalidate()
			}
		})
	}
	return f
}

// Section groups related fields beneath a heading.
func (f *Form) Section(title string, build func()) ui.Element {
	c := f.c
	return ui.Column(c).FillWidth().MinWidth(0).Gap(c.Theme().Space(3)).
		Role(ui.RoleGroup).Label(title).Children(func() {
		if title != "" {
			ui.Text(c, title).Role(ui.RoleHeading).FontSize(14).FontWeight(600).TextColor(f.theme.Foreground)
		}
		if build != nil {
			build()
		}
	})
}

// FieldOption configures the label, help or error of a field.
type FieldOption interface{ applyField(*fieldConfig) }

type fieldConfig struct {
	id, help, error string
	required        bool
}

type fieldOptionFunc func(*fieldConfig)

func (f fieldOptionFunc) applyField(cfg *fieldConfig) { f(cfg) }

// ID sets a stable key for a dynamic field.
func ID(id string) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.id = id })
}

// Description shows help text below the field and describes the control.
func Description(help string) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.help = help })
}

// Error shows an error below the field and marks its control invalid.
func Error(message string) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.error = message })
}

// Required indicates that a value is required. The caller checks its value.
func Required(required bool) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.required = required })
}

// Field builds one label and its control. build returns the element that
// takes focus, such as Input.Control for an adorned text input.
func (f *Form) Field(label string, build func() ui.Element, opts ...FieldOption) ui.Element {
	var cfg fieldConfig
	for _, opt := range opts {
		if opt != nil {
			opt.applyField(&cfg)
		}
	}

	c := f.c
	if cfg.id != "" {
		c.Key("gg:form-field:" + cfg.id)
	}
	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(c.Theme().Space(3))
	if !f.wide {
		row.Column().Gap(c.Theme().Space(1))
	}
	row.Children(func() {
		if cfg.required {
			label += " (required)"
		}
		caption := ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(f.theme.Foreground).MinWidth(0)
		body := ui.Column(c).MinWidth(0).Gap(c.Theme().Space(1))
		if f.wide {
			caption.Width(160).Shrink(0)
			body.Grow(1)
		} else {
			caption.FillWidth()
			body.FillWidth()
		}
		body.Children(func() {
			var control ui.Element
			if build != nil {
				control = build()
				control.LabelledBy(caption)
			}
			if cfg.help != "" {
				hint := ui.Text(c, cfg.help).FillWidth().MinWidth(0).FontSize(12).TextColor(f.theme.MutedText)
				control.DescribedBy(hint)
			}
			if cfg.error != "" {
				message := ui.Text(c, cfg.error).FillWidth().MinWidth(0).FontSize(12).TextColor(f.theme.Destructive)
				control.Invalid(true).ErrorMessage(message)
				if !f.firstInvalid.Valid() && control.Valid() && !control.IsDisabled() {
					f.firstInvalid = control
				}
			}
		})
	})
	return row
}

// FocusFirstInvalid focuses the first enabled field with an error in build
// order and scrolls it into view. Call it after a failed submission, in the
// frame that builds those errors. Returns false if no field can take focus.
func (f Form) FocusFirstInvalid() bool {
	if !f.firstInvalid.Valid() {
		return false
	}
	f.firstInvalid.Focus()
	return true
}
