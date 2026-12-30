package liquid

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/optics"
)

// EtchingMode selects how an etching mask interacts with the Liquid Glass
// surface.
type EtchingMode uint8

const (
	// EtchingWatermark renders a flat, subtle translucent dark-glass watermark
	// with minimal shader cost (single texture sample).
	EtchingWatermark EtchingMode = iota
	// EtchingEtched renders recessed intaglio glass engraving (阴刻), perturbing
	// backdrop refraction and catching light on the recessed edge with a fine
	// opposing shadow.
	EtchingEtched
	// EtchingEmbossed renders raised relief glass embossing (阳刻), flipping the
	// surface slope so light catches the leading raised edge.
	EtchingEmbossed
)

// String names the etching mode.
func (m EtchingMode) String() string {
	switch m {
	case EtchingEtched:
		return "Etched"
	case EtchingEmbossed:
		return "Embossed"
	default:
		return "Watermark"
	}
}

// EtchingPlacement controls where the etching mask is positioned inside the
// glass pane.
type EtchingPlacement uint8

const (
	// EtchingFill covers the entire glass pane.
	EtchingFill EtchingPlacement = iota
	// EtchingBottom anchors the mask along the bottom edge (e.g. distant
	// mountain linework) with optional upward fade.
	EtchingBottom
	// EtchingTopRight anchors the mask to the top-right corner, optionally
	// extending past the rounded corner clip via Bleed (e.g. seal impressions).
	EtchingTopRight
	// EtchingCenter centers the mask inside the pane while preserving its aspect
	// ratio.
	EtchingCenter
	// EtchingEdges concentrates the mask around the glass perimeter, keeping the
	// central content area clear (e.g. ice-crackle glaze lines).
	EtchingEdges
)

// String names the etching placement.
func (p EtchingPlacement) String() string {
	switch p {
	case EtchingBottom:
		return "Bottom"
	case EtchingTopRight:
		return "TopRight"
	case EtchingCenter:
		return "Center"
	case EtchingEdges:
		return "Edges"
	default:
		return "Fill"
	}
}

// Etching configures optional optical glass etching, engraving, or watermark
// rendering inside a liquid.Material pane.
type Etching struct {
	// Mask supplies height from its alpha channel. A nil mask disables etching.
	Mask *ui.Bitmap
	// UseLuminance reads premultiplied luminance instead of alpha. Enable it
	// for opaque grayscale bitmaps where black is empty and white is full.
	UseLuminance bool
	// Mode selects Watermark, Etched (阴刻), or Embossed (阳刻).
	Mode EtchingMode
	// Placement positions the mask inside the glass pane.
	Placement EtchingPlacement
	// Opacity controls overall etching visibility in [0, 1]. Zero defaults to
	// 0.05 when Mask is non-nil.
	Opacity float32
	// Depth scales the height-field slope for Etched/Embossed modes in [0, 2].
	// Zero defaults to 1.0.
	Depth float32
	// Roughness adds localized frosted micro-scatter inside etched regions in
	// [0, 1].
	Roughness float32
	// Refraction controls localized backdrop displacement along the etched
	// micro-normal, in DIPs. Zero defaults to 2.2 for Etched/Embossed modes;
	// negative disables refraction perturbation.
	Refraction float32
	// Specular scales directional edge highlights and opposing micro-shadows in
	// [0, 2]. Zero defaults to 1.0 for Etched/Embossed modes; negative disables
	// specular edge lighting.
	Specular float32
	// LightAngle rotates the etching light direction in degrees. Zero inherits
	// Material.LightAngle (or defaults to upper-left -135°).
	LightAngle float32
	// Scale scales the mask relative to its placement slot (<= 0 defaults to 1).
	Scale float32
	// Bleed shifts edge- or corner-anchored masks outward (in DIPs) so the
	// pane's rounded contour clips part of the motif.
	Bleed float32
	// Fade controls soft falloff in [0, 1] (upward dissolve for Bottom, inward
	// falloff for Edges).
	Fade float32
	// FollowLight tracks the pointer over the pane as a dynamic local light
	// source that illuminates nearby etched facets as the cursor passes.
	FollowLight bool
	// PointerReveal blends between always-visible etching (0) and pointer-only
	// reveal (1). Reveal works independently of directional FollowLight.
	PointerReveal float32
	// Color tints the motif. Nonzero alpha scales its visibility. Zero alpha
	// selects a dark ink in light themes and a cool white in dark themes.
	Color sty.Color
}

