// Package form lays out configurable field sections and associates labels,
// help and errors with their controls. The caller owns values and validation.
//
//	email := ui.NewSignal("")
//	fields := form.New(func(f *form.Form) {
//		f.Field("Email address", func() ui.Element {
//			in := input.New(email, input.Invalid(emailError != ""))
//			in.Style(sty.Width(sty.Fill))
//			return in.Control()
//		}, form.Required(true), form.Error(emailError))
//	})
//	if invalidSubmission {
//		fields.FocusFirstInvalid()
//	}
package form

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// Form is a layout container and the focus targets of the fields it built.
type Form struct {
	ui.Element
	c         *ui.Context
	readTheme func() theme.Theme
	readUI    func() *ui.Theme
	wide      func() bool
	targets   *[]*validationTarget
}

type validationTarget struct {
	ui.Element
	invalid func() bool
}

// Option configures a Form.
type Option interface{ apply(*config) }

type config struct {
	name       func() string
	stackBelow float32
}

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Name sets the accessible name of the form group.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
}

// StackBelow stacks labels above controls when the form is narrower than
// width DIPs. A nonpositive width always stacks the fields.
func StackBelow(width float32) Option {
	return optionFunc(func(cfg *config) { cfg.stackBelow = width })
}

// New builds a responsive form. Call Field and Section within build.
// A form uses its own available width, including when it is inside a dialog.
func New(build func(*Form), opts ...Option) Form {
	c := ui.Current()

	cfg := config{name: func() string { return "Form" }, stackBelow: 520}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	readTheme := theme.Track(c)
	readUI := theme.TrackUI(c)
	f := Form{
		targets:   new([]*validationTarget),
		Element:   ui.Column().Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Gap(func() float32 { return readUI().Space(4) })).Role(ui.RoleGroup).Label(cfg.name),
		c:         c,
		readTheme: readTheme,
		readUI:    readUI,
	}
	size := f.Size()
	f.wide = func() bool { return cfg.stackBelow > 0 && size.Get().Width >= cfg.stackBelow }
	if build != nil {
		f.Children(func() { build(&f) })
	}

	return f
}

// Section groups related fields beneath a heading.
func (f *Form) Section(title string, build func()) ui.Element {
	return ui.Column().Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Gap(func() float32 { return f.readUI().Space(3) })).
		Role(ui.RoleGroup).Label(title).Children(func() {
		if title != "" {
			ui.Text(title).Role(ui.RoleHeading).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(func() sty.Color { return f.readTheme().Foreground }))
		}
		if build != nil {
			build()
		}
	})
}

// FieldOption configures the label, help or error of a field.
type FieldOption interface{ applyField(*fieldConfig) }

type fieldConfig struct {
	id       string
	help     func() string
	error    func() string
	required func() bool
}

type fieldOptionFunc func(*fieldConfig)

func (f fieldOptionFunc) applyField(cfg *fieldConfig) { f(cfg) }

// ID sets a stable key for a dynamic field.
func ID(id string) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.id = id })
}

// Description shows help text below the field and describes the control.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](help V) FieldOption {
	fn := values.String(help)
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.help = fn })
}

// Error shows an error below the field and marks its control invalid.
func Error[V ui.StringValue](message V) FieldOption {
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.error = values.String(message) })
}

// Required indicates that a value is required. The caller checks its value.
// Accepts a static bool, *ui.Signal[bool], *ui.Memo[bool], or func() bool.
func Required[V ui.BoolValue](required V) FieldOption {
	fn := values.Bool(required)
	return fieldOptionFunc(func(cfg *fieldConfig) { cfg.required = fn })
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

	row := ui.Row().Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Align(sty.Start), sty.Gap(func() float32 { return f.readUI().Space(3) }))
	if cfg.id != "" {
		row.Key(cfg.id)
	}
	row.Style(sty.Dynamic(func() sty.Attr {
		if f.wide() {
			return sty.Attr{}
		}
		return sty.Of(sty.Direction(sty.Vertical), sty.Gap(f.readUI().Space(1)))
	}))
	row.Children(func() {
		labelText := func() string {
			if cfg.required != nil && cfg.required() {
				return label + " (required)"
			}
			return label
		}
		caption := ui.Text(labelText).Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(func() sty.Color { return f.readTheme().Foreground }), sty.MinWidth(0))
		body := ui.Column().Style(sty.MinWidth(0), sty.Gap(func() float32 { return f.readUI().Space(1) }))
		caption.Style(sty.Width(sty.Fill), sty.When(f.wide, sty.Width(160), sty.Shrink(0)))
		body.Style(sty.Dynamic(func() sty.Attr {
			if f.wide() {
				return sty.Grow(1)
			}
			return sty.Width(sty.Fill)
		}))
		body.Children(func() {
			var control ui.Element
			if build != nil {
				control = build()
				control.Label(labelText).LabelledBy(caption)
				caption.OnClick(func() { control.Focus() })
			}
			if cfg.help != nil {
				ui.Show(func() bool { return cfg.help() != "" }, func() {
					hint := ui.Text(cfg.help).Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.FontSize(12), sty.TextColor(func() sty.Color { return f.readTheme().MutedText }))
					control.DescribedBy(hint)
				})
			}
			if cfg.error != nil {
				invalid := func() bool { return cfg.error() != "" }
				control.Invalid(invalid)
				target := &validationTarget{control, invalid}
				*f.targets = append(*f.targets, target)
				ui.OnCleanup(func() {
					if i := slices.Index(*f.targets, target); i >= 0 {
						*f.targets = slices.Delete(*f.targets, i, i+1)
					}
				})
				ui.Show(invalid, func() {
					message := ui.Text(cfg.error).Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.FontSize(12), sty.TextColor(func() sty.Color { return f.readTheme().Destructive }))
					control.ErrorMessage(message)
				})

			}
		})
	})
	return row
}

// FocusFirstInvalid focuses the first enabled field with an error in build
// order and scrolls it into view. Call it after a failed submission. Returns false if no field can take focus.
func (f Form) FocusFirstInvalid() bool {
	if f.targets == nil {
		return false
	}
	for _, field := range *f.targets {
		if field.Valid() && field.invalid() {
			field.Focus()
			if field.Focused() {
				return true
			}
		}
	}
	return false
}
