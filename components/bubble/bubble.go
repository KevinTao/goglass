// Package bubble draws a floating glass speech-bubble dialog with an integrated
// pointer triangle (beak) that emerges elastically from an anchor element or an
// explicit window coordinate, using the Liquid Popover spring motion model.
//
// Anchored to an element:
//
//	btn := button.New("Info", button.Glass)
//	btn.OnClick(func() { app.tipOpen.Set(!app.tipOpen.Peek()) })
//	bubble.New(btn.Element, app.tipOpen, func() {
//		ui.Text("Your traffic is routed through the selected proxy node.")
//	},
//		bubble.Title("Connection status"),
//		bubble.Top,
//		bubble.Closable(true),
//	)
//
// Or emerging from an explicit window position (x, y):
//
//	bubble.NewAt(app.bubbleOpen, x, y, func() {
//		ui.Text("Anchored right at the clicked point.")
//	}, bubble.Title("Quick note"), bubble.Bottom)
package bubble

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/internal/callout"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Side controls which side of the origin/anchor the bubble appears on.
// Top places the bubble above the origin with its pointer triangle on the
// bottom edge pointing down toward the origin.
type Side int

const (
	Auto Side = iota
	Top
	Bottom
	Left
	Right
)

func (s Side) String() string {
	switch s {
	case Auto:
		return "auto"
	case Top:
		return "top"
	case Bottom:
		return "bottom"
	case Left:
		return "left"
	case Right:
		return "right"
	default:
		return "auto"
	}
}

func (s Side) apply(cfg *config) { cfg.side = s }

func (s Side) toCallout() callout.Side {
	switch s {
	case Top:
		return callout.SideTop
	case Bottom:
		return callout.SideBottom
	case Left:
		return callout.SideLeft
	case Right:
		return callout.SideRight
	default:
		return callout.SideAuto
	}
}

// Align controls cross-axis alignment of the bubble relative to its origin.
type Align int

const (
	AlignCenter Align = iota
	AlignStart
	AlignEnd
)

func (a Align) apply(cfg *config) { cfg.align = a }

func (a Align) toCallout() callout.Align {
	switch a {
	case AlignStart:
		return callout.AlignStart
	case AlignEnd:
		return callout.AlignEnd
	default:
		return callout.AlignCenter
	}
}

// Option configures a bubble dialog before New/NewAt builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets an optional heading at the top of the bubble.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Title[V ui.StringValue](title V) Option {
	fn := values.String(title)
	return optionFunc(func(cfg *config) { cfg.title = fn })
}

// Description sets an optional muted subtitle below the title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
}

// Footer builds an optional action row along the bottom of the bubble.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Closable shows a subtle close button in the top-right corner of the bubble.
func Closable(closable bool) Option {
	return optionFunc(func(cfg *config) { cfg.closable = closable })
}

// Width sets an explicit width for the bubble panel in DIPs (280 by default).
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Width[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.width = fn })
}

// MaxWidth caps the bubble panel's width in DIPs.
func MaxWidth(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.maxWidth = dips
		}
	})
}

// Padding sets the inner padding of the bubble in DIPs (16 by default).
func Padding(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.padding = dips
		}
	})
}

// Gap sets the resting distance between the pointer tip and the origin point
// in DIPs (4 by default).
func Gap(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.gap = dips
		}
	})
}

// ArrowSize sets the base width and protrusion height of the pointer triangle
// in DIPs (20 x 9 by default). Pass (0, 0) to hide the triangle.
func ArrowSize(width, height float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.arrowW = max(0, width)
		cfg.arrowH = max(0, height)
		cfg.hasArrow = true
	})
}

// Radius overrides the resting corner radius of the bubble in DIPs.
func Radius(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.radius = dips
			cfg.hasRadius = true
		}
	})
}

// Tint colors the bubble's glass surface.
func Tint(c sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = c })
}

// Name sets the accessible name of the bubble dialog.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
}

// DismissOnOutside controls whether clicking outside the bubble closes it
// (true by default).
func DismissOnOutside(dismiss bool) Option {
	return optionFunc(func(cfg *config) { cfg.dismissOnOutside = dismiss })
}

// OnDismiss runs fn when the bubble is dismissed via Escape, clicking outside,
// or its close button.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// OpenDuration sets the elastic opening spring duration (460ms by default).
func OpenDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.openDuration = d
		}
	})
}

// CloseDuration sets the closing retraction spring duration (260ms by default).
func CloseDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.closeDuration = d
		}
	})
}

