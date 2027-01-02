// Package popup draws a popup from a button or custom anchor. LiquidMorph
// is the default liquid bridge. DropMorph pulls a rounded drop free of the
// trigger. IOSMorph expands the trigger itself into the panel.
//
//	btn := button.New("Share", button.Glass, button.MD)
//	btn.OnClick(func() { app.shareOpen.Set(!app.shareOpen.Peek()) })
//	popup.New(btn, app.shareOpen, func() {
//		ui.Text("Anyone with the link can view.")
//	}, popup.Title("Share document"), popup.Width(280))
//
// The optical model follows Glass-HQ/liquid-glass: continuous squircle corners
// (SQUIRCLE = 0.8125), 20 DIP lens refraction along the rim and liquid bridge,
// calibrated tone curves, luminance-modulated tint and springy motion.
package popup

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Placement controls where the popup separates to relative to its trigger
// button.
type Placement int

const (
	BottomStart Placement = iota
	BottomCenter
	BottomEnd
	TopStart
	TopCenter
	TopEnd
	RightStart
	LeftStart
	RightCenter
	LeftCenter
)

func (p Placement) horizontal() bool {
	return p == RightStart || p == LeftStart || p == RightCenter || p == LeftCenter
}

func (p Placement) apply(cfg *config) { cfg.placement = p }

// Option configures a popup before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets an optional heading at the top of the popup.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets an optional muted line below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Footer builds an optional action row along the bottom of the popup.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Closable shows a circular close button in the top-right corner of the header.
func Closable(closable bool) Option {
	return optionFunc(func(cfg *config) { cfg.closable = closable })
}

// Width sets an explicit width for the popup panel in DIPs (260 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width, cfg.matchWidth = dips, false })
}

// MatchWidth keeps the panel as wide as its anchor, including after a resize.
// The last of MatchWidth and Width takes precedence.
func MatchWidth() Option {
	return optionFunc(func(cfg *config) { cfg.width, cfg.matchWidth = 0, true })
}

// Padding sets the panel's inner padding in DIPs (16 by default).
func Padding(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.padding = dips })
}

// Gap sets the resting separation distance between the trigger button and the
// popup in DIPs (20 by default). IOSMorph offsets the shared edge instead
// and defaults to zero.
func Gap(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.gap = dips
		}
	})
}

// Merge sets the liquid-bridge smooth-minimum radius in DIPs during separation
// (56 by default). Larger values stretch a thicker, longer liquid neck between
// the button and the popup before snapping cleanly apart.
func Merge(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.merge = dips
		}
	})
}

// Groups switches the liquid bridge to the broad Liquidum "Groups" union:
// the blend width follows only the angle between the two facing normals
// (Merge still sets its maximum), without the localized bridge window, root
// meniscus or neck bias. Use it to compare the Group melt with the default
// popup neck.
func Groups(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.groupBlend = enable })
}

// Radius overrides the popup's resting corner radius in DIPs.
func Radius(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.radius = dips
			cfg.hasRadius = true
		}
	})
}

// Tint colors the popup's Liquid Glass surface.
func Tint(c sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = c })
}

// OnDismiss runs fn when the popup is closed via Escape, clicking outside, or
// its close button.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Lens draws the popup with goglass's Liquid Glass shader and liquid-bridge
// optics (the default). Accepts a bool, signal, memo, or getter.
func Lens[V ui.BoolValue](lens V) Option {
	return Skin(values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid))
}

// Liquid draws the popup with clear refracting liquid glass tuned for bright
// backdrops. Accepts a bool, signal, memo, or getter.
func Liquid[V ui.BoolValue](liq V) Option {
	return Skin(values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid))
}

// Solid draws the popup with the Solid Glass smoky popover finish while keeping
// the liquid-separation morph transition. Accepts a bool, signal, memo, or getter.
func Solid[V ui.BoolValue](solid V) Option {
	return Skin(values.BoolSkin(solid, theme.SkinSolid, theme.SkinDefault))
}

// Skin selects a built-in material without remounting the open panel.
// SkinDefault uses the popup's default lens finish.
func Skin[V theme.SkinValue](v V) Option {
	read := values.Skin(v)
	return optionFunc(func(cfg *config) { cfg.skin = skinLens; cfg.skinFunc = read })
}

func (cfg config) resolveSkin() morph.Skin {
	if cfg.skinFunc == nil {
		return cfg.skin
	}
	switch cfg.skinFunc() {
	case theme.SkinSolid:
		return skinSolid
	case theme.SkinLiquid:
		return skinLiquid
	default:
		return skinLens
	}
}

// LiquidWith draws the popup with a caller-provided liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = nil
		cfg.skin = skinCustom
		cfg.customMat = m
	})
}

// SoftwareLens forces the full optical liquid-morph shader on software
// renderers (useful for offline snapshots and visual tests).
func SoftwareLens(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.softwareLens = enable })
}

// OpenDuration sets the opening motion duration (550ms by default, 420ms for IOSMorph, 560ms for DropMorph).
func OpenDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.openDuration = d
		}
	})
}

// CloseDuration sets the closing/re-merge motion duration (350ms by default, 560ms for IOSMorph and DropMorph).
func CloseDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.closeDuration = d
		}
	})
}

// Bounce sets the opening spring bounce in [0, 0.6] (0.24 by default, 0.12 for IOSMorph).
func Bounce(bounce float64) Option {
	return optionFunc(func(cfg *config) {
		if bounce < 0 {
			bounce = 0
		} else if bounce > 0.6 {
			bounce = 0.6
		}
		cfg.bounce = bounce
	})
}

// PinchStart sets the normalized bridge phase [0, 1] at which the liquid bridge
// begins thinning toward separation (0.60 by default).
func PinchStart(p float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.pinchStart = motion.Clamp01(p)
	})
}

// PinchEnd sets the normalized bridge phase [0, 1] at which the liquid bridge
// finishes recoiling into the two surfaces (0.95 by default).
func PinchEnd(p float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.pinchEnd = motion.Clamp01(p)
	})
}

// LeadPower controls how quickly the popup's near edge pulls away from the
// button (p^LeadPower, 0.88 by default). Smaller values open the gap earlier;
// larger values keep the popup closer to the button longer.
func LeadPower(exp float32) Option {
	return optionFunc(func(cfg *config) {
		if exp > 0.05 {
			cfg.leadPower = exp
		}
	})
}

