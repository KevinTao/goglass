package photocard

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/theme"
)

var stateKey = ui.NewThemeKey[*State]()

// State exposes the enclosing PhotoCard's reactive interaction, selection,
// surface, and geometry state to custom overlays and composable sub-components.
//
// All getter methods are read-only and safe to call inside reactive scopes
// (sty.Dynamic, ui.Show, ui.Effect, ui.NewMemo, ui.Text). Obtain the nearest
// enclosing State with Use(ui.Current()) or from a state-aware callback such as
// Layer, OverlaySlot, Media, or Content.
type State struct {
	hovered     func() bool
	hover       func() float32
	pressed     func() bool
	selected    func() bool
	selection   func() float32
	focused     func() bool
	focus       func() float32
	disabled    func() bool
	interactive bool
	animated    bool

	size        Size
	metrics     metrics
	outerRadius float32
	framePad    float32
	innerRadius float32

	readTheme      func() theme.Theme
	resolveSkin    func() skin
	flat           func() bool
	customMaterial ui.Material
	frameContent   func(*State)
}

// Use returns the nearest enclosing PhotoCard State, or nil if called outside a
// PhotoCard Frame or New subtree.
func Use(c *ui.Context) *State {
	if c == nil {
		return nil
	}
	st, _ := stateKey.Lookup(ui.Untrack(c.Theme))
	return st
}

// Hovered reports whether the pointer is currently over the card frame.
func (s *State) Hovered() bool {
	if s == nil || s.hovered == nil {
		return false
	}
	return s.hovered()
}

// HoverProgress returns the animated 0..1 hover transition value.
func (s *State) HoverProgress() float32 {
	if s == nil || s.hover == nil {
		return 0
	}
	return s.hover()
}

// Pressed reports whether the card frame is currently being pressed.
func (s *State) Pressed() bool {
	if s == nil || s.pressed == nil {
		return false
	}
	return s.pressed()
}

// Selected reports the card's committed selection state.
func (s *State) Selected() bool {
	if s == nil || s.selected == nil {
		return false
	}
	return s.selected()
}

// SelectionProgress returns the animated 0..1 selection transition value.
func (s *State) SelectionProgress() float32 {
	if s == nil || s.selection == nil {
		return 0
	}
	return s.selection()
}

// Focused reports whether the card frame currently shows keyboard focus.
func (s *State) Focused() bool {
	if s == nil || s.focused == nil {
		return false
	}
	return s.focused()
}

// FocusProgress returns the animated 0..1 focus-visible transition value.
func (s *State) FocusProgress() float32 {
	if s == nil || s.focus == nil {
		return 0
	}
	return s.focus()
}

// Disabled reports whether the card is disabled.
func (s *State) Disabled() bool {
	if s == nil || s.disabled == nil {
		return false
	}
	return s.disabled()
}

// Interactive reports whether the card frame accepts pointer/keyboard activation.
func (s *State) Interactive() bool {
	if s == nil {
		return false
	}
	return s.interactive
}

// Animated reports whether state transitions are enabled on the card.
func (s *State) Animated() bool {
	if s == nil {
		return true
	}
	return s.animated
}

// Size returns the card's preset size (SM, MD, or LG).
func (s *State) Size() Size {
	if s == nil {
		return MD
	}
	return s.size
}

// Skin returns the card's effective surface material family (SkinSolid,
// SkinLiquid, or SkinLens), accounting for Surface flat inheritance and
// accessibility preferences.
func (s *State) Skin() theme.Skin {
	if s == nil || s.resolveSkin == nil {
		return theme.SkinSolid
	}
	switch s.resolveSkin() {
	case skinLiquid:
		return theme.SkinLiquid
	case skinLens:
		return theme.SkinLens
	default:
		return theme.SkinSolid
	}
}

// Flat reports whether the card surface is currently flattened (via SurfaceFlat,
// glass-ancestor Auto inheritance, ReduceTransparency, or HighContrast).
func (s *State) Flat() bool {
	if s == nil || s.flat == nil {
		return false
	}
	return s.flat()
}

// OuterRadius returns the card frame's outer corner radius in DIPs.
func (s *State) OuterRadius() float32 {
	if s == nil {
		return metricsFor(MD).outerRadius
	}
	return s.outerRadius
}

// FramePadding returns the concentric padding between frame and viewport in DIPs.
func (s *State) FramePadding() float32 {
	if s == nil {
		return metricsFor(MD).framePad
	}
	return s.framePad
}

// InnerRadius returns the concentric inner photo viewport radius in DIPs.
func (s *State) InnerRadius() float32 {
	if s == nil {
		m := metricsFor(MD)
		return max(m.outerRadius-m.framePad, 0)
	}
	return s.innerRadius
}

// CornerInset returns the preset corner overlay inset for the card's Size.
func (s *State) CornerInset() float32 {
	if s == nil {
		return metricsFor(MD).cornerInset
	}
	return s.metrics.cornerInset
}

// IconButtonSize returns the preset circular overlay button diameter in DIPs.
func (s *State) IconButtonSize() float32 {
	if s == nil {
		return metricsFor(MD).iconBtn
	}
	return s.metrics.iconBtn
}

func (s *State) resolvedSkin() skin {
	if s == nil || s.resolveSkin == nil {
		return skinSolid
	}
	return s.resolveSkin()
}

func (s *State) themeReader(c *ui.Context) func() theme.Theme {
	if s != nil && s.readTheme != nil {
		return s.readTheme
	}
	return theme.Track(c)
}

func (s *State) badgeSkinOption() badge.Option {
	if s != nil && s.resolveSkin != nil && ui.Untrack(s.resolveSkin) == skinCustom {
		if s.customMaterial != nil {
			return badge.LiquidWith(s.customMaterial)
		}
		return badge.Solid(true)
	}
	return badge.Skin(func() theme.Skin {
		return s.Skin()
	})
}
