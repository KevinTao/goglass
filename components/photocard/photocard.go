// Package photocard draws a darkroom micro-glass photo frame for image grids
// and asset browsers in mygo's native UI. Selection state belongs to the
// caller. Only the caller writes that signal.
//
//	photocard.New(thumb,
//		photocard.Title("DSC04821.ARW"),
//		photocard.Subtitle("4000 × 6000 · f/1.8"),
//		photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
//			photocard.Pill("RAW")
//		}),
//		photocard.Selected(isSelected),
//		photocard.OnSelect(func(v bool) { setSelected(v) }),
//	).Style(sty.Width(220))
//
// A PhotoCard wraps the photo thumbnail in a concentric continuous-corner
// squircle frame (default 12 DIP outer radius, 4 DIP inset, 8 DIP inner photo
// radius). By default it renders with goglass's Liquid Glass Optics
// (liquid.Material Enhanced: curved bezel refraction, chromatic dispersion,
// Fresnel edge lighting, and Clear lens corner badge.New overlays), while still
// supporting Solid and Liquid skins:
//
//   - Lens (default): goglass Liquid Glass Optics (liquid.Material.Enhanced)
//     with curved bezel refraction, chromatic dispersion, and adaptive Fresnel
//     rim lighting on the concentric frame, paired with Clear optical lens
//     badge.New overlays over the photo.
//   - Liquid: native Clear glass (glass.Glass) on both the concentric frame and
//     corner badge overlays, paired with adaptive Fresnel edge lighting.
//   - Solid: scroll-safe darkroom micro-glass with zero backdrop-filter on the
//     card body (restrained smoked tint, 1px top specular hairline, outer
//     hairline border) and zero-blur corner badges.
//
// In all skins the photo viewport itself stays untouched (zero scale, zero
// filter, zero blur) so sharpness and framing inspection remain 100% accurate.
package photocard

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	gfeedback "github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the concentric frame geometry, typography, and overlay scale.
type Size int

const (
	// SM uses a compact 10 DIP outer / 3 DIP inset / 7 DIP inner frame.
	SM Size = iota
	// MD is the default 12 DIP outer / 4 DIP inset / 8 DIP inner frame.
	MD
	// LG uses a spacious 14 DIP outer / 5 DIP inset / 9 DIP inner frame.
	LG
)

// Sizes lists all preset photo card sizes.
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

// LightEffect selects an explicit edge lighting effect from internal/light for
// the card's perimeter. LightAuto uses a selection line on Solid and
// Liquid, and tints the existing specular reflection on Lens.
type LightEffect uint8

const (
	// LightAuto uses skin-aware darkroom lighting (default).
	LightAuto LightEffect = iota
	// LightNone disables extra internal/light perimeter effects.
	LightNone
	// LightGlow paints a soft luminous edge with Gaussian bloom.
	LightGlow
	// LightSweep animates a flowing light beam traveling around the border.
	LightSweep
	// LightPointer illuminates the border segment nearest to the pointer.
	LightPointer
	// LightIridescent paints a Kage-shader chromatic iridescent rim.
	LightIridescent
	// LightSpecular paints a tinted Fresnel highlight inside the glass edge.
	LightSpecular
)

func (e LightEffect) apply(cfg *config) { cfg.lightEffect = e }

// String names the photo card's edge light effect.
func (e LightEffect) String() string {
	switch e {
	case LightAuto:
		return "Auto"
	case LightNone:
		return "None"
	default:
		return lightModeFor(e).String()
	}
}

func lightModeFor(e LightEffect) light.Mode {
	switch e {
	case LightGlow:
		return light.Glow
	case LightSweep:
		return light.Sweep
	case LightPointer:
		return light.Pointer
	case LightIridescent:
		return light.Iridescent
	case LightSpecular:
		return light.Specular
	default:
		return light.None
	}
}

// OpticsSpec configures the Liquid Glass Optics parameters used by the default
// Lens skin. Zero-valued numeric fields fall back to the calibrated darkroom
// defaults returned by DefaultOptics; set Dispersion < 0 to disable chromatic
// dispersion completely.
type OpticsSpec struct {
	// Clear switches the card frame from liquid.Regular (frosted) to
	// liquid.Clear (unfrosted).
	Clear bool
	// Refraction is the bezel refraction strength in DIPs (<= 0 defaults to 16).
	Refraction float32
	// Bezel is the curved bezel width in DIPs (<= 0 defaults to 9).
	Bezel float32
	// BezelProfile selects the bezel curvature profile (default BezelSoft).
	BezelProfile liquid.BezelProfile
	// Dispersion sets chromatic bezel dispersion in [0, 1] (0 defaults to 0.14;
	// < 0 disables dispersion).
	Dispersion float32
	// Fresnel sets the selected-state Fresnel rim strength in [0, 1] (<= 0
	// defaults to 0.72).
	Fresnel float32
	// SoftwareLens forces full lens optics on software renderers (for offline
	// snapshots).
	SoftwareLens bool
}

