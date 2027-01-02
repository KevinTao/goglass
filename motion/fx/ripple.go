package fx

import (
	"image"
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/motion"
)

// RippleOption configures Ripple.
type RippleOption interface{ applyRipple(*rippleConfig) }

type rippleOptionFunc func(*rippleConfig)

func (f rippleOptionFunc) applyRipple(c *rippleConfig) { f(c) }

type rippleConfig struct {
	radius     float32
	duration   time.Duration
	mode       liquid.EtchingMode
	material   liquid.Material
	hasMat     bool
	color      sty.Color
	opacity    float32
	depth      float32
	refraction float32
	specular   float32
}

// RippleRadius sets the glass pane's corner radius in DIPs (default 16).
func RippleRadius(r float32) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) { c.radius = max(0, r) })
}

// RippleDuration sets the lifetime of each expanding liquid wave (default 1.1s).
func RippleDuration(d time.Duration) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		if d > 0 {
			c.duration = d
		}
	})
}

// RippleMode selects whether the wave ridges are embossed (阳刻, default) or
// etched (阴刻) into the Liquid Glass surface.
func RippleMode(mode liquid.EtchingMode) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) { c.mode = mode })
}

// RippleMaterial overrides the base Liquid Glass material that carries the
// etched wave height field.
func RippleMaterial(m liquid.Material) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		c.material = m
		c.hasMat = true
	})
}

// RippleColor sets an optional tint for the etched glass wave ridges.
func RippleColor(col sty.Color) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) { c.color = col })
}

// RippleOpacity sets the peak etching opacity in (0, 1] (default 0.24).
func RippleOpacity(a float32) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		if a > 0 {
			c.opacity = motion.Clamp01(a)
		}
	})
}

// RippleRefraction sets the backdrop refraction displacement along the wave
// normals in DIPs (default 8.5).
func RippleRefraction(dips float32) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		c.refraction = max(0, dips)
	})
}

// RippleDepth sets the wave height-field slope strength in (0, 2] (default 1.8).
func RippleDepth(depth float32) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		if depth > 0 {
			c.depth = min(2, depth)
		}
	})
}

// RippleSpecular sets the directional wave-crest highlight and micro-shadow
// strength in (0, 2] (default 1.7).
func RippleSpecular(spec float32) RippleOption {
	return rippleOptionFunc(func(c *rippleConfig) {
		if spec > 0 {
			c.specular = min(2, spec)
		}
	})
}

const (
	maxRippleTaps = 6
	rippleMaskW   = 160
	rippleMaskH   = 96
)

type rippleTap struct {
	x, y      float32
	hasPos    bool
	startedAt time.Time
	active    bool
}

type rippleGlassMaterial struct {
	cfg    rippleConfig
	base   liquid.Material
	taps   *[maxRippleTaps]rippleTap
	bufs   [2]*image.RGBA
	bufIdx int
	bmp    *ui.Bitmap
}

