package values

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// Surface returns a reactive reader for a surface policy.
func Surface[V theme.SurfaceValue](v V) func() theme.SurfaceMode {
	switch x := any(v).(type) {
	case theme.SurfaceMode:
		return constant(x)
	case func() theme.SurfaceMode:
		return x
	case ui.Reader[theme.SurfaceMode]:
		return x.Get
	default:
		return constant(theme.SurfaceAuto)
	}
}
