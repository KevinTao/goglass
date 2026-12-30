// Package typography provides opt-in text roles for MyGo styles and component
// slots such as verticaltext.TextStyle and empty.TitleStyle. Roles leave text
// color, wrapping, truncation and accessibility to the component.
package typography

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Role describes a text's purpose. The zero value is Body.
type Role uint8

const (
	Body Role = iota
	Display
	Heading
	Title
	Caption
	Label
	Numeric
	Monospace
	Editorial
)

func metrics(size float32, weight sty.Weight, spacing, height float32) sty.Attr {
	return sty.Of(sty.FontSize(size), sty.FontWeight(weight), sty.LetterSpacing(spacing), sty.LineHeight(height))
}

var defaults = [...]sty.Attr{
	Body:      metrics(14, 400, 0, 1.45),
	Display:   metrics(32, 700, -0.6, 1.15),
	Heading:   metrics(22, 600, -0.3, 1.25),
	Title:     metrics(17, 600, 0, 1.3),
	Caption:   metrics(12, 400, 0.1, 1.4),
	Label:     metrics(13, 500, 0, 1.3),
	Numeric:   sty.Of(metrics(13, 500, 0, 1.3), sty.FontFeatures("tnum")),
	Monospace: sty.Of(metrics(13, 400, 0, 1.4), sty.Font("monospace")),
	Editorial: metrics(20, 500, 1, 1.5),
}

// Style returns the built-in role followed by local overrides. Unknown roles
// use Body. All but Monospace inherit the family. Missing families and glyphs
// use MyGo's platform fallback. Numeric requests tabular digits where available.
func (r Role) Style(local ...sty.Attr) sty.Attr {
	if int(r) >= len(defaults) {
		r = Body
	}
	return sty.Of(defaults[r], sty.Of(local...))
}

var roles = ui.NewThemeKey[func(Role) sty.Attr]()

// WithRoles returns a derived theme. The optional reader supplies overrides
// for each role, may read signals and can return an empty attribute to keep
// defaults. A nested reader replaces its ancestor's reader.
func WithRoles(base *ui.Theme, read func(Role) sty.Attr) *ui.Theme {
	return roles.With(base, read)
}

// Track binds one style resolver to the current theme scope at build time.
// Reuse it across the view. Local attributes win over theme overrides, then
// role defaults, then any styles already applied by the component.
func Track(c *ui.Context) func(Role, ...sty.Attr) sty.Attr {
	current := theme.TrackUI(c)
	return func(r Role, local ...sty.Attr) sty.Attr {
		if int(r) >= len(defaults) {
			r = Body
		}
		return sty.Of(defaults[r], sty.Dynamic(func() sty.Attr {
			if read, _ := roles.Lookup(current()); read != nil {
				return read(r)
			}
			return sty.Attr{}
		}), sty.Of(local...))
	}
}
