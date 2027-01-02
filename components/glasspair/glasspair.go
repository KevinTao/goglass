// Package glasspair draws two closely placed Liquid Glass action buttons that
// share a unified optical field and smooth-minimum (metaball) meniscus bridge.
//
//	glasspair.New(
//		glasspair.Item{Label: "Share", Icon: shareIcon, OnClick: onShare},
//		glasspair.Item{Label: "Delete", Icon: trashIcon, Variant: glasspair.Destructive, OnClick: onDelete},
//		glasspair.MD,
//		glasspair.Lens(true),
//	)
//
// In Lens (default), Liquid, Solid with an active bridge, and custom
// LiquidWith skins, both buttons are
// rendered in a single liquid.Morph pass so adjacent edges form a subtle liquid
// meniscus and react elastically when either button is pressed or pulled.
// SurfaceFlat, ReduceTransparency, and HighContrast degrade cleanly
// to crisp closely paired controls without backdrop sampling.
package glasspair

import (
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glassgroup"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the button pair's height, padding, icon size, and typography.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 34 DIPs tall with 13.5 DIP text: the default.
	MD
	// LG is 40 DIPs tall with 14.5 DIP text.
	LG
)

// Sizes lists all preset sizes.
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

// Orientation selects how the two buttons are arranged.
type Orientation int

const (
	// Horizontal places the two buttons side by side (default).
	Horizontal Orientation = iota
	// Vertical stacks the two buttons closely top to bottom.
	Vertical
)

func (o Orientation) String() string {
	switch o {
	case Horizontal:
		return "horizontal"
	case Vertical:
		return "vertical"
	}
	return "orientation(" + strconv.Itoa(int(o)) + ")"
}

func (o Orientation) apply(cfg *config) { cfg.orientation = o }

// Variant selects a button's semantic tint and contrast role within the pair.
type Variant int

const (
	// Default uses the standard neutral glass control surface.
	Default Variant = iota
	// Primary emphasizes an action with the theme's bright progress tint.
	Primary
	// Destructive tints the button with the theme's destructive color.
	Destructive
)

func (v Variant) String() string {
	switch v {
	case Default:
		return "default"
	case Primary:
		return "primary"
	case Destructive:
		return "destructive"
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

// Item describes one of the two buttons in a GlassPair.
// Reactive *Func fields take precedence over their static counterparts when non-nil.
type Item struct {
	Label        string
	LabelFunc    func() string
	Name         string
	Tooltip      string
	TooltipFunc  func() string
	Icon             *ui.SVG
	IconSpec         icon.Spec
	TrailingIcon     *ui.SVG
	TrailingIconSpec icon.Spec
	Variant      Variant
	Tint         sty.Color
	Disabled     bool
	DisabledFunc func() bool
	Active       bool
	ActiveFunc   func() bool
	OnClick      func()
}

func (it Item) label() string {
	if it.LabelFunc != nil {
		return it.LabelFunc()
	}
	return it.Label
}

func (it Item) tooltip() string {
	if it.TooltipFunc != nil {
		return it.TooltipFunc()
	}
	return it.Tooltip
}

func (it Item) disabled() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc()
	}
	return it.Disabled
}

func (it Item) active() bool {
	if it.ActiveFunc != nil {
		return it.ActiveFunc()
	}
	return it.Active
}

func (it Item) accessibleName() string {
	if it.Name != "" {
		return it.Name
	}
	return it.label()
}

// Option configures a GlassPair before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Direction sets whether the two buttons sit horizontally or vertically.
func Direction(o Orientation) Option {
	return optionFunc(func(cfg *config) { cfg.orientation = o })
}

// Name sets the accessible name of the button pair group ("Actions" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Pill rounds each button into a capsule or circle (true by default). When false,
// outer corners use the theme control radius and facing inner corners soften to
// emphasize pairing.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Equal gives both buttons the same flex share along the main axis.
func Equal(equal bool) Option {
	return optionFunc(func(cfg *config) { cfg.equal = equal })
}

// Gap sets the resting spacing between the two buttons in DIPs (5 by default).
// Supports reactive values.Float32Value.
func Gap[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.gap = read })
}