func (m Material) tracksEtching() bool {
	e := m.Etching
	return !m.pointerOverride && e != nil && e.Mask != nil && (e.FollowLight || e.PointerReveal > 0)
}

// maskRect computes the placement once per pane. The shader only needs to
// transform positions and finite differences into normalized mask coordinates.
func (e *Etching) maskRect(w, h, aspect float32) ui.Rect {
	scale := e.Scale
	if scale <= 0 {
		scale = 1
	}
	dw, dh := w*scale, h*scale
	switch e.Placement {
	case EtchingBottom:
		dh = dw * aspect
		return ui.Rect{X: (w - dw) / 2, Y: h - dh + e.Bleed, W: dw, H: dh}
	case EtchingTopRight:
		dw = min(w, h) * .38 * scale / max(1, aspect)
		dh = dw * aspect
		return ui.Rect{X: w - dw + e.Bleed, Y: -e.Bleed, W: dw, H: dh}
	case EtchingCenter:
		dw = min(w, h) * .68 * scale / max(1, aspect)
		dh = dw * aspect
	}
	return ui.Rect{X: (w - dw) / 2, Y: (h - dh) / 2, W: dw, H: dh}
}

func (m Material) setEtching(values *shader.Values, th *ui.Theme, box ui.Rect) *ui.Bitmap {
	e := m.Etching
	reveal := min(max(e.PointerReveal, 0), 1)
	if reveal == 1 && m.pointerStrength <= 0 {
		return nil
	}
	w, h := e.Mask.Size()
	if w <= 0 || h <= 0 {
		return nil
	}
	rect := e.maskRect(box.W, box.H, float32(h)/float32(w))
	values.Vec4(lensEtchUV, rect.X, rect.Y, 1/max(rect.W, 1), 1/max(rect.H, 1))
	if e.UseLuminance {
		values.Vec4(lensEtchChannel, .299, .587, .114, 0)
	} else {
		values.Vec4(lensEtchChannel, 0, 0, 0, 1)
	}
	opacity := min(e.Opacity, 1)
	if opacity <= 0 {
		opacity = .05
	}
	col := sty.RGB(44, 68, 94)
	if e.Color.A > 0 {
		col = th.Resolve(e.Color)
	} else if th.Dark {
		col = sty.RGB(236, 246, 255)
	}
	values.Color(lensEtchColor, col)
	mode := e.Mode
	if mode > EtchingEmbossed {
		mode = EtchingWatermark
	}
	values.Float(lensEtchMode, float32(mode)+1)
	var depth, roughness, refraction, specular, lx, ly float32
	if mode != EtchingWatermark {
		depth = min(e.Depth, 2)
		if depth <= 0 {
			depth = 1
		}
		refraction = min(max(e.Refraction, 0), 14)
		if e.Refraction == 0 {
			refraction = 2.2
		}
		specular = min(max(e.Specular, 0), 2)
		if e.Specular == 0 {
			specular = 1
		}
		// Below the lab's 8% reference opacity, fade the physical relief
		// as well as the tint so low-opacity strokes do not stay shiny.
		relief := min(opacity/.08, 1)
		depth *= relief
		roughness = min(max(e.Roughness, 0), 1) * relief
		angle := e.LightAngle
		if angle == 0 {
			angle = m.LightAngle
		}
		if angle == 0 {
			angle = -135
		}
		lx, ly = optics.ResolveLight(angle)
	}
	values.Vec4(lensEtchParams, opacity, depth, roughness, refraction)
	values.Vec4(lensEtchLight, specular, lx, ly, min(max(e.Fade, 0), 1))
	values.Vec4(lensEtchPlace, float32(e.Placement), reveal, boolFloat(e.FollowLight), boolFloat(th.Dark))
	radius := max(min(box.W, box.H)*.48, 88)
	values.Vec4(lensEtchPointer, m.pointerX, m.pointerY, m.pointerStrength, 1/(.52*radius*radius))
	return e.Mask
}