// DefaultOptics returns the calibrated darkroom Liquid Glass Optics defaults
// for a PhotoCard. Callers can modify individual fields and pass the result to
// Optics(...).
func DefaultOptics() OpticsSpec {
	return OpticsSpec{
		Refraction:   16,
		Bezel:        9,
		BezelProfile: liquid.BezelSoft,
		Dispersion:   0.14,
		Fresnel:      0.72,
	}
}

// PhotoCard is a built photo card element. It embeds ui.Element so Width,
// Grow, Margin and other mygo layout modifiers chain directly onto it.
type PhotoCard struct{ ui.Element }

// Option configures a PhotoCard before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the primary caption line in the bottom info strip. Supports
// reactive ui.StringValue.
func Title[V ui.StringValue](title V) Option {
	return optionFunc(func(cfg *config) { cfg.title = values.String(title) })
}

// Subtitle sets the secondary metadata line in the bottom info strip. Supports
// reactive ui.StringValue.
func Subtitle[V ui.StringValue](subtitle V) Option {
	return optionFunc(func(cfg *config) { cfg.subtitle = values.String(subtitle) })
}

// Trailing builds an optional right-aligned slot inside the bottom info strip.
func Trailing(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = build })
}

// Footer builds custom content inside the bottom info area of the concentric
// frame. It may be used on its own (replacing the default title/subtitle row)
// or combined with Title/Subtitle to append an extra row such as tags or EXIF
// controls. Ignored when Bottom(...) is set.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// DarkImage supplies an alternate photo for dark themes. It replaces a
// non-nil source only while painting, keeping the card and its overlays mounted.
func DarkImage(src ui.ImageSource) Option {
	return optionFunc(func(cfg *config) { cfg.darkImage = src })
}

// Placeholder builds custom content inside the photo viewport when src is nil
// (for example a skeleton shimmer or loading spinner). When unset, a quiet
// darkroom frame icon is drawn.
func Placeholder(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.placeholder = build })
}

// Radius overrides the card's outer continuous-corner radius in DIPs. The inner
// photo radius automatically stays concentric (max(outer - framePad, 0)).
func Radius(outer float32) Option {
	return optionFunc(func(cfg *config) {
		if outer >= 0 {
			cfg.outerRadius = &outer
		}
	})
}

// FramePadding overrides the concentric inset between the outer glass frame and
// the photo thumbnail in DIPs.
func FramePadding(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.framePad = &dips
		}
	})
}

// HoverGlow enables or disables the subtle pointer-following radial micro-glow
// on the outer glass frame and bottom info strip (default true).
func HoverGlow(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.hoverGlow = enabled })
}

// Optics customizes the Liquid Glass Optics parameters (refraction, bezel,
// dispersion, Fresnel strength, bezel profile) used by the Lens skin.
func Optics(spec OpticsSpec) Option {
	return optionFunc(func(cfg *config) {
		cfg.optics = spec
		cfg.opticsSet = true
	})
}

// AspectRatio sets the photo viewport's width/height ratio (default 4/3).
// Ignored when PhotoHeight is positive.
func AspectRatio(ratio float32) Option {
	return optionFunc(func(cfg *config) {
		if ratio > 0 {
			cfg.aspectRatio = ratio
		}
	})
}

// PhotoHeight pins the photo viewport to a fixed height in DIPs instead of
// deriving it from AspectRatio.
func PhotoHeight(height float32) Option {
	return optionFunc(func(cfg *config) { cfg.photoHeight = height })
}

// Fit selects how the photo fills its inner rounded viewport (default ui.Cover).
// Use ui.Contain for zero-crop framing inspection on a neutral darkroom mat.
func Fit(fit ui.Fit) Option {
	return optionFunc(func(cfg *config) { cfg.fit = fit })
}

// Selected marks the card with a tinted frame and drives State.Selected().
func Selected[V ui.BoolValue](selected V) Option {
	_, static := any(selected).(bool)
	return optionFunc(func(cfg *config) {
		cfg.selected = values.Bool(selected)
		cfg.dynamicSelected = !static
	})
}

