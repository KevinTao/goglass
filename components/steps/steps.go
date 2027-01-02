// Package steps draws Solid Glass's multi-step progress indicator — circular
// glass step nodes connected by luminous progress tracks, with an optional
// attached frosted-glass callout card whose pointer glides smoothly to the
// active step — for mygo's native UI.
//
//	steps.New(app.step, []steps.Item{
//		{Title: "Profile Info"},
//		{Title: "Experience"},
//		{Title: "Preferences", Content: func() { ... }},
//		{Title: "Finish"},
//	}, steps.Clickable(true))
//
// Every surface honours Solid Glass's three faces: Solid (default), Liquid,
// Lens and LiquidWith, as well as ReduceMotion and ReduceTransparency.
package steps

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Status optionally overrides a step's derived visual state.
type Status int

const (
	// StatusAuto derives the step's state from the active index: steps before
	// active are completed, the active step is current, and later steps are
	// pending.
	StatusAuto Status = iota
	// StatusPending draws the step as upcoming.
	StatusPending
	// StatusActive marks the current step with a ripple when motion is enabled.
	StatusActive
	// StatusCompleted draws the step as completed with a check badge.
	StatusCompleted
	// StatusError highlights the step in the theme's destructive color.
	StatusError
)

// Item describes one step in a Steps indicator.
type Item struct {
	// Title is the primary label shown beneath the step circle.
	Title string
	// TitleFunc, when non-nil, dynamically supplies the step title in place
	// without rebuilding the step node or interrupting animations.
	TitleFunc func() string
	// Description is an optional secondary muted line below Title.
	Description string
	// DescriptionFunc, when non-nil, dynamically supplies the step description
	// in place without rebuilding the step node.
	DescriptionFunc func() string
	// Label optionally replaces the 1-based step number inside the circle when
	// the step is active or pending (e.g. "A", "01", "I").
	Label string
	// Icon optionally replaces the step number/Label inside the circle when the
	// step is active or pending.
	Icon *ui.SVG
	// IconSpec optionally replaces the step number/Label with a unified icon.Spec
	// (SVG, SF Symbol, or animated PulsoIcon).
	IconSpec icon.Spec
	// CompletedIcon optionally replaces the default animated checkmark inside
	// the circle when the step is completed.
	CompletedIcon *ui.SVG
	// CompletedIconSpec optionally replaces the completed checkmark with a
	// unified icon.Spec.
	CompletedIconSpec icon.Spec
	// ErrorIcon optionally replaces the default cross icon inside the circle
	// when the step has StatusError.
	ErrorIcon *ui.SVG
	// ErrorIconSpec optionally replaces the error icon with a unified icon.Spec.
	ErrorIconSpec icon.Spec
	// Badge optionally renders completely custom content inside the step circle
	// for the given resolved status, overriding Icon, Label and default marks.
	Badge func(Status)
	// Status overrides the state derived from the active index.
	Status Status
	// Disabled prevents clicking this step when Clickable is enabled.
	Disabled bool
	// DisabledFunc, when non-nil, dynamically controls whether this step is
	// disabled in place.
	DisabledFunc func() bool
	// Content optionally renders inside the attached glass card when this step
	// is active (either pinned below or emerging via the liquid popup).
	Content func()
}

func (it Item) resolveTitle() string {
	if it.TitleFunc != nil {
		return it.TitleFunc()
	}
	return it.Title
}

func (it Item) resolveDescription() string {
	if it.DescriptionFunc != nil {
		return it.DescriptionFunc()
	}
	return it.Description
}

func (it Item) isDisabled() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc()
	}
	return it.Disabled
}

// CardMode selects how the step content card is displayed below the steps bar.
type CardMode int

const (
	// CardPinned keeps the frosted glass callout card always visible below the
	// steps track, with its pointer gliding to the active step (default).
	CardPinned CardMode = iota
	// CardPopup hides the card initially and opens it via the Liquid Glass
	// metaball morphing popup (components/popup) anchored to the clicked step.
	CardPopup
)

func (m CardMode) apply(cfg *config) { cfg.cardMode = m }

// Size selects the step circle diameter, connector thickness and typography.
type Size int

const (
	// SM draws compact 28 DIP step circles.
	SM Size = iota
	// MD draws 38 DIP step circles: the default.
	MD
	// LG draws 46 DIP step circles.
	LG
)

// Sizes lists all step indicator sizes.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a Steps indicator before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Tint sets the accent color for completed steps, the active glass ring and
// completed connectors. A Transparent tint keeps theme.Progress.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Clickable allows clicking any non-disabled step node to activate it.
func Clickable(clickable bool) Option {
	return optionFunc(func(cfg *config) { cfg.clickable = clickable })
}

// ClickableCompleted allows clicking completed steps to jump back to them
// while keeping upcoming steps non-interactive.
func ClickableCompleted(clickable bool) Option {
	return optionFunc(func(cfg *config) { cfg.clickableCompleted = clickable })
}

// ShowNumbers controls whether 1-based step numbers appear inside active and
// pending circles (true by default).
func ShowNumbers(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showNumbers = show })
}

// CompletedIcon replaces the default animated checkmark for all completed
// steps (can still be overridden per step via Item.CompletedIcon).
func CompletedIcon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.completedIcon = ic; cfg.completedIconSpec = icon.Spec{} })
}

// CompletedIconSpec replaces the default completed checkmark across all steps
// with a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon).
func CompletedIconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.completedIconSpec = spec })
}

