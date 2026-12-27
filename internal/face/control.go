package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/optics"
	"github.com/kevintao/goglass/theme"
)

// Control paints a Solid control without a backdrop read. The first inset
// supplies the tint and opacity of the reflection, including during fades.
func Control(p *ui.Painter, r ui.Rect, radius, border float32, fill, edge sty.Color, insets []Line, t theme.Theme) {
	ControlRadii(p, r, corner.Uniform(radius), border, fill, edge, insets, t)
}

// ControlRadii preserves the independent corners of docked or moving controls.
func ControlRadii(p *ui.Painter, r ui.Rect, radii [4]float32, border float32, fill, edge sty.Color, insets []Line, t theme.Theme) {
	if t.FlatSurface {
		insets = nil
		if fill.A > 0 && (p.Preferences().HighContrast || p.Preferences().ReduceTransparency) {
			bg := p.Theme().Background
			bg.A = 255
			fill = fill.Over(bg)
		}
	}
	// A half-DIP theme hairline straddles two pixels at 3x. Align
	// the fill and the stroke before either path computes its inset.
	if border == t.Hairline && min(r.W, r.H) > 2/p.Scale() {
		border = hairline(p, border)
	}
	if len(insets) == 0 || insets[0].C.A == 0 || !canReflect(p, t) {
		DrawRadii(p, r, radii, border, fill, edge, insets, 1)
		return
	}
	w := 1 / p.Scale()
	inner, curves := insetBox(r, radii, border)
	if min(inner.W, inner.H) <= 2*w || insets[0].Y <= 0 || insets[0].Blur > 0 {
		DrawRadii(p, r, radii, border, fill, edge, insets, 1)
		return
	}
	top := insets[0].C
	rest := insets[1:]
	bottom := top.Alpha(.95)
	if len(rest) > 0 && rest[0].Y < 0 {
		// Preserve intentionally reversed relief on wells and colored fills.
		bottom = rest[0].C
		rest = rest[1:]
	} else if t.Dark && top.R == 255 && top.G == 255 && top.B == 255 {
		// Cap opaque status colors so they cannot wash out the mark.
		top = top.Alpha(1.55)
		top.A = min(top.A, 66)
		bottom = top.Alpha(.95)
	}
	DrawRadii(p, r, radii, border, fill, contactEdge(t, edge), rest, 1)
	optics.PaintRim(p, inner, curves, corner.DefaultSmoothing, top, bottom, false)
}

// ControlEdge finishes a gradient or animated fill without covering its content.
// In accessibility modes the contact line alone defines the silhouette.
func ControlEdge(p *ui.Painter, box ui.Rect, radius float32, t theme.Theme, edge, rim sty.Color) {
	var insets []Line
	if canReflect(p, t) {
		insets = []Line{{Y: t.Hairline, C: rim}}
	}
	Control(p, box, radius, t.Hairline, sty.Transparent, edge, insets, t)
}

// ApplyMutedControl gives small inset surfaces the same layout across skins.
// Solid draws its own contact line in place of the style border.
func ApplyMutedControl(el ui.Element, read func() theme.Theme, solid func() bool, spec func(theme.Theme) (float32, sty.Color)) {
	el.Style(sty.Dynamic(func() sty.Attr {
		t := read()
		radius, _ := spec(t)
		edge := t.Border
		if solid() {
			edge = sty.Transparent
		}
		return sty.Of(sty.Radius(radius), sty.Background(t.Muted), sty.BorderWidth(t.Hairline), sty.BorderColor(edge))
	}))
	// Changing the rim can leave all layout and background tokens equal.
	ui.Effect(func() { read(); solid(); el.Repaint() })
	el.Draw(func(p *ui.Painter, box ui.Rect) {
		if ui.Untrack(solid) {
			t := ui.Untrack(read)
			radius, rim := spec(t)
			ControlEdge(p, box, radius, t, t.Border, rim)
		}
	})
}

// FieldRim keeps input surfaces subordinate to the enclosing panel.
func FieldRim(t theme.Theme) sty.Color {
	if t.Dark {
		return t.FieldRim.Alpha(.35)
	}
	return t.FieldRim
}

