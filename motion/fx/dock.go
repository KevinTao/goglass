package fx

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/theme"
)

// DockItem describes a single interactive icon slot in Dock.
type DockItem struct {
	Label   string
	Icon    *ui.SVG
	Color   sty.Color
	Build   func()
	OnClick func()
}

// DockOption configures Dock.
type DockOption interface{ applyDock(*dockConfig) }

type dockOptionFunc func(*dockConfig)

func (f dockOptionFunc) applyDock(c *dockConfig) { f(c) }

type dockConfig struct {
	iconSize      float32
	magnification float32
	distance      float32
	gap           float32
	radius        float32
	lens          bool
	disableMag    bool
}

// DockIconSize sets the resting icon tile size in DIPs (default 40).
func DockIconSize(dips float32) DockOption {
	return dockOptionFunc(func(c *dockConfig) {
		if dips > 0 {
			c.iconSize = dips
		}
	})
}

// DockMagnification sets the peak magnified tile size in DIPs when the pointer
// hovers directly over an item (default 62).
func DockMagnification(dips float32) DockOption {
	return dockOptionFunc(func(c *dockConfig) {
		if dips > 0 {
			c.magnification = dips
		}
	})
}

// DockDistance sets the horizontal pointer influence radius in DIPs
// (default 132).
func DockDistance(dips float32) DockOption {
	return dockOptionFunc(func(c *dockConfig) {
		if dips > 0 {
			c.distance = dips
		}
	})
}

// DockGap sets the horizontal spacing between dock tiles in DIPs (default 8).
func DockGap(dips float32) DockOption {
	return dockOptionFunc(func(c *dockConfig) { c.gap = max(0, dips) })
}

// DockRadius sets the outer glass tray corner radius in DIPs (default 20).
func DockRadius(r float32) DockOption {
	return dockOptionFunc(func(c *dockConfig) { c.radius = max(0, r) })
}

// DockLens enables or disables the Liquid Glass Lens tray material
// (default true).
func DockLens(enable bool) DockOption {
	return dockOptionFunc(func(c *dockConfig) { c.lens = enable })
}

// DockDisableMagnification keeps all icons at their resting size.
func DockDisableMagnification(disable bool) DockOption {
	return dockOptionFunc(func(c *dockConfig) { c.disableMag = disable })
}

// Dock builds a desktop dock tray with pointer-distance-driven continuous
// spring magnification, inspired by macOS Dock. Icons smoothly scale along a
// cosine proximity field as the pointer glides across the tray and settle back
// cleanly on leave. Under ReduceMotion magnification is disabled while
// preserving focus and click targets.
func Dock(items []DockItem, opts ...DockOption) ui.Element {
	cfg := dockConfig{
		iconSize:      40,
		magnification: 62,
		distance:      132,
		gap:           8,
		radius:        20,
		lens:          true,
	}
	for _, o := range opts {
		if o != nil {
			o.applyDock(&cfg)
		}
	}
	if cfg.magnification < cfg.iconSize {
		cfg.magnification = cfg.iconSize
	}

	c := ui.Current()
	readTheme := theme.Track(c)

	n := len(items)
	const padX = float32(10)
	const padY = float32(8)
	magAnim := motion.Spring(170*time.Millisecond, 0.14)

	sizes := make([]*ui.Animated, n)
	for i := range sizes {
		sizes[i] = ui.NewAnimated(cfg.iconSize, magAnim)
	}

	updateTargets := func(mouseX float32, active bool) {
		reduce := c != nil && c.Preferences().ReduceMotion
		for i := range sizes {
			target := cfg.iconSize
			if active && !cfg.disableMag && !reduce {
				center := padX + float32(i)*(cfg.iconSize+cfg.gap) + cfg.iconSize*0.5
				dist := float32(math.Abs(float64(mouseX - center)))
				if dist < cfg.distance {
					w := 0.5 * (1 + float32(math.Cos(math.Pi*float64(dist/cfg.distance))))
					target = cfg.iconSize + (cfg.magnification-cfg.iconSize)*w
				}
			}
			if reduce {
				sizes[i].Jump(target)
			} else {
				sizes[i].Animate(target, magAnim)
			}
		}
	}

	// Reserve headroom above the resting tray so magnified icons grow upward
	// without shifting surrounding page layout.
	headroom := max(0, cfg.magnification-cfg.iconSize)
	shell := ui.Box().Style(
		sty.PaddingTop(headroom),
		sty.Align(sty.End),
	)

	shell.Children(func() {
		tray := ui.Row().Style(
			sty.Align(sty.End),
			sty.Gap(cfg.gap),
			sty.Padding(padY, padX),
			sty.Height(cfg.iconSize+padY*2),
			sty.Radius(cfg.radius),
			sty.Dynamic(func() sty.Attr {
				t := readTheme()
				if cfg.lens && (c == nil || !c.Preferences().ReduceTransparency) {
					return sty.Shadow(
						sty.BoxShadow{Y: 6, Blur: 18, Color: t.Shade},
						sty.BoxShadow{Y: 1, Blur: 3, Color: t.Contact},
					)
				}
				return sty.Of(
					sty.Background(t.Card),
					sty.BorderWidth(t.Hairline),
					sty.BorderColor(t.Edge),
					sty.Shadow(sty.BoxShadow{Y: 4, Blur: 12, Color: t.Shade}),
				)
			}),
		)

		ui.Effect(func() {
			readTheme()
			if cfg.lens && (c == nil || !c.Preferences().ReduceTransparency) {
				tray.Material(liquid.Material{
					Style:      liquid.Regular,
					Refraction: 16,
					Bezel:      12,
					Specular:   true,
				})
			} else {
				tray.Material(nil)
			}
		})

		tray.OnHover(func(hovered bool) {
			if !hovered {
				updateTargets(0, false)
			}
		})
		tray.OnPointerMove(func(x, _ float32) {
			updateTargets(x, true)
		})

		tray.Children(func() {
			for i, item := range items {
				it := item
				sz := sizes[i]
				btn := ui.ButtonBase().Label(it.Label).Style(
					sty.Align(sty.Center),
					sty.Justify(sty.Center),
					sty.Shrink(0),
					sty.Dynamic(func() sty.Attr {
						s := sz.Get()
						t := readTheme()
						bg := t.Accent
						if it.Color.A > 0 {
							bg = it.Color
						}
						return sty.Of(
							sty.Width(s),
							sty.Height(s),
							sty.Radius(s*0.28),
							sty.Background(bg),
							sty.BorderWidth(t.Hairline),
							sty.BorderColor(t.Rim),
							sty.Shadow(sty.BoxShadow{Y: 2, Blur: 6, Color: t.Contact}),
						)
					}),
				)
				if it.OnClick != nil {
					btn.OnClick(it.OnClick)
				}
				btn.Children(func() {
					if it.Build != nil {
						it.Build()
					} else if it.Icon != nil {
						ui.Icon(it.Icon).Style(sty.Dynamic(func() sty.Attr {
							s := sz.Get() * 0.52
							iconCol := readTheme().Foreground
							if it.Color.A > 0 {
								iconCol = sty.RGB(255, 255, 255)
							}
							return sty.Of(sty.Width(s), sty.Height(s), sty.TextColor(iconCol))
						}))
					} else {
						lbl := it.Label
						if len(lbl) > 2 {
							lbl = lbl[:2]
						}
						ui.Text(lbl).Style(sty.Dynamic(func() sty.Attr {
							return sty.Of(sty.FontSize(sz.Get()*0.34), sty.FontWeight(600), sty.TextColor(readTheme().Foreground))
						}))
					}
				})
			}
		})
	})

	return shell
}
