// Package page provides iOS and Liquid Glass page-level navigation and
// presentation containers built on goglass/motion and goglass/motion/gesture:
//
//   - NavigationStack: parallax push/pop stack with interactive edge-swipe back
//   - Sheet: multi-detent modal sheet with velocity projection and stacked
//     background card scaling
package page

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/motion/gesture"
)

type stackEntry[R comparable] struct {
	id      uint64
	route   R
	root    bool
	popping bool
}

// StackController manages the navigation route stack for NavigationStack.
type StackController[R comparable] struct {
	// Stable pointers keep the page and its scrubber mounted through pop.
	entries []*stackEntry[R]
	nextID  uint64
	ver     *ui.Signal[uint64]
}

// NewStack creates a StackController initialized with root as the base route.
func NewStack[R comparable](root R) *StackController[R] {
	return &StackController[R]{
		entries: []*stackEntry[R]{{id: 1, route: root, root: true}},
		nextID:  1,
		ver:     ui.NewSignal(uint64(0)),
	}
}

func (c *StackController[R]) bump() {
	c.ver.Set(c.ver.Peek() + 1)
}

func (c *StackController[R]) snapshot() []*stackEntry[R] {
	c.ver.Get()
	return c.entries
}

// Push pushes a new route onto the navigation stack.
func (c *StackController[R]) Push(route R) {
	c.nextID++
	c.entries = append(c.entries, &stackEntry[R]{
		id:    c.nextID,
		route: route,
	})
	c.bump()
}

// Pop pops the topmost active route if the stack has more than one active
// route. Returns true if a pop was initiated.
func (c *StackController[R]) Pop() bool {
	active := 0
	lastIdx := -1
	for i, e := range c.entries {
		if !e.popping {
			active++
			lastIdx = i
		}
	}
	if active <= 1 || lastIdx <= 0 {
		return false
	}
	c.entries[lastIdx].popping = true
	c.bump()
	return true
}

// PopToRoot pops every active route above the root route.
func (c *StackController[R]) PopToRoot() {
	changed := false
	for _, e := range c.entries[1:] {
		if !e.popping {
			e.popping = true
			changed = true
		}
	}
	if changed {
		c.bump()
	}
}

// Depth returns the number of active routes reactively (at least 1).
func (c *StackController[R]) Depth() int {
	n := 0
	for _, e := range c.snapshot() {
		if !e.popping {
			n++
		}
	}
	return n
}

// CanPop reports reactively whether Pop will pop a route.
func (c *StackController[R]) CanPop() bool {
	return c.Depth() > 1
}

// Top returns the topmost active route reactively.
func (c *StackController[R]) Top() R {
	all := c.snapshot()
	for i := len(all) - 1; i >= 0; i-- {
		if !all[i].popping {
			return all[i].route
		}
	}
	var zero R
	return zero
}

func (c *StackController[R]) markPopping(id uint64) {
	for i := range c.entries {
		if c.entries[i].id == id && !c.entries[i].root && !c.entries[i].popping {
			c.entries[i].popping = true
			c.bump()
			return
		}
	}
}

func (c *StackController[R]) removeEntry(id uint64) {
	for i, e := range c.entries {
		if e.id == id {
			c.entries = slices.Delete(c.entries, i, i+1)
			c.bump()
			return
		}
	}
}

// NavOption configures NavigationStack.
type NavOption interface{ applyNav(*navConfig) }

type navOptionFunc func(*navConfig)

func (f navOptionFunc) applyNav(c *navConfig) { f(c) }

type navConfig struct {
	pushAnim  ui.Animation
	popAnim   ui.Animation
	parallax  float32
	scrimMax  float32
	edgeSwipe bool
	edgeWidth float32
}

// NavPushAnimation sets the spring used when pushing a page (default motion.Smooth).
func NavPushAnimation(a ui.Animation) NavOption {
	return navOptionFunc(func(c *navConfig) { c.pushAnim = a })
}