// ErrorIcon replaces the default error cross icon for all error steps (can
// still be overridden per step via Item.ErrorIcon).
func ErrorIcon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.errorIcon = ic; cfg.errorIconSpec = icon.Spec{} })
}

// ErrorIconSpec replaces the default error icon across all steps with a
// unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon).
func ErrorIconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.errorIconSpec = spec })
}

// PopupOpen binds external open/close state for CardPopup mode. When omitted,
// Steps manages the popup open state internally.
func PopupOpen(open *ui.Signal[bool]) Option {
	return optionFunc(func(cfg *config) { cfg.popupOpen = open })
}

// PopupMotion selects the opening/closing animation for CardPopup mode
// (popup.LiquidPreset, popup.DropPreset, popup.IOSPreset, or custom Motion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

// Content renders the body of the attached glass callout card for the active
// step index. Per-item Item.Content takes precedence when set.
func Content(build func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.content = build })
}

// CardWidth sets an explicit width in DIPs for the attached glass callout card.
// When zero (the default), the callout card spans the full width of the steps
// container.
func CardWidth(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.cardWidth = dips
		}
	})
}

// CardPadding sets the inner padding of the attached glass callout card in
// DIPs (20 by default).
func CardPadding(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.cardPadding = dips
		}
	})
}

// Label sets the accessible name of the steps group.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Label[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.label = fn })
}

// Disabled greys out the entire steps indicator and disables interaction.
// Accepts a static bool, *ui.Signal[bool], *ui.Memo[bool], or func() bool.
func Disabled[V ui.BoolValue](disabled V) Option {
	fn := values.Bool(disabled)
	return optionFunc(func(cfg *config) { cfg.disabled = fn })
}

// OnChange runs fn whenever the user clicks a step to change the active index.
func OnChange(fn func(int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Skin selects the surface skin (Solid, Liquid, or Lens) and updates in place
// without rebuilding the steps subtree when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the step nodes and callout card in Solid Glass (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the step nodes and callout card on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the step nodes and callout card with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the glass surfaces with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
		cfg.skin = skinCustom
		cfg.face = m
	})
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Feedback configures decorative hover and press feedback intensity for
// interactive step nodes.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource feedback.Source
	policy             face.SurfacePolicy
	size               Size
	tint               sty.Color
	clickable          bool
	clickableCompleted bool
	showNumbers        bool
	completedIcon      *ui.SVG
	errorIcon          *ui.SVG
	completedIconSpec  icon.Spec
	errorIconSpec      icon.Spec
	cardMode           CardMode
	popupOpen          *ui.Signal[bool]
	popupMotion        popup.Motion
	content            func(int)
	cardWidth          float32
	cardPadding        float32
	label              func() string
	disabled           func() bool
	onChange           func(int)
	skin               skin
	skinFn             func() theme.Skin
	face               ui.Material
}