// Interactive makes the card clickable and keyboard-focusable with pointer
// cursor, frame hover glow, pointer edge light, and focus ring.
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// Disabled turns off interaction and dims the card. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	_, static := any(disabled).(bool)
	return optionFunc(func(cfg *config) {
		cfg.disabled = values.Bool(disabled)
		cfg.dynamicDisabled = !static
	})
}

// Animated enables or disables smooth state transitions and continuous edge
// lighting (default true; always respects ReduceMotion).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Tint overrides the selected-state highlight color. The zero value keeps the
// darkroom neutral luminous glass edge with zero color cast.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Name sets the accessible name of the photo card (defaults to Title, else
// "Photo").
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Lighting enables or disables perimeter internal/light effects on the card
// (default true). When false, both automatic skin/hover/selection edge light
// and any explicit Light(...) effect are suppressed.
func Lighting[V ui.BoolValue](enabled V) Option {
	return optionFunc(func(cfg *config) { cfg.lighting = values.Bool(enabled) })
}

// Light selects an explicit internal/light edge lighting effect for the card's
// perimeter.
func Light(effect LightEffect) Option {
	return optionFunc(func(cfg *config) { cfg.lightEffect = effect })
}

// LightColor overrides the edge light tint.
func LightColor(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightColor = color })
}

// LightSecondary sets an optional secondary tint for dual-tone edge highlights.
func LightSecondary(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightSecondary = color })
}

// LightIntensity scales the edge light brightness and bloom (<= 0 defaults to 1).
func LightIntensity(intensity float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIntensity = intensity })
}

// LightBloomWidth sets the Gaussian halo width multiplier for Glow and Sweep.
func LightBloomWidth(scale float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightBloomWidth = scale })
}

// LightAngle sets the directional angle of edge lighting in degrees.
func LightAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightAngle = degrees })
}

// LightSpread sets the diffusion or reveal radius in DIPs for Specular,
// Iridescent, and Pointer modes.
func LightSpread(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightSpread = dips })
}

// LightIncidenceAngle sets the Specular light's angle from the screen normal
// in degrees for Fresnel reflection.
func LightIncidenceAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.lightIncidence = &degrees })
}

// OnClick makes the card interactive and calls fn when the card body is clicked
// or activated via keyboard.
func OnClick(fn func()) Option {
	return optionFunc(func(cfg *config) {
		cfg.onClick = fn
		if fn != nil {
			cfg.interactive = true
		}
	})
}

// OnSelect makes the card interactive and calls fn with the toggled selection
// state when the card is clicked or activated via keyboard (and OnClick is not
// set).
func OnSelect(fn func(selected bool)) Option {
	return optionFunc(func(cfg *config) {
		cfg.onSelect = fn
		if fn != nil {
			cfg.interactive = true
		}
	})
}

// Solid uses the scroll-safe darkroom micro-glass frame (zero backdrop blur on
// the card body) with frosted Solid corner badges over the photo. Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid renders the card frame and corner badges with mygo's Clear glass
// plugin and a tinted selection line. Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens renders the card frame and corner badges with goglass's Liquid Glass
// Optics (bezel refraction, chromatic dispersion, and adaptive Fresnel edge
// lighting). This is the default. Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the photo card's surface material family (Default/Lens, Solid,
// Liquid, or Lens) and updates it in place without rebuilding the card when
// given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith applies a caller-provided material to the card frame.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.liquidWith = m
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

// FeedbackPolicy configures decorative hover glow intensity for the photo card
// via a goglass feedback.Source.
func FeedbackPolicy(src gfeedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource  gfeedback.Source
	policy          face.SurfacePolicy
	size            Size
	title           func() string
	subtitle        func() string
	trailing        func()
	footer          func()
	bottom          func(*State)
	layers          []layerConfig
	content         func(*State)
	media           func(*State)
	placeholder     func()
	darkImage       ui.ImageSource
	outerRadius     *float32
	framePad        *float32
	hoverGlow       bool
	optics          OpticsSpec
	opticsSet       bool
	aspectRatio     float32
	photoHeight     float32
	fit             ui.Fit
	selected        func() bool
	dynamicSelected bool
	interactive     bool
	disabled        func() bool
	dynamicDisabled bool
	animated        bool
	tint            sty.Color
	skinFunc        func() theme.Skin
	name            string
	lighting        func() bool
	lightEffect     LightEffect
	lightColor      sty.Color
	lightSecondary  sty.Color
	lightIntensity  float32
	lightBloomWidth float32
	lightAngle      float32
	lightSpread     float32
	lightIncidence  *float32
	onClick         func()
	onSelect        func(bool)
	skin            skin
	liquidWith      ui.Material
}