// SizeStart sets the normalized progress [0, 0.8] at which the emerging drop
// begins growing from its initial size (0.10 by default).
func SizeStart(p float32) Option {
	return optionFunc(func(cfg *config) {
		if p < 0 {
			p = 0
		} else if p > 0.8 {
			p = 0.8
		}
		cfg.sizeStart = p
	})
}

// Refraction overrides the glass lens refraction displacement in DIPs.
func Refraction(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.refraction = dips
			cfg.hasRefraction = true
		}
	})
}

// Bezel overrides the glass lens bezel depth in DIPs.
func Bezel(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.bezel = dips
		}
	})
}

// Dispersion sets the R/G/B chromatic refraction split along the curved bezel
// and liquid meniscus (0.18 by default; 0 disables chromatic dispersion).
func Dispersion(amount float32) Option {
	return optionFunc(func(cfg *config) {
		if amount < 0 {
			amount = 0
		} else if amount > 0.5 {
			amount = 0.5
		}
		cfg.dispersion = amount
	})
}

// ExcludeAnchor controls whether the overlay is clipped away from the button
// whenever the two surfaces are painted separately (true by default).
func ExcludeAnchor(exclude bool) Option {
	return optionFunc(func(cfg *config) { cfg.excludeAnchor = exclude })
}

// ManualProgress sets the travel, growth and bridge animation channels to the
// same fixed progress in [0, 1] for inspecting the morph. For IOSMorph and DropMorph
// this is normalized time along the opening track.
func ManualProgress[V ui.FloatValue](p V) Option {
	read := values.Float(p)
	return optionFunc(func(cfg *config) {
		cfg.manualProgress = func() float32 { return motion.Clamp01(float32(read())) }
		cfg.hasManual = true
	})
}

const (
	skinLens   = morph.Lens
	skinLiquid = morph.Liquid
	skinSolid  = morph.Solid
	skinCustom = morph.Custom
)

type animation uint8

const (
	liquidMode animation = iota
	dropMode
	iosMode
	customMode
)

// LiquidMorph joins the trigger and panel with one spring-driven liquid bridge.
func LiquidMorph() Option { return optionFunc(func(cfg *config) { cfg.mode = liquidMode }) }

// DropMorph pulls a rounded drop from the trigger and pinches the neck
// before the panel settles. Opening and closing each take 560 ms by default.
func DropMorph() Option { return optionFunc(func(cfg *config) { cfg.mode = dropMode }) }

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy         face.SurfacePolicy
	mode           animation
	morphStyle     morph.Style
	pullFace       ui.Element
	morphBlur      float32
	customMotion   CustomMotion
	title          string
	description    string
	footer         func()
	closable       bool
	width          float32
	matchWidth     bool
	padding        float32
	gap            float32
	merge          float32
	radius         float32
	hasRadius      bool
	tint           sty.Color
	placement      Placement
	onDismiss      func()
	skin           morph.Skin
	skinFunc       func() theme.Skin
	customMat      liquid.Material
	softwareLens   bool
	openDuration   time.Duration
	closeDuration  time.Duration
	bounce         float64
	pinchStart     float32
	pinchEnd       float32
	leadPower      float32
	sizeStart      float32
	refraction     float32
	hasRefraction  bool
	bezel          float32
	dispersion     float32
	excludeAnchor  bool
	groupBlend     bool
	manualProgress func() float32
	hasManual      bool
}

// Popup is a built liquid-separation popup element (invalid while fully closed).
type Popup struct {
	ui.Element
	progress    *ui.Signal[float32]
	elapsed     *ui.Signal[time.Duration]
	start       time.Time
	mergeRadius *ui.Signal[float32]
}

// Progress returns the panel travel progress (0 = at the trigger button,
// 1 = at the resting panel position). A spring can overshoot either end.
func (p *Popup) Progress() float32 {
	if p == nil || p.progress == nil {
		return 0
	}
	return p.progress.Get()
}

// Elapsed returns how long the current open/close transition has been running.
func (p *Popup) Elapsed() time.Duration {
	if p == nil || p.elapsed == nil {
		return 0
	}
	return p.elapsed.Get()
}

// MergeRadius returns the active liquid-bridge merge radius in DIPs for this
// frame.
func (p *Popup) MergeRadius() float32 {
	if p == nil || p.mergeRadius == nil {
		return 0
	}
	return p.mergeRadius.Get()
}

func newState() *Popup {
	return &Popup{progress: ui.NewSignal(float32(0)), elapsed: ui.NewSignal(time.Duration(0)), mergeRadius: ui.NewSignal(float32(0))}
}

type popupMotion struct {
	travel, size, adhesion, root float32
}

var panelEaseOut = ui.CubicBezier(0.23, 1, 0.32, 1)

func animatePopup(c *ui.Context, visible *ui.Signal[bool], cfg config, pop *Popup) func() popupMotion {
	if cfg.hasManual {
		return func() popupMotion { p := cfg.manualProgress(); return popupMotion{p, p, p, 1} }
	}
	channel := func() *ui.Animated { return ui.NewAnimated(0, ui.Animation{}) }
	pos, area, bridge, neck := channel(), channel(), channel(), channel()

	drive := func(open bool) {
		pop.start = c.Now()
		if pop.elapsed.Peek() != 0 {
			pop.elapsed.Set(0)
		}
		travel := ui.Animation{Spring: ui.SpringOptions{Duration: cfg.closeDuration}}
		size := travel
		// As the panel returns, delay the adhesion until the gap has narrowed.
		adhesion := ui.Animation{Duration: max(1, cfg.closeDuration/9*4), Ease: ui.EaseIn}
		if open {
			travel.Spring = ui.SpringOptions{Duration: cfg.openDuration, Bounce: cfg.bounce}
			size = ui.Animation{Duration: cfg.openDuration, Ease: panelEaseOut}
			adhesion.Duration = max(1, cfg.openDuration/2)
			adhesion.Ease = ui.Linear
		}
		target := motion.Bool(open)
		// Bring the full-width root in before the drop emerges. A quick fade
		// also releases it gracefully when an opening is reversed.
		root := ui.Animation{Duration: 40 * time.Millisecond, Ease: ui.EaseInOut}
		root.Duration = min(root.Duration, max(1, travel.Spring.Duration/8))
		pos.Animate(target, travel)
		area.Animate(target, size)
		bridge.Animate(target, adhesion)
		neck.Animate(target, root)
	}
	ui.Watch(visible.Get, func(open, _ bool) { drive(open) })
	if visible.Peek() {
		drive(true)
	}
	return func() popupMotion {
		return popupMotion{pos.Get(), area.Get(), bridge.Get(), neck.Get()}
	}
}

