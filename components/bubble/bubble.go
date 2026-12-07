// Package bubble draws a floating glass speech-bubble dialog with an integrated
// pointer triangle (beak) that emerges elastically from an anchor element or an
// explicit window coordinate, using the Liquid Popover spring motion model.
//
// Anchored to an element:
//
//	btn := button.New(c, "Info", button.Glass)
//	if btn.Clicked() {
//		app.tipOpen = !app.tipOpen
//	}
//	bubble.New(c, btn.Element, &app.tipOpen, func() {
//		ui.Text(c, "Your traffic is routed through the selected proxy node.")
//	},
//		bubble.Title("Connection status"),
//		bubble.Top,
//		bubble.Closable(true),
//	)
//
// Or emerging from an explicit window position (x, y):
//
//	bubble.NewAt(c, &app.bubbleOpen, x, y, func() {
//		ui.Text(c, "Anchored right at the clicked point.")
//	}, bubble.Title("Quick note"), bubble.Bottom)
package bubble

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/callout"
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
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets an optional muted subtitle below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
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
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.width = dips
		}
	})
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
func Tint(c ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = c })
}

// Name sets the accessible name of the bubble dialog.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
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

// Solid draws the bubble with Solid Glass's smoky popover finish.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = callout.SkinSolid
		}
	})
}

// Liquid draws the bubble with clear refracting frosted glass.
func Liquid(liq bool) Option {
	return optionFunc(func(cfg *config) {
		if liq {
			cfg.skin = callout.SkinLiquid
		} else {
			cfg.skin = callout.SkinSolid
		}
	})
}

// Lens draws the bubble with goglass's full Liquid Glass optics (default).
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = callout.SkinLens
		} else {
			cfg.skin = callout.SkinSolid
		}
	})
}

// LiquidWith draws the bubble with a caller-provided liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = callout.SkinCustom
		cfg.customMat = m
		cfg.hasCustomMat = true
	})
}

// SoftwareLens enables the full optical SDF shader on software renderers
// (useful for offline snapshots and visual tests).
func SoftwareLens(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.softwareLens = enable })
}

type config struct {
	title            string
	description      string
	footer           func()
	closable         bool
	side             Side
	align            Align
	width            float32
	maxWidth         float32
	padding          float32
	gap              float32
	arrowW           float32
	arrowH           float32
	hasArrow         bool
	radius           float32
	hasRadius        bool
	tint             ui.Color
	name             string
	dismissOnOutside bool
	onDismiss        func()
	openDuration     time.Duration
	closeDuration    time.Duration
	bounce           float64
	skin             callout.Skin
	customMat        liquid.Material
	hasCustomMat     bool
	softwareLens     bool
}

// Bubble is a built floating speech-bubble dialog element (invalid while fully
// closed).
type Bubble struct {
	ui.Element
	dismissed bool
	progress  float32
}

// Dismissed reports whether the bubble was dismissed during this frame.
func (b Bubble) Dismissed() bool { return b.dismissed }

// Progress returns the current spring travel progress (0 = closed, 1 = open).
func (b Bubble) Progress() float32 { return b.progress }

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

type bubbleState struct {
	lastTarget ui.Rect
	lastOpen   bool
	openedNow  bool
}

func defaultConfig() config {
	return config{
		side:             Auto,
		align:            AlignCenter,
		width:            280,
		padding:          16,
		gap:              callout.DefaultGap,
		arrowW:           callout.DefaultArrowW,
		arrowH:           callout.DefaultArrowH,
		dismissOnOutside: true,
		openDuration:     callout.DefaultOpenDuration,
		closeDuration:    callout.DefaultCloseDuration,
		bounce:           callout.DefaultBounce,
		skin:             callout.SkinLens,
		name:             "Bubble dialog",
	}
}