func (m *rippleGlassMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if p.Preferences().ReduceMotion || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		m.base.PaintMaterial(p, box, radii)
		return
	}

	now := p.Now()
	durSec := m.cfg.duration.Seconds()
	if durSec <= 0 {
		m.base.PaintMaterial(p, box, radii)
		return
	}

	type activeWave struct {
		tx, ty float32
		front  float32
		amp    float32
		sigma  float32
	}
	diag := float32(math.Hypot(float64(box.W), float64(box.H)))
	reach := max(120, diag*1.08)
	baseSigma := max(7, reach*0.048)

	var waves [maxRippleTaps]activeWave
	nWaves := 0
	maxAmp := float32(0)

	for i := range m.taps {
		if !m.taps[i].active {
			continue
		}
		age := now.Sub(m.taps[i].startedAt).Seconds()
		if age < 0 {
			age = 0
		}
		if age >= durSec {
			m.taps[i].active = false
			continue
		}
		u := float32(age / durSec)
		front := reach * float32(1-math.Exp(-2.6*float64(u)))
		rampIn := smoothstep01(u / 0.06)
		tailOut := 1 - smoothstep01((u-0.55)/0.45)
		amp := rampIn * float32(math.Exp(-1.25*float64(u))) * tailOut
		if amp <= 0.005 {
			continue
		}
		tx, ty := box.W*0.5, box.H*0.5
		if m.taps[i].hasPos {
			tx, ty = m.taps[i].x, m.taps[i].y
		}
		waves[nWaves] = activeWave{
			tx:    tx,
			ty:    ty,
			front: max(3, front),
			amp:   amp,
			sigma: baseSigma * (0.75 + 0.55*u),
		}
		if amp > maxAmp {
			maxAmp = amp
		}
		nWaves++
	}

	if nWaves == 0 {
		m.base.PaintMaterial(p, box, radii)
		return
	}

	// Alternate between two pre-allocated RGBA buffers so bmp.Update never
	// mutates pixels still referenced by the previous frame.
	buf := m.bufs[m.bufIdx]
	m.bufIdx = 1 - m.bufIdx
	pix := buf.Pix

	sx := box.W / float32(rippleMaskW)
	sy := box.H / float32(rippleMaskH)
	for py := 0; py < rippleMaskH; py++ {
		y := (float32(py) + 0.5) * sy
		rowOff := py * buf.Stride
		for px := 0; px < rippleMaskW; px++ {
			x := (float32(px) + 0.5) * sx
			var h float32
			for k := 0; k < nWaves; k++ {
				w := waves[k]
				dx := x - w.tx
				dy := y - w.ty
				d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
				inv2s2 := 1 / (2 * w.sigma * w.sigma)

				// Primary liquid crest.
				d0 := d - w.front
				v := float32(math.Exp(float64(-d0 * d0 * inv2s2)))

				// Trailing harmonic second & third crests inside the wave front.
				if d < w.front {
					d1 := d - (w.front - 2.35*w.sigma)
					v += 0.56 * float32(math.Exp(float64(-d1*d1*inv2s2*1.25)))
					d2 := d - (w.front - 4.45*w.sigma)
					v += 0.26 * float32(math.Exp(float64(-d2*d2*inv2s2*1.5)))
				}
				h += v * w.amp
			}
			if h > 1 {
				h = 1
			}
			a := uint8(h * 255)
			o := rowOff + px*4
			pix[o] = a
			pix[o+1] = a
			pix[o+2] = a
			pix[o+3] = a
		}
	}

	if m.bmp == nil {
		m.bmp = ui.NewBitmap(buf)
	} else {
		m.bmp.Update(buf)
	}

	mat := m.base
	mat.Etching = &liquid.Etching{
		Mask:        m.bmp,
		Mode:        m.cfg.mode,
		Placement:   liquid.EtchingFill,
		Opacity:     m.cfg.opacity * maxAmp,
		Depth:       m.cfg.depth,
		Refraction:  m.cfg.refraction,
		Specular:    m.cfg.specular,
		Roughness:   0.06,
		FollowLight: true,
		Color:       m.cfg.color,
	}

	p.RepaintNext()
	mat.PaintMaterial(p, box, radii)
}

// Ripple wraps build in a Liquid Glass surface whose optical etching layer
// physically ripples when pressed anywhere inside the subtree (including
// nested buttons). Each press emits concentric embossed/etched glass wave
// ridges with live backdrop refraction and directional specular shading, and
// drops back to zero etching and zero frame requests once settled.
func Ripple(build func(), opts ...RippleOption) ui.Element {
	cfg := rippleConfig{
		radius:     16,
		duration:   1100 * time.Millisecond,
		mode:       liquid.EtchingEmbossed,
		opacity:    0.24,
		depth:      1.8,
		refraction: 8.5,
		specular:   1.7,
	}
	for _, o := range opts {
		if o != nil {
			o.applyRipple(&cfg)
		}
	}
	baseMat := cfg.material
	if !cfg.hasMat {
		baseMat = liquid.Material{
			Style:      liquid.Regular,
			Refraction: 22,
			Bezel:      14,
			Specular:   true,
		}
	}

	ctx := ui.Current()
	var taps [maxRippleTaps]rippleTap
	nextSlot := 0
	var lastX, lastY float32
	hasPtr := false

	mat := &rippleGlassMaterial{
		cfg:  cfg,
		base: baseMat,
		taps: &taps,
		bufs: [2]*image.RGBA{
			image.NewRGBA(image.Rect(0, 0, rippleMaskW, rippleMaskH)),
			image.NewRGBA(image.Rect(0, 0, rippleMaskW, rippleMaskH)),
		},
	}

	root := ui.Box().
		Style(sty.Radius(cfg.radius)).
		Material(mat)

	root.OnPointerMove(func(x, y float32) {
		lastX, lastY, hasPtr = x, y, true
	})
	root.OnPressInside(func() {
		if ctx != nil && ctx.Preferences().ReduceMotion {
			return
		}
		now := time.Now()
		if ctx != nil {
			now = ctx.Now()
		}
		taps[nextSlot] = rippleTap{
			x:         lastX,
			y:         lastY,
			hasPos:    hasPtr,
			startedAt: now,
			active:    true,
		}
		nextSlot = (nextSlot + 1) % maxRippleTaps
		root.Repaint()
	})

	root.Children(func() {
		if build != nil {
			build()
		}
	})

	return root
}

func smoothstep01(x float32) float32 {
	x = motion.Clamp01(x)
	return x * x * (3 - 2*x)
}