func (cfg config) isDisabled() bool {
	return cfg.disabled != nil && cfg.disabled()
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.face != nil {
		return skinCustom
	}
	if cfg.skinFn != nil {
		switch cfg.skinFn() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return cfg.skin
}

// Steps is a built multi-step indicator element.
type Steps struct {
	ui.Element
}

var (
	errorIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)

type metrics struct {
	circle    float32
	ringPad   float32
	trackH    float32
	numSize   float32
	titleSize float32
	descSize  float32
	checkSize float32
	cardGap   float32
	caretH    float32
	caretW    float32
}

func sizeMetrics(s Size) metrics {
	switch s {
	case SM:
		return metrics{
			circle: 28, ringPad: 6, trackH: 2.5,
			numSize: 12.5, titleSize: 12, descSize: 11,
			checkSize: 11, cardGap: 12, caretH: 9, caretW: 22,
		}
	case LG:
		return metrics{
			circle: 46, ringPad: 8, trackH: 3.5,
			numSize: 18, titleSize: 14, descSize: 12.5,
			checkSize: 15, cardGap: 18, caretH: 12, caretW: 28,
		}
	default:
		return metrics{
			circle: 38, ringPad: 7, trackH: 3,
			numSize: 15.5, titleSize: 13, descSize: 11.5,
			checkSize: 13, cardGap: 16, caretH: 11, caretW: 26,
		}
	}
}

type blurPane struct {
	blur glass.Blur
	fill sty.Color
}

func (m blurPane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if !p.Preferences().ReduceTransparency {
		m.blur.PaintMaterial(p, r, radii)
	}
	if m.fill.A > 0 {
		p.FillRadii(r, radii, m.fill)
	}
}

type stepSurface func(*ui.Painter, ui.Rect)

func (s stepSurface) PaintMaterial(p *ui.Painter, box ui.Rect, _ [4]float32) {
	s(p, box)
}

func stepBody(items []Item, idx int, fallback func(int)) func() {
	if idx < 0 || idx >= len(items) {
		return nil
	}
	if items[idx].Content != nil {
		return items[idx].Content
	}
	if fallback != nil {
		i := idx
		return func() { fallback(i) }
	}
	return nil
}

// New builds a glass multi-step indicator bound to active.
// Clicking an interactive step automatically updates active (active.Set(i))
// before invoking OnChange.
func New(active *ui.Signal[int], items []Item, opts ...Option) Steps {
	c := ui.Current()
	cfg := config{
		size:        MD,
		showNumbers: true,
		cardPadding: 20,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	m := sizeMetrics(cfg.size)
	accentFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A != 0 {
			return cfg.tint
		}
		return t.Progress
	}

	n := len(items)
	if active == nil {
		active = ui.NewSignal(0)
	}
	current := ui.NewMemo(func() int { return max(0, min(n, active.Get())) })
	root := ui.Column().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).
		Role(ui.RoleNavigation).Style(sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	root.Label(func() string {
		if cfg.label != nil {
			if s := cfg.label(); s != "" {
				return s
			}
		}
		return "Steps"
	})
	root.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return .5
		}
		return 1
	}))
	if n == 0 {
		return Steps{Element: root}
	}
	position := func() float32 { return float32(min(current.Get(), n-1)) }
	progress := ui.AnimateTo(position, motion.Toggle)
	caret := ui.AnimateTo(func() float32 { return (position() + .5) / float32(n) }, motion.Pop)
	if cfg.popupOpen == nil {
		cfg.popupOpen = ui.NewSignal(false)
	}
	var headerRect ui.Rect
	root.Children(func() {
		// Step header row: evenly spaced columns with connectors painted underneath.
		header := ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Start))

		// Paint horizontal connectors behind the step circles.
		nodeBox := m.circle + 2*m.ringPad
		circleCenterY := m.ringPad + m.circle/2
		ui.Effect(func() { readTheme(); cfg.resolveSkin(); progress.Get(); current.Get(); header.Repaint() })
		header.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			accent := accentFor(t)
			cur, animProg := current.Peek(), progress.Peek()
			headerRect = r
			if n < 2 || r.W <= 0 {
				return
			}
			colW := r.W / float32(n)
			cy := r.Y + circleCenterY
			reduceTrans := p.Preferences().ReduceTransparency

			for i := 0; i < n-1; i++ {
				cx1 := r.X + (float32(i)+0.5)*colW
				cx2 := r.X + (float32(i+1)+0.5)*colW
				// Span cleanly from edge of circle i to edge of circle i+1.
				x1 := cx1 + m.circle/2 - 1
				x2 := cx2 - m.circle/2 + 1
				if x2 <= x1 {
					continue
				}
				segW := x2 - x1
				trackRect := ui.Rect{
					X: x1,
					Y: cy - m.trackH/2,
					W: segW,
					H: m.trackH,
				}
				trackRadius := m.trackH / 2

				// Base upcoming track (glass groove).
				var trackFill sty.Color
				if t.Dark {
					trackFill = sty.Oklch(1, 0, 0).Alpha(0.14)
				} else {
					trackFill = sty.Oklch(0.35, 0.02, 265).Alpha(0.18)
				}
				if reduceTrans {
					trackFill = opaqueTrackColor(t)
				}
				p.Fill(trackRect, trackFill, trackRadius)
				if !reduceTrans {
					// Subtle lower rim highlight for glass groove depth.
					rimRect := ui.Rect{X: x1 + 1, Y: trackRect.Y + trackRect.H, W: max(segW-2, 0), H: t.Hairline}
					face.Glint(p, rimRect, 0, t.WellRim.Alpha(0.6), 1)
				}

				// Animated completed fill.
				segStatus := resolveStatus(items[i], i, cur)
				segFill := clamp01(animProg - float32(i))
				if items[i].Status == StatusCompleted && segFill < 1 {
					segFill = 1
				}
				if segFill > 0.005 {
					barColor := accent
					if segStatus == StatusError {
						barColor = t.Destructive
					}
					fillW := segW * segFill
					fillRect := ui.Rect{
						X: x1,
						Y: trackRect.Y,
						W: fillW,
						H: m.trackH,
					}
					// Luminous soft glow behind active/completed connector.
					if !reduceTrans {
						glowAlpha := float32(0.24)
						if t.Dark {
							glowAlpha = 0.34
						}
						glowRect := ui.Rect{
							X: x1,
							Y: cy - m.trackH*2.1,
							W: fillW,
							H: m.trackH * 4.2,
						}
						p.FillGradient(glowRect, ui.LinearGradient{
							Angle: 180,
							Stops: []ui.GradientStop{
								{Color: sty.Transparent, At: 0},
								{Color: barColor.Alpha(glowAlpha), At: 0.5},
								{Color: sty.Transparent, At: 1},
							},
						}, m.trackH*2)
					}
					// Crisp gradient connector fill.
					lit := barColor.MixOklab(sty.RGB(255, 255, 255), 0.22)
					p.FillGradient(fillRect, ui.LinearGradient{
						Angle: 90,
						Stops: []ui.GradientStop{
							{Color: barColor, At: 0},
							{Color: lit, At: 0.55},
							{Color: barColor, At: 1},
						},
					}, trackRadius)
					// Specular top line along connector.
					specRect := ui.Rect{
						X: x1 + 1,
						Y: fillRect.Y,
						W: max(fillW-2, 0),
						H: t.Hairline,
					}
					face.Glint(p, specRect, 0, sty.RGB(255, 255, 255).Alpha(0.38), 1)
				}
			}
		})

		header.Children(func() {
			for i, item := range items {
				status := ui.NewMemo(func() Status { return resolveStatus(item, i, current.Get()) })
				itemBody := stepBody(items, i, cfg.content)
				canActivate := func() bool {
					return !cfg.isDisabled() && !item.isDisabled() && (cfg.clickable || cfg.clickableCompleted && status.Get() == StatusCompleted || cfg.cardMode == CardPopup && itemBody != nil)
				}
				activeAmount := ui.AnimateTo(func() float32 { return motion.Bool(status.Get() == StatusActive) }, motion.Toggle)
				completeAmount := ui.AnimateTo(func() float32 { return motion.Bool(status.Get() == StatusCompleted) }, motion.Toggle)
				check := ui.NewAnimated(1, ui.Animation{Duration: 360 * time.Millisecond, Ease: ui.EaseOut})
				ui.Watch(status.Get, func(st, prev Status) {
					if st == StatusCompleted {
						check.Jump(0)
						check.Set(1)
					}
				})
				col := ui.Column().Style(sty.Grow(1), sty.Align(sty.Center), sty.Gap(6))
				col.Children(func() {
					ui.DynamicOn(canActivate, func(canClick bool) {
						// Step circle container (button when clickable, box otherwise).
						var node ui.Element
						if canClick {
							node = ui.ButtonBase().Style(sty.Width(nodeBox), sty.Height(nodeBox), sty.Align(sty.Center), sty.Justify(sty.Center)).
								FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).
								Label(func() string { return stepAccessLabel(i, item, status.Get()) })
						} else {
							node = ui.Box().Style(sty.Width(nodeBox), sty.Height(nodeBox), sty.Align(sty.Center), sty.Justify(sty.Center)).
								Role(ui.RoleGroup).
								Label(func() string { return stepAccessLabel(i, item, status.Get()) })
						}

						hover := ui.NewSignal(false)
						node.OnHover(hover.Set)
						hovAmt := ui.AnimateTo(func() float32 {
							res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, canClick, c.Preferences())
							if res.Hover == feedback.None {
								return 0
							}
							return motion.Bool(hover.Get() && canClick)
						}, motion.Color)
						var light func() (float32, float32, float32)
						if canClick {
							light = glow.TrackFeedback(node, cfg.feedbackSource)
						}
						ui.Effect(func() {
							readTheme()
							cfg.resolveSkin()
							c.Preferences()
							status.Get()
							activeAmount.Get()
							completeAmount.Get()
							hovAmt.Get()
							node.Repaint()
						})
						innerRadius := m.circle / 2
						node.Draw(func(p *ui.Painter, r ui.Rect) {
							t := ui.Untrack(readTheme)
							accent := accentFor(t)
							st := status.Peek()
							activeAnim, compAnim, hov := activeAmount.Peek(), completeAmount.Peek(), hovAmt.Peek()
							var gs, gx, gy float32
							if light != nil {
								gs, gx, gy = light()
							}

							reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast
							cx := r.X + r.W/2
							cy := r.Y + r.H/2
							circleRect := ui.Rect{
								X: cx - m.circle/2,
								Y: cy - m.circle/2,
								W: m.circle,
								H: m.circle,
							}
							paintStepNode(p, r, circleRect, innerRadius, t, m, cfg, st, accent, activeAnim, compAnim, hov, reduceTrans)
							if gs > 0.004 {
								glow.Draw(p, circleRect, innerRadius, r.X+gx, r.Y+gy, gs, t.Dark)
							}
						})

						// Inner circle element for glass material (Liquid/Lens) and icon/number content.
						var inner ui.Element
						node.Children(func() {
							inner = ui.Box().Style(sty.Width(m.circle), sty.Height(m.circle), sty.Radius(innerRadius), sty.Align(sty.Center), sty.Justify(sty.Center))
							ui.Effect(func() {
								t := readTheme()
								inner.Material(nodeMaterial(cfg, cfg.resolveSkin(), c.Preferences(), t, status.Get(), accentFor(t)))
							})
							inner.Children(func() {
								ui.DynamicOn(status.Get, func(st Status) {
									if item.Badge != nil {
										item.Badge(st)
										return
									}
									switch st {
									case StatusCompleted:
										compSpec := icon.Resolve(item.CompletedIconSpec, item.CompletedIcon)
										if !compSpec.IsSet() {
											compSpec = icon.Resolve(cfg.completedIconSpec, cfg.completedIcon)
										}
										if compSpec.IsSet() {
											compSpec.Mount(icon.MountOptions{Size: m.checkSize + 3, StaticColor: sty.RGB(255, 255, 255)})
											return
										}
										// Iconic white translucent inner disc with stroke-animated tinted check.
										discSize := m.circle * 0.52
										disc := ui.Box().Style(sty.Width(discSize), sty.Height(discSize), sty.Radius(discSize/2), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Background(sty.RGB(255, 255, 255).Alpha(0.95)))
										disc.Style(sty.Scale(func() float32 { return .72 + .28*completeAmount.Get() }))
										ui.Effect(func() { readTheme(); check.Get(); disc.Repaint() })
										disc.Draw(func(p *ui.Painter, r ui.Rect) {
											drawFrac := check.Peek()
											if drawFrac > 0.01 {
												pad := r.W * 0.16
												markBox := ui.Rect{
													X: r.X + pad,
													Y: r.Y + pad,
													W: r.W - 2*pad,
													H: r.H - 2*pad,
												}
												drawCheckmark(p, markBox, accentFor(ui.Untrack(readTheme)), max(1.8, r.W*0.12), drawFrac)
											}
										})
									case StatusError:
										errSpec := icon.Resolve(item.ErrorIconSpec, item.ErrorIcon)
										if !errSpec.IsSet() {
											errSpec = icon.Resolve(cfg.errorIconSpec, cfg.errorIcon)
										}
										if !errSpec.IsSet() {
											errSpec = icon.SVG(errorIcon)
										}
										errSpec.Mount(icon.MountOptions{Size: m.checkSize + 2, StaticColor: sty.RGB(255, 255, 255)})
									default:
										txtColor := func() sty.Color {
											if st == StatusActive {
												return sty.RGB(255, 255, 255)
											}
											return readTheme().MutedText
										}
										weight := 600
										if st == StatusActive {
											weight = 700
										}
										switch {
										case item.IconSpec.IsSet() || item.Icon != nil:
											icon.Resolve(item.IconSpec, item.Icon).Mount(icon.MountOptions{Size: m.checkSize + 3, Color: txtColor})
										case item.Label != "":
											ui.Text(item.Label).Style(sty.FontSize(m.numSize), sty.FontWeight(weight), sty.TextColor(txtColor))
										case cfg.showNumbers:
											ui.Text(strconv.Itoa(i+1)).Style(sty.FontSize(m.numSize), sty.FontWeight(weight), sty.TextColor(txtColor))
										}
									}
								})
							})

							// Signature goglass press-grow & pointer-follow drag deformation.
						})
						if canClick {
							follow.Apply(c, node, node, follow.Options{
								Gain: func() float32 {
									return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences()).Gain
								},
							})
							node.OnClick(func() {
								changed := current.Peek() != i
								if changed {
									active.Set(i)
								}
								if cfg.cardMode == CardPopup && itemBody != nil {
									cfg.popupOpen.Set(changed || !cfg.popupOpen.Peek())
								}
								if changed {
									root.SetChanged()
									if cfg.onChange != nil {
										cfg.onChange(i)
									}
								}
							})
						}
						if cfg.cardMode == CardPopup && itemBody != nil {
							open := ui.NewSignal(false)
							ui.Watch(func() bool { return cfg.popupOpen.Get() && current.Get() == i }, func(v, _ bool) { open.Set(v) })
							cardW := cfg.cardWidth
							if cardW <= 0 {
								cardW = 320
							}
							popOpts := []popup.Option{
								popup.BottomCenter, popup.Width(cardW), popup.Padding(cfg.cardPadding), popup.Gap(34), popupFaceOption(cfg),
								popup.OnDismiss(func() {
									if current.Peek() == i {
										cfg.popupOpen.Set(false)
									}
								}),
							}
							if cfg.popupMotion.Valid() {
								popOpts = append(popOpts, cfg.popupMotion.PopupOption())
							}
							popup.NewAnchor(popup.Anchor{
								Element:      inner,
								CornerRadius: m.circle / 2,
								SurfaceTintFunc: func() sty.Color {
									t := readTheme()
									if item.Status == StatusError {
										return t.Destructive
									}
									return accentFor(t)
								},
								ReplaceSurface: func(paint func(*ui.Painter, ui.Rect)) {
									if !inner.Valid() {
										return
									}
									if paint != nil {
										inner.Material(stepSurface(paint))
									} else {
										t := ui.Untrack(readTheme)
										inner.Material(nodeMaterial(cfg, ui.Untrack(cfg.resolveSkin), ui.Untrack(c.Preferences), t, status.Peek(), accentFor(t)))
									}
								},
							}, open, itemBody, popOpts...)
						}
						hasTitle := item.Title != "" || item.TitleFunc != nil
						hasDesc := item.Description != "" || item.DescriptionFunc != nil
						if hasTitle || hasDesc {
							labelCol := ui.Column().Style(sty.Align(sty.Center), sty.Gap(2), sty.Padding(0, 4))
							labelCol.Children(func() {
								if hasTitle {
									titleColor := func() sty.Color {
										t := readTheme()
										switch status.Get() {
										case StatusActive, StatusCompleted:
											return t.Foreground
										case StatusError:
											return t.Destructive
										default:
											return t.MutedText
										}
									}
									ui.Show(func() bool { return item.resolveTitle() != "" }, func() {
										ui.Text(item.resolveTitle).Style(
											sty.FontSize(m.titleSize),
											sty.Dynamic(func() sty.Attr {
												weight := 500
												switch status.Get() {
												case StatusActive, StatusError:
													weight = 600
												}
												return sty.FontWeight(weight)
											}),
											sty.TextColor(titleColor),
											sty.TextAlign(sty.Center),
										)
									})
								}
								if hasDesc {
									ui.Show(func() bool { return item.resolveDescription() != "" }, func() {
										ui.Text(item.resolveDescription).Style(
											sty.FontSize(m.descSize),
											sty.FontWeight(400),
											sty.TextColor(func() sty.Color { return readTheme().MutedText }),
											sty.TextAlign(sty.Center),
										)
									})
								}
							})
						}
					})
				})
			}
		})
		if cfg.cardMode != CardPopup {
			ui.DynamicOn(current.Get, func(cur int) {
				if bodyFn := stepBody(items, cur, cfg.content); bodyFn != nil {
					buildCalloutCard(readTheme, m, cfg, &headerRect, caret, bodyFn)
				}
			})
		}
	})
	return Steps{Element: root}
}