// Bounce sets the opening spring bounce in [0, 0.6] (0.24 by default).
func Bounce(b float64) Option {
	return optionFunc(func(cfg *config) {
		if b < 0 {
			b = 0
		} else if b > 0.6 {
			b = 0.6
		}
		cfg.bounce = b
	})
}

// Skin changes the bubble surface without restarting the opening spring.
// SkinDefault restores the default Lens surface.
func Skin[V theme.SkinValue](skin V) Option {
	read := values.Skin(skin)
	return optionFunc(func(cfg *config) {
		cfg.skin = read
		cfg.hasCustomMat = false
	})
}

// Solid switches between Solid and the default Lens surface.
func Solid[V ui.BoolValue](solid V) Option {
	return Skin(values.BoolSkin(solid, theme.SkinSolid, theme.SkinDefault))
}

// Liquid switches between Liquid and Solid.
func Liquid[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLiquid, theme.SkinSolid))
}

// Lens switches between Lens and Solid.
func Lens[V ui.BoolValue](enabled V) Option {
	return Skin(values.BoolSkin(enabled, theme.SkinLens, theme.SkinSolid))
}

func (cfg config) surface() callout.SurfaceOptions {
	surface := callout.SurfaceOptions{Skin: callout.SkinLens, Tint: cfg.tint, SoftwareLens: cfg.softwareLens, Opacity: 1}
	if cfg.hasCustomMat {
		surface.Skin = callout.SkinCustom
		surface.HasCustomMat = true
		surface.CustomMat = cfg.customMat
	} else if cfg.skin != nil {
		switch cfg.skin() {
		case theme.SkinSolid:
			surface.Skin = callout.SkinSolid
		case theme.SkinLiquid:
			surface.Skin = callout.SkinLiquid
		}
	}
	return surface
}

// LiquidWith draws the bubble with a caller-provided liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = nil
		cfg.customMat = m
		cfg.hasCustomMat = true
	})
}

// SoftwareLens enables the full optical SDF shader on software renderers
// (useful for offline snapshots and visual tests).
func SoftwareLens(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.softwareLens = enable })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// PopupMotion selects the opening/closing animation (popup.LiquidPreset,
// popup.DropPreset, popup.IOSPreset, or a caller-provided popup.CustomMotion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

type config struct {
	policy           face.SurfacePolicy
	popupMotion      popup.Motion
	title            func() string
	description      func() string
	footer           func()
	closable         bool
	side             Side
	align            Align
	width            func() float32
	maxWidth         float32
	padding          float32
	gap              float32
	arrowW           float32
	arrowH           float32
	hasArrow         bool
	radius           float32
	hasRadius        bool
	tint             sty.Color
	name             func() string
	dismissOnOutside bool
	onDismiss        func()
	openDuration     time.Duration
	closeDuration    time.Duration
	bounce           float64
	skin             func() theme.Skin
	customMat        liquid.Material
	hasCustomMat     bool
	softwareLens     bool
}

// Bubble is a built floating speech-bubble dialog element (invalid while fully
// closed).
type Bubble struct {
	ui.Element
	anim *callout.Animation
	pop  *popup.Popup
}