var (
	closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)

// Anchor describes any trigger element for NewAnchor so non-button controls
// (such as circular step nodes) can drive the same liquid-morphing popup.
type Anchor struct {
	Element          ui.Element
	CornerRadius     float32
	CornerRadiusFunc func() float32
	SurfaceTint      sty.Color
	SurfaceTintFunc  func() sty.Color
	ReplaceSurface   func(func(*ui.Painter, ui.Rect))
	ContentOpacity   func(float32)
}

func (a Anchor) cornerRadius(fallback float32) float32 {
	r := a.CornerRadius
	if a.CornerRadiusFunc != nil {
		r = a.CornerRadiusFunc()
	}
	if r <= 0 {
		return fallback
	}
	return r
}

func (a Anchor) surfaceTint() sty.Color {
	if a.SurfaceTintFunc != nil {
		return a.SurfaceTintFunc()
	}
	return a.SurfaceTint
}

// New shows a Liquid Glass popup that separates from trigger while open is
// true, and smoothly merges back into trigger when open becomes false.
func New(trigger button.Button, open *ui.Signal[bool], content func(), opts ...Option) *Popup {
	c := ui.Current()

	return newPopup(c, Anchor{
		Element:          trigger.Element,
		CornerRadius:     trigger.CornerRadius(),
		CornerRadiusFunc: trigger.TrackCornerRadius(),
		SurfaceTint:      trigger.SurfaceTint(),
		SurfaceTintFunc:  trigger.TrackSurfaceTint(),
		ReplaceSurface:   trigger.ReplaceSurface,
	}, open, content, trigger.ContentOpacity, opts...)
}

// NewAnchor shows a Liquid Glass popup that separates from anchor while open
// is true, and smoothly merges back into anchor when open becomes false.
func NewAnchor(anchor Anchor, open *ui.Signal[bool], content func(), opts ...Option) *Popup {
	c := ui.Current()

	return newPopup(c, anchor, open, content, anchor.ContentOpacity, opts...)
}