func resolveStatus(item Item, idx, active int) Status {
	if item.Status != StatusAuto {
		return item.Status
	}
	switch {
	case idx < active:
		return StatusCompleted
	case idx == active:
		return StatusActive
	default:
		return StatusPending
	}
}

func stepAccessLabel(idx int, item Item, st Status) string {
	base := "Step " + strconv.Itoa(idx+1)
	if title := item.resolveTitle(); title != "" {
		base += ": " + title
	}
	switch st {
	case StatusCompleted:
		return base + " (completed)"
	case StatusActive:
		return base + " (current)"
	case StatusError:
		return base + " (error)"
	default:
		return base
	}
}

func paintStepNode(
	p *ui.Painter,
	outer, circle ui.Rect,
	radius float32,
	t theme.Theme,
	m metrics,
	cfg config,
	st Status,
	accent sty.Color,
	activeAnim, compAnim, hov float32,
	reduceTrans bool,
) {
	cx := circle.X + circle.W/2
	cy := circle.Y + circle.H/2
	hl := t.Hairline
	sk := ui.Untrack(cfg.resolveSkin)
	if reduceTrans && (sk == skinLiquid || sk == skinLens) {
		sk = skinSolid
	}

	switch st {
	case StatusActive:
		// 1. Delicate expanding glass ripple from the circle edge outward.
		if !reduceTrans && !p.Preferences().ReduceMotion {
			const ripplePeriod = 2.4 // seconds per wave
			nowSec := float64(p.Now().UnixNano()) / 1e9
			p.RepaintNext()
			rStart := radius
			rEnd := radius + 9.0
			phase := float32(math.Mod(nowSec/ripplePeriod, 1.0))
			inv := 1 - phase
			ease := 1 - inv*inv*inv
			rr := rStart + (rEnd-rStart)*ease

			fadeIn := clamp01(phase / 0.12)
			fadeOut := inv * inv
			alpha := fadeIn * fadeOut
			if alpha > 0.008 {
				rippleBox := ui.Rect{X: cx - rr, Y: cy - rr, W: rr * 2, H: rr * 2}
				bloomA := float32(0.10) * alpha
				edgeA := float32(0.36) * alpha
				if t.Dark {
					bloomA = 0.14 * alpha
					edgeA = 0.42 * alpha
				}
				p.Border(rippleBox, accent.Alpha(bloomA), 1.8-0.9*ease, rr)
				rippleColor := accent.MixOklab(sty.RGB(255, 255, 255), 0.48).Alpha(edgeA)
				p.Border(rippleBox, rippleColor, 1.1-0.55*ease, rr)
			}
		}

		// 2. Clean tinted glass core circle (no static outer ring or halo).
		if sk == skinSolid || reduceTrans {
			fillTop := accent.MixOklab(sty.RGB(255, 255, 255), 0.14)
			fillBot := accent.MixOklab(sty.RGB(0, 0, 0), 0.07)
			if !reduceTrans {
				fillTop = fillTop.Alpha(0.94)
				fillBot = fillBot.Alpha(0.96)
			}
			p.FillGradient(circle, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: fillTop, At: 0},
					{Color: fillBot, At: 1},
				},
			}, radius)
		}
		if sk != skinCustom {
			break
		}
		var coreRim ui.Path
		coreRim.Circle(cx, cy, radius-0.5)
		p.StrokePathConicGradient(&coreRim, max(hl, 0.9), ui.ConicGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Angle:  320,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: sty.RGB(255, 255, 255).Alpha(0.58), At: 0},
				{Color: sty.RGB(255, 255, 255).Alpha(0.14), At: 0.35},
				{Color: sty.RGB(255, 255, 255).Alpha(0.32), At: 0.60},
				{Color: sty.RGB(255, 255, 255).Alpha(0.16), At: 0.80},
				{Color: sty.RGB(255, 255, 255).Alpha(0.58), At: 1},
			},
		})

	case StatusCompleted:
		if sk == skinSolid || reduceTrans {
			fillTop := accent.MixOklab(sty.RGB(255, 255, 255), 0.08)
			fillBot := accent.MixOklab(sty.RGB(0, 0, 0), 0.06)
			if !reduceTrans {
				fillTop = fillTop.Alpha(0.90)
				fillBot = fillBot.Alpha(0.94)
			}
			p.FillGradient(circle, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: fillTop, At: 0},
					{Color: fillBot, At: 1},
				},
			}, radius)
			if sk != skinSolid {
				face.Control(p, circle, radius, hl, sty.Color{}, theme.Mix(accent, t.PrimaryEdge, 50), []face.Line{
					{Y: hl, C: sty.RGB(255, 255, 255).Alpha(0.40)},
				}, t)
			}
		} else if sk == skinCustom {
			p.Border(circle, sty.RGB(255, 255, 255).Alpha(0.32), hl, radius)
		}
		if hov > 0.01 {
			p.Fill(circle, sty.RGB(255, 255, 255).Alpha(0.14*hov), radius)
		}

	case StatusError:
		errColor := t.Destructive
		if sk == skinSolid || reduceTrans {
			fill := errColor
			if !reduceTrans {
				fill = errColor.Alpha(0.92)
			}
			p.Fill(circle, fill, radius)
			if sk != skinSolid {
				face.Control(p, circle, radius, hl, sty.Color{}, theme.Mix(errColor, t.PrimaryEdge, 50), []face.Line{
					{Y: hl, C: sty.RGB(255, 255, 255).Alpha(0.35)},
				}, t)
			}
		}
		if hov > 0.01 {
			p.Fill(circle, sty.RGB(255, 255, 255).Alpha(0.14*hov), radius)
		}

	default: // StatusPending
		if sk == skinSolid || reduceTrans {
			// Blur the backdrop before the finish. Putting the blur on the
			// inner label would diffuse the rim painted by its parent.
			if !reduceTrans && t.ControlBlur > 0 {
				glass.Blur{Radius: t.ControlBlur}.PaintMaterial(p, circle, corner.Uniform(radius))
			}
			fill := t.Card
			if !t.Dark && !reduceTrans {
				fill = t.Card.MixOklab(t.Muted, 0.35)
			}
			if reduceTrans {
				fill = opaqueSurface(t)
			}
			if hov > 0.01 {
				fill = fill.MixOklab(t.Foreground, 0.05*hov)
			}
			p.Fill(circle, fill, radius)
			if sk == skinSolid {
				break
			}
			face.Control(p, circle, radius, max(hl, 1), sty.Color{}, t.Edge, []face.Line{
				{Y: hl, C: t.Rim},
				{Spread: hl, C: t.Inner},
			}, t)
		} else {
			if hov > 0.01 {
				p.Fill(circle, t.Hover.Alpha(hov), radius)
			}
			if sk == skinCustom {
				p.Border(circle, t.Edge.Alpha(0.75), max(hl, 1), radius)
			}
		}
	}

	// Finish all Solid nodes after their gradient and hover wash. The active
	// ripple stays outside this contour and keeps its own animated light.
	if sk == skinSolid {
		edge, rim := t.Edge, t.ControlRim
		switch st {
		case StatusActive:
			edge, rim = theme.Mix(accent, t.PrimaryEdge, 50), t.Rim
		case StatusCompleted:
			edge, rim = theme.Mix(accent, t.PrimaryEdge, 50), t.PrimaryRim
		case StatusError:
			edge, rim = theme.Mix(t.Destructive, t.PrimaryEdge, 50), t.PrimaryRim
		}
		face.ControlEdge(p, circle, radius, t, edge, rim)
	}
}