func canReflect(p *ui.Painter, t theme.Theme) bool {
	prefs := p.Preferences()
	return !t.FlatSurface && t.Hairline > 0 && t.Rim.A > 0 && !prefs.HighContrast && !prefs.ReduceTransparency
}

// PathEdge keeps a single, continuous rim around a non-rectangular Solid
// surface such as an arrow or a joined popup. Use the same path as the fill.
func PathEdge(p *ui.Painter, path *ui.Path, t theme.Theme, edge sty.Color, alpha float32) {
	w := hairline(p, t.Hairline)
	if canReflect(p, t) {
		p.ClipPath(path, func() {
			rim := t.Rim.Alpha(alpha)
			if t.Dark {
				rim = rim.Alpha(1.55)
			}
			p.StrokePathGradient(path, 2/p.Scale(), optics.VerticalRim(rim, rim.Alpha(.95), .28))
			if min(path.Bounds().W, path.Bounds().H) > 12 {
				p.StrokePathGradient(path, 4, optics.VerticalRim(rim.Alpha(.14), rim.Alpha(.13), .28))
			}
		})
		edge = contactEdge(t, edge)
	}
	p.StrokePath(path, w, edge.Alpha(alpha))
}

// ControlRing paints a glass control whose outline sits outside the fill.
func ControlRing(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, edge sty.Color) {
	ControlRingRadii(p, r, corner.Uniform(radius), t, edge)
}

// ControlRingRadii follows each corner of a moving or docked control.
func ControlRingRadii(p *ui.Painter, r ui.Rect, radii [4]float32, t theme.Theme, edge sty.Color) {
	if canReflect(p, t) {
		edge = contactEdge(t, edge)
	}
	RingRadii(p, r, radii, hairline(p, t.Hairline), edge)
}

// FlatEdge uses only rounded primitives on dense photo grids. No clip mask,
// shader or additional backdrop is needed for these small highlights.
func FlatEdge(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, rim, edge sty.Color) {
	w := hairline(p, t.Hairline)
	if canReflect(p, t) {
		inset := max(w, min(radius, min(r.W, r.H)/2))
		if rim.A > 0 && r.W > 2*inset && r.H >= 3*w {
			band := ui.Rect{X: r.X + inset, Y: r.Y + w, W: r.W - 2*inset, H: 1 / p.Scale()}
			Glint(p, band, 0, rim.Alpha(.45), 0)
		}
	}
	p.Border(r, edge, w, radius)
}

// SelectionColors returns the shared Solid navigation pill fill and reflection.
func SelectionColors(t theme.Theme) (fill, rim sty.Color) {
	if t.Dark {
		return sty.Oklch(1, 0, 0).Alpha(0.14), t.Rim
	}
	return t.Control, t.ControlRim
}

// LiftedControl keeps the same contact edge when a thumb or a selection
// lifts. The moving sheen stays inside the outline even at full lift.
func LiftedControl(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, fill, edge, rim sty.Color, lift float32) {
	ControlRadii(p, box, radii, t.Hairline, fill, edge, []Line{{Y: t.Hairline, C: rim}}, t)
	if lift <= .01 || !canReflect(p, t) {
		return
	}
	w := hairline(p, t.Hairline)
	inner, curves := insetBox(box, radii, w)
	if min(inner.W, inner.H) <= 2*w {
		return
	}
	top, bottom := float32(.32), float32(.14)
	if t.Dark {
		top, bottom = .22, .10
	}
	white := sty.RGB(255, 255, 255)
	corner.Clip(p, inner, curves, func() {
		p.FillGradient(inner, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: white.Alpha(top * lift), At: 0},
			{Color: white.Alpha(top * .24 * lift), At: .36},
			{Color: sty.Transparent, At: .62},
			{Color: white.Alpha(bottom * lift), At: 1},
		}}, 0)
	})
}

// FieldBorder avoids caching the first, transparent frame of an animated
// outline when the disabled editor is composited as an opacity group.
func FieldBorder(t theme.Theme, border *ui.AnimatedColor, disabled bool) sty.Color {
	if disabled && t.FlatSurface {
		return border.Target()
	}
	return border.Peek()
}