// NavPopAnimation sets the spring used when popping a page (default motion.Snappy).
func NavPopAnimation(a ui.Animation) NavOption {
	return navOptionFunc(func(c *navConfig) { c.popAnim = a })
}

// NavParallax sets the underlying page's parallax shift fraction (0..0.5, default 0.30).
func NavParallax(fraction float32) NavOption {
	return navOptionFunc(func(c *navConfig) { c.parallax = min(0.5, max(0, fraction)) })
}

// NavScrim sets the maximum dimming scrim opacity on the underlying page (default 0.14).
func NavScrim(opacity float32) NavOption {
	return navOptionFunc(func(c *navConfig) { c.scrimMax = motion.Clamp01(opacity) })
}

// NavEdgeSwipe enables or disables interactive leading-edge swipe-to-pop (default true).
func NavEdgeSwipe(enabled bool) NavOption {
	return navOptionFunc(func(c *navConfig) { c.edgeSwipe = enabled })
}

// NavEdgeWidth sets the leading-edge activation zone width in DIPs (default 28).
func NavEdgeWidth(dips float32) NavOption {
	return navOptionFunc(func(c *navConfig) {
		if dips > 0 {
			c.edgeWidth = dips
		}
	})
}

// NavigationStack renders a stack of routes with iOS-style parallax push/pop
// transitions, darkening scrim on the covered page, and interactive leading-edge
// swipe-to-pop driven by gesture.Scrubber. Under ReduceMotion, horizontal slide
// and parallax degrade to an in-place cross-fade.
func NavigationStack[R comparable](ctrl *StackController[R], render func(R), opts ...NavOption) ui.Element {
	cfg := navConfig{
		pushAnim:  motion.Smooth,
		popAnim:   motion.Snappy,
		parallax:  0.30,
		scrimMax:  0.14,
		edgeSwipe: true,
		edgeWidth: 28,
	}
	for _, o := range opts {
		if o != nil {
			o.applyNav(&cfg)
		}
	}

	ctx := ui.Current()
	root := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Overflow(sty.Clip))
	if ctrl == nil || render == nil {
		return root
	}

	size := root.Size()
	width := func() float32 {
		if w := size.Get().Width; w > 0 {
			return w
		}
		return 360
	}

	// Track live scrubbers by entry ID so underlying pages can compute parallax
	// directly from the page immediately above them.
	scrubbers := map[uint64]*gesture.Scrubber{}

	root.Children(func() {
		ui.For(ctrl.snapshot, func(e *stackEntry[R]) uint64 { return e.id }, func(e *stackEntry[R]) {
			entryID := e.id
			entryRoute := e.route
			isRoot := e.root

			initProg := float32(0)
			if isRoot {
				initProg = 1
			}
			sc := gesture.NewScrubber(
				gesture.InitialProgress(initProg),
				gesture.FinishAnimation(cfg.pushAnim),
				gesture.CancelAnimation(cfg.popAnim),
			)
			scrubbers[entryID] = sc
			ui.OnCleanup(func() {
				delete(scrubbers, entryID)
			})

			if !isRoot {
				sc.Finish(0)
			}

			isPopping := func() bool {
				ctrl.ver.Get()
				return e.popping
			}

			isTopActive := func() bool {
				all := ctrl.snapshot()
				for i := len(all) - 1; i >= 0; i-- {
					if !all[i].popping {
						return all[i].id == entryID
					}
				}
				return false
			}

			// Cover progress of the entry immediately above this one (0 = uncovered, 1 = fully covered).
			coverProgress := func() float32 {
				all := ctrl.snapshot()
				idx := -1
				for i, cur := range all {
					if cur.id == entryID {
						idx = i
						break
					}
				}
				if idx < 0 || idx+1 >= len(all) {
					return 0
				}
				aboveID := all[idx+1].id
				if aboveSc := scrubbers[aboveID]; aboveSc != nil {
					return motion.Clamp01(aboveSc.Progress())
				}
				return 0
			}

			if !isRoot {
				ui.Watch(isPopping, func(pop, _ bool) {
					if pop && (sc.Scrubbing() || sc.Target() != 0) {
						sc.Cancel(0)
					}
				})
				ui.Watch(func() bool {
					return isPopping() && sc.Settled() && sc.Progress() == 0
				}, func(done, _ bool) {
					if done {
						ctx.Post(func() { ctrl.removeEntry(entryID) })
					}
				})
			}

			inactive := func() bool { return !isTopActive() }

			pageBox := ui.Box().
				IgnoreInput(inactive).
				Disabled(inactive).
				DimDisabled(false).
				AccessHidden(inactive).
				Style(
					sty.Position(sty.Absolute),
					sty.Insets(0),
					sty.Width(sty.Fill),
					sty.Height(sty.Fill),
					sty.Overflow(sty.Clip),
					sty.Dynamic(func() sty.Attr {
						reduce := ctx != nil && ctx.Preferences().ReduceMotion
						p := sc.Progress()
						cover := coverProgress()
						if reduce {
							if isRoot {
								return sty.Attr{}
							}
							if sc.Settled() && p >= 0.999 {
								return sty.Attr{}
							}
							return sty.Opacity(motion.Clamp01(p))
						}
						w := width()
						var x float32
						if !isRoot {
							x += w * (1 - p)
						}
						if cover > 0 {
							x -= w * cfg.parallax * cover
						}
						if x == 0 {
							return sty.Attr{}
						}
						return sty.X(x)
					}),
				)

			// Leading-edge interactive swipe-to-pop on non-root pages.
			if !isRoot && cfg.edgeSwipe {
				var arming, scrubbing bool
				var startX, startProgress float32
				var vt gesture.VelocityTracker

				pageBox.OnPointer(func(ev ui.PointerEvent) {
					if ui.Untrack(isPopping) {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 || !ui.Untrack(isTopActive) {
							return
						}
						if ev.X <= cfg.edgeWidth {
							arming = true
							scrubbing = false
							startX = ev.Window.X
							vt.Reset(ev.Window, ctx.Now())
						}
					case ui.PointerMove:
						if !arming {
							return
						}
						dx := ev.Window.X - startX
						if !scrubbing {
							if dx < 6 {
								return
							}
							scrubbing = true
							sc.Begin()
							startProgress = sc.Peek()
						}
						vt.Add(ev.Window, ctx.Now())
						w := max(float32(1), ui.Untrack(width))
						sc.Update(startProgress - dx/w)
					case ui.PointerRelease, ui.PointerCancel:
						if !arming {
							return
						}
						arming = false
						if !scrubbing {
							return
						}
						scrubbing = false
						if ev.Kind == ui.PointerCancel {
							if !ui.Untrack(isPopping) {
								sc.Finish(0)
							}
							return
						}
						vx, _ := vt.Release(ev.Window, ctx.Now())
						w := max(float32(1), ui.Untrack(width))
						// Dragging right (vx > 0) moves progress toward 0 (pop).
						kept := sc.Decide(-vx / w)
						if !kept {
							ctrl.markPopping(entryID)
						}
					}
				})
			}

			pageBox.Children(func() {
				render(entryRoute)

				// Darkening scrim while another page slides over this one.
				ui.Show(func() bool { return coverProgress() > 0.001 && cfg.scrimMax > 0 }, func() {
					ui.Box().IgnoreInput(true).AccessHidden(true).Style(
						sty.Position(sty.Absolute),
						sty.Insets(0),
						sty.Background(sty.RGBA(0, 0, 0, 255)),
						sty.Opacity(func() float32 { return cfg.scrimMax * coverProgress() }),
					)
				})
			})
		})
	})

	return root
}