type metrics struct {
	outerRadius float32
	framePad    float32
	infoPadX    float32
	infoPadY    float32
	infoGap     float32
	titleFont   float32
	subFont     float32
	badgeSize   badge.Size
	iconBtn     float32
	cornerInset float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{
			outerRadius: 10,
			framePad:    3,
			infoPadX:    5,
			infoPadY:    5,
			infoGap:     2,
			titleFont:   11.5,
			subFont:     10,
			badgeSize:   badge.SM,
			iconBtn:     20,
			cornerInset: 6,
		}
	case LG:
		return metrics{
			outerRadius: 14,
			framePad:    5,
			infoPadX:    8,
			infoPadY:    8,
			infoGap:     3,
			titleFont:   13.5,
			subFont:     11.5,
			badgeSize:   badge.MD,
			iconBtn:     24,
			cornerInset: 8,
		}
	default: // MD
		return metrics{
			outerRadius: 12,
			framePad:    4,
			infoPadX:    6,
			infoPadY:    6,
			infoGap:     2,
			titleFont:   12.5,
			subFont:     11,
			badgeSize:   badge.SM,
			iconBtn:     22,
			cornerInset: 7,
		}
	}
}

// New builds a darkroom micro-glass photo card displaying src. When src is nil,
// a restrained darkroom placeholder is rendered inside the concentric frame.
// New never writes Selected.
//
// For custom overlay stacking, pass repeatable Layer(...) options or custom
// Media(...) content. For full control over the internal layout, compose Frame,
// Viewport, OverlaySlot, Scrim, Pill, IconButton, and Info directly.
func New(src ui.ImageSource, opts ...Option) PhotoCard {
	el, st, cfg := buildFrame(opts)
	if !el.Valid() {
		return PhotoCard{Element: el}
	}

	el.Children(func() {
		vpOpts := []ViewportOption{
			ViewportAspectRatio(cfg.aspectRatio),
			ViewportHeight(cfg.photoHeight),
			ViewportFit(cfg.fit),
			ViewportDarkImage(cfg.darkImage),
			ViewportPlaceholder(cfg.placeholder),
			ViewportMedia(cfg.media),
		}
		photoBox := Viewport(src, vpOpts...)

		if len(cfg.layers) > 0 {
			photoBox.Children(func() {
				for _, layer := range cfg.layers {
					mountLayer(layer, st)
				}
			})
		}

		// Bottom area: if Bottom(...) is set, the caller owns the entire bottom
		// layout; otherwise Title/Subtitle/Trailing/Footer act as a shortcut to
		// the built-in Info strip.
		if cfg.bottom != nil {
			ui.Column().Style(sty.Width(sty.Fill), sty.ZIndex(1)).Children(func() {
				cfg.bottom(st)
			})
		} else if cfg.title != nil || cfg.subtitle != nil || cfg.trailing != nil || cfg.footer != nil {
			var infoOpts []InfoOption
			if cfg.title != nil {
				infoOpts = append(infoOpts, InfoTitle(cfg.title))
			}
			if cfg.subtitle != nil {
				infoOpts = append(infoOpts, InfoSubtitle(cfg.subtitle))
			}
			if cfg.trailing != nil {
				infoOpts = append(infoOpts, InfoTrailing(cfg.trailing))
			}
			if cfg.footer != nil {
				infoOpts = append(infoOpts, InfoFooter(cfg.footer))
			}
			Info(infoOpts...)
		}
	})

	return PhotoCard{Element: el}
}

func hasInteractiveLayer(layers []layerConfig) bool {
	for _, l := range layers {
		if l.interactive {
			return true
		}
	}
	return false
}

