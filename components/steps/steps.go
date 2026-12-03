// Package steps draws Solid Glass's multi-step progress indicator — circular
// glass step nodes connected by luminous progress tracks, with an optional
// attached frosted-glass callout card whose pointer glides smoothly to the
// active step — for mygo's native UI.
//
//	steps.New(c, &app.step, []steps.Item{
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
	// StatusActive draws the step as the current step with a luminous glass ring.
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
	// Description is an optional secondary muted line below Title.
	Description string
	// Label optionally replaces the 1-based step number inside the circle when
	// the step is active or pending (e.g. "A", "01", "I").
	Label string
	// Icon optionally replaces the step number/Label inside the circle when the
	// step is active or pending.
	Icon *ui.SVG
	// CompletedIcon optionally replaces the default animated checkmark inside
	// the circle when the step is completed.
	CompletedIcon *ui.SVG
	// ErrorIcon optionally replaces the default cross icon inside the circle
	// when the step has StatusError.
	ErrorIcon *ui.SVG
	// Badge optionally renders completely custom content inside the step circle
	// for the given resolved status, overriding Icon, Label and default marks.
	Badge func(Status)
	// Status overrides the state derived from the active index.
	Status Status
	// Disabled prevents clicking this step when Clickable is enabled.
	Disabled bool
	// Content optionally renders inside the attached glass card when this step
	// is active (either pinned below or emerging via the liquid popup).
	Content func()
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
func Tint(color ui.Color) Option {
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
func CompletedIcon(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.completedIcon = icon })
}

// ErrorIcon replaces the default error cross icon for all error steps (can
// still be overridden per step via Item.ErrorIcon).
func ErrorIcon(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.errorIcon = icon })
}