// New shows a floating speech-bubble dialog anchored to anchor while *open is
// true, with its pointer triangle aimed at anchor's edge.
func New(c *ui.Context, anchor ui.Element, open *bool, content func(), opts ...Option) Bubble {
	if open == nil || !anchor.Valid() {
		return Bubble{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	st := ui.Local(anchor, "gg:bubble-state", func() bubbleState { return bubbleState{} })
	if st == nil {
		return Bubble{}
	}
	anchorRect := anchor.LayoutBounds()
	return buildBubble(c, anchor, anchor, st, open, anchorRect, content, cfg)
}

// NewAt shows a floating speech-bubble dialog emerging from an explicit window
// coordinate (x, y) while *open is true.
func NewAt(c *ui.Context, open *bool, x, y float32, content func(), opts ...Option) Bubble {
	if open == nil {
		return Bubble{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	host := ui.Box(c).Size(0, 0).Shrink(0).IgnoreInput(true).AccessHidden(true)
	if !host.Valid() {
		return Bubble{}
	}
	st := ui.Local(host, "gg:bubble-state", func() bubbleState { return bubbleState{} })
	if st == nil {
		return Bubble{}
	}
	return buildBubble(c, host, ui.Element{}, st, open, ui.Rect{X: x, Y: y}, content, cfg)
}

func buildBubble(
	c *ui.Context,
	host ui.Element,
	anchorEl ui.Element,
	st *bubbleState,
	open *bool,
	anchorRect ui.Rect,
	content func(),
	cfg config,
) Bubble {
	if *open && !st.lastOpen {
		st.openedNow = true
	}
	st.lastOpen = *open

	m, _ := callout.Animate(host, "gg:bubble", *open, cfg.openDuration, cfg.closeDuration, cfg.bounce)
	if !*open && m.Travel <= 0.008 && m.Size <= 0.008 {
		st.openedNow = false
		return Bubble{progress: 0}
	}

	t := theme.Resolve(c)
	targetRadius := t.Radius * 1.3
	if cfg.hasRadius {
		targetRadius = cfg.radius
	}
	arrowW, arrowH := cfg.arrowW, cfg.arrowH
	if !cfg.hasArrow {
		arrowW, arrowH = callout.DefaultArrowW, callout.DefaultArrowH
	}

	winW, winH := c.Size()
	estW := cfg.width
	if estW <= 0 {
		estW = 280
	}
	estH := float32(120)
	if st.lastTarget.W > 0 && st.lastTarget.H > 0 {
		estW, estH = st.lastTarget.W, st.lastTarget.H
	}

	pl := callout.ResolvePlacement(
		anchorRect,
		estW, estH,
		winW, winH,
		cfg.side.toCallout(), callout.SideTop,
		cfg.align.toCallout(),
		cfg.gap, arrowW, arrowH, targetRadius, callout.DefaultWindowMargin,
	)

	var panel ui.Element
	dismissed := false
	openBefore := *open

	ui.Overlay(c, func() {
		canvas := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).IgnoreInput(true)

		panel = ui.Column(c).
			Absolute().
			Left(pl.Body.X).
			Top(pl.Body.Y).
			Padding(cfg.padding).
			Gap(10).
			Radius(targetRadius).
			TextColor(t.Foreground).
			FocusRing(false).
			Role(ui.RoleDialog)

		if cfg.width > 0 {
			panel.Width(cfg.width)
		}
		if cfg.maxWidth > 0 {
			panel.MaxWidth(cfg.maxWidth)
		}
		accName := cfg.title
		if accName == "" {
			accName = cfg.name
		}
		if accName != "" {
			panel.Label(accName)
		}

		measured := panel.LayoutBounds()
		if measured.W > 0 && measured.H > 0 {
			st.lastTarget = measured
			pl = callout.ResolvePlacement(
				anchorRect,
				measured.W, measured.H,
				winW, winH,
				cfg.side.toCallout(), callout.SideTop,
				cfg.align.toCallout(),
				cfg.gap, arrowW, arrowH, targetRadius, callout.DefaultWindowMargin,
			)
			panel.Left(pl.Body.X).Top(pl.Body.Y)
		}

		fr := callout.MorphFrame(pl, targetRadius, m)
		dx := (fr.Body.X + fr.Body.W/2) - (pl.Body.X + pl.Body.W/2)
		dy := (fr.Body.Y + fr.Body.H/2) - (pl.Body.Y + pl.Body.H/2)
		panel.Translate(dx, dy)
		if fr.Body != pl.Body {
			insetX := max(0, (pl.Body.W-fr.Body.W)/2)
			insetY := max(0, (pl.Body.H-fr.Body.H)/2)
			panel.ClipInset(insetY, insetX, insetY, insetX, fr.Radius)
		}

		inert := !*open || m.ContentAlpha < 0.45
		panel.Opacity(m.ContentAlpha).IgnoreInput(inert).AccessHidden(inert)

		canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
			callout.Paint(p, t, pl.Side, fr, callout.SurfaceOptions{
				Skin:         cfg.skin,
				CustomMat:    cfg.customMat,
				HasCustomMat: cfg.hasCustomMat,
				Tint:         cfg.tint,
				SoftwareLens: cfg.softwareLens,
				ShadowAlpha:  m.ShadowAlpha,
				Opacity:      1,
			})
		})

		panel.Children(func() {
			if cfg.title != "" || cfg.description != "" || cfg.closable {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
					ui.Column(c).Grow(1).Gap(3).Children(func() {
						if cfg.title != "" {
							ui.Text(c, cfg.title).
								FontSize(14.5).
								FontWeight(600).
								LineHeight(1.3).
								TextColor(t.Foreground)
						}
						if cfg.description != "" {
							ui.Text(c, cfg.description).
								FontSize(12.5).
								LineHeight(1.4).
								TextColor(t.MutedText)
						}
					})
					if cfg.closable {
						closeBtn := ui.ButtonBase(c).
							Size(24, 24).
							Radius(12).
							Shrink(0).
							AlignItems(ui.Center).
							Justify(ui.Center).
							Cursor(ui.CursorPointer).
							FocusRing(false).
							Label("Close")
						if closeBtn.Hovered() {
							closeBtn.Background(t.Hover)
						}
						closeBtn.Children(func() {
							ui.Icon(c, closeIcon).Size(13, 13).TextColor(t.MutedText)
						})
						if closeBtn.Clicked() {
							*open = false
							dismissed = true
						}
					}
				})
			}

			if content != nil {
				content()
			}

			if cfg.footer != nil {
				ui.Box(c).FillWidth().Height(t.Hairline).
					Background(theme.Solid(t.Foreground, 12)).
					AccessHidden(true)
				ui.Row(c).FillWidth().Gap(8).Justify(ui.End).AlignItems(ui.Center).Children(cfg.footer)
			}
		})

		if *open && !inert {
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				*open = false
				dismissed = true
			} else if cfg.dismissOnOutside && !st.openedNow && panel.PressedOutside() {
				onAnchor := anchorEl.Valid() && !anchorEl.PressedOutside()
				if !onAnchor {
					*open = false
					dismissed = true
				}
			}
		}
	})

	st.openedNow = false
	if openBefore && !*open && dismissed && cfg.onDismiss != nil {
		cfg.onDismiss()
	}

	return Bubble{
		Element:   panel,
		dismissed: dismissed,
		progress:  m.Travel,
	}
}