func buildFrame(opts []Option) (ui.Element, *State, config) {
	c := ui.Current()

	cfg := config{
		selected:    values.Bool(false),
		disabled:    values.Bool(false),
		size:        MD,
		aspectRatio: 4.0 / 3.0,
		fit:         ui.Cover,
		animated:    true,
		hoverGlow:   true,
		lighting:    values.Bool(true),
		skin:        skinLens,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	outerRadius := m.outerRadius
	if cfg.outerRadius != nil {
		outerRadius = *cfg.outerRadius
	}
	framePad := m.framePad
	if cfg.framePad != nil {
		framePad = *cfg.framePad
	}
	innerRadius := max(outerRadius-framePad, 0)

	labelFn := func() string {
		if cfg.name != "" {
			return cfg.name
		}
		if cfg.title != nil {
			if s := cfg.title(); s != "" {
				return s
			}
		}
		return "Photo"
	}

	initiallyDisabled := ui.Untrack(cfg.disabled)
	interactive := cfg.interactive && (cfg.dynamicDisabled || !initiallyDisabled)
	hasOverlayButtons := hasInteractiveLayer(cfg.layers)

	st := &State{
		selected:       cfg.selected,
		disabled:       cfg.disabled,
		interactive:    interactive,
		animated:       cfg.animated,
		size:           cfg.size,
		metrics:        m,
		outerRadius:    outerRadius,
		framePad:       framePad,
		innerRadius:    innerRadius,
		readTheme:      readTheme,
		resolveSkin:    cfg.resolveSkin,
		flat:           cfg.policy.Flat,
		customMaterial: cfg.liquidWith,
		frameContent:   cfg.content,
	}

	el := cfg.policy.ColumnWith(
		func() bool { return cfg.resolveSkin() != skinSolid },
		func(th *ui.Theme) *ui.Theme { return stateKey.With(th, st) },
	)
	if interactive {
		el.Focusable().Role(ui.RoleButton).Style(sty.Direction(sty.Vertical), sty.Shrink(0), sty.Radius(outerRadius), sty.Align(sty.Stretch)).FocusRing(false).
			Style(sty.Dynamic(func() sty.Attr {
				if cfg.disabled() {
					return sty.Of(sty.Opacity(0.5), sty.Cursor(sty.CursorDefault))
				}
				return sty.Of(sty.Opacity(1), sty.Cursor(sty.CursorPointer))
			})).
			Disabled(cfg.disabled).
			Label(labelFn).AccessSelected(cfg.selected)
		if hasOverlayButtons || ui.Untrack(cfg.selected) {
			// RoleCell is a non-leaf container role that exposes AccessSelected
			// while keeping nested overlay buttons reachable in the
			// accessibility tree.
			el.Role(ui.RoleCell)
		}
	} else {
		el.Style(sty.Shrink(0), sty.Radius(outerRadius), sty.Align(sty.Stretch)).Role(ui.RoleGroup).Label(labelFn)
		if initiallyDisabled || cfg.disabled != nil {
			el.Disabled(cfg.disabled).Style(sty.Opacity(func() float32 {
				if cfg.disabled() {
					return 0.5
				}
				return 1
			}))
		}
	}
	if !el.Valid() {
		return el, nil, cfg
	}

	el.Style(sty.Padding(framePad))
	el.Style(sty.TextColor(func() sty.Color { return readTheme().Foreground }))

	// Smooth hover, selection, and keyboard focus states (NonMotion so color
	// feedback stays smooth under ReduceMotion).
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	var ptr light.PointerState
	if interactive {
		el.OnHover(hovered.Set).OnPress(pressed.Set)
		el.OnPointerMove(func(x, y float32) { ptr.X, ptr.Y = x, y; el.Repaint() })
	}
	feedback := func(active func() bool) func() float32 {
		target := func() float32 { return motion.Bool(active()) }
		if cfg.animated {
			return ui.AnimateTo(target, motion.Color).Get
		}
		return target
	}
	hover := func() float32 { return 0 }
	focus := func() float32 { return 0 }
	focused := func() bool { return false }
	if interactive {
		hover = feedback(hovered.Get)
		focused = el.FocusVisible
		focus = feedback(el.FocusVisible)
	}
	selection := func() float32 { return motion.Bool(cfg.selected()) }
	if cfg.dynamicSelected {
		selection = feedback(cfg.selected)
	}

	st.hovered = hovered.Get
	st.hover = hover
	st.pressed = pressed.Get
	st.selection = selection
	st.focused = focused
	st.focus = focus

	ui.Effect(func() {
		readTheme()
		c.Preferences()
		cfg.resolveSkin()
		hover()
		selection()
		focus()
		pressed.Get()
		cfg.lighting()
		el.Repaint()
	})
	outerRadii := corner.Uniform(outerRadius)

	// Apply skin-specific glass material to the card frame:
	//   - Solid: ZERO backdrop-filter on card body (60fps scroll-safe!)
	//   - Liquid: native Clear glass (glass.Glass)
	//   - Lens: goglass Liquid Glass Clear refraction optics (liquid.Material.Enhanced)
	//   - LiquidWith: caller-supplied ui.Material
	var prevFrameMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		if sk == skinSolid {
			if prevFrameMat != nil {
				prevFrameMat = nil
				el.Material(nil)
			}
			return
		}
		var frameMat ui.Material
		hov, sel := hover(), selection()
		switch sk {
		case skinLiquid:
			frameMat = face.Liquid{Style: glass.Clear, Tint: liquidFrameTint(t, hov, sel)}
		case skinLens:
			opt := resolveOptics(cfg)
			var fresnel float32
			var specTint sty.Color
			if !t.FlatSurface && cfg.lighting() && cfg.lightEffect == LightAuto && sel > 0.01 {
				fresnel = opt.Fresnel * sel
				specTint = selectedLightColor(t, cfg).Alpha(sel)
			}
			style := liquid.Regular
			if opt.Clear {
				style = liquid.Clear
			}
			frameMat = liquid.Material{
				Style:        style,
				Tint:         liquidFrameTint(t, hov, sel),
				Refraction:   opt.Refraction,
				Bezel:        opt.Bezel,
				BezelProfile: opt.BezelProfile,
				Dispersion:   opt.Dispersion,
				Fresnel:      fresnel,
				LightAngle:   cfg.lightAngle,
				SpecularTint: specTint,
				Specular:     true,
				AdaptiveRim:  true,
				SoftwareLens: opt.SoftwareLens,
			}
		case skinCustom:
			if cfg.liquidWith != nil {
				frameMat = cfg.liquidWith
			} else {
				frameMat = face.Liquid{Style: glass.Clear}
			}
		}
		frameMat = liquid.PreserveInteraction(frameMat, prevFrameMat)
		prevFrameMat = frameMat
		el.Material(frameMat)
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		hov, sel := hover(), selection()
		// Soft bottom contact shadow; reserve the wide 16px ambient blur shadow for
		// hovered/selected cards so large scrolling photo grids stay smooth.
		if hov > 0.01 || sel > 0.01 {
			return sty.Shadow(sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -8, Color: t.Shade.Alpha(0.55 * max(hov, sel))})
		}
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact})
	}))
	// Card body draw:
	//   - Solid: smoked micro-glass fill + subtle vertical sheen + top 1px
	//     specular hairline + outer hairline border + pointer micro-glow.
	//     Uses mygo's native GPU rounded-rect primitives (Fill/FillGradient/Stroke)
	//     to avoid per-card CPU path rasterization and offscreen clip masks.
	//   - Liquid / Lens / Custom: material paints the optical glass backdrop;
	//     Draw adds subtle pointer micro-glow on the frame & .photo-info strip.
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		hov, sel := hover(), selection()
		reduceTrans := p.Preferences().ReduceTransparency
		fill, _, _ := frameColors(p, t, hov, sel, reduceTrans)
		if ui.Untrack(cfg.resolveSkin) == skinSolid {
			p.Fill(r, fill, outerRadius)
			if !reduceTrans && !t.FlatSurface {
				sheenTop := sty.RGB(255, 255, 255).Alpha(0.032 + 0.025*hov + 0.035*sel)
				if !t.Dark {
					sheenTop = sty.RGB(255, 255, 255).Alpha(0.24 + 0.10*hov + 0.12*sel)
				}
				p.FillGradient(r, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: sheenTop, At: 0},
						{Color: sty.Transparent, At: 0.42},
					},
				}, outerRadius)
			}
			var lightPtr light.PointerState
			if cfg.hoverGlow && hov > 0.004 {
				lightPtr = light.PointerState{X: ptr.X, Y: ptr.Y, Strength: hov}
			}
			face.PanelEdge(p, r, outerRadii, t, cfg.lightEffect == LightAuto, lightPtr)
		}

		// Pointer-following micro-glow on frame & bottom .photo-info strip.
		if cfg.hoverGlow {
			gain := gfeedback.Resolve(ui.Untrack(func() gfeedback.Policy { return gfeedback.Read(cfg.feedbackSource) }), gfeedback.Medium, gfeedback.Strong, true, p.Preferences()).Gain
			strength := hov * .56 * gain
			if pressed.Peek() {
				strength = .85 * gain
			}
			if strength > 0.004 {
				glow.DrawRadii(p, r, outerRadii, r.X+ptr.X, r.Y+ptr.Y, strength, t.Dark)
			}
		}
	})

	// Edge lighting (internal/light) and keyboard focus ring painted over the
	// card perimeter:
	//   - Explicit Light(...) mode: renders the caller's chosen internal/light effect.
	//   - LightAuto (default):
	//       * Lens skin renders its restrained Fresnel + SpecularTint lighting
	//         natively inside liquid.Material when selected.
	//       * Solid and Liquid use a tinted hairline on the existing contour.
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		th := p.Theme()
		t := ui.Untrack(readTheme)
		fw := th.FocusRingWidth
		if fw <= 0 {
			fw = 2
		}
		foff := th.FocusRingOffset
		foc, sel := focus(), selection()
		outerFocus := t.FocusLine.Alpha(foc)
		lightPtr := ptr
		lightPtr.Strength = hover()
		if !t.FlatSurface && cfg.lighting() && cfg.lightEffect != LightNone && (cfg.lightEffect != LightAuto || (ui.Untrack(cfg.resolveSkin) != skinLens && sel > .01)) {
			paintPerimeterLight(p, r, outerRadius, t, cfg, lightPtr, sel)
		}
		if foc > 0.01 {
			box := ui.Rect{
				X: r.X - foff - fw,
				Y: r.Y - foff - fw,
				W: r.W + 2*(foff+fw),
				H: r.H + 2*(foff+fw),
			}
			corner.Stroke(p, box, corner.Uniform(outerRadius+foff+fw), fw, outerFocus)
		}
	})

	// Route clicks cleanly: overlay buttons handle their own actions without
	// double-firing the card's click handler.
	if interactive {
		el.OnClick(func() {
			if ui.Untrack(cfg.disabled) {
				return
			}
			if cfg.onClick != nil {
				cfg.onClick()
			} else if cfg.onSelect != nil {
				cfg.onSelect(!cfg.selected())
			}
		})
	}

	return el, st, cfg
}

