package page

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/motion/gesture"
	"github.com/kevintao/goglass/theme"
)

// SheetOption configures Sheet.
type SheetOption interface{ applySheet(*sheetConfig) }

type sheetOptionFunc func(*sheetConfig)

func (f sheetOptionFunc) applySheet(c *sheetConfig) { f(c) }

type sheetConfig struct {
	detents       []float32
	initialDetent int
	detentSig     *ui.Signal[int]
	stackScale    float32
	stackOffsetY  float32
	stackRadius   float32
	scrimMax      float32
	dismissible   bool
	anim          ui.Animation
	cornerRadius  float32
	onDetent      func(int)
}

// SheetDetents sets the available sheet heights as normalized fractions of the
// container height in (0, 1] (default [0.50, 0.92]). Values are clamped and
// sorted ascending.
func SheetDetents(fractions ...float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) {
		var clean []float32
		for _, f := range fractions {
			if f > 0 {
				clean = append(clean, min(1, f))
			}
		}
		if len(clean) > 0 {
			slices.Sort(clean)
			c.detents = slices.Compact(clean)
		}
	})
}

// SheetInitialDetent sets which detent index the sheet opens to initially
// (default 0).
func SheetInitialDetent(index int) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.initialDetent = index })
}

// SheetDetentSignal binds an external reactive signal to the active detent
// index so callers can both observe and programmatically change detents.
func SheetDetentSignal(sig *ui.Signal[int]) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.detentSig = sig })
}

// SheetStackScale sets the background view's scale at the tallest detent
// (default 0.92). Set to 1.0 to disable background scaling.
func SheetStackScale(scale float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) {
		if scale > 0.5 && scale <= 1.0 {
			c.stackScale = scale
		}
	})
}

// SheetStackOffsetY sets the background view's downward shift in DIPs at the
// tallest detent (default 10).
func SheetStackOffsetY(dips float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.stackOffsetY = max(0, dips) })
}

// SheetStackRadius sets the background view's corner radius in DIPs at the
// tallest detent (default 14).
func SheetStackRadius(dips float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.stackRadius = max(0, dips) })
}

// SheetScrim sets the maximum dimming scrim opacity behind the sheet (default 0.28).
func SheetScrim(opacity float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.scrimMax = motion.Clamp01(opacity) })
}

// SheetDismissible controls whether tapping the scrim, dragging down past the
// lowest detent, or pressing Escape closes the sheet (default true).
func SheetDismissible(dismissible bool) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.dismissible = dismissible })
}

// SheetAnimation sets the spring used for opening, closing, and detent snapping
// (default motion.Slide).
func SheetAnimation(a ui.Animation) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.anim = a })
}

// SheetCornerRadius sets the top corner radius of the sheet panel in DIPs
// (default 20).
func SheetCornerRadius(dips float32) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.cornerRadius = max(0, dips) })
}

// SheetOnDetentChange invokes fn whenever the active detent index changes.
func SheetOnDetentChange(fn func(int)) SheetOption {
	return sheetOptionFunc(func(c *sheetConfig) { c.onDetent = fn })
}