// Progress returns the current spring travel (0 closed, 1 open).
func (b *Bubble) Progress() float32 {
	if b.pop != nil {
		return b.pop.Progress()
	}
	return b.anim.Progress()
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

func defaultConfig() config {
	return config{
		side:             Auto,
		align:            AlignCenter,
		width:            func() float32 { return 280 },
		padding:          16,
		gap:              callout.DefaultGap,
		arrowW:           callout.DefaultArrowW,
		arrowH:           callout.DefaultArrowH,
		dismissOnOutside: true,
		openDuration:     callout.DefaultOpenDuration,
		closeDuration:    callout.DefaultCloseDuration,
		bounce:           callout.DefaultBounce,
		name:             func() string { return "Bubble dialog" },
	}
}

// New shows a floating speech-bubble dialog anchored to anchor while open is
// true, with its pointer triangle aimed at anchor's edge.
func New(anchor ui.Element, open *ui.Signal[bool], content func(), opts ...Option) *Bubble {
	c := ui.Current()

	if open == nil || !anchor.Valid() {
		return &Bubble{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	return buildBubble(c, open, func() ui.Rect { anchor.Size().Get(); return anchor.LayoutBounds() }, anchor, content, cfg)
}

// NewAt shows a floating speech-bubble dialog emerging from an explicit window
// coordinate (x, y) while open is true.
func NewAt(open *ui.Signal[bool], x, y float32, content func(), opts ...Option) *Bubble {
	c := ui.Current()

	if open == nil {
		return &Bubble{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	return buildBubble(c, open, func() ui.Rect { return ui.Rect{X: x, Y: y} }, ui.Element{}, content, cfg)
}
func buildBubble(c *ui.Context, open *ui.Signal[bool], anchor func() ui.Rect, anchorEl ui.Element, content func(), cfg config) *Bubble {
	readTheme := cfg.policy.Track(c, face.FloatingContainer, cfg.hasCustomMat)
	if anchorEl.Valid() && cfg.popupMotion.Valid() {
		return newMorphBubble(anchorEl, open, content, cfg, readTheme)
	}
	targetRadiusFor := func(t theme.Theme) float32 {
		if cfg.hasRadius {
			return cfg.radius
		}
		return t.Radius * 1.3
	}
	arrowW, arrowH := cfg.arrowW, cfg.arrowH
	if !cfg.hasArrow {
		arrowW, arrowH = callout.DefaultArrowW, callout.DefaultArrowH
	}

	openDur, closeDur, bounce := cfg.openDuration, cfg.closeDuration, cfg.bounce
	if cfg.popupMotion.Valid() {
		openDur = cfg.popupMotion.OpenDurationOr(openDur)
		closeDur = cfg.popupMotion.CloseDurationOr(closeDur)
		if sp := cfg.popupMotion.Animation(true).Spring; sp.Duration > 0 {
			bounce = sp.Bounce
		}
	}
	anim := callout.Animate(open, openDur, closeDur, bounce)
	out := &Bubble{anim: anim}
	dismiss := func() {
		if open.Peek() {
			open.Set(false)
			if cfg.onDismiss != nil {
				cfg.onDismiss()
			}
		}
	}
	ui.Show(anim.Visible, func() {
		ui.Overlay(func() {
			canvas := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).IgnoreInput(true)

			panel := cfg.policy.Column(func() bool { return cfg.surface().Skin != callout.SkinSolid || readTheme().Blur > 0 }).Style(sty.Position(sty.Absolute), sty.Padding(cfg.padding), sty.Gap(10), sty.Radius(func() float32 { return targetRadiusFor(readTheme()) }), sty.TextColor(func() sty.Color { return readTheme().Foreground })).
				FocusRing(false).
				Role(ui.RoleDialog)

			if cfg.width != nil {
				panel.Style(sty.Dynamic(func() sty.Attr {
					if w := cfg.width(); w > 0 {
						return sty.Width(w)
					}
					return sty.Attr{}
				}))
			}
			if cfg.maxWidth > 0 {
				panel.Style(sty.MaxWidth(cfg.maxWidth))
			}
			panel.Label(func() string {
				if cfg.title != nil {
					if s := cfg.title(); s != "" {
						return s
					}
				}
				if cfg.name != nil {
					return cfg.name()
				}
				return ""
			})

			out.Element = panel
			ui.OnCleanup(func() { out.Element = ui.Element{} })
			anim.Bind(c, readTheme, panel, canvas, anchor, cfg.side.toCallout(), cfg.align.toCallout(), cfg.gap, arrowW, arrowH, targetRadiusFor, cfg.surface)
			if cfg.popupMotion.Kind == popup.KindCustom && cfg.popupMotion.Custom.Apply != nil {
				ui.Effect(func() {
					cfg.popupMotion.ApplyPanel(panel, anim.Progress(), open.Get())
				})
			}
			panel.Children(func() {
				if cfg.title != nil || cfg.description != nil || cfg.closable {
					ui.Show(func() bool {
						return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "") || cfg.closable
					}, func() {
						ui.Row().Style(sty.Width(sty.Fill), sty.Gap(10), sty.Align(sty.Start)).Children(func() {
							ui.Column().Style(sty.Grow(1), sty.Gap(3)).Children(func() {
								if cfg.title != nil {
									ui.Show(func() bool { return cfg.title() != "" }, func() {
										ui.Text(cfg.title).Style(sty.FontSize(14.5), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
									})
								}
								if cfg.description != nil {
									ui.Show(func() bool { return cfg.description() != "" }, func() {
										ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
									})
								}
							})
							if cfg.closable {
								closeHovered := ui.NewSignal(false)
								closeBtn := ui.ButtonBase().Style(sty.Width(24), sty.Height(24), sty.Radius(12), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).
									FocusRing(false).
									Label("Close").
									OnHover(closeHovered.Set)
								closeBtn.Style(sty.Background(func() sty.Color {
									if closeHovered.Get() {
										return readTheme().Hover
									}
									return sty.Transparent
								}))
								closeBtn.Children(func() {
									ui.Icon(closeIcon).Style(sty.Width(13), sty.Height(13), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
								})
								closeBtn.OnClick(dismiss)
							}
						})
					})
				}

				if content != nil {
					content()
				}

				if cfg.footer != nil {
					ui.Box().Style(sty.Width(sty.Fill), sty.Dynamic(func() sty.Attr {
						t := readTheme()
						return sty.Of(sty.Height(t.Hairline), sty.Background(theme.Solid(t.Foreground, 12)))
					})).AccessHidden(true)
					ui.Row().Style(sty.Width(sty.Fill), sty.Gap(8), sty.Justify(sty.End), sty.Align(sty.Center)).Children(cfg.footer)
				}
			})

			panel.OverlayShortcut(0, ui.KeyEscape, dismiss)
			if cfg.dismissOnOutside {
				panel.OnPressOutside(func() {
					if anchorEl.Valid() && anchorEl.FocusWithin() {
						return
					}
					dismiss()
				})
			}
		})
	})
	return out
}

func newMorphBubble(anchor ui.Element, open *ui.Signal[bool], content func(), cfg config, readTheme func() theme.Theme) *Bubble {
	popPlace := popup.BottomCenter
	switch cfg.side {
	case Top:
		switch cfg.align {
		case AlignStart:
			popPlace = popup.TopStart
		case AlignEnd:
			popPlace = popup.TopEnd
		default:
			popPlace = popup.TopCenter
		}
	case Left:
		if cfg.align == AlignCenter {
			popPlace = popup.LeftCenter
		} else {
			popPlace = popup.LeftStart
		}
	case Right:
		if cfg.align == AlignCenter {
			popPlace = popup.RightCenter
		} else {
			popPlace = popup.RightStart
		}
	default:
		switch cfg.align {
		case AlignStart:
			popPlace = popup.BottomStart
		case AlignEnd:
			popPlace = popup.BottomEnd
		default:
			popPlace = popup.BottomCenter
		}
	}

	popOpts := []popup.Option{
		popPlace,
		popup.Padding(cfg.padding),
		cfg.popupMotion.PopupOption(),
	}
	if cfg.width != nil {
		if w := ui.Untrack(cfg.width); w > 0 {
			popOpts = append(popOpts, popup.Width(w))
		}
	}
	if cfg.hasRadius {
		popOpts = append(popOpts, popup.Radius(cfg.radius))
	}
	if cfg.policy.Mode != nil {
		popOpts = append(popOpts, popup.Surface(cfg.policy.Mode))
	}
	if cfg.hasCustomMat {
		popOpts = append(popOpts, popup.LiquidWith(cfg.customMat))
	} else if cfg.skin != nil {
		popOpts = append(popOpts, popup.Skin(cfg.skin))
	} else {
		popOpts = append(popOpts, popup.Lens(true))
	}
	if cfg.tint.IsSet() {
		popOpts = append(popOpts, popup.Tint(cfg.tint))
	}
	if cfg.softwareLens {
		popOpts = append(popOpts, popup.SoftwareLens(true))
	}
	if cfg.closable {
		popOpts = append(popOpts, popup.Closable(true))
	}
	if cfg.footer != nil {
		popOpts = append(popOpts, popup.Footer(cfg.footer))
	}
	if cfg.onDismiss != nil {
		popOpts = append(popOpts, popup.OnDismiss(cfg.onDismiss))
	}

	pop := popup.NewAnchor(popup.Anchor{Element: anchor}, open, func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Children(func() {
			if cfg.title != nil || cfg.description != nil {
				ui.Show(func() bool {
					return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "")
				}, func() {
					ui.Column().Style(sty.Gap(3)).Children(func() {
						if cfg.title != nil {
							ui.Show(func() bool { return cfg.title() != "" }, func() {
								ui.Text(cfg.title).Style(sty.FontSize(14.5), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
							})
						}
						if cfg.description != nil {
							ui.Show(func() bool { return cfg.description() != "" }, func() {
								ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
							})
						}
					})
				})
			}
			if content != nil {
				content()
			}
		})
	}, popOpts...)

	return &Bubble{Element: pop.Element, pop: pop}
}