func newPopup(c *ui.Context, anchor Anchor, open *ui.Signal[bool], content func(), fadeTrigger func(float32), opts ...Option) *Popup {
	cfg := config{
		width:         260,
		padding:       16,
		gap:           -1,
		morphStyle:    morph.DefaultStyle(),
		morphBlur:     13,
		merge:         56,
		placement:     BottomStart,
		skin:          skinLens,
		bounce:        -1,
		pinchStart:    0.60,
		pinchEnd:      0.95,
		leadPower:     0.88,
		sizeStart:     0.10,
		dispersion:    0.18,
		excludeAnchor: true,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	cfg.pinchStart = min(cfg.pinchStart, 0.98)
	cfg.pinchEnd = max(cfg.pinchEnd, cfg.pinchStart+0.02)
	if open == nil || !anchor.Element.Valid() {
		return &Popup{}
	}

	if cfg.gap < 0 {
		cfg.gap = 20
		if cfg.mode == iosMode {
			cfg.gap = 0
		}
	}
	if cfg.mode != liquidMode {
		return newTimedPopup(c, anchor, open, content, cfg, fadeTrigger)
	}
	if cfg.openDuration == 0 {
		cfg.openDuration = 550 * time.Millisecond
	}
	if cfg.closeDuration == 0 {
		cfg.closeDuration = 350 * time.Millisecond
	}
	if cfg.bounce < 0 {
		cfg.bounce = .24
	}
	pop := newState()
	channelsNow := animatePopup(c, open, cfg, pop)
	ui.Watch(channelsNow, func(v, _ popupMotion) {
		pop.progress.Set(v.travel)
		if !cfg.hasManual {
			pop.elapsed.Set(c.Now().Sub(pop.start))
		}
	})
	readTheme := cfg.policy.Track(c, face.FloatingContainer, cfg.skin == skinCustom)
	// Use the resting layout to identify circles. The visual bounds can
	// already be stretched by the trigger's press animation.
	ui.Show(func() bool {
		v := channelsNow()
		if cfg.hasManual {
			return v.travel > .001
		}
		return open.Get() || v.travel > .008 || v.size > .008
	}, func() {
		mountPanel(c, readTheme, anchor, open, content, cfg, pop, func(canvas, panel ui.Element) {
			type morphInputs struct {
				skin        morph.Skin
				t           theme.Theme
				channels    popupMotion
				fromRadius  float32
				tint        sty.Color
				reduceTrans bool
			}
			ui.WatchFunc(func() morphInputs {
				t := readTheme()
				panel.Size().Get()
				anchor.Element.Size().Get()
				c.Size().Get()
				panel.AttachedPlacement()
				return morphInputs{
					skin:        cfg.resolveSkin(),
					t:           t,
					channels:    channelsNow(),
					fromRadius:  anchor.cornerRadius(t.ControlRadius),
					tint:        anchor.surfaceTint(),
					reduceTrans: c.Preferences().ReduceTransparency,
				}
			}, func(in, _ morphInputs) {
				cfg := cfg
				cfg.skin = in.skin
				t := in.t
				targetRadius := cfg.panelRadius(t)
				channels := in.channels
				fromRadius := in.fromRadius
				tint := in.tint
				anchorLayout := anchor.Element.LayoutBounds()
				circularAnchor := anchorLayout.W > 0 && anchorLayout.H > 0 && math.Abs(float64(anchorLayout.W-anchorLayout.H)) <= .5 && 2*fromRadius >= max(anchorLayout.W, anchorLayout.H)-.5
				panel.Style(sty.Translate(0, 0), sty.ClipInset(sty.Inset{}))
				mat := materialFor(cfg, t)
				pinchOff := (cfg.pinchStart + cfg.pinchEnd) / 2
				replaceFace := channels.adhesion > 0.06 && channels.adhesion < cfg.pinchEnd &&
					!t.FlatSurface && !in.reduceTrans && anchor.ReplaceSurface != nil
				var paintedAt time.Time
				var sharedSurface liquid.Morph
				var overlayClip ui.Rect
				pad := cfg.padding
				bloom := panelBloom(cfg.sizeStart, channels.size)
				// Keep the original progress-driven reveal in the manual morph preview.
				contentAlpha := smoothstep(0.80, 0.99, bloom)
				contentFits := channels.size == 1 && channels.travel == 1
				anchorNow := rectOf(anchor.Element)
				targetNow := panel.LayoutBounds()
				if cfg.hasManual {
					// The absolute preview moves one layout pass after it is
					// measured. A paused timeline won't tick again to pick up
					// that position, so use the same placement as mountPanel.
					size := ui.Size{Width: targetNow.W, Height: targetNow.H}
					loc := previewPosition(anchorLayout, size, c.Size().Peek(), cfg, c.Direction() == ui.RightToLeft)
					targetNow.X, targetNow.Y = loc.X, loc.Y
				}
				if anchorNow.W > 0 && anchorNow.H > 0 && targetNow.W > 0 && targetNow.H > 0 {
					frame := morphGeometry(anchorNow, targetNow, targetRadius, cfg, channels, replaceFace)
					curRect := frame.rect
					pop.mergeRadius.Set(frame.merge)
					dx := (curRect.X + curRect.W/2) - (targetNow.X + targetNow.W/2)
					dy := (curRect.Y + curRect.H/2) - (targetNow.Y + targetNow.H/2)
					panel.Style(sty.Translate(dx, dy))
					if curRect != targetNow {
						insetX := max(0, (targetNow.W-curRect.W)/2)
						insetY := max(0, (targetNow.H-curRect.H)/2)
						panel.Style(sty.ClipInset(sty.Inset{Top: insetY, Right: insetX, Bottom: insetY, Left: insetX, Radius: frame.radius}))
						if !cfg.hasManual && !contentFits {
							// Enable interaction when the clip reaches the padding on
							// every side. The bridge can keep moving behind the controls.
							padY := pad
							if cfg.footer != nil {
								padY = min(padY, footerPadY)
							}
							innerW := max(targetNow.W-2*max(pad, 0), 0)
							innerH := max(targetNow.H-2*max(padY, 0), 0)
							fit := min(curRect.W/max(innerW, curRect.W), curRect.H/max(innerH, curRect.H))
							contentAlpha = smoothstep(0.80, 1, fit)
							contentFits = fit >= 1
						}
					} else if !cfg.hasManual {
						contentAlpha = 1
						contentFits = true
					}
					if replaceFace && (frame.merge > 0.25 || frame.stretch > 0.05 || frame.stretch < -0.05) {
						sharedSurface = liquid.Morph{
							Material:    mat,
							From:        anchorNow,
							FromRadii:   corner.Uniform(fromRadius),
							FromEllipse: circularAnchor,
							FromTint:    &tint,
							To:          curRect,
							ToRadii:     corner.Uniform(frame.radius),
							Direction:   frame.direction,
							Merge:       frame.merge,
							NeckBias:    frame.neckBias,
							AnchorPull:  frame.stretch,
							AnchorAlpha: 1,
							Dispersion:  cfg.dispersion,
							GroupBlend:  cfg.groupBlend,
						}
						anchorClip, frontClip := splitAtTriggerOffset(anchorNow, curRect, frame.direction, max(0, frame.stretch))
						overlayClip = frontClip
						// Clip one contour at the original trigger edge. Its rear
						// half is under the label, and its front half is in the
						// overlay so neighbouring controls can't cover the drop.
						anchor.ReplaceSurface(func(p *ui.Painter, box ui.Rect) {
							sx, sy := box.W/anchorNow.W, box.H/anchorNow.H
							toLocal := func(r ui.Rect) ui.Rect {
								return ui.Rect{
									X: box.X + (r.X-anchorNow.X)*sx,
									Y: box.Y + (r.Y-anchorNow.Y)*sy,
									W: r.W * sx,
									H: r.H * sy,
								}
							}
							scale := min(sx, sy)
							surface := sharedSurface
							surface.From = toLocal(surface.From)
							surface.To = toLocal(surface.To)
							for i := range surface.FromRadii {
								surface.FromRadii[i] *= scale
							}
							surface.ToRadii = corner.Uniform(frame.radius * scale)
							surface.Merge *= scale
							surface.AnchorPull *= scale
							p.Clip(toLocal(anchorClip), 0, func() { surface.Paint(p) })
							paintedAt = p.Now()
						})
					}
				}
				// Replacing a live painter in place keeps a GlassPair anchor
				// disconnected. Clearing it every frame restarts both springs.
				if anchor.ReplaceSurface != nil && sharedSurface.Merge == 0 && sharedSurface.AnchorPull == 0 {
					anchor.ReplaceSurface(nil)
				}
				inert := !cfg.hasManual && (!open.Get() || !contentFits)
				panel.Style(sty.Opacity(contentAlpha)).IgnoreInput(inert).AccessHidden(inert)

				// Paint the liquid-separated glass surface on the canvas behind panel.
				canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
					anchorRect := rectOf(anchor.Element)
					targetRect := panel.LayoutBounds()
					if targetRect.W <= 0 || targetRect.H <= 0 {
						return
					}
					if overlayClip.W > 0 && paintedAt.Equal(p.Now()) {
						front := sharedSurface
						front.BackdropClipAlong = max(0, sharedSurface.AnchorPull) + 0.01
						p.Clip(overlayClip, 0, func() { front.Paint(p) })
						return
					}
					frame := morphGeometry(anchorRect, targetRect, targetRadius, cfg, channels, false)
					curRect, curR, mergeK := frame.rect, frame.radius, frame.merge
					if t.FlatSurface {
						face.FlatSurfaceFill(p, curRect, curR, t, t.Popover, t.PopoverEdge)
						return
					}

					// The shadow follows the glass itself and arrives after pinch-off.
					if shadow := smoothstep(0.80, 1, channels.size); shadow > 0 {
						drawShadow := func() {
							p.Shadow(curRect, curR, 0, 22*shadow, 54*shadow, -16*shadow, t.Shade.Alpha(shadow))
							p.Shadow(curRect, curR, 0, 6*shadow, 16*shadow, -6*shadow, t.Lift.Alpha(shadow))
						}
						// Excluding the trigger must also keep the popup's shadow
						// off its newly restored lower highlight.
						if cfg.excludeAnchor && anchorRect.W > 0 && anchorRect.H > 0 {
							cutout := corner.Path(anchorRect, corner.Uniform(fromRadius), corner.DefaultSmoothing)
							corner.Trace(cutout, bounds, [4]float32{}, 0)
							p.ClipPath(cutout.FillRule(ui.EvenOdd), drawShadow)
						} else {
							drawShadow()
						}
					}

					// Once separated the Solid finish supplies the whole rim.
					pane := mat
					if cfg.skin == skinSolid && mergeK <= .5 {
						pane.Specular = false
					}
					liquid.Morph{
						Material:      pane,
						From:          anchorRect,
						FromRadii:     corner.Uniform(fromRadius),
						FromEllipse:   circularAnchor,
						FromTint:      &tint,
						To:            curRect,
						ToRadii:       corner.Uniform(curR),
						Direction:     frame.direction,
						Merge:         mergeK,
						RootSpread:    frame.rootSpread,
						NeckBias:      frame.neckBias,
						AnchorAlpha:   0.88 * (1 - smoothstep(pinchOff, cfg.pinchEnd, channels.adhesion)),
						ExcludeAnchor: cfg.excludeAnchor,
						Dispersion:    cfg.dispersion,
						GroupBlend:    cfg.groupBlend,
					}.Paint(p)

					// For the Solid skin, add the crisp Solid Glass rim and hairline
					// once the popup has separated from the button.
					if cfg.skin == skinSolid && mergeK <= 0.5 && !p.Preferences().ReduceTransparency {
						faceAlpha := smoothstep(0.45, 1, bloom)
						if faceAlpha > 0.01 {
							face.PopoverEdgeAlpha(p, curRect, curR, t, t.PopoverEdge, faceAlpha)
						}
					}
				})

			}, nil)
		})
	})
	return pop
}