// Sheet presents an iOS-style multi-detent modal sheet over background, with
// interactive drag-to-snap velocity projection, rubber-banding past the tallest
// detent, and stacked background card depth scaling.
//
// When open is non-nil, Sheet writes false back to open upon interactive
// dismissal (scrim click, Escape key, or downward fling).
func Sheet(open *ui.Signal[bool], background func(), content func(), opts ...SheetOption) ui.Element {
	cfg := sheetConfig{
		detents:      []float32{0.50, 0.92},
		stackScale:   0.92,
		stackOffsetY: 10,
		stackRadius:  14,
		scrimMax:     0.28,
		dismissible:  true,
		anim:         motion.Slide,
		cornerRadius: 20,
	}
	for _, o := range opts {
		if o != nil {
			o.applySheet(&cfg)
		}
	}

	clampDetent := func(idx int) int {
		if idx < 0 {
			return 0
		}
		if idx >= len(cfg.detents) {
			return len(cfg.detents) - 1
		}
		return idx
	}

	detentSig := cfg.detentSig
	if detentSig == nil {
		detentSig = ui.NewSignal(clampDetent(cfg.initialDetent))
	}

	maxDetent := cfg.detents[len(cfg.detents)-1]
	isOpen := func() bool {
		if open == nil {
			return false
		}
		return open.Get()
	}

	initFrac := float32(0)
	if ui.Untrack(isOpen) {
		initFrac = cfg.detents[clampDetent(detentSig.Peek())]
	}

	frac := ui.NewAnimated(initFrac, cfg.anim)
	dragging := ui.NewSignal(false)
	ctx := ui.Current()

	// Synchronize programmatic open/close changes.
	firstOpen := true
	ui.Watch(isOpen, func(on, _ bool) {
		if firstOpen {
			firstOpen = false
			return
		}
		dragging.Set(false)
		if on {
			idx := clampDetent(detentSig.Peek())
			frac.Animate(cfg.detents[idx], cfg.anim)
		} else if frac.Target() != 0 {
			frac.Animate(0, cfg.anim)
		}
	})

	// Synchronize programmatic detent index changes while open.
	firstDetent := true
	ui.Watch(func() int { return clampDetent(detentSig.Get()) }, func(idx, _ int) {
		if firstDetent {
			firstDetent = false
			return
		}
		if !ui.Untrack(isOpen) {
			return
		}
		dragging.Set(false)
		// A gesture has already started the spring with its release velocity.
		if frac.Target() != cfg.detents[idx] {
			frac.Animate(cfg.detents[idx], cfg.anim)
		}
		if cfg.onDetent != nil {
			cfg.onDetent(idx)
		}
	})

	root := ui.Box().Style(
		sty.Width(sty.Fill),
		sty.Height(sty.Fill),
		sty.Overflow(sty.Clip),
		sty.Background(func() sty.Color { return theme.Resolve(ctx).Background }),
	)
	if cfg.dismissible && open != nil {
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && open.Peek() {
				open.Set(false)
				return true
			}
			return false
		})
	}

	size := root.Size()
	height := func() float32 {
		if h := size.Get().Height; h > 0 {
			return h
		}
		return 520
	}

	visible := func() bool {
		return isOpen() || dragging.Get() || !frac.Settled() || frac.Get() > 0.001
	}

	root.Children(func() {
		// Background layer with stacked-card depth scale.
		if background != nil {
			bgInert := func() bool { return isOpen() }
			bg := ui.Box().
				IgnoreInput(bgInert).
				Disabled(bgInert).
				DimDisabled(false).
				AccessHidden(bgInert).
				Style(
					sty.Width(sty.Fill),
					sty.Height(sty.Fill),
					sty.Overflow(sty.Clip),
					sty.Dynamic(func() sty.Attr {
						f := frac.Get()
						if f <= 0.001 {
							return sty.Attr{}
						}
						if ctx != nil && ctx.Preferences().ReduceMotion {
							return sty.Attr{}
						}
						depth := motion.Clamp01(f / max(float32(0.01), maxDetent))
						sc := 1 - (1-cfg.stackScale)*depth
						oy := cfg.stackOffsetY * depth
						rad := cfg.stackRadius * depth
						return sty.Of(
							sty.Origin(0.5, 0),
							sty.Scale(sc),
							sty.Y(oy),
							sty.Radius(rad),
						)
					}),
				)
			bg.Children(background)
		}

		// Dimming scrim + Sheet panel mounted only while open or animating.
		ui.Show(visible, func() {
			if cfg.scrimMax > 0 {
				scrim := ui.Box().AccessHidden(true).Style(
					sty.Position(sty.Absolute),
					sty.Insets(0),
					sty.Background(sty.RGB(0, 0, 0)),
					sty.Opacity(func() float32 {
						depth := motion.Clamp01(frac.Get() / max(float32(0.01), maxDetent))
						return cfg.scrimMax * depth
					}),
				)
				if cfg.dismissible && open != nil {
					scrim.OnPointer(func(e ui.PointerEvent) {
						if e.Kind == ui.PointerPress && e.Button == 0 {
							open.Set(false)
						}
					})
				}
			}

			// Sheet surface panel anchored to bottom of container.
			panelBg := func() sty.Color {
				color := theme.Resolve(ctx).Popover
				color.A = 255 // Keep the background controls from bleeding through the panel.
				return color
			}
			grabberColor := func() sty.Color { return theme.Resolve(ctx).MutedText }

			inactive := func() bool { return !isOpen() }
			panel := ui.Column().IgnoreInput(inactive).Disabled(inactive).
				DimDisabled(false).AccessHidden(inactive).Style(
				sty.Position(sty.Absolute),
				sty.Left(0),
				sty.Right(0),
				sty.Bottom(0),
				sty.Width(sty.Fill),
				sty.Height(sty.Percent(100*maxDetent)),
				sty.Background(panelBg),
				sty.Radius(cfg.cornerRadius),
				sty.Overflow(sty.Clip),
				sty.Dynamic(func() sty.Attr {
					// Animated already snaps under ReduceMotion. The translation
					// still determines the selected detent's resting position.
					return sty.TranslatePercent(0, 100*(1-frac.Get()/maxDetent))
				}),
			)

			if cfg.dismissible {
				// Route Escape into the sheet even when its launcher is outside
				// the container. Respect controls that autofocus in content.
				panel.TabStop(false).AutoFocus(ui.FocusOptions{PreventScroll: true})
			}

			// Interactive drag handle header.
			var startWinY, startFrac float32
			var vt gesture.VelocityTracker

			panel.Children(func() {
				handle := ui.Row().
					Style(
						sty.Width(sty.Fill),
						sty.Height(28),
						sty.Shrink(0),
						sty.Align(sty.Center),
						sty.Justify(sty.Center),
					)
				handle.OnPointer(func(e ui.PointerEvent) {
					switch e.Kind {
					case ui.PointerPress:
						if e.Button != 0 {
							return
						}
						dragging.Set(true)
						frac.Stop()
						startWinY = e.Window.Y
						startFrac = frac.Peek()
						vt.Reset(e.Window, ctx.Now())
					case ui.PointerMove:
						if !dragging.Peek() {
							return
						}
						vt.Add(e.Window, ctx.Now())
						h := max(float32(1), ui.Untrack(height))
						raw := startFrac - (e.Window.Y-startWinY)/h
						minBound := float32(0)
						if !cfg.dismissible {
							minBound = cfg.detents[0]
						}
						clamped := motion.ClampRubber(raw, minBound, maxDetent, 0.14, motion.DefaultRubberCoeff)
						frac.Jump(clamped)
					case ui.PointerRelease, ui.PointerCancel:
						if !dragging.Peek() {
							return
						}
						dragging.Set(false)
						if e.Kind == ui.PointerCancel {
							frac.Stop()
							frac.Animate(cfg.detents[clampDetent(detentSig.Peek())], cfg.anim)
							return
						}
						_, vy := vt.Release(e.Window, ctx.Now())
						h := max(float32(1), ui.Untrack(height))
						velFrac := -vy / h

						stops := cfg.detents
						offset := 0
						if cfg.dismissible {
							stops = append([]float32{0}, cfg.detents...)
							offset = 1
						}
						idx, target := motion.NearestDetent(frac.Peek(), velFrac, stops, motion.DecelFast)
						anim := cfg.anim
						if velFrac == 0 {
							frac.Stop()
						} else if anim.Duration == 0 {
							anim.Spring.Velocity = velFrac
						}
						if cfg.dismissible && idx == 0 {
							frac.Animate(0, anim)
							if open != nil {
								open.Set(false)
							}
							return
						}
						detentIdx := clampDetent(idx - offset)
						frac.Animate(target, anim)
						detentSig.Set(detentIdx)
					}
				})
				handle.Children(func() {
					ui.Box().IgnoreInput(true).Style(
						sty.Width(36),
						sty.Height(4),
						sty.Radius(2),
						sty.Background(grabberColor),
						sty.Opacity(0.45),
					)
				})

				if content != nil {
					ui.Column().Style(sty.Width(sty.Fill), sty.Grow(1), sty.Padding(8, 16)).Children(content)
				}
			})
		})
	})

	return root
}