func popupFaceOption(cfg config) popup.Option {
	switch ui.Untrack(cfg.resolveSkin) {
	case skinSolid:
		return popup.Solid(true)
	case skinLiquid:
		return popup.Liquid(true)
	case skinCustom:
		if lm, ok := cfg.face.(liquid.Material); ok {
			return popup.LiquidWith(lm)
		}
		return popup.Lens(true)
	default:
		return popup.Lens(true)
	}
}

func nodeMaterial(cfg config, sk skin, prefs ui.Preferences, t theme.Theme, st Status, accent sty.Color) ui.Material {
	// The parent paints the opaque node. An opaque material above it would
	// hide the status color and its accessibility outline.
	if (sk == skinLiquid || sk == skinLens) && (prefs.ReduceTransparency || prefs.HighContrast) {
		return nil
	}
	switch sk {
	case skinLiquid:
		switch st {
		case StatusActive, StatusCompleted:
			return face.Liquid{Tint: accent.Alpha(0.72)}
		case StatusError:
			return face.Liquid{Tint: t.Destructive.Alpha(0.72)}
		default:
			return face.Liquid{}
		}
	case skinLens:
		switch st {
		case StatusActive, StatusCompleted:
			return liquid.Material{Style: liquid.Clear, Tint: accent.Alpha(0.78), Refraction: 16, Bezel: 10, Specular: true}
		case StatusError:
			return liquid.Material{Style: liquid.Clear, Tint: t.Destructive.Alpha(0.78), Refraction: 16, Bezel: 10, Specular: true}
		default:
			return liquid.Material{Style: liquid.Regular, Refraction: 18, Bezel: 10, Specular: true}
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}

func buildCalloutCard(
	readTheme func() theme.Theme,
	m metrics,
	cfg config,
	headerRect *ui.Rect,
	caret *ui.Animated,
	bodyFn func(),
) {
	radiusFor := func(t theme.Theme) float32 {
		// Slightly softer 18 DIP card radius matching the reference.
		return max(t.Radius+4, 14)
	}

	// Outer wrapper gives room above the card for the pointer caret without clipping.
	wrap := ui.Column().Style(sty.Margin(m.cardGap, 0, 0, 0), sty.Align(sty.Center))
	if cfg.cardWidth > 0 {
		wrap.Style(sty.Width(cfg.cardWidth))
	} else {
		wrap.Style(sty.Width(sty.Fill))
	}

	wrap.Children(func() {
		cardEl := cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Width(sty.Fill), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Padding(cfg.cardPadding, cfg.cardPadding, cfg.cardPadding, cfg.cardPadding), sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Shadow(sty.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: t.Contact}, sty.BoxShadow{X: 0, Y: 14, Blur: 34, Spread: -10, Color: t.Shade})
		}))

		// Apply glass backdrop material on the card body reactively.
		ui.Effect(func() {
			t := readTheme()
			switch cfg.resolveSkin() {
			case skinLiquid:
				cardEl.Material(face.Liquid{})
			case skinLens:
				cardEl.Material(liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 14, Specular: true})
			case skinCustom:
				cardEl.Material(cfg.face)
			default:
				if t.Blur > 0 {
					cardEl.Material(blurPane{blur: glass.Blur{Radius: t.Blur}})
				} else {
					cardEl.Material(nil)
				}
			}
		})

		// Paint the unified glass bubble (card body + gliding top caret) seamlessly.
		ui.Effect(func() { readTheme(); cfg.resolveSkin(); caret.Get(); cardEl.Repaint() })
		cardEl.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			sk := ui.Untrack(cfg.resolveSkin)
			radius := radiusFor(t)
			animFrac := caret.Peek()
			if r.W <= 0 || r.H <= 0 {
				return
			}
			reduceTrans := p.Preferences().ReduceTransparency
			tipX := computeTipX(r, radius, m.caretW/2, *headerRect, animFrac)
			bubble := calloutPath(r, radius, tipX, m.caretW, m.caretH)

			// Surface fill.
			var fill sty.Color
			switch {
			case reduceTrans:
				fill = opaqueSurface(t)
			case sk == skinSolid:
				// Rich frosted glass pane slightly denser than Card so form controls inside pop cleanly.
				fill = t.Card.MixOklab(t.Popover, 0.35)
			case sk == skinLiquid || sk == skinLens || sk == skinCustom:
				// Material paints the card body; fill only the caret beak with matching frosted tint
				// so the beak visually fuses with the glass card.
				caret := caretOnlyPath(r, tipX, m.caretW, m.caretH)
				var beakFill sty.Color
				if t.Dark {
					beakFill = sty.Oklch(0.32, 0, 0).Alpha(0.55)
				} else {
					beakFill = sty.Oklch(0.985, 0.003, 265).Alpha(0.72)
				}
				p.FillPath(caret, beakFill)
				if sk == skinCustom {
					p.StrokePath(bubble, t.Hairline, t.Edge.Alpha(0.85))
				}
				return
			}

			p.FillPath(bubble, fill)

			if reduceTrans {
				p.StrokePath(bubble, t.Hairline, t.Border)
			} else {
				face.PathEdge(p, bubble, t, t.Edge, 1)
			}
		})

		cardEl.Children(bodyFn)
	})
}