func paintPerimeterLight(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, cfg config, ptr light.PointerState, sel float32) {
	// Explicit caller-chosen internal/light mode.
	if cfg.lightEffect != LightAuto {
		mode := lightModeFor(cfg.lightEffect)
		if mode == light.None {
			return
		}
		col := cfg.lightColor
		if col.A == 0 && mode != light.Specular {
			col = neutralLightColor(t, cfg)
		}
		light.DrawRect(p, r, radius, light.Spec{
			Mode:            mode,
			Color:           col,
			Secondary:       cfg.lightSecondary,
			Intensity:       cfg.lightIntensity,
			Angle:           cfg.lightAngle,
			BloomWidthScale: cfg.lightBloomWidth,
			IncidenceAngle:  cfg.lightIncidence,
			Spread:          cfg.lightSpread,
			AdaptiveRim:     mode == light.Specular,
			Dark:            t.Dark,
			Animated:        cfg.animated,
			Pointer:         ptr,
			TipFlare:        mode == light.Sweep,
		})
		return
	}

	// Avoid a second specular pass for the selected frame in a photo grid.
	sk := ui.Untrack(cfg.resolveSkin)
	if sel <= 0.01 || sk == skinLens {
		return
	}
	selColor := selectedLightColor(t, cfg)
	intensity := float32(0.78) * sel
	if cfg.lightIntensity > 0 {
		intensity = cfg.lightIntensity * sel
	}
	simple := cfg.lightAngle == 0 && cfg.lightSpread == 0
	if simple && (sk == skinSolid || sk == skinLiquid && cfg.lightIncidence == nil && cfg.lightSecondary.A == 0) {
		p.Border(r, selColor.Alpha(min(intensity, 1)), max(t.Hairline, 1/p.Scale()), radius)
		return
	}
	angle := cfg.lightAngle
	if angle == 0 {
		angle = -90
	}
	spread := cfg.lightSpread
	if spread <= 0 {
		spread = 2
	}
	light.DrawRect(p, r, radius, light.Spec{
		Mode:           light.Specular,
		Color:          selColor,
		Secondary:      cfg.lightSecondary,
		Intensity:      intensity,
		Angle:          angle,
		IncidenceAngle: cfg.lightIncidence,
		Spread:         spread,
		AdaptiveRim:    true,
		Dark:           t.Dark,
		Animated:       cfg.animated,
	})
}

