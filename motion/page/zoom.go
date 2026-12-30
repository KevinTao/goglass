package page

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/motion/gesture"
)

// ZoomNamespace scopes Match/Fly identities for ZoomRoute so hero transitions
// in independent containers never collide.
type ZoomNamespace struct {
	id *byte // unique pointer identity per namespace
}

type zoomKey struct {
	ns *byte
	id any
}

// NewZoomNamespace creates a unique namespace for pairing Source and
// Destination hero elements.
func NewZoomNamespace() *ZoomNamespace {
	return &ZoomNamespace{id: new(byte)}
}

// ZoomMatchOption configures Source and Destination hero style attributes.
type ZoomMatchOption interface{ applyZoomMatch(*zoomMatchConfig) }

type zoomMatchOptionFunc func(*zoomMatchConfig)

func (f zoomMatchOptionFunc) applyZoomMatch(c *zoomMatchConfig) { f(c) }

type zoomMatchConfig struct {
	anim         ui.Animation
	scaleContent bool
	fly          bool
}

// ZoomMatchAnimation sets the spring used to fly the matched hero element
// (default motion.Snappy).
func ZoomMatchAnimation(a ui.Animation) ZoomMatchOption {
	return zoomMatchOptionFunc(func(c *zoomMatchConfig) { c.anim = a })
}

// ZoomMatchScaleContent controls whether the hero scales its laid-out content
// smoothly instead of re-laying out text every frame (default true).
func ZoomMatchScaleContent(scale bool) ZoomMatchOption {
	return zoomMatchOptionFunc(func(c *zoomMatchConfig) { c.scaleContent = scale })
}

// ZoomMatchFly controls whether the incoming hero cross-fades over the outgoing
// hero in flight like Keynote Magic Move (default true).
func ZoomMatchFly(fly bool) ZoomMatchOption {
	return zoomMatchOptionFunc(func(c *zoomMatchConfig) { c.fly = fly })
}

func (ns *ZoomNamespace) matchAttr(id any, opts ...ZoomMatchOption) sty.Attr {
	cfg := zoomMatchConfig{
		anim:         motion.Snappy,
		scaleContent: true,
		fly:          true,
	}
	for _, o := range opts {
		if o != nil {
			o.applyZoomMatch(&cfg)
		}
	}
	return ui.Animate(&ui.Transition{
		Animation:    cfg.anim,
		Match:        zoomKey{ns: ns.id, id: id},
		Fly:          cfg.fly,
		ScaleContent: cfg.scaleContent,
		Colors:       true,
		Opacity:      true,
		Radius:       true,
		Shadow:       true,
		Pose:         true,
	})
}

// Source returns a mygo style attribute marking an element as the hero source
// for id within ns. Attach it to any card, thumbnail, or button in the grid.
func (ns *ZoomNamespace) Source(id any, opts ...ZoomMatchOption) sty.Attr {
	return ns.matchAttr(id, opts...)
}

// Destination returns a mygo style attribute marking an element as the hero
// destination for id within ns. Attach it to the expanded container in the
// detail view.
func (ns *ZoomNamespace) Destination(id any, opts ...ZoomMatchOption) sty.Attr {
	return ns.matchAttr(id, opts...)
}

// ZoomRouteOption configures ZoomRoute.
type ZoomRouteOption interface{ applyZoomRoute(*zoomRouteConfig) }

type zoomRouteOptionFunc func(*zoomRouteConfig)

func (f zoomRouteOptionFunc) applyZoomRoute(c *zoomRouteConfig) { f(c) }

type zoomRouteConfig struct {
	dismissOnEscape bool
	dragDismiss     bool
	dragThreshold   float32
}

// ZoomDismissOnEscape controls whether pressing Escape returns to the source
// view when a detail route is open (default true).
func ZoomDismissOnEscape(enabled bool) ZoomRouteOption {
	return zoomRouteOptionFunc(func(c *zoomRouteConfig) { c.dismissOnEscape = enabled })
}

// ZoomDragDismiss enables downward drag-to-dismiss on the detail view with
// live scale-down feedback and velocity projection (default true).
func ZoomDragDismiss(enabled bool) ZoomRouteOption {
	return zoomRouteOptionFunc(func(c *zoomRouteConfig) { c.dragDismiss = enabled })
}