// PopupOpen binds external open/close state for CardPopup mode. When omitted,
// Steps manages the popup open state internally.
func PopupOpen(open *bool) Option {
	return optionFunc(func(cfg *config) { cfg.popupOpen = open })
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
func Label(name string) Option {
	return optionFunc(func(cfg *config) { cfg.label = name })
}

// Disabled greys out the entire steps indicator and disables interaction.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// OnChange runs fn whenever the user clicks a step to change the active index.
func OnChange(fn func(int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid draws the step nodes and callout card in Solid Glass (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the step nodes and callout card on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the step nodes and callout card with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the glass surfaces with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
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

type config struct {
	size               Size
	tint               ui.Color
	clickable          bool
	clickableCompleted bool
	showNumbers        bool
	completedIcon      *ui.SVG
	errorIcon          *ui.SVG
	cardMode           CardMode
	popupOpen          *bool
	content            func(int)
	cardWidth          float32
	cardPadding        float32
	label              string
	disabled           bool
	onChange           func(int)
	skin               skin
	face               ui.Material
}

// Steps is a built multi-step indicator element.
type Steps struct {
	ui.Element
	changed bool
}

// Changed reports whether the active step changed in this frame.
func (s Steps) Changed() bool { return s.changed }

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
	fill ui.Color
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

type popupState struct {
	openIdx int
	opens   []bool
}

type popupAnchorInfo struct {
	el    ui.Element
	tint  ui.Color
	body  func()
	index int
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

// New builds a glass multi-step indicator bound to *active.
func New(c *ui.Context, active *int, items []Item, opts ...Option) Steps {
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

	t := theme.Resolve(c)
	m := sizeMetrics(cfg.size)
	accent := cfg.tint
	if accent.A == 0 {
		accent = t.Progress
	}

	n := len(items)
	cur := 0
	if active != nil {
		cur = *active
	}
	if n > 0 {
		if cur < 0 {
			cur = 0
		}
		if cur > n {
			cur = n
		}
	} else {
		cur = 0
	}

	root := ui.Column(c).FillWidth().AlignItems(ui.Center).
		Role(ui.RoleNavigation).TextColor(t.Foreground)
	if cfg.label != "" {
		root.Label(cfg.label)
	} else {
		root.Label("Steps")
	}

	en := root.AnimateTo("gg:steps-en", motion.Bool(!cfg.disabled), motion.Color)
	if en < 1 {
		root.Opacity(0.5 + 0.5*en)
	}

	if n == 0 {
		return Steps{Element: root}
	}

	// Animate connector progress across segments [0, n-1].
	targetProg := float32(cur)
	if targetProg > float32(n-1) {
		targetProg = float32(n - 1)
	}
	var animProg float32
	if c.Preferences().ReduceMotion {
		root.Jump("gg:steps-prog", targetProg)
		animProg = targetProg
	} else {
		animProg = root.AnimateTo("gg:steps-prog", targetProg, motion.Toggle)
	}

	// Animate the callout caret fraction along the step track.
	caretIdx := cur
	if caretIdx >= n {
		caretIdx = n - 1
	}
	targetFrac := (float32(caretIdx) + 0.5) / float32(n)
	var animFrac float32
	if c.Preferences().ReduceMotion {
		root.Jump("gg:steps-caret", targetFrac)
		animFrac = targetFrac
	} else {
		animFrac = root.AnimateTo("gg:steps-caret", targetFrac, motion.Pop)
	}

	changed := false
	nextActive := cur
	var headerRect ui.Rect

	// Track per-step liquid popup state when CardPopup mode is active.
	var popSt *popupState
	var popAnchors []popupAnchorInfo
	if cfg.cardMode == CardPopup {
		popSt = ui.Local(root, "gg:steps-popup", func() popupState { return popupState{openIdx: -1} })
		if len(popSt.opens) != n {
			popSt.opens = make([]bool, n)
		}
		if cfg.popupOpen != nil {
			if *cfg.popupOpen {
				if popSt.openIdx != cur {
					popSt.openIdx = cur
				}
			} else {
				popSt.openIdx = -1
			}
		}
		for i := range popSt.opens {
			popSt.opens[i] = (i == popSt.openIdx)
		}
	}

	root.Children(func() {
		// Step header row: evenly spaced columns with connectors painted underneath.
		header := ui.Row(c).FillWidth().AlignItems(ui.Start)

		// Paint horizontal connectors behind the step circles.
		nodeBox := m.circle + 2*m.ringPad
		circleCenterY := m.ringPad + m.circle/2
		header.Draw(func(p *ui.Painter, r ui.Rect) {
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
				trackFill := t.Border
				if t.Dark {
					trackFill = ui.Oklch(1, 0, 0).Alpha(0.14)
				} else {
					trackFill = ui.Oklch(0.35, 0.02, 265).Alpha(0.18)
				}
				if reduceTrans {
					trackFill = opaqueTrackColor(t)
				}
				p.Fill(trackRect, trackFill, trackRadius)
				if !reduceTrans {
					// Subtle lower rim highlight for glass groove depth.
					rimRect := ui.Rect{X: x1 + 1, Y: trackRect.Y + trackRect.H, W: max(segW-2, 0), H: t.Hairline}
					p.Fill(rimRect, t.WellRim.Alpha(0.6), 0)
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
								{Color: ui.Transparent, At: 0},
								{Color: barColor.Alpha(glowAlpha), At: 0.5},
								{Color: ui.Transparent, At: 1},
							},
						}, m.trackH*2)
					}
					// Crisp gradient connector fill.
					lit := barColor.MixOklab(ui.RGB(255, 255, 255), 0.22)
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
					p.Fill(specRect, ui.RGB(255, 255, 255).Alpha(0.38), 0)
				}
			}
		})

		header.Children(func() {
			for i, item := range items {
				st := resolveStatus(item, i, cur)
				itemBody := stepBody(items, i, cfg.content)
				canClick := !cfg.disabled && !item.Disabled &&
					(cfg.clickable ||
						(cfg.clickableCompleted && st == StatusCompleted) ||
						(cfg.cardMode == CardPopup && itemBody != nil))

				col := ui.Column(c).Grow(1).AlignItems(ui.Center).Gap(6)
				col.Children(func() {
					// Step circle container (button when clickable, box otherwise).
					var node ui.Element
					if canClick {
						node = ui.ButtonBase(c).Size(nodeBox, nodeBox).
							AlignItems(ui.Center).Justify(ui.Center).
							FocusRing(false).Cursor(ui.CursorPointer).
							Label(stepAccessLabel(i, item, st))
					} else {
						node = ui.Box(c).Size(nodeBox, nodeBox).
							AlignItems(ui.Center).Justify(ui.Center).
							Role(ui.RoleGroup).
							Label(stepAccessLabel(i, item, st))
					}

					hov := node.AnimateTo("gg:step-hov", motion.Bool(canClick && node.Hovered()), motion.Color)
					btn, held := node.PressedButton()
					pressed := canClick && held && btn == 0
					gs, gx, gy := glow.Apply(node, pressed)
					activeAnim := node.AnimateTo("gg:step-act", motion.Bool(st == StatusActive), motion.Toggle)
					compAnim := node.AnimateTo("gg:step-comp", motion.Bool(st == StatusCompleted), motion.Toggle)

					// Detect transition to Completed to trigger stroke-drawn checkmark animation.
					prevSt := ui.Local(node, "gg:step-prev-st", func() Status { return st })
					if prevSt != nil && *prevSt != st {
						if st == StatusCompleted {
							node.Jump("gg:step-check", 0)
						}
						*prevSt = st
					}

					var checkDraw float32 = 1
					if !c.Preferences().ReduceMotion && st == StatusCompleted {
						checkDraw = node.AnimateTo("gg:step-check", 1, ui.Animation{
							Duration: 360 * time.Millisecond,
							Ease:     ui.EaseOut,
						})
					}

					// Material for Liquid/Lens/Custom on the inner circle.
					innerRadius := m.circle / 2
					node.Draw(func(p *ui.Painter, r ui.Rect) {
						reduceTrans := p.Preferences().ReduceTransparency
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
						inner = ui.Box(c).Size(m.circle, m.circle).Radius(innerRadius).
							AlignItems(ui.Center).Justify(ui.Center)
						if mat := nodeMaterial(cfg, t, st, accent); mat != nil {
							inner.Material(mat)
						}

						inner.Children(func() {
							if item.Badge != nil {
								item.Badge(st)
								return
							}
							switch st {
							case StatusCompleted:
								compIcon := item.CompletedIcon
								if compIcon == nil {
									compIcon = cfg.completedIcon
								}
								if compIcon != nil {
									ui.Icon(c, compIcon).Size(m.checkSize+3, m.checkSize+3).
										TextColor(ui.RGB(255, 255, 255))
									return
								}
								// Iconic white translucent inner disc with stroke-animated tinted check.
								discSize := m.circle * 0.52
								disc := ui.Box(c).Size(discSize, discSize).Radius(discSize / 2).
									AlignItems(ui.Center).Justify(ui.Center).
									Background(ui.RGB(255, 255, 255).Alpha(0.95))
								if compAnim < 0.999 && !c.Preferences().ReduceMotion {
									s := 0.72 + 0.28*compAnim
									disc.Scale(s, s)
								}
								drawFrac := checkDraw
								disc.Draw(func(p *ui.Painter, r ui.Rect) {
									if drawFrac > 0.01 {
										pad := r.W * 0.16
										markBox := ui.Rect{
											X: r.X + pad,
											Y: r.Y + pad,
											W: r.W - 2*pad,
											H: r.H - 2*pad,
										}
										drawCheckmark(p, markBox, accent, max(1.8, r.W*0.12), drawFrac)
									}
								})
							case StatusError:
								errIco := item.ErrorIcon
								if errIco == nil {
									errIco = cfg.errorIcon
								}
								if errIco == nil {
									errIco = errorIcon
								}
								ui.Icon(c, errIco).Size(m.checkSize+2, m.checkSize+2).
									TextColor(ui.RGB(255, 255, 255))
							default:
								txtColor := t.MutedText
								weight := 600
								if st == StatusActive {
									txtColor = ui.RGB(255, 255, 255)
									weight = 700
								}
								if item.Icon != nil {
									ui.Icon(c, item.Icon).Size(m.checkSize+3, m.checkSize+3).TextColor(txtColor)
								} else if item.Label != "" {
									ui.Text(c, item.Label).
										FontSize(m.numSize).FontWeight(weight).
										TextColor(txtColor)
								} else if cfg.showNumbers {
									ui.Text(c, strconv.Itoa(i+1)).
										FontSize(m.numSize).FontWeight(weight).
										TextColor(txtColor)
								}
							}
						})
					})

					// Signature goglass press-grow & pointer-follow drag deformation.
					if canClick {
						follow.Apply(c, node, node, follow.Options{})
					}

					if canClick && node.Clicked() {
						if cur != i {
							nextActive = i
							changed = true
							if cfg.cardMode == CardPopup && popSt != nil && itemBody != nil {
								popSt.openIdx = i
								for k := range popSt.opens {
									popSt.opens[k] = (k == i)
								}
								if cfg.popupOpen != nil {
									*cfg.popupOpen = true
								}
							}
						} else if cfg.cardMode == CardPopup && popSt != nil && itemBody != nil {
							if popSt.openIdx == i {
								popSt.openIdx = -1
								popSt.opens[i] = false
								if cfg.popupOpen != nil {
									*cfg.popupOpen = false
								}
							} else {
								popSt.openIdx = i
								for k := range popSt.opens {
									popSt.opens[k] = (k == i)
								}
								if cfg.popupOpen != nil {
									*cfg.popupOpen = true
								}
							}
						}
					}

					if cfg.cardMode == CardPopup && itemBody != nil {
						surfTint := t.Card
						if st == StatusActive || st == StatusCompleted {
							surfTint = accent
						} else if st == StatusError {
							surfTint = t.Destructive
						}
						popAnchors = append(popAnchors, popupAnchorInfo{
							el:    inner,
							tint:  surfTint,
							body:  itemBody,
							index: i,
						})
					}

					// Step label & optional description.
					if item.Title != "" || item.Description != "" {
						labelCol := ui.Column(c).AlignItems(ui.Center).Gap(2).Padding(0, 4)
						labelCol.Children(func() {
							if item.Title != "" {
								titleColor := t.MutedText
								weight := 500
								switch st {
								case StatusActive:
									titleColor = t.Foreground
									weight = 600
								case StatusCompleted:
									titleColor = t.Foreground
									weight = 500
								case StatusError:
									titleColor = t.Destructive
									weight = 600
								}
								ui.Text(c, item.Title).
									FontSize(m.titleSize).FontWeight(weight).
									TextColor(titleColor).TextAlign(ui.Center)
							}
							if item.Description != "" {
								ui.Text(c, item.Description).
									FontSize(m.descSize).FontWeight(400).
									TextColor(t.MutedText).TextAlign(ui.Center)
							}
						})
					}
				})
			}
		})

		// Attached glass content card: pinned callout OR liquid morphing popup.
		switch cfg.cardMode {
		case CardPopup:
			if popSt != nil {
				cardW := cfg.cardWidth
				if cardW <= 0 {
					cardW = 320
				}
				for _, anc := range popAnchors {
					idx := anc.index
					el := anc.el
					popOpts := []popup.Option{
						popup.BottomCenter,
						popup.Width(cardW),
						popup.Padding(cfg.cardPadding),
						popup.Gap(34),
						popupFaceOption(cfg),
					}
					wasOpen := popSt.opens[idx]
					popup.NewAnchor(c, popup.Anchor{
						Element:      el,
						CornerRadius: m.circle / 2,
						SurfaceTint:  anc.tint,
						ReplaceSurface: func(paint func(*ui.Painter, ui.Rect)) {
							if paint != nil {
								el.Material(stepSurface(paint))
							}
						},
					}, &popSt.opens[idx], anc.body, popOpts...)
					if wasOpen && !popSt.opens[idx] && popSt.openIdx == idx {
						popSt.openIdx = -1
						if cfg.popupOpen != nil {
							*cfg.popupOpen = false
						}
					}
				}
			}
		default: // CardPinned
			if bodyFn := stepBody(items, cur, cfg.content); bodyFn != nil {
				buildCalloutCard(c, t, m, cfg, &headerRect, animFrac, bodyFn)
			}
		}
	})

	if changed {
		if active != nil {
			*active = nextActive
		}
		if cfg.onChange != nil {
			cfg.onChange(nextActive)
		}
	}

	return Steps{Element: root, changed: changed}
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
	if item.Title != "" {
		base += ": " + item.Title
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
	accent ui.Color,
	activeAnim, compAnim, hov float32,
	reduceTrans bool,
) {
	cx := circle.X + circle.W/2
	cy := circle.Y + circle.H/2
	hl := t.Hairline

	switch st {
	case StatusActive:
		// 1. Delicate expanding glass ripple from the circle edge outward.
		if !reduceTrans && !p.Preferences().ReduceMotion {
			const ripplePeriod = 2.4 // seconds per wave
			nowSec := float64(p.Now().UnixNano()) / 1e9
			p.AnimationFrame()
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
				p.Stroke(rippleBox, accent.Alpha(bloomA), rr, 1.8-0.9*ease)
				rippleColor := accent.MixOklab(ui.RGB(255, 255, 255), 0.48).Alpha(edgeA)
				p.Stroke(rippleBox, rippleColor, rr, 1.1-0.55*ease)
			}
		}

		// 2. Clean tinted glass core circle (no static outer ring or halo).
		if cfg.skin == skinSolid || reduceTrans {
			fillTop := accent.MixOklab(ui.RGB(255, 255, 255), 0.14)
			fillBot := accent.MixOklab(ui.RGB(0, 0, 0), 0.07)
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
		// Subtle specular glass rim on core circle.
		var coreRim ui.Path
		coreRim.Circle(cx, cy, radius-0.5)
		p.StrokePathConicGradient(&coreRim, max(hl, 0.9), ui.ConicGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Angle:  320,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: ui.RGB(255, 255, 255).Alpha(0.58), At: 0},
				{Color: ui.RGB(255, 255, 255).Alpha(0.14), At: 0.35},
				{Color: ui.RGB(255, 255, 255).Alpha(0.32), At: 0.60},
				{Color: ui.RGB(255, 255, 255).Alpha(0.16), At: 0.80},
				{Color: ui.RGB(255, 255, 255).Alpha(0.58), At: 1},
			},
		})

	case StatusCompleted:
		if cfg.skin == skinSolid || reduceTrans {
			fillTop := accent.MixOklab(ui.RGB(255, 255, 255), 0.08)
			fillBot := accent.MixOklab(ui.RGB(0, 0, 0), 0.06)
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
			face.Draw(p, circle, radius, hl, ui.Color{}, theme.Mix(accent, t.PrimaryEdge, 50), []face.Line{
				{Y: hl, C: ui.RGB(255, 255, 255).Alpha(0.40)},
			}, 1)
		} else {
			p.Stroke(circle, ui.RGB(255, 255, 255).Alpha(0.32), radius, hl)
		}
		if hov > 0.01 {
			p.Fill(circle, ui.RGB(255, 255, 255).Alpha(0.14*hov), radius)
		}

	case StatusError:
		errColor := t.Destructive
		if cfg.skin == skinSolid || reduceTrans {
			fill := errColor
			if !reduceTrans {
				fill = errColor.Alpha(0.92)
			}
			p.Fill(circle, fill, radius)
			face.Draw(p, circle, radius, hl, ui.Color{}, theme.Mix(errColor, t.PrimaryEdge, 50), []face.Line{
				{Y: hl, C: ui.RGB(255, 255, 255).Alpha(0.35)},
			}, 1)
		}
		if hov > 0.01 {
			p.Fill(circle, ui.RGB(255, 255, 255).Alpha(0.14*hov), radius)
		}

	default: // StatusPending
		if cfg.skin == skinSolid || reduceTrans {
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
			face.Draw(p, circle, radius, max(hl, 1), ui.Color{}, t.Edge, []face.Line{
				{Y: hl, C: t.Rim},
				{Spread: hl, C: t.Inner},
			}, 1)
		} else {
			if hov > 0.01 {
				p.Fill(circle, t.Hover.Alpha(hov), radius)
			}
			p.Stroke(circle, t.Edge.Alpha(0.75), radius, max(hl, 1))
		}
	}
}