func resolveOptics(cfg config) OpticsSpec {
	def := DefaultOptics()
	if !cfg.opticsSet {
		return def
	}
	opt := cfg.optics
	if opt.Refraction <= 0 {
		opt.Refraction = def.Refraction
	}
	if opt.Bezel <= 0 {
		opt.Bezel = def.Bezel
	}
	if opt.Dispersion == 0 {
		opt.Dispersion = def.Dispersion
	}
	if opt.Fresnel <= 0 {
		opt.Fresnel = def.Fresnel
	}
	return opt
}

func selectedLightColor(t theme.Theme, cfg config) sty.Color {
	if cfg.lightColor.A > 0 {
		return cfg.lightColor
	}
	if cfg.tint.A > 0 {
		return cfg.tint
	}
	return t.Progress
}

func neutralLightColor(t theme.Theme, cfg config) sty.Color {
	if cfg.lightColor.A > 0 {
		return cfg.lightColor
	}
	if cfg.tint.A > 0 {
		return cfg.tint
	}
	if t.Dark {
		return sty.RGB(248, 250, 255)
	}
	return sty.Oklch(0.32, 0.01, 265)
}

func liquidFrameTint(t theme.Theme, hov, sel float32) sty.Color {
	if t.Dark {
		return sty.RGB(255, 255, 255).Alpha(0.032 + 0.024*hov + 0.042*sel)
	}
	return sty.RGB(255, 255, 255).Alpha(0.18 + 0.08*hov + 0.12*sel)
}