// ZoomDragThreshold sets the downward drag distance in DIPs required to dismiss
// when released without fling velocity (default 90).
func ZoomDragThreshold(dips float32) ZoomRouteOption {
	return zoomRouteOptionFunc(func(c *zoomRouteConfig) {
		if dips > 10 {
			c.dragThreshold = dips
		}
	})
}

// ZoomRoute coordinates a source-to-detail hero zoom transition powered by
// mygo/ui's Match and Fly compositor primitives.
//
// When selected equals zero, source(ns) is rendered. When selected holds any
// other key k, detail(k, ns) is rendered and any element styled with
// ns.Destination(k) flies smoothly from the matching ns.Source(k) box (and
// flies back when selected returns to zero).
//
// When Escape or downward drag dismissal triggers, ZoomRoute writes zero back
// to selected.
func ZoomRoute[K comparable](
	selected *ui.Signal[K],
	zero K,
	source func(ns *ZoomNamespace),
	detail func(id K, ns *ZoomNamespace),
	opts ...ZoomRouteOption,
) ui.Element {
	cfg := zoomRouteConfig{
		dismissOnEscape: true,
		dragDismiss:     true,
		dragThreshold:   90,
	}
	for _, o := range opts {
		if o != nil {
			o.applyZoomRoute(&cfg)
		}
	}

	ns := NewZoomNamespace()
	ctx := ui.Current()
	root := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip))
	if selected == nil {
		return root
	}

	if cfg.dismissOnEscape {
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && selected.Peek() != zero {
				selected.Set(zero)
				return true
			}
			return false
		})
	}

	root.Children(func() {
		ui.DynamicOn(selected.Get, func(cur K) {
			if cur == zero {
				if source != nil {
					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
						source(ns)
					})
				}
				return
			}
			if detail == nil {
				return
			}
			dragY := ui.NewAnimated(0, motion.Snappy)
			wrap := ui.Box().Style(
				sty.Width(sty.Fill),
				sty.Height(sty.Fill),
				sty.Dynamic(func() sty.Attr {
					dy := dragY.Get()
					if dy <= 0.5 || (ctx != nil && ctx.Preferences().ReduceMotion) {
						return sty.Attr{}
					}
					p := motion.Clamp01(dy / max(float32(1), cfg.dragThreshold*2))
					return sty.Of(
						sty.Y(dy),
						sty.Scale(1-0.14*p),
					)
				}),
			)
			if cfg.dismissOnEscape {
				wrap.TabStop(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
			}
			if cfg.dragDismiss {
				var arming, dragging bool
				var startY float32
				var vt gesture.VelocityTracker
				wrap.OnPointer(func(e ui.PointerEvent) {
					switch e.Kind {
					case ui.PointerPress:
						if e.Button != 0 {
							return
						}
						arming = true
						dragging = false
						startY = e.Window.Y
						vt.Reset(e.Window, ctx.Now())
					case ui.PointerMove:
						if !arming {
							return
						}
						dy := e.Window.Y - startY
						if !dragging {
							if dy < 8 {
								return
							}
							dragging = true
							dragY.Stop()
						}
						vt.Add(e.Window, ctx.Now())
						dragY.Jump(motion.RubberBand(max(0, dy), cfg.dragThreshold*1.8, motion.DefaultRubberCoeff))
					case ui.PointerRelease, ui.PointerCancel:
						if !arming {
							return
						}
						arming = false
						if !dragging {
							return
						}
						dragging = false
						if e.Kind == ui.PointerCancel {
							dragY.Stop()
							dragY.Animate(0, motion.Snappy)
							return
						}
						// The threshold describes finger travel, not the damped
						// visual offset. Project in the same units as the velocity.
						_, vy := vt.Release(e.Window, ctx.Now())
						projected := motion.Project(e.Window.Y-startY, vy, motion.DecelFast)
						if projected >= cfg.dragThreshold {
							dragY.Jump(0)
							selected.Set(zero)
						} else {
							dragY.Animate(0, motion.Snappy)
						}
					}
				})
			}
			wrap.Children(func() { detail(cur, ns) })
		})
	})

	return root
}