func popupFaceOption(cfg config) popup.Option {
	switch cfg.skin {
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

func nodeMaterial(cfg config, t theme.Theme, st Status, accent ui.Color) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		switch st {
		case StatusActive, StatusCompleted:
			return glass.Glass{Tint: accent.Alpha(0.72)}
		case StatusError:
			return glass.Glass{Tint: t.Destructive.Alpha(0.72)}
		default:
			return glass.Glass{}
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
	case skinSolid:
		if st == StatusPending && t.ControlBlur > 0 {
			return blurPane{blur: glass.Blur{Radius: t.ControlBlur}}
		}
	}
	return nil
}

func buildCalloutCard(
	c *ui.Context,
	t theme.Theme,
	m metrics,
	cfg config,
	headerRect *ui.Rect,
	animFrac float32,
	bodyFn func(),
) {
	radius := t.Radius + 4 // Slightly softer 18 DIP card radius matching the reference.
	if radius < 14 {
		radius = 14
	}

	// Outer wrapper gives room above the card for the pointer caret without clipping.
	wrap := ui.Column(c).Margin(m.cardGap, 0, 0, 0).AlignItems(ui.Center)
	if cfg.cardWidth > 0 {
		wrap.Width(cfg.cardWidth)
	} else {
		wrap.FillWidth()
	}

	wrap.Children(func() {
		cardEl := ui.Column(c).FillWidth().Radius(radius).
			Padding(cfg.cardPadding, cfg.cardPadding, cfg.cardPadding, cfg.cardPadding).
			Shadow(0, 2, 6, 0, t.Contact).
			Shadow(0, 14, 34, -10, t.Shade)

		// Apply glass backdrop material on the card body.
		switch cfg.skin {
		case skinLiquid:
			cardEl.Material(glass.Glass{})
		case skinLens:
			cardEl.Material(liquid.Material{Style: liquid.Regular, Refraction: 24, Bezel: 14, Specular: true})
		case skinCustom:
			if cfg.face != nil {
				cardEl.Material(cfg.face)
			}
		default:
			if t.Blur > 0 {
				cardEl.Material(blurPane{blur: glass.Blur{Radius: t.Blur}})
			}
		}

		// Paint the unified glass bubble (card body + gliding top caret) seamlessly.
		cardEl.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			reduceTrans := p.Preferences().ReduceTransparency
			tipX := computeTipX(r, radius, m.caretW/2, *headerRect, animFrac)
			bubble := calloutPath(r, radius, tipX, m.caretW, m.caretH)

			// Surface fill.
			var fill ui.Color
			switch {
			case reduceTrans:
				fill = opaqueSurface(t)
			case cfg.skin == skinSolid:
				// Rich frosted glass pane slightly denser than Card so form controls inside pop cleanly.
				fill = t.Card.MixOklab(t.Popover, 0.35)
			case cfg.skin == skinLiquid || cfg.skin == skinLens || cfg.skin == skinCustom:
				// Material paints the card body; fill only the caret beak with matching frosted tint
				// so the beak visually fuses with the glass card.
				caret := caretOnlyPath(r, tipX, m.caretW, m.caretH)
				beakFill := t.Card
				if t.Dark {
					beakFill = ui.Oklch(0.32, 0, 0).Alpha(0.55)
				} else {
					beakFill = ui.Oklch(0.985, 0.003, 265).Alpha(0.72)
				}
				p.FillPath(caret, beakFill)
				p.StrokePath(bubble, t.Hairline, t.Edge.Alpha(0.85))
				return
			}

			p.FillPath(bubble, fill)

			// Inner top specular rim clipped to the bubble path.
			if !reduceTrans {
				p.ClipPath(bubble, func() {
					rimBand := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: t.Hairline * 2}
					p.Fill(rimBand, t.Rim.Alpha(0.75), 0)
				})
			}

			// Single continuous hairline border around card + caret (zero seam).
			borderColor := t.Edge
			if reduceTrans {
				borderColor = t.Border
			}
			p.StrokePath(bubble, t.Hairline, borderColor)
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

func opaqueSurface(t theme.Theme) ui.Color {
	if t.Dark {
		return ui.Oklch(0.24, 0, 0)
	}
	return ui.Oklch(0.97, 0.004, 265)
}

func opaqueTrackColor(t theme.Theme) ui.Color {
	if t.Dark {
		return ui.Oklch(0.34, 0, 0)
	}
	return ui.Oklch(0.82, 0.008, 265)
}

func drawCheckmark(p *ui.Painter, r ui.Rect, c ui.Color, strokeWidth, progress float32) {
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