// Merge sets the liquid smooth-minimum radius k in DIPs for the meniscus bridge
// between the two buttons (14 by default). Pass 0 to disable liquid bridging
// while preserving the close-pair layout and shared interaction.
// Supports reactive values.Float32Value.
func Merge[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.merge = read })
}

// GroupBlend selects Liquidum's symmetric GlassGroup smooth-minimum union
// between the two buttons (true by default). When false, uses the localized
// bridge neck profile.
func GroupBlend(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.groupBlend = enable })
}

// Disabled disables both buttons in the pair. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	read := values.Bool(disabled)
	return optionFunc(func(cfg *config) { cfg.disabled = read })
}

// Solid draws the pair with Solid Glass tactile frosted controls.
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinLens)
	})
}

// Liquid draws the pair with a brighter clear Liquid Glass optical recipe.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLiquid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
	})
}

// Lens draws the pair with goglass's Liquid Glass morph shader (default).
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
	})
}

// Skin selects the pair's surface material family (Solid, Liquid, or Lens) and
// updates it in place without rebuilding the pair when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = read
	})
}

// LiquidWith draws the pair using a caller-supplied liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.customMat = m
	})
}

// Surface selects automatic inheritance, a flat fill, or the configured glass
// skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Feedback configures hover and decorative motion intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

type skin = glassgroup.Skin

const (
	skinSolid  = glassgroup.Solid
	skinLiquid = glassgroup.Liquid
	skinLens   = glassgroup.Lens
	skinCustom = glassgroup.Custom
)

type config struct {
	policy         face.SurfacePolicy
	size           Size
	orientation    Orientation
	name           string
	pill           bool
	equal          bool
	gap            func() float32
	merge          func() float32
	groupBlend     bool
	disabled       func() bool
	skin           skin
	skinFunc       func() theme.Skin
	customMat      liquid.Material
	feedbackSource feedback.Source
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skin == skinCustom {
		return skinCustom
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinSolid:
			return skinSolid
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinLens
		}
	}
	return cfg.skin
}

func (cfg config) gapVal() float32 {
	if cfg.gap != nil {
		return max(float32(0), cfg.gap())
	}
	return glassgroup.DefaultGap
}

func (cfg config) mergeVal() float32 {
	if cfg.merge != nil {
		return max(float32(0), cfg.merge())
	}
	return glassgroup.DefaultMerge
}

func (cfg config) pairDisabled() bool {
	return cfg.disabled != nil && cfg.disabled()
}

// GlassPair is a built closely-paired Liquid Glass button group element.
type GlassPair struct {
	ui.Element
	c          *ui.Context
	slots      [2]*slotState
	root       ui.Element
	mergeScale *ui.Animated
}

// First returns the first button element in the pair (for example, to anchor a
// popup.NewAnchor overlay).
func (g GlassPair) First() ui.Element {
	if g.slots[0] == nil {
		return ui.Element{}
	}
	return g.slots[0].btn
}

// Second returns the second button element in the pair (for example, to anchor
// a popup.NewAnchor overlay).
func (g GlassPair) Second() ui.Element {
	if g.slots[1] == nil {
		return ui.Element{}
	}
	return g.slots[1].btn
}

// ReplaceFirstSurface replaces the first button's glass surface during a morph
// animation (such as popup.DropMorph). Passing nil restores the normal pair
// surface.
func (g GlassPair) ReplaceFirstSurface(paint func(*ui.Painter, ui.Rect)) {
	g.replaceSlotSurface(0, paint)
}

// ReplaceSecondSurface replaces the second button's glass surface during a
// morph animation (such as popup.DropMorph). Passing nil restores the normal
// pair surface.
func (g GlassPair) ReplaceSecondSurface(paint func(*ui.Painter, ui.Rect)) {
	g.replaceSlotSurface(1, paint)
}

// FirstContentOpacity fades the first button's label and icons without hiding
// its surface, used by popup.DropMorph when contracting the trigger.
func (g GlassPair) FirstContentOpacity(alpha float32) {
	if g.slots[0] != nil && g.slots[0].contentOpacity != nil {
		g.slots[0].contentOpacity.Set(motion.Clamp01(alpha))
	}
}