func frameColors(p *ui.Painter, t theme.Theme, hov, sel float32, reduceTrans bool) (fill, rim, edge sty.Color) {
	if t.Dark {
		// Darkroom micro-glass: ultra-restrained smoked glass rgba(255,255,255,0.032)
		baseAlpha := float32(0.032) + 0.024*hov + 0.038*sel
		fill = sty.RGB(255, 255, 255).Alpha(baseAlpha)
		rim = sty.RGB(255, 255, 255).Alpha(0.14 + 0.14*hov + 0.34*sel)
		edge = sty.RGB(255, 255, 255).Alpha(0.11 + 0.13*hov + 0.12*sel)
	} else {
		baseAlpha := float32(0.56) + 0.14*hov + 0.18*sel
		fill = sty.Oklch(0.985, 0.003, 265).Alpha(min(baseAlpha, 0.94))
		rim = sty.RGB(255, 255, 255).Alpha(0.82 + 0.12*hov + 0.06*sel)
		edge = t.Edge.Alpha(0.85 + 0.15*hov)
	}
	if reduceTrans {
		bg := p.Theme().Background
		bg.A = 255
		fill = fill.Over(bg)
	}
	return fill, rim, edge
}

func photoMatColor(t theme.Theme) sty.Color {
	if t.Dark {
		return sty.RGB(14, 15, 22)
	}
	return sty.Oklch(0.89, 0.006, 265)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinSolid:
			return skinSolid
		case theme.SkinLiquid:
			return skinLiquid
		default:
			return skinLens
		}
	}
	return cfg.skin
}

// buildSolidIconBadge draws a zero-blur GPU circular icon pill over the photo
// viewport for Solid skin.
func buildSolidIconBadge(readTheme func() theme.Theme, m metrics, tintFor func(theme.Theme) sty.Color) ui.Element {
	el := ui.Row().Style(sty.Shrink(0), sty.Width(m.iconBtn), sty.Height(m.iconBtn), sty.Radius(m.iconBtn/2), sty.Align(sty.Center), sty.Justify(sty.Center))
	ui.Effect(func() { readTheme(); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		fill := sty.RGB(14, 16, 24).Alpha(0.68)
		border := sty.RGB(255, 255, 255).Alpha(0.20)
		if tint := tintFor(t); tint.A > 0 {
			fill = tint.Alpha(0.90)
			border = sty.RGB(255, 255, 255).Alpha(0.28)
		}
		rad := r.H / 2
		p.Fill(r, fill, rad)
		face.FlatEdge(p, r, rad, t, border, border)
	})
	el.Style(sty.TextColor(sty.RGB(255, 255, 255)))
	return el
}

// drawPlaceholderIcon draws a quiet framed mountain/sun glyph when src is nil.
func drawPlaceholderIcon(p *ui.Painter, r ui.Rect, t theme.Theme) {
	dim := float32(math.Min(float64(r.W), float64(r.H)))
	if dim < 24 {
		return
	}
	s := min(dim*0.24, 34)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	box := ui.Rect{X: cx - s/2, Y: cy - s*0.40, W: s, H: s * 0.80}
	ink := t.MutedText.Alpha(0.45)
	corner.Stroke(p, box, corner.Uniform(s*0.16), 1.35, ink)

	// Sun dot.
	sunR := s * 0.085
	sunX := box.X + box.W*0.30
	sunY := box.Y + box.H*0.32
	p.Fill(ui.Rect{X: sunX - sunR, Y: sunY - sunR, W: sunR * 2, H: sunR * 2}, ink, sunR)

	// Mountain ridge using ui.Path (never p.Line for diagonals).
	var ridge ui.Path
	ridge.MoveTo(box.X+box.W*0.14, box.Y+box.H*0.82)
	ridge.LineTo(box.X+box.W*0.42, box.Y+box.H*0.48)
	ridge.LineTo(box.X+box.W*0.60, box.Y+box.H*0.68)
	ridge.LineTo(box.X+box.W*0.74, box.Y+box.H*0.54)
	ridge.LineTo(box.X+box.W*0.88, box.Y+box.H*0.82)
	ridge.Cap(ui.RoundCap)
	ridge.Join(ui.RoundJoin)
	p.StrokePath(&ridge, 1.35, ink)
}
