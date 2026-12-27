package theme

import "github.com/egoist/mygo/ui"

// SurfaceMode controls backdrop sampling on the component's own face.
// It leaves the configured Skin and Highlight intact.
type SurfaceMode uint8

const (
	// SurfaceAuto shares an ancestor's glass when available.
	SurfaceAuto SurfaceMode = iota
	// SurfaceFlat paints a fill and outline without reading the backdrop.
	SurfaceFlat
	// SurfaceGlass keeps the selected skin even inside a glass container.
	SurfaceGlass
)

// SurfaceValue accepts a fixed or reactive surface policy.
type SurfaceValue interface {
	SurfaceMode | func() SurfaceMode | *ui.Signal[SurfaceMode] | *ui.Memo[SurfaceMode] | *ui.Async[SurfaceMode]
}

// WithSurface returns a theme with a shared default for descendant surfaces.
// A component's explicit Surface option takes precedence. The reader is
// evaluated inside each component so switching modes does not rebuild views.
func WithSurface(base *ui.Theme, mode func() SurfaceMode) *ui.Theme {
	return surfaceKey.With(base, mode)
}

var surfaceKey = ui.NewThemeKey[func() SurfaceMode]()

// SurfaceDefault returns the scoped policy reader, or nil for automatic mode.
func SurfaceDefault(base *ui.Theme) func() SurfaceMode {
	read, _ := surfaceKey.Lookup(base)
	return read
}