// SecondContentOpacity fades the second button's label and icons without hiding
// its surface, used by popup.DropMorph when contracting the trigger.
func (g GlassPair) SecondContentOpacity(alpha float32) {
	if g.slots[1] != nil && g.slots[1].contentOpacity != nil {
		g.slots[1].contentOpacity.Set(motion.Clamp01(alpha))
	}
}

var (
	bridgeDisconnect = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}
	bridgeReconnect  = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.20}}
)

func (g GlassPair) replaceSlotSurface(idx int, paint func(*ui.Painter, ui.Rect)) {
	if g.slots[idx] == nil {
		return
	}
	wasReplaced := (g.slots[0] != nil && g.slots[0].replacePaint != nil) || (g.slots[1] != nil && g.slots[1].replacePaint != nil)
	s := g.slots[idx]
	s.replacePaint = paint
	nowReplaced := (g.slots[0] != nil && g.slots[0].replacePaint != nil) || (g.slots[1] != nil && g.slots[1].replacePaint != nil)

	if g.mergeScale != nil && wasReplaced != nowReplaced {
		reduce := g.c != nil && g.c.Preferences().ReduceMotion
		if nowReplaced {
			if reduce {
				g.mergeScale.Jump(0)
			} else {
				g.mergeScale.Animate(0, bridgeDisconnect)
			}
		} else {
			if reduce {
				g.mergeScale.Jump(1)
			} else {
				g.mergeScale.Animate(1, bridgeReconnect)
			}
		}
	}

	if s.btn.Valid() {
		s.btn.Repaint()
	}
	if g.root.Valid() {
		g.root.Repaint()
	}
}

type metrics struct {
	height   float32
	minWidth float32
	fontSize float32
	iconSize float32
	padX     float32
	iconGap  float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{height: 28, minWidth: 28, fontSize: 12.8, iconSize: 13, padX: 10, iconGap: 5}
	case LG:
		return metrics{height: 40, minWidth: 40, fontSize: 14.5, iconSize: 16, padX: 16, iconGap: 6}
	default:
		return metrics{height: 34, minWidth: 34, fontSize: 13.5, iconSize: 15, padX: 13, iconGap: 6}
	}
}

type slotState struct {
	item     Item
	btn      ui.Element
	rawHover *ui.Signal[bool]
	hover    *ui.Memo[bool]
	hoverMix *ui.Animated
	glassgroup.Pull
	contentOpacity *ui.Signal[float32]
	replacePaint   func(*ui.Painter, ui.Rect)
	glowSample     func() (float32, float32, float32)
}