// computeTipX maps the active step's normalized horizontal center (animFrac)
// along the header rect into the card's X coordinate space, clamped cleanly
// inside the flat top edge of the card.
func computeTipX(r ui.Rect, radius, caretHalfW float32, headerRect ui.Rect, animFrac float32) float32 {
	cardCenter := r.X + r.W/2
	var tipX float32
	if headerRect.W > 0 {
		tipX = headerRect.X + animFrac*headerRect.W
	} else {
		tipX = r.X + animFrac*r.W
	}

	minX := r.X + radius + caretHalfW + 6
	maxX := r.X + r.W - radius - caretHalfW - 6
	if minX > maxX {
		return cardCenter
	}
	if tipX < minX {
		return minX
	}
	if tipX > maxX {
		return maxX
	}
	return tipX
}

// calloutPath builds a unified rounded-rectangle path with a smooth rounded
// speech-bubble pointer caret protruding upward at tipX.
func calloutPath(r ui.Rect, radius, tipX, caretW, caretH float32) *ui.Path {
	rad := min(radius, min(r.W/2, r.H/2))
	halfW := caretW / 2
	// Smooth quadratic corner constant (approximating a circular arc).
	k := float32(0.55228475) * rad

	x0, y0 := r.X, r.Y
	x1, y1 := r.X+r.W, r.Y+r.H

	var path ui.Path
	// Start at top-left after corner radius.
	path.MoveTo(x0+rad, y0)

	// Top edge to left base of caret, then smooth curved beak.
	leftBase := tipX - halfW
	rightBase := tipX + halfW
	apexY := y0 - caretH
	fillet := min(halfW*0.35, 5)
	apexSpread := min(halfW*0.22, 3)

	path.LineTo(leftBase-fillet, y0)
	path.QuadTo(leftBase+fillet*0.3, y0, tipX-apexSpread, apexY+apexSpread*0.55)
	path.QuadTo(tipX, apexY-apexSpread*0.35, tipX+apexSpread, apexY+apexSpread*0.55)
	path.QuadTo(rightBase-fillet*0.3, y0, rightBase+fillet, y0)

	// Top-right corner.
	path.LineTo(x1-rad, y0)
	path.CubeTo(x1-rad+k, y0, x1, y0+rad-k, x1, y0+rad)

	// Right edge & bottom-right corner.
	path.LineTo(x1, y1-rad)
	path.CubeTo(x1, y1-rad+k, x1-rad+k, y1, x1-rad, y1)

	// Bottom edge & bottom-left corner.
	path.LineTo(x0+rad, y1)
	path.CubeTo(x0+rad-k, y1, x0, y1-rad+k, x0, y1-rad)

	// Left edge & top-left corner.
	path.LineTo(x0, y0+rad)
	path.CubeTo(x0, y0+rad-k, x0+rad-k, y0, x0+rad, y0)
	path.Close()
	return &path
}