func newTimedPopup(c *ui.Context, anchor Anchor, open *ui.Signal[bool], content func(), cfg config, fadeTrigger func(float32)) *Popup {
	pop := newState()
	if cfg.openDuration == 0 {
		cfg.openDuration = morph.OpenDuration
		if cfg.mode == dropMode {
			cfg.openDuration = morph.DropDuration
		} else if cfg.mode == customMode {
			cfg.openDuration = 280 * time.Millisecond
		}
	}
	if cfg.closeDuration == 0 {
		cfg.closeDuration = morph.CloseDuration
		if cfg.mode == dropMode {
			cfg.closeDuration = morph.DropDuration
		} else if cfg.mode == customMode {
			cfg.closeDuration = 200 * time.Millisecond
		}
	}
	clock := morph.Transition{}
	sample := ui.NewSignal(clock)
	advance := func() bool {
		duration := cfg.openDuration
		if clock.Returning {
			duration = cfg.closeDuration
		}
		clock.Advance(c.Now(), duration, c.Preferences().ReduceMotion)
		pop.progress.Set(clock.Progress())
		pop.elapsed.Set(time.Duration(clock.Time * float64(duration)))
		sample.Set(clock)
		return clock.Running()
	}
	if cfg.hasManual {
		ui.Watch(cfg.manualProgress, func(v, _ float32) { clock.Seek(float64(v)); advance() })
	} else {
		loop := ui.OnFrame(func(ui.Frame) bool { return advance() })
		ui.Watch(open.Get, func(shown, _ bool) {
			if shown != clock.Open {
				clock.Play(c.Now(), shown)
			}
			if advance() {
				loop.Start()
			}
		})
	}
	readTheme := cfg.policy.Track(c, face.FloatingContainer, cfg.skin == skinCustom)
	ui.Show(func() bool { v := sample.Get(); return v.Progress() > 0 || v.Running() }, func() {
		mountPanel(c, readTheme, anchor, open, content, cfg, pop, func(canvas, panel ui.Element) {
			ui.OnCleanup(func() {
				if fadeTrigger != nil {
					fadeTrigger(1)
				}
				if cfg.mode == iosMode && anchor.Element.Valid() {
					// A zero Inset is an unset style attribute and leaves the last
					// animated clip in place. Zero percent explicitly spans the anchor.
					cfg.iosFace(anchor.Element).Style(sty.Opacity(1), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0), sty.ClipInset(sty.Inset{Percent: true})).Blur(0)
				}
			})
			type timedInputs struct {
				skin         morph.Skin
				t            theme.Theme
				v            morph.Transition
				opened       bool
				fromRadius   float32
				tint         sty.Color
				anchorBounds ui.Rect
				panelBounds  ui.Rect
			}
			ui.WatchFunc(func() timedInputs {
				t := readTheme()
				panel.Size().Get()
				anchor.Element.Size().Get()
				c.Size().Get()
				panel.AttachedPlacement()
				in := timedInputs{
					skin:         cfg.resolveSkin(),
					t:            t,
					v:            sample.Get(),
					opened:       open.Get(),
					fromRadius:   anchor.cornerRadius(t.ControlRadius),
					anchorBounds: anchor.Element.LayoutBounds(),
					panelBounds:  panel.LayoutBounds(),
				}
				if cfg.mode != dropMode {
					in.tint = anchor.surfaceTint()
				}
				return in
			}, func(in, _ timedInputs) {
				t := in.t
				v := in.v
				curCfg := cfg
				curCfg.skin = in.skin
				curCfg.radius = cfg.panelRadius(t)
				curAnchor := anchor
				curAnchor.CornerRadius = in.fromRadius
				if curCfg.mode == dropMode {
					pop.mergeRadius.Set(applyDrop(c, t, curAnchor, canvas, panel, curCfg, v.Progress(), in.opened, fadeTrigger))
				} else if curCfg.mode == customMode {
					pop.mergeRadius.Set(applyCustom(c, t, curAnchor, canvas, panel, curCfg, &v, in.opened))
				} else {
					curAnchor.SurfaceTint = in.tint
					pop.mergeRadius.Set(applyIOS(c, t, curAnchor, canvas, panel, curCfg, &v, in.opened))
				}
			}, nil)
		})
	})
	return pop
}