// New builds a closely-paired Liquid Glass button group from first and second.
func New(first, second Item, opts ...Option) GlassPair {
	c := ui.Current()
	cfg := config{
		size:        MD,
		orientation: Horizontal,
		name:        "Actions",
		pill:        true,
		groupBlend:  true,
		skin:        skinLens,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	resolvedFeedback := ui.NewMemo(func() feedback.Result {
		return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, true, c.Preferences())
	})

	var root ui.Element
	if cfg.orientation == Vertical {
		root = ui.Column().Style(sty.Align(sty.Stretch), sty.Gap(cfg.gapVal))
	} else {
		root = ui.Row().Style(sty.Align(sty.Center), sty.Gap(cfg.gapVal))
	}
	root = root.Role(ui.RoleGroup).Label(cfg.name)
	if !root.Valid() {
		return GlassPair{Element: root}
	}

	items := [2]Item{first, second}
	var slots [2]*slotState
	mergeScale := ui.NewAnimated(1, bridgeReconnect)
	recoil := glassgroup.NewRecoil()

	for i := range slots {
		it := items[i]
		s := &slotState{
			item:           it,
			rawHover:       ui.NewSignal(false),
			Pull:           glassgroup.NewPull(),
			contentOpacity: ui.NewSignal[float32](1),
		}
		isDisabled := func() bool {
			return cfg.pairDisabled() || it.disabled()
		}
		s.hover = ui.NewMemo(func() bool {
			return s.rawHover.Get() && !isDisabled() && resolvedFeedback.Get().Hover != feedback.None
		})
		s.hoverMix = ui.AnimateTo(func() float32 {
			return motion.Bool(s.hover.Get())
		}, motion.Color)
		slots[i] = s
	}

	// Compute live pose (translation + scale) for slot i, including sympathetic
	// elastic pull from the sibling button when Merge > 0.
	poseFor := func(i int, track bool, rec float32) (tx, ty, sx, sy float32) {
		sx, sy = 1, 1
		if c.Preferences().ReduceMotion {
			return 0, 0, 1, 1
		}
		var gain float32
		if track {
			gain = resolvedFeedback.Get().Gain
		} else {
			gain = resolvedFeedback.Peek().Gain
		}
		if gain <= 0 {
			return 0, 0, 1, 1
		}

		s := slots[i]
		other := slots[1-i]

		var dx, dy, lift, odx, ody float32
		if track {
			dx, dy, lift = s.X.Get(), s.Y.Get(), s.Lift.Get()
			odx, ody = other.X.Get(), other.Y.Get()
		} else {
			dx, dy, lift = s.X.Peek(), s.Y.Peek(), s.Lift.Peek()
			odx, ody = other.X.Peek(), other.Y.Peek()
		}

		var mergeVal float32
		if track {
			mergeVal = cfg.mergeVal()
		} else {
			mergeVal = ui.Untrack(cfg.mergeVal)
		}

		tx, ty, sx, sy = glassgroup.Pose(s.btn.LayoutBounds(), dx, dy, lift, odx, ody, mergeVal, gain)
		axisSign := float32(-1)
		if i == 1 {
			axisSign = 1
		}
		return glassgroup.ApplyRecoil(tx, ty, sx, sy, rec, axisSign, gain, cfg.orientation == Vertical)
	}

	root.Children(func() {
		for i := range slots {
			idx := i
			s := slots[idx]
			it := s.item
			isDisabled := func() bool {
				return cfg.pairDisabled() || it.disabled()
			}
			iconOnly := it.LabelFunc == nil && it.Label == ""

			btn := ui.ButtonBase().
				Label(it.accessibleName).
				Disabled(isDisabled).
				FocusRing(true).
				Style(
					sty.Height(m.height),
					sty.MinWidth(m.minWidth),
					sty.Align(sty.Center),
					sty.Justify(sty.Center),
					sty.Gap(m.iconGap),
					sty.Cursor(sty.CursorPointer),
					sty.Background(sty.Transparent),
				)
			if iconOnly {
				btn.Style(sty.Width(m.height), sty.Padding(0))
			} else {
				btn.Style(sty.Padding(0, m.padX))
			}
			if cfg.equal {
				btn.Style(sty.Grow(1), sty.Basis(0))
			}
			if it.Tooltip != "" || it.TooltipFunc != nil {
				btn.Tooltip(it.tooltip)
			}

			// Border radius for focus ring alignment.
			btn.Style(sty.Radius(func() float32 {
				t := readTheme()
				if cfg.pill {
					return m.height / 2
				}
				return t.ControlRadius
			}))

			// Keep pressed button above its sibling while deforming.
			btn.Style(sty.Dynamic(func() sty.Attr {
				z := 1
				if s.Pressed.Get() {
					z = 2
				}
				tx, ty, sx, sy := poseFor(idx, true, recoil.Track())
				if tx == 0 && ty == 0 && sx == 1 && sy == 1 {
					return sty.ZIndex(z)
				}
				return sty.Of(sty.ZIndex(z), sty.Translate(tx, ty), sty.ScaleX(sx), sty.ScaleY(sy))
			}))

			textColor := ui.AnimateColorTo(func() sty.Color {
				t := readTheme()
				return itemTextColor(it, t, cfg.resolveSkin(), isDisabled(), s.hover.Get())
			}, motion.Color)
			btn.Style(sty.TextColor(textColor.Get))

			btn.OnHover(s.rawHover.Set)
			outward := ui.Point{X: float32(2*idx - 1)}
			if cfg.orientation == Vertical {
				outward.X, outward.Y = 0, outward.X
			}
			s.Pull.Bind(btn, isDisabled, outward)

			if it.OnClick != nil {
				btn.OnClick(func() {
					if !ui.Untrack(isDisabled) {
						it.OnClick()
					}
				})
			}

			s.glowSample = glow.TrackFeedback(btn, cfg.feedbackSource)
			s.btn = btn
			btn.Draw(func(p *ui.Painter, box ui.Rect) {
				if s.replacePaint != nil {
					s.replacePaint(p, box)
				}
			})

			btn.Children(func() {
				ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(m.iconGap), sty.Opacity(s.contentOpacity.Get)).Children(func() {
					if spec := icon.Resolve(it.IconSpec, it.Icon); spec.IsSet() {
						spec.Mount(icon.MountOptions{Size: m.iconSize, Hovered: s.hover.Get, Feedback: cfg.feedbackSource})
					}
					if it.LabelFunc != nil {
						ui.Text(it.LabelFunc).Style(
							sty.FontSize(m.fontSize),
							sty.FontWeight(500),
							sty.SingleLine(true),
							sty.Ellipsis("…"),
							sty.Shrink(1),
							sty.MinWidth(0),
						)
					} else if it.Label != "" {
						ui.Text(it.Label).Style(
							sty.FontSize(m.fontSize),
							sty.FontWeight(500),
							sty.SingleLine(true),
							sty.Ellipsis("…"),
							sty.Shrink(1),
							sty.MinWidth(0),
						)
					}
					if spec := icon.Resolve(it.TrailingIconSpec, it.TrailingIcon); spec.IsSet() {
						spec.Mount(icon.MountOptions{Size: m.iconSize, Hovered: s.hover.Get, Feedback: cfg.feedbackSource})
					}
				})
			})
		}
	})

	// Subscribe to reactive visual dependencies and repaint the unified surface
	// in place without rebuilding the subtree.
	ui.Effect(func() {
		readTheme()
		cfg.resolveSkin()
		cfg.gapVal()
		cfg.mergeVal()
		cfg.pairDisabled()
		resolvedFeedback.Get()
		mergeScale.Get()
		recoil.Track()
		for i := range slots {
			s := slots[i]
			s.hoverMix.Get()
			s.Pull.Track()
			s.item.disabled()
			s.item.active()
			s.glowSample()
		}
		root.Repaint()
	})

	// Draw both buttons' glass surface together on the group container behind
	// the button labels/icons.
	root.Draw(func(p *ui.Painter, bounds ui.Rect) {
		r0, ok0 := glassgroup.LocalBounds(slots[0].btn, root)
		r1, ok1 := glassgroup.LocalBounds(slots[1].btn, root)
		if !ok0 || !ok1 {
			return
		}

		t := ui.Untrack(readTheme)
		activeSkin := ui.Untrack(cfg.resolveSkin)
		baseMerge := ui.Untrack(cfg.mergeVal)

		// Apply live spring pose to each lobe so the liquid surface and meniscus
		// move in exact lockstep with the button content.
		tx0, ty0, sx0, sy0 := poseFor(0, false, recoil.Peek())
		tx1, ty1, sx1, sy1 := poseFor(1, false, recoil.Peek())
		box0 := glassgroup.TransformRect(glassgroup.ShiftRect(r0, bounds.X, bounds.Y), tx0, ty0, sx0, sy0)
		box1 := glassgroup.TransformRect(glassgroup.ShiftRect(r1, bounds.X, bounds.Y), tx1, ty1, sx1, sy1)

		rad0 := slotRadii(box0, 0, cfg.orientation, cfg.pill, t.ControlRadius)
		rad1 := slotRadii(box1, 1, cfg.orientation, cfg.pill, t.ControlRadius)

		hm0, hm1 := slots[0].hoverMix.Peek(), slots[1].hoverMix.Peek()
		pl0, pl1 := slots[0].Lift.Peek(), slots[1].Lift.Peek()
		dis0 := ui.Untrack(cfg.pairDisabled) || ui.Untrack(slots[0].item.disabled)
		dis1 := ui.Untrack(cfg.pairDisabled) || ui.Untrack(slots[1].item.disabled)
		act0 := ui.Untrack(slots[0].item.active)
		act1 := ui.Untrack(slots[1].item.active)

		face0 := slots[0].item.surface(t, hm0, pl0, dis0, act0)
		face1 := slots[1].item.surface(t, hm1, pl1, dis1, act1)
		rep0 := slots[0].replacePaint != nil
		rep1 := slots[1].replacePaint != nil
		if rep0 && rep1 {
			return
		}

		// Flat surface or accessibility opaque fallback: crisp closely paired
		// controls with zero backdrop sampling.
		if t.FlatSurface || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
			if !rep0 {
				face0.PaintFlat(p, box0, rad0, t)
				paintSlotGlow(p, box0, rad0, slots[0], t)
			}
			if !rep1 {
				face1.PaintFlat(p, box1, rad1, t)
				paintSlotGlow(p, box1, rad1, slots[1], t)
			}
			return
		}

		// Solid skin without an active liquid bridge (e.g. Merge(0) or fully
		// disconnected): draw tactile frosted Solid controls.
		scale := motion.Clamp01(mergeScale.Peek())
		paintedGap := gapBetween(box0, box1, cfg.orientation)
		pulledGap := paintedGap
		if recoil.Peek() != 0 {
			unrecoiled := func(i int, box ui.Rect) ui.Rect {
				tx, ty, sx, sy := poseFor(i, false, 0)
				return glassgroup.TransformRect(box, tx, ty, sx, sy)
			}
			pulledGap = gapBetween(unrecoiled(0, r0), unrecoiled(1, r1), cfg.orientation)
		}
		gain := resolvedFeedback.Peek().Gain
		mergeK := recoil.Join(baseMerge, scale, gapBetween(r0, r1, cfg.orientation), pulledGap, paintedGap, max(pl0, pl1)*gain, gain)

		if activeSkin == skinSolid && mergeK <= 0.5 {
			if !rep0 {
				face0.PaintSolid(p, box0, rad0, t)
				paintSlotGlow(p, box0, rad0, slots[0], t)
			}
			if !rep1 {
				face1.PaintSolid(p, box1, rad1, t)
				paintSlotGlow(p, box1, rad1, slots[1], t)
			}
			return
		}

		// Solid (with active bridge), Lens, Liquid, and Custom: unified
		// liquid.Morph pass. When one slot is temporarily replaced by an
		// external morph (such as popup.DropMorph), ExcludeAnchor masks out
		// the replaced slot's interior while mergeScale animates the liquid
		// meniscus smoothly down to 0 on disconnect and back to 1 on reconnect.
		mat := glassgroup.MaterialFor(activeSkin, cfg.customMat, t)
		tint0 := face0.MorphTint(activeSkin, t)
		tint1 := face1.MorphTint(activeSkin, t)

		dir := ui.Point{X: 1, Y: 0}
		if cfg.orientation == Vertical {
			dir = ui.Point{X: 0, Y: 1}
		}

		// Classify circular anchors from layout, so a stretched circle
		// never switches distance fields in the middle of a drag.
		if rep0 || rep1 {
			if !rep0 {
				if t.Contact.A > 0 {
					p.Shadow(box0, min(rad0[0], rad0[1]), 0, 1, 4, 0, t.Contact)
				}
				m0 := mat
				m0.Tint = tint0
				fromEllipse := cfg.pill && abs32(r1.W-r1.H) <= 1.5
				liquid.Morph{
					Material:      m0,
					From:          box1,
					FromRadii:     rad1,
					FromEllipse:   fromEllipse,
					FromTint:      &tint1,
					To:            box0,
					ToRadii:       rad0,
					Direction:     ui.Point{X: -dir.X, Y: -dir.Y},
					Merge:         mergeK,
					ExcludeAnchor: true,
					Dispersion:    m0.Dispersion,
					GroupBlend:    cfg.groupBlend,
				}.Paint(p)
				paintSlotGlow(p, box0, rad0, slots[0], t)
			}
			if !rep1 {
				if t.Contact.A > 0 {
					p.Shadow(box1, min(rad1[0], rad1[1]), 0, 1, 4, 0, t.Contact)
				}
				m1 := mat
				m1.Tint = tint1
				fromEllipse := cfg.pill && abs32(r0.W-r0.H) <= 1.5
				liquid.Morph{
					Material:      m1,
					From:          box0,
					FromRadii:     rad0,
					FromEllipse:   fromEllipse,
					FromTint:      &tint0,
					To:            box1,
					ToRadii:       rad1,
					Direction:     dir,
					Merge:         mergeK,
					ExcludeAnchor: true,
					Dispersion:    m1.Dispersion,
					GroupBlend:    cfg.groupBlend,
				}.Paint(p)
				paintSlotGlow(p, box1, rad1, slots[1], t)
			}
			return
		}

		mat.Tint = tint1
		fromEllipse := cfg.pill && abs32(r0.W-r0.H) <= 1.5

		// Subtle contact shadows beneath both lobes.
		if t.Contact.A > 0 {
			p.Shadow(box0, min(rad0[0], rad0[1]), 0, 1, 4, 0, t.Contact)
			p.Shadow(box1, min(rad1[0], rad1[1]), 0, 1, 4, 0, t.Contact)
		}

		liquid.Morph{
			Material:    mat,
			From:        box0,
			FromRadii:   rad0,
			FromEllipse: fromEllipse,
			FromTint:    &tint0,
			To:          box1,
			ToRadii:     rad1,
			Direction:   dir,
			Merge:       mergeK,
			AnchorAlpha: 1,
			Dispersion:  mat.Dispersion,
			GroupBlend:  cfg.groupBlend,
		}.Paint(p)

		paintSlotGlow(p, box0, rad0, slots[0], t)
		paintSlotGlow(p, box1, rad1, slots[1], t)
	})

	return GlassPair{Element: root, c: c, slots: slots, root: root, mergeScale: mergeScale}
}

