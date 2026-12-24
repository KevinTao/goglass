package face

import (
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/optics"
)

// Liquid uses MyGo's glass shader and adds the inward part of the rim.
// Only built-in materials use this adapter. LiquidWith remains caller-owned.
type Liquid glass.Glass

// NativeGlass lets lifted lenses inherit the base material's style and tint.
func (g Liquid) NativeGlass() glass.Glass { return glass.Glass(g) }

func (g Liquid) AttachMaterial(el ui.Element) ui.Material {
	if g.Native {
		return glass.Glass(g).AttachMaterial(el)
	}
	if !g.Interactive {
		return g
	}
	return &interactiveGlass{glass.Glass(g).AttachMaterial(el)}
}

// Let MyGo retain its own hover, press, pen and touch animations.
type interactiveGlass struct{ base ui.Material }

func (a *interactiveGlass) UpdateMaterial(el ui.Element, next ui.Material) bool {
	g, ok := next.(Liquid)
	if !ok || !g.Interactive || g.Native {
		return false
	}
	u, ok := a.base.(interface {
		UpdateMaterial(ui.Element, ui.Material) bool
	})
	return ok && u.UpdateMaterial(el, glass.Glass(g))
}

func (a *interactiveGlass) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	a.base.PaintMaterial(p, r, radii)
	liquidFalloff(p, r, radii, 1)
}

func (g Liquid) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	prefs := p.Preferences()
	if g.Native || prefs.ReduceTransparency || prefs.HighContrast {
		glass.Glass(g).PaintMaterial(p, r, radii)
		return
	}
	short := min(r.W, r.H)
	if short > 40 && g.Clarity == 0 && !g.Interactive {
		g.paintPanel(p, r, radii, short, 1)
	} else {
		glass.Glass(g).PaintMaterial(p, r, radii)
	}
	liquidFalloff(p, r, radii, 1)
}

// PaintStrength fades a built-in resting pane towards an unchanged backdrop.
// The shader reads the actual scene, even during the transition.
func (g Liquid) PaintStrength(p *ui.Painter, r ui.Rect, radii [4]float32, strength float32) {
	if strength <= 0 {
		return
	}
	if strength >= 1 || p.Preferences().ReduceTransparency || g.Native || g.Interactive || g.Clarity != 0 {
		g.PaintMaterial(p, r, radii)
		return
	}
	g.paintPanel(p, r, radii, min(r.W, r.H), strength)
	liquidFalloff(p, r, radii, strength)
}

// A full-size pane would otherwise mirror content from up to 58 DIP
// inside its edge. Blend down to a shallower bevel as the pane grows.
// Keep this in the same backdrop pass. MyGo glass.Effect parameters are
// bezel / refraction / rim / width, tint, tone, light direction and wide tint.
func (g Liquid) paintPanel(p *ui.Painter, r ui.Rect, radii [4]float32, short, strength float32) {
	s := p.Scale()
	mix := max(0, min(1, (short-40)/40))
	bezel := min(36, short/2)
	depth := 1.6 * bezel
	blur := max(1, min(10, short*.035))
	tone := [4]float32{.541, 1, 1.2, 1}
	if g.Style == glass.Clear {
		blur = 1
		tone = [4]float32{.125, 1.082, 1, 1}
	} else if p.Theme().Dark {
		tone = [4]float32{.15, .51, 2, 2.2}
	}
	tint, wide := p.EffectColor(g.Tint)
	tint[3] *= .88 * strength
	wide[3] *= .88 * strength
	rim, width := float32(.35), float32(1)
	if p.Preferences().HighContrast {
		rim, width = .5, 1.5
	}
	// Neutral tone is (0, 1, 1, 1).
	tone[0] *= strength
	for i := 1; i < len(tone); i++ {
		tone[i] = 1 + (tone[i]-1)*strength
	}
	p.Effect(glass.Effect, r, radii, blur*s*strength, [5][4]float32{
		{(bezel + (18-bezel)*mix) * s, (depth + (14-depth)*mix) * s * strength, rim * strength, width},
		tint, tone, {0, 1}, wide,
	})
}

func liquidFalloff(p *ui.Painter, r ui.Rect, radii [4]float32, strength float32) {
	if p.Preferences().ReduceTransparency || p.Preferences().HighContrast || min(r.W, r.H) < 8 {
		return
	}
	c := sty.RGB(255, 255, 255).Alpha(.26 * strength)
	// The plugin uses circular arcs for its outline.
	optics.PaintRim(p, r, radii, 0, c, c, true)
}