func (cfg config) panelRadius(t theme.Theme) float32 {
	if cfg.hasRadius {
		return cfg.radius
	}
	switch cfg.mode {
	case dropMode:
		return 31
	case iosMode:
		return 2 * t.Radius
	default:
		return 1.25 * t.Radius
	}
}

// mountPanel installs the canvas beneath a native attached layer. Attachment
// handles flipping, clipping to the window and presses on the anchor.
func mountPanel(c *ui.Context, readTheme func() theme.Theme, anchor Anchor, open *ui.Signal[bool], content func(), cfg config, pop *Popup, draw func(canvas, panel ui.Element)) {
	trigger := anchor.Element
	var canvas ui.Element
	ui.Overlay(func() {
		canvas = ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).IgnoreInput(true)
	})
	place := ui.Placement{Side: ui.SideBottom, Align: sty.Start, Offset: cfg.gap, MatchWidth: cfg.matchWidth}
	switch cfg.placement {
	case TopStart, TopCenter, TopEnd:
		place.Side = ui.SideTop
	case RightStart, RightCenter:
		place.Side = ui.SideRight
	case LeftStart, LeftCenter:
		place.Side = ui.SideLeft
	}
	switch cfg.placement {
	case BottomCenter, TopCenter, RightCenter, LeftCenter:
		place.Align = sty.Center
	case BottomEnd, TopEnd:
		place.Align = sty.End
	}
	if cfg.mode == iosMode {
		a := trigger.LayoutBounds()
		if !cfg.placement.horizontal() && place.Align == sty.Start && cfg.width > 0 && a.X+cfg.width > c.Size().Peek().Width-4 && a.X+a.W >= cfg.width+4 {
			place.Align = sty.End
		}

		if cfg.placement.horizontal() {
			place.Offset -= a.W
		} else {
			place.Offset -= a.H
		}
	}
	build := func(panel ui.Element) {
		pop.Element = panel
		ui.OnCleanup(func() {
			pop.Element = ui.Element{}
			pop.mergeRadius.Set(0)
			if anchor.ReplaceSurface != nil {
				anchor.ReplaceSurface(nil)
			}
		})
		panel.Role(ui.RolePopup).FocusRing(false).Style(
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
			sty.Radius(func() float32 { return cfg.panelRadius(readTheme()) }),
			sty.Overflow(sty.Clip),
		)
		if cfg.width > 0 {
			panel.Style(sty.Width(cfg.width))
		} else if cfg.matchWidth && cfg.hasManual {
			panel.Style(sty.Width(func() float32 { return trigger.Size().Get().Width }))
		}
		if cfg.title != "" {
			panel.Label(cfg.title)
		}
		dismiss := func() {
			if open.Peek() {
				if panel.FocusWithin() {
					trigger.Focus()
				}
				open.Set(false)
				if cfg.onDismiss != nil {
					cfg.onDismiss()
				}
			}
		}
		if !cfg.hasManual {
			canvas.OverlayShortcut(0, ui.KeyEscape, func() {
				if open.Peek() {
					dismiss()
				}
			})
			panel.OnPressOutside(dismiss)
		}
		draw(canvas, panel)
		buildPanel(readTheme, panel, content, cfg, dismiss)
	}
	if !cfg.hasManual {
		ui.AttachTo(trigger, place, build)
		return
	}
	// The full hit box of an attached layer intercepts presses even when
	// its element ignores input. A scrubbed preview must leave all the
	// neighboring controls usable, including those under its final bounds.
	ui.Overlay(func() {
		panel := cfg.policy.Column(func() bool { return true }).Style(sty.Position(sty.Absolute))
		panel.Style(sty.Dynamic(func() sty.Attr {
			trigger.Size().Get()
			a := trigger.LayoutBounds()
			win, sz := c.Size().Get(), panel.Size().Get()
			loc := previewPosition(a, sz, win, cfg, c.Direction() == ui.RightToLeft)
			return sty.Of(sty.Left(loc.X), sty.Top(loc.Y))
		}))
		build(panel)
		panel.IgnoreInput(true)
	})
}

// previewPosition aligns the non-interactive preview to its source.
func previewPosition(a ui.Rect, panel, win ui.Size, cfg config, rtl bool) ui.Point {
	const margin = 4
	horizontal := cfg.placement.horizontal()
	reverse := cfg.placement == TopStart || cfg.placement == TopCenter || cfg.placement == TopEnd || cfg.placement == LeftStart || cfg.placement == LeftCenter
	start, extent, depth, room := a.Y, a.H, panel.Height, win.Height
	cross, span, width, limit := a.X, a.W, panel.Width, win.Width
	if horizontal {
		start, extent, depth, room, cross, span, width, limit = cross, span, width, limit, start, extent, depth, room
	}
	gap := cfg.gap
	if cfg.mode == iosMode {
		gap -= extent
	}
	before, after := start-gap, room-start-extent-gap
	if reverse && before < depth+margin && after > before || !reverse && after < depth+margin && before > after {
		reverse = !reverse
	}
	main := start + extent + gap
	if reverse {
		main = start - gap - depth
	}
	switch cfg.placement {
	case TopCenter, BottomCenter, LeftCenter, RightCenter:
		cross += (span - width) / 2
	case TopEnd, BottomEnd:
		if !rtl {
			cross += span - width
		}
	default:
		if !horizontal && rtl {
			cross += span - width
		}
	}
	main = max(margin, min(main, room-depth-margin))
	cross = max(margin, min(cross, limit-width-margin))
	if horizontal {
		return ui.Point{X: main, Y: cross}
	}
	return ui.Point{X: cross, Y: main}
}

const footerPadY = 12

