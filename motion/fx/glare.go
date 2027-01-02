package fx

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/curve"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/theme"
)

// GlareOption configures Glare.
type GlareOption interface{ applyGlare(*glareConfig) }

type glareOptionFunc func(*glareConfig)

func (f glareOptionFunc) applyGlare(c *glareConfig) { f(c) }

type glareConfig struct {
	radius     float32
	angle      float32
	duration   time.Duration
	band       float32
	color      sty.Color
	hasColor   bool
	opacity    float32
	hasOpacity bool
	onHover    bool
	trigger    func() int
}

// GlareRadius sets the continuous corner radius clipped by the sheen overlay
// in DIPs (default 16).
func GlareRadius(r float32) GlareOption {
	return glareOptionFunc(func(c *glareConfig) { c.radius = max(0, r) })
}

// GlareAngle sets the sweep direction in degrees clockwise from upwards
// (default 122, top-left to bottom-right diagonal).
func GlareAngle(degrees float32) GlareOption {
	return glareOptionFunc(func(c *glareConfig) { c.angle = degrees })
}

// GlareDuration sets the duration of a single sheen sweep (default 520ms).
func GlareDuration(d time.Duration) GlareOption {
	return glareOptionFunc(func(c *glareConfig) {
		if d > 0 {
			c.duration = d
		}
	})
}

// GlareBand sets the highlight band width as a fraction of the gradient span
// in (0.05, 0.9] (default 0.32).
func GlareBand(fraction float32) GlareOption {
	return glareOptionFunc(func(c *glareConfig) {
		c.band = min(0.9, max(0.05, fraction))
	})
}

// GlareColor overrides the sheen tint (defaults to specular white).
func GlareColor(col sty.Color) GlareOption {
	return glareOptionFunc(func(c *glareConfig) {
		c.color = col
		c.hasColor = true
	})
}

// GlareOpacity overrides the peak sheen opacity in [0, 1] (defaults to 0.34
// in light mode and 0.18 in dark mode).
func GlareOpacity(a float32) GlareOption {
	return glareOptionFunc(func(c *glareConfig) {
		c.opacity = motion.Clamp01(a)
		c.hasOpacity = true
	})
}

// GlareHover enables or disables triggering a single sweep on pointer hover
// enter (default true).
func GlareHover(enable bool) GlareOption {
	return glareOptionFunc(func(c *glareConfig) { c.onHover = enable })
}

// GlareTrigger fires a single sheen sweep whenever fn returns a new value.
func GlareTrigger(fn func() int) GlareOption {
	return glareOptionFunc(func(c *glareConfig) { c.trigger = fn })
}

// Glare wraps build with a restrained, single-pass diagonal glass sheen that
// sweeps across the surface on hover enter or programmatic trigger. It requests
// zero frames at rest and is suppressed automatically under ReduceMotion.
func Glare(build func(), opts ...GlareOption) ui.Element {
	cfg := glareConfig{
		radius:   16,
		angle:    122,
		duration: 520 * time.Millisecond,
		band:     0.32,
		color:    sty.RGB(255, 255, 255),
		onHover:  true,
	}
	for _, o := range opts {
		if o != nil {
			o.applyGlare(&cfg)
		}
	}

	ctx := ui.Current()
	anim := motion.Timed(cfg.duration, curve.EaseOutCubic.Easing())
	sweep := ui.NewAnimated(1, anim)

	fire := func() {
		if ctx != nil && ctx.Preferences().ReduceMotion {
			return
		}
		sweep.Jump(0)
		sweep.Stop()
		sweep.Animate(1, anim)
	}

	root := ui.Box()
	if cfg.onHover {
		root.OnHover(func(hovered bool) {
			if hovered {
				fire()
			}
		})
	}
	if cfg.trigger != nil {
		first := true
		ui.Watch(cfg.trigger, func(_, _ int) {
			if first {
				first = false
				return
			}
			fire()
		})
	}

	root.Children(func() {
		if build != nil {
			build()
		}
		overlay := ui.Box().
			IgnoreInput(true).
			AccessHidden(true).
			Style(
				sty.Position(sty.Absolute),
				sty.Top(0), sty.Right(0), sty.Bottom(0), sty.Left(0),
			)
		ui.Effect(func() {
			sweep.Get()
			overlay.Repaint()
		})
		overlay.Draw(func(p *ui.Painter, box ui.Rect) {
			if box.W <= 0 || box.H <= 0 || p.Preferences().ReduceMotion {
				return
			}
			t := sweep.Peek()
			if t <= 0.001 || t >= 0.999 {
				return
			}
			peak := cfg.opacity
			if !cfg.hasOpacity {
				if theme.FromUI(p.Theme()).Dark {
					peak = 0.18
				} else {
					peak = 0.34
				}
			}
			env := float32(math.Sin(math.Pi * float64(motion.Clamp01(t))))
			alpha := peak * env
			if alpha <= 0.003 {
				return
			}
			col := cfg.color
			if cfg.hasColor {
				col = p.Theme().Resolve(col)
			}
			stops := glareStops(t, cfg.band, col, alpha)
			rad := min(cfg.radius, min(box.W, box.H)/2)
			corner.Clip(p, box, corner.Uniform(rad), func() {
				p.FillGradient(box, ui.LinearGradient{
					Angle: cfg.angle,
					Stops: stops,
				}, 0)
			})
		})
	})

	return root
}

// glareStops builds gradient stops for a soft diagonal sheen band sliding
// across [0, 1] as progress advances from 0 to 1.
func glareStops(progress, band float32, col sty.Color, peak float32) []ui.GradientStop {
	half := band * 0.5
	center := -half + (1+band)*progress
	lo := motion.Clamp01(center - half)
	mid := motion.Clamp01(center)
	hi := motion.Clamp01(center + half)
	return []ui.GradientStop{
		{Color: sty.Transparent, At: lo},
		{Color: col.Alpha(peak * 0.45), At: lo + (mid-lo)*0.55},
		{Color: col.Alpha(peak), At: mid},
		{Color: col.Alpha(peak * 0.45), At: mid + (hi-mid)*0.45},
		{Color: sty.Transparent, At: hi},
	}
}
