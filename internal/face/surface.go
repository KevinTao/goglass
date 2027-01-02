package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/theme"
)

// Capture the scope at construction. Its reader stays reactive when an
// ancestor changes policy, without replacing the theme or rebuilding children.
var glassAncestor = ui.NewThemeKey[func() bool]()

// GlassAncestor returns the coverage reader of the enclosing visual container.
func GlassAncestor(c *ui.Context) func() bool {
	read, _ := glassAncestor.Lookup(ui.Untrack(c.Theme))
	return read
}

// FlatSurface tracks accessibility even for a standalone built-in skin.
// The native material may still sample its backdrop under HighContrast.
func FlatSurface(c *ui.Context, mode func() theme.SurfaceMode, ancestor func() bool, custom bool) func() bool {
	if mode == nil {
		mode = theme.SurfaceDefault(ui.Untrack(c.Theme))
	}
	if mode == nil && ancestor == nil && !custom {
		return func() bool {
			prefs := c.Preferences()
			return prefs.ReduceTransparency || prefs.HighContrast
		}
	}
	return ui.NewMemo(func() bool {
		prefs := c.Preferences()
		if prefs.ReduceTransparency || prefs.HighContrast {
			return true
		}
		if mode != nil {
			switch mode() {
			case theme.SurfaceFlat:
				return true
			case theme.SurfaceGlass:
				return false
			}
		}
		return !custom && ancestor != nil && ancestor()
	}).Get
}

// SurfaceColumn forwards an existing glass layer through flat containers.
func SurfaceColumn(base func() *ui.Theme, ancestor, samples func() bool) ui.Element {
	covered := ui.NewMemo(func() bool {
		return (ancestor != nil && ancestor()) || samples()
	})
	return ui.Themed(func() *ui.Theme {
		return glassAncestor.With(base(), covered.Get)
	}).Style(sty.Background(sty.Transparent))
}

// FlatSurfaceFill retains a semantic fill and a single outline. Neither
// operation reads the backdrop, even when the selected skin has a blur.
func FlatSurfaceFill(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, fill, edge sty.Color) {
	width := t.Hairline
	prefs := p.Preferences()
	if prefs.ReduceTransparency || prefs.HighContrast {
		bg := p.Theme().Background
		bg.A = 255
		fill = fill.Over(bg)
		edge = t.Foreground
		if prefs.HighContrast {
			width = max(width, 2)
		}
	}
	radii := corner.Uniform(radius)
	corner.Fill(p, r, radii, fill)
	corner.Stroke(p, r, radii, width, edge)
}

// SurfacePolicy keeps the requested family separate from the current flat
// decision. Bind once before copying a component config into callbacks.
type SurfacePolicy struct {
	Mode           func() theme.SurfaceMode
	flat, ancestor func() bool
	base           func() *ui.Theme
}

// SurfaceKind identifies whether a face inherits or starts a stack, and
// whether it can host children that need to inherit its resolved coverage.
type SurfaceKind uint8

const (
	InlineSurface SurfaceKind = iota
	ContainerSurface
	FloatingSurface
	FloatingContainer
)

// Track binds the configured policy to the current visual scope.
func (s *SurfacePolicy) Track(c *ui.Context, kind SurfaceKind, custom bool) func() theme.Theme {
	s.ancestor = nil
	if kind == InlineSurface || kind == ContainerSurface {
		s.ancestor = GlassAncestor(c)
	}
	s.flat = FlatSurface(c, s.Mode, s.ancestor, custom)
	if kind == ContainerSurface || kind == FloatingContainer {
		base := theme.TrackUI(c)
		s.base = base
		return s.Tokens(func() theme.Theme { return theme.FromUI(base()) })
	}
	return s.Tokens(theme.Track(c))
}

// Flat reports the effective policy, including user accessibility preferences.
func (s SurfacePolicy) Flat() bool { return s.flat != nil && s.flat() }

// Tokens derives zero-blur paint tokens without changing layout or mutating
// the surrounding theme. A component's skin resolver handles refractive faces.
func (s SurfacePolicy) Tokens(read func() theme.Theme) func() theme.Theme {
	if s.flat == nil {
		return read
	}
	return func() theme.Theme {
		t := read()
		if s.Flat() {
			t.FlatSurface = true
			t.Blur, t.ControlBlur = 0, 0
			t.Contact, t.Shade, t.Lift = sty.Transparent, sty.Transparent, sty.Transparent
		}
		return t
	}
}

// Column replaces a layout column, preserving ancestor coverage through
// flat and frameless containers. Floating roots intentionally omit ancestors.
func (s SurfacePolicy) Column(samples func() bool) ui.Element {
	return s.ColumnWith(samples, nil)
}

// ColumnWith is like Column, and lets the container attach extra scoped theme
// keys on the same element without adding a wrapper node.
func (s SurfacePolicy) ColumnWith(samples func() bool, decorate func(*ui.Theme) *ui.Theme) ui.Element {
	covered := ui.NewMemo(func() bool {
		return (s.ancestor != nil && s.ancestor()) || (!s.Flat() && samples())
	})
	return ui.Themed(func() *ui.Theme {
		th := glassAncestor.With(s.base(), covered.Get)
		if decorate != nil {
			th = decorate(th)
		}
		return th
	}).Style(sty.Background(sty.Transparent))
}

// ApplySurfacePane uses a flat fill when a skin would otherwise re-read the
// window blur from Painter.Theme, bypassing the component's local policy.
func ApplySurfacePane(el ui.Element, read func() theme.Theme, spec func(theme.Theme) (float32, sty.Color)) {
	if t := read(); t.FlatSurface {
		_, fill := spec(t)
		el.Material(Pane(0, fill))
		return
	}
	ApplyThemedPane(el, spec)
}

// Enabled reports whether the surface may change independently of its skin.
func (s SurfacePolicy) Enabled() bool { return s.flat != nil }

// Bind adapts a caller's existing theme reader for an inline surface.
func (s *SurfacePolicy) Bind(c *ui.Context, custom bool, read func() theme.Theme) func() theme.Theme {
	s.ancestor = GlassAncestor(c)
	s.flat = FlatSurface(c, s.Mode, s.ancestor, custom)
	return s.Tokens(read)
}