func buildPanel(readTheme func() theme.Theme, panel ui.Element, content func(), cfg config, dismiss func()) {
	pad := cfg.padding
	// Build popup children (header, body, optional footer).
	panel.Style(sty.Gap(10))
	if cfg.footer != nil {
		panel.Style(sty.Padding(pad, 0, 0, 0))
	} else {
		panel.Style(sty.Padding(pad, 0, pad, 0))
	}
	panel.Children(func() {
		if cfg.title != "" || cfg.description != "" || cfg.closable {
			ui.Row().Style(sty.Padding(0, pad, 0, pad), sty.Gap(10), sty.Align(sty.Start)).Children(func() {
				ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
					if cfg.title != "" {
						ui.Text(cfg.title).Style(sty.FontSize(14), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
					}
					if cfg.description != "" {
						ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					}
				})
				if cfg.closable {
					cls := ui.ButtonBase().Style(sty.Width(22), sty.Height(22), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false).Label("Close")
					hover := ui.NewSignal(false)
					cls.OnHover(hover.Set)
					hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get()) }, motion.Color)
					scale := motion.PressScale(cls, .88)
					cls.Style(sty.Scale(scale.Get), sty.TextColor(func() sty.Color {
						t := readTheme()
						return t.MutedText.MixOklab(t.Foreground, hov.Get())
					}), sty.Background(func() sty.Color { return readTheme().Hover.Alpha(hov.Get()) }))
					cls.Children(func() {
						ui.Icon(closeIcon).Style(sty.Width(13), sty.Height(13))
					})
					cls.OnClick(dismiss)
				}
			})
		}
		if content != nil {
			ui.Column().Style(sty.Padding(0, pad, 0, pad), sty.Gap(8)).Children(content)
		}
		if cfg.footer != nil {
			ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.End), sty.Gap(8), sty.Padding(footerPadY, pad), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.BorderWidth(t.Hairline, 0, 0, 0), sty.BorderColor(t.Border), sty.Background(t.Muted.Alpha(0.35)))
			})).Children(cfg.footer)
		}
	})

}
func rectOf(el ui.Element) ui.Rect {
	if r := el.Bounds(); r.W > 0 && r.H > 0 {
		return r
	}
	return el.LayoutBounds()
}

func splitAtTrigger(anchor, target ui.Rect, direction ui.Point) (back, front ui.Rect) {
	return splitAtTriggerOffset(anchor, target, direction, 0)
}

func splitAtTriggerOffset(anchor, target ui.Rect, direction ui.Point, pull float32) (back, front ui.Rect) {
	const padding = 48 // Room for the bridge and its refracted edge.
	x0, y0 := min(anchor.X, target.X)-padding, min(anchor.Y, target.Y)-padding
	x1 := max(anchor.X+anchor.W, target.X+target.W) + padding
	y1 := max(anchor.Y+anchor.H, target.Y+target.H) + padding
	if direction.X != 0 {
		edge := anchor.X + anchor.W*(1+direction.X)/2 + direction.X*pull
		back = ui.Rect{X: x0, Y: y0, W: edge - x0, H: y1 - y0}
		front = ui.Rect{X: edge, Y: y0, W: x1 - edge, H: y1 - y0}
	} else {
		edge := anchor.Y + anchor.H*(1+direction.Y)/2 + direction.Y*pull
		back = ui.Rect{X: x0, Y: y0, W: x1 - x0, H: edge - y0}
		front = ui.Rect{X: x0, Y: edge, W: x1 - x0, H: y1 - edge}
	}
	if direction.X < 0 || direction.Y < 0 {
		return front, back
	}
	return back, front
}

type morphFrame struct {
	rect       ui.Rect
	radius     float32
	direction  ui.Point
	merge      float32
	rootSpread float32
	neckBias   float32
	stretch    float32
}

func (f morphFrame) stretchedAnchor(r ui.Rect) ui.Rect {
	dx, dy := f.stretch*f.direction.X, f.stretch*f.direction.Y
	r.X += min(dx, 0)
	r.Y += min(dy, 0)
	r.W += max(dx, -dx)
	r.H += max(dy, -dy)
	return r
}

func (f morphFrame) anchorRadii(radius float32) [4]float32 {
	radii := corner.Uniform(radius)
	facing := radius + f.stretch*1.45
	switch f.direction {
	case ui.Point{X: -1}:
		radii[0], radii[3] = facing, facing
	case ui.Point{X: 1}:
		radii[1], radii[2] = facing, facing
	case ui.Point{Y: -1}:
		radii[0], radii[1] = facing, facing
	default:
		radii[2], radii[3] = facing, facing
	}
	return radii
}

func panelBloom(sizeStart, size float32) float32 {
	return smoothstep(lerp(sizeStart, 1, 0.62), 1, size)
}