func slotRadii(box ui.Rect, idx int, orient Orientation, pill bool, controlRadius float32) [4]float32 {
	if pill {
		return corner.Capsule(box.W, box.H)
	}
	outer := controlRadius
	inner := max(float32(4), controlRadius*0.48)
	var r [4]float32
	if orient == Vertical {
		if idx == 0 {
			r = [4]float32{outer, outer, inner, inner}
		} else {
			r = [4]float32{inner, inner, outer, outer}
		}
	} else {
		if idx == 0 {
			r = [4]float32{outer, inner, inner, outer}
		} else {
			r = [4]float32{inner, outer, outer, inner}
		}
	}
	return corner.FitRadii(box.W, box.H, r)
}

func (it Item) surface(t theme.Theme, hover, press float32, disabled, active bool) glassgroup.Face {
	tint := it.Tint
	if tint.A == 0 {
		switch it.Variant {
		case Primary:
			tint = t.Progress
		case Destructive:
			tint = t.Destructive
		}
	}
	return glassgroup.Face{Tint: tint, Hover: hover, Press: press, Disabled: disabled, Active: active}
}

func itemTextColor(it Item, t theme.Theme, activeSkin skin, disabled, hovered bool) sty.Color {
	var c sty.Color
	switch {
	case it.Variant == Primary || it.Variant == Destructive:
		c = sty.RGB(255, 255, 255)
	case it.Tint.A != 0:
		c = sty.RGB(255, 255, 255)
	case it.active():
		c = t.Progress
	default:
		c = t.Foreground
		if !hovered && activeSkin == skinSolid {
			c = theme.Solid(t.Foreground, 92)
		}
	}
	if disabled {
		return c.Alpha(0.45)
	}
	return c
}

func paintSlotGlow(p *ui.Painter, box ui.Rect, radii [4]float32, s *slotState, t theme.Theme) {
	gs, gx, gy := s.glowSample()
	if gs <= 0.004 {
		return
	}
	rad := min(min(radii[0], radii[1]), min(radii[2], radii[3]))
	glow.Draw(p, box, rad, box.X+gx, box.Y+gy, gs, t.Dark)
}

func gapBetween(a, b ui.Rect, orient Orientation) float32 {
	if orient == Vertical {
		return b.Y - (a.Y + a.H)
	}
	return b.X - (a.X + a.W)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