// caretOnlyPath builds just the protruding caret beak for Liquid/Lens faces
// where the card body itself is painted by a Material.
func caretOnlyPath(r ui.Rect, tipX, caretW, caretH float32) *ui.Path {
	halfW := caretW / 2
	y0 := r.Y
	leftBase := tipX - halfW
	rightBase := tipX + halfW
	apexY := y0 - caretH
	fillet := min(halfW*0.35, 5)
	apexSpread := min(halfW*0.22, 3)

	var path ui.Path
	path.MoveTo(leftBase-fillet, y0+0.5)
	path.QuadTo(leftBase+fillet*0.3, y0, tipX-apexSpread, apexY+apexSpread*0.55)
	path.QuadTo(tipX, apexY-apexSpread*0.35, tipX+apexSpread, apexY+apexSpread*0.55)
	path.QuadTo(rightBase-fillet*0.3, y0, rightBase+fillet, y0+0.5)
	path.Close()
	return &path
}

func opaqueSurface(t theme.Theme) sty.Color {
	if t.Dark {
		return sty.Oklch(0.24, 0, 0)
	}
	return sty.Oklch(0.97, 0.004, 265)
}

func opaqueTrackColor(t theme.Theme) sty.Color {
	if t.Dark {
		return sty.Oklch(0.34, 0, 0)
	}
	return sty.Oklch(0.82, 0.008, 265)
}

func drawCheckmark(p *ui.Painter, r ui.Rect, c sty.Color, strokeWidth, progress float32) {
	if progress <= 0.005 || r.W <= 0 || r.H <= 0 || c.A == 0 {
		return
	}
	var path ui.Path
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	path.MoveTo(r.X+r.W*0.18, r.Y+r.H*0.53)
	path.LineTo(r.X+r.W*0.41, r.Y+r.H*0.76)
	path.LineTo(r.X+r.W*0.84, r.Y+r.H*0.26)
	if progress < 0.999 {
		path.Trim(0, clamp01(progress))
	}
	p.StrokePath(&path, strokeWidth, c)
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