func morphGeometry(anchor, target ui.Rect, radius float32, cfg config, channels popupMotion, stretchAnchor bool) morphFrame {
	if anchor.W <= 0 || anchor.H <= 0 {
		return morphFrame{rect: target, radius: radius}
	}

	// Work in coordinates where X is across the attachment and Y is along
	// it. The laid-out target determines the sign, including viewport flips.
	horizontal := cfg.placement.horizontal()
	if horizontal {
		anchor = ui.Rect{X: anchor.Y, Y: anchor.X, W: anchor.H, H: anchor.W}
		target = ui.Rect{X: target.Y, Y: target.X, W: target.H, H: target.W}
	}
	sign := float32(1)
	if target.Y+target.H/2 < anchor.Y+anchor.H/2 {
		sign = -1
	}

	travel := motion.Clamp01(channels.travel)
	size := motion.Clamp01(channels.size)
	anchorShort := min(anchor.W, anchor.H)
	seed := max(1, min(anchorShort*0.32, target.W, target.H))

	// First collect a rounded drop near the anchor. Keep its body compact
	// through the pull, then let it spread into the panel as it settles.
	dropWidth := max(seed, min(target.W, target.H*0.82, anchorShort*1.48))
	dropLength := min(target.H, dropWidth*1.23)
	drop := smoothstep(cfg.sizeStart, lerp(cfg.sizeStart, 1, 0.56), size)
	spread := panelBloom(cfg.sizeStart, size)
	extend := smoothstep(lerp(cfg.sizeStart, 1, 0.55), 1, size)
	width := lerp(lerp(seed, dropWidth, drop), target.W, spread)
	length := lerp(lerp(seed, dropLength, drop), target.H, extend)

	// Expand around the point on the near edge facing the button, including
	// start/end-aligned and viewport-clamped panels.
	anchorX := anchor.X + anchor.W/2
	origin := motion.Clamp01((anchorX - target.X) / target.W)
	x := lerp(anchorX, target.X+origin*target.W, smoothstep(0.15, 0.96, travel))

	// A bounded overshoot stretches with the pull and relaxes back into the
	// resting rectangle. The spring retains velocity on rapid toggles.
	overshoot := min(max(channels.travel-1, 0), 0.2)
	width *= 1 - 0.24*overshoot
	length *= 1 + 0.45*overshoot
	x -= width * lerp(0.5, origin, spread)

	anchorFace := anchor.Y + anchor.H*(1+sign)/2
	targetFace := target.Y + target.H*(1-sign)/2
	seedFace := anchor.Y + anchor.H/2 - sign*seed/2
	pull := float32(math.Pow(float64(travel), float64(cfg.leadPower)))
	face := lerp(seedFace, targetFace, pull) + sign*overshoot*min(26, target.H*0.27)
	y := face - length*(1-sign)/2

	roundest := min(width, length) / 2
	curRadius := lerp(roundest, min(radius, roundest), smoothstep(0.08, 0.95, spread))
	frame := morphFrame{
		rect:      ui.Rect{X: x, Y: y, W: width, H: length},
		radius:    curRadius,
		direction: ui.Point{Y: sign},
	}
	if horizontal {
		frame.rect = ui.Rect{X: y, Y: x, W: length, H: width}
		frame.direction = ui.Point{X: sign}
	}
	if cfg.merge <= 0 {
		return frame
	}

	phase := channels.adhesion
	pinchOff := (cfg.pinchStart + cfg.pinchEnd) / 2
	grow := smoothstep(0.06, 0.34, phase) * motion.Clamp01(cfg.merge/8)
	if stretchAnchor {
		restGap := max(0, sign*(targetFace-anchorFace))
		pull := max(0, sign*(face-anchorFace)+length)
		maxPull := min(anchorShort*0.28, max(5, restGap*0.45), 11.5)
		pullGain := smoothstep(0, max(12, restGap+anchorShort*0.4), pull)
		if phase <= pinchOff {
			// Bow the button toward the emerging drop while the bridge holds tension,
			// easing slightly as the waist thins before snap.
			tension := grow * pullGain * (1 - 0.30*smoothstep(cfg.pinchStart, pinchOff, phase))
			frame.stretch = maxPull * tension
		} else {
			// After pinch-off, snap the deformed button back to its resting shape
			// with a subtle underdamped elastic recoil.
			u := motion.Clamp01((phase - pinchOff) / (cfg.pinchEnd - pinchOff))
			release := 0.70 * maxPull * grow * pullGain
			recoil := (1 - u) * (1 - u) * float32(math.Cos(1.20*math.Pi*float64(u)))
			frame.stretch = max(-0.8, release*recoil)
		}
	}
	gap := max(0, sign*(face-anchorFace)-max(0, frame.stretch))
	// The thinning neck moves toward the anchor and leaves a longer tail
	// on the drop. Introduce the bias while the meniscus is stretching.
	frame.neckBias = 0.65 * smoothstep(0.25, pinchOff, phase)

	// Between facing edges the fractional waist width is sqrt(1-2*gap/k).
	// Ease the width directly so even a short bridge visibly thins.
	// The floor keeps a finite blend while the faces are touching.
	waist := 1 - smoothstep(cfg.pinchStart, pinchOff, phase)
	critical := 2 * gap
	blend := max(critical, 1)
	merge := critical + cfg.merge*waist*waist*blend/(blend+cfg.merge*(1-waist*waist))
	if phase > pinchOff {
		// Only a few display frames remain after pinch-off. Use one smooth
		// compression and recovery, reversible on the same adhesion clock.
		// Bound the travel on large panels and conserve the projected area.
		u := motion.Clamp01((phase - pinchOff) / (1 - pinchOff))
		pulse := 4 * u * (1 - u)
		recoil := pulse * pulse * motion.Clamp01(cfg.merge/24)
		compression := min(.035, 4/max(width, length)) * recoil
		shift := min(2, gap*.18) * recoil
		w, h := width/(1-compression), length*(1-compression)
		body := ui.Rect{X: x + (width-w)/2, Y: y + (length-h)/2 + sign*shift, W: w, H: h}
		if horizontal {
			body = ui.Rect{X: body.Y, Y: body.X, W: h, H: w}
		}
		frame.rect = body
		frame.radius = min(frame.radius, min(w, h)/2)

		// Recompute the gap at the moving lip. Using the old distance
		// would make the filament disappear as soon as the panel recoils.
		gap = max(0, sign*(face-anchorFace)-max(0, frame.stretch)+shift+(length-h)/2)
		remaining := motion.Clamp01((cfg.pinchEnd - phase) / (cfg.pinchEnd - pinchOff))
		tip := gap / 2 * remaining * remaining
		merge = gap + 2*float32(math.Sqrt(float64(tip*(gap-tip))))
	}
	fade := 1 - smoothstep(lerp(pinchOff, cfg.pinchEnd, 0.74), cfg.pinchEnd, phase)
	frame.merge = grow * fade * merge
	return frame
}

func materialFor(cfg config, t theme.Theme) liquid.Material {
	var m liquid.Material
	switch cfg.skin {
	case skinCustom:
		m = cfg.customMat
	case skinLiquid:
		m = liquid.Material{
			Style:      liquid.Clear,
			Refraction: 40,
			Bezel:      18,
			Specular:   true,
			Tint:       cfg.tint,
		}
	case skinSolid:
		tint := cfg.tint
		if tint.A == 0 {
			tint = t.Popover
		}
		m = liquid.Material{
			Style:      liquid.Regular,
			Refraction: 26,
			Bezel:      14,
			Specular:   true,
			Tint:       tint,
		}
	default: // skinLens
		m = liquid.Material{
			Style:      liquid.Regular,
			Refraction: 38,
			Bezel:      18,
			Specular:   true,
			Tint:       cfg.tint,
		}
	}
	return applyOptics(m, cfg)
}

func applyOptics(m liquid.Material, cfg config) liquid.Material {
	if cfg.hasRefraction {
		m.Refraction = cfg.refraction
	}
	if cfg.bezel > 0 {
		m.Bezel = cfg.bezel
	}
	if cfg.softwareLens {
		m.SoftwareLens = true
	}
	return m
}

func lerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	t := motion.Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}
