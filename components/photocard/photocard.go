// Package photocard draws a darkroom micro-glass photo frame for image grids
// and asset browsers in mygo's native UI.
//
//	photocard.New(c, thumb,
//		photocard.Title("DSC04821.ARW"),
//		photocard.Subtitle("4000 × 6000 · f/1.8"),
//		photocard.Badge("RAW"),
//		photocard.Selected(isSelected),
//		photocard.Favorite(isFav),
//		photocard.OnSelect(func(v bool) { setSelected(v) }),
//		photocard.OnFavorite(func(v bool) { setFav(v) }),
//	).Width(220)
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
//     hairline border), reserving backdrop blur strictly for corner badges.
//
// In all skins the photo viewport itself stays untouched (zero scale, zero
// filter, zero blur) so sharpness and framing inspection remain 100% accurate.
package photocard

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/internal/motion"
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
// the card's perimeter. When left at LightAuto, the card chooses skin-aware
// darkroom lighting (Pointer edge light on hover, Glow rim on selected, and
// adaptive Specular catch-lights on Liquid/Lens skins).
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

// Title sets the primary caption line in the bottom info strip.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Subtitle sets the secondary metadata line in the bottom info strip.
func Subtitle(subtitle string) Option {
	return optionFunc(func(cfg *config) { cfg.subtitle = subtitle })
}

// Trailing builds an optional right-aligned slot inside the bottom info strip.
func Trailing(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = build })
}

// Footer builds custom content inside the bottom info area of the concentric
// frame. It may be used on its own (replacing the default title/subtitle row)
// or combined with Title/Subtitle to append an extra row such as tags or EXIF
// controls.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Overlay builds custom elements positioned directly over the photo viewport at
// ZIndex(2), alongside any corner slots.
func Overlay(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.overlay = build })
}

// TopLeft replaces the default top-left selection button with a custom corner
// slot positioned at the top-left inset of the photo viewport (ZIndex 2).
// Selected(bool) continues to drive the card's frame lighting independently.
func TopLeft(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.topLeft = build })
}

// TopRight replaces the default top-right favorite button with a custom corner
// slot positioned at the top-right inset of the photo viewport (ZIndex 2).
func TopRight(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.topRight = build })
}

// BottomLeft replaces the default bottom-left Badge(label) with a custom corner
// slot positioned at the bottom-left inset of the photo viewport (ZIndex 2).
func BottomLeft(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.bottomLeft = build })
}

// BottomRight replaces the default bottom-right Meta(label) with a custom
// corner slot positioned at the bottom-right inset of the photo viewport
// (ZIndex 2).
func BottomRight(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.bottomRight = build })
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

// FavoriteColor overrides the accent tint of the favorited heart badge.
func FavoriteColor(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.favoriteColor = color })
}

// CheckIcon overrides the SVG icon rendered inside the selected check badge.
func CheckIcon(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.checkIcon = icon })
}

// FavoriteIcons overrides the outline and filled SVG icons rendered inside the
// favorite toggle badge.
func FavoriteIcons(outline, filled *ui.SVG) Option {
	return optionFunc(func(cfg *config) {
		cfg.heartOutline = outline
		cfg.heartFilled = filled
	})
}

// Badge sets the bottom-left format/tag badge over the photo (for example
// "RAW", "HEIC", or "LIVE"), rendered using components/badge.
func Badge(label string) Option {
	return optionFunc(func(cfg *config) { cfg.badge = label })
}

// Meta sets an optional bottom-right metadata badge over the photo (for example
// video duration "0:18" or resolution "4K"), rendered using components/badge.
func Meta(label string) Option {
	return optionFunc(func(cfg *config) { cfg.meta = label })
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

// Selected marks the card as selected, lighting the outer glass frame with a
// neutral luminous highlight edge (via internal/light Glow) and showing the
// top-left selection badge.
func Selected(selected bool) Option {
	return optionFunc(func(cfg *config) { cfg.selected = selected })
}

// Selectable reveals a subtle top-left selection badge on hover even when the
// card is not yet selected.
func Selectable(selectable bool) Option {
	return optionFunc(func(cfg *config) { cfg.selectable = selectable })
}

// Favorite displays the top-right favorite badge in its favorited state.
func Favorite(favorite bool) Option {
	return optionFunc(func(cfg *config) { cfg.favorite = favorite })
}

// Interactive makes the card clickable and keyboard-focusable with pointer
// cursor, frame hover glow, pointer edge light, and focus ring.
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// Disabled turns off interaction and dims the card.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Animated enables or disables smooth state transitions and continuous edge
// lighting (default true; always respects ReduceMotion).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Tint overrides the selected-state highlight color. The zero value keeps the
// darkroom neutral luminous glass edge with zero color cast.
func Tint(color ui.Color) Option {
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
func Lighting(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.lighting = enabled })
}

// Light selects an explicit internal/light edge lighting effect for the card's
// perimeter.
func Light(effect LightEffect) Option {
	return optionFunc(func(cfg *config) { cfg.lightEffect = effect })
}

// LightColor overrides the edge light tint.
func LightColor(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.lightColor = color })
}

// LightSecondary sets an optional secondary tint for dual-tone edge highlights.
func LightSecondary(color ui.Color) Option {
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

// OnSelect makes the card selectable and calls fn with the toggled selection
// state when the top-left check badge is clicked (or when the card itself is
// clicked and OnClick is not set).
func OnSelect(fn func(selected bool)) Option {
	return optionFunc(func(cfg *config) {
		cfg.onSelect = fn
		if fn != nil {
			cfg.selectable = true
			cfg.interactive = true
		}
	})
}

// OnFavorite adds an interactive top-right favorite toggle badge and calls fn
// with the toggled favorite state when clicked.
func OnFavorite(fn func(favorite bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onFavorite = fn })
}

// Solid uses the scroll-safe darkroom micro-glass frame (zero backdrop blur on
// the card body) with frosted Solid corner badges over the photo.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		} else {
			cfg.skin = skinLens
		}
	})
}

// Liquid renders the card frame and corner badges with mygo's Clear glass
// plugin and adaptive Fresnel edge lighting.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinLens
		}
	})
}

// Lens renders the card frame and corner badges with goglass's Liquid Glass
// Optics (bezel refraction, chromatic dispersion, and adaptive Fresnel edge
// lighting). This is the default.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith applies a caller-provided material to the card frame.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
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

type config struct {
	size            Size
	title           string
	subtitle        string
	trailing        func()
	footer          func()
	overlay         func()
	topLeft         func()
	topRight        func()
	bottomLeft      func()
	bottomRight     func()
	placeholder     func()
	outerRadius     *float32
	framePad        *float32
	hoverGlow       bool
	optics          OpticsSpec
	opticsSet       bool
	favoriteColor   ui.Color
	checkIcon       *ui.SVG
	heartOutline    *ui.SVG
	heartFilled     *ui.SVG
	badge           string
	meta            string
	aspectRatio     float32
	photoHeight     float32
	fit             ui.Fit
	selected        bool
	selectable      bool
	favorite        bool
	interactive     bool
	disabled        bool
	animated        bool
	tint            ui.Color
	name            string
	lighting        bool
	lightEffect     LightEffect
	lightColor      ui.Color
	lightSecondary  ui.Color
	lightIntensity  float32
	lightBloomWidth float32
	lightAngle      float32
	lightSpread     float32
	lightIncidence  *float32
	onClick         func()
	onSelect        func(bool)
	onFavorite      func(bool)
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

var (
	checkIcon        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.75" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	circleIcon       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="7.5"/></svg>`))
	heartOutlineIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/></svg>`))
	heartFilledIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/></svg>`))
)

// New builds a darkroom micro-glass photo card displaying src. When src is nil,
// a restrained darkroom placeholder is rendered inside the concentric frame.
func New(c *ui.Context, src ui.ImageSource, opts ...Option) PhotoCard {
	cfg := config{
		size:        MD,
		aspectRatio: 4.0 / 3.0,
		fit:         ui.Cover,
		animated:    true,
		hoverGlow:   true,
		lighting:    true,
		skin:        skinLens,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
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
	hasInfo := cfg.title != "" || cfg.subtitle != "" || cfg.trailing != nil || cfg.footer != nil

	label := cfg.name
	if label == "" {
		label = cfg.title
	}
	if label == "" {
		label = "Photo"
	}

	interactive := cfg.interactive && !cfg.disabled
	hasOverlayButtons := !cfg.disabled && (cfg.onSelect != nil || cfg.onFavorite != nil ||
		cfg.topLeft != nil || cfg.topRight != nil || cfg.bottomLeft != nil || cfg.bottomRight != nil || cfg.overlay != nil)
	var el ui.Element
	if interactive {
		el = ui.ButtonBase(c).Column().Shrink(0).Radius(outerRadius).
			AlignItems(ui.Stretch).FocusRing(false).Cursor(ui.CursorPointer).
			Label(label).AccessSelected(cfg.selected)
		if hasOverlayButtons || cfg.selectable || cfg.selected {
			// RoleCell is a non-leaf container role that exposes AccessSelected
			// while keeping nested overlay buttons (select/favorite) reachable
			// in the accessibility tree.
			el.Role(ui.RoleCell)
		}
	} else {
		el = ui.Column(c).Shrink(0).Radius(outerRadius).
			AlignItems(ui.Stretch).Role(ui.RoleGroup).Label(label)
		if cfg.disabled {
			el.Disabled(true).Opacity(0.5)
		}
	}
	if !el.Valid() {
		return PhotoCard{Element: el}
	}

	el.Padding(framePad)
	el.TextColor(t.Foreground)

	// Smooth hover, selection, and keyboard focus states (NonMotion so color
	// feedback stays smooth under ReduceMotion).
	hovered := interactive && el.Hovered()
	var pressed bool
	if interactive {
		btn, held := el.PressedButton()
		pressed = held && btn == 0
	}
	focused := interactive && el.FocusVisible()

	var hov, sel, foc float32
	if cfg.animated {
		hov = el.AnimateTo("gg:pc-hov", motion.Bool(hovered), motion.Color)
		sel = el.AnimateTo("gg:pc-sel", motion.Bool(cfg.selected), motion.Color)
		foc = el.AnimateTo("gg:pc-foc", motion.Bool(focused), motion.Color)
	} else {
		hov = motion.Bool(hovered)
		sel = motion.Bool(cfg.selected)
		foc = motion.Bool(focused)
	}

	// Pointer-following glow on hover and press (drawn behind the opaque photo
	// thumbnail so only the concentric frame and .photo-info area glow).
	var gs, gx, gy float32
	if interactive && cfg.hoverGlow {
		gs, gx, gy = glow.Apply(el, hovered || pressed)
	}

	// Pointer-following edge light state (only needed for explicit LightPointer).
	trackPointer := interactive && cfg.lighting && cfg.lightEffect == LightPointer
	var lightPtr light.PointerState
	if trackPointer {
		lightPtr = light.Track(el, true)
	}

	reduceTrans := c.Preferences().ReduceTransparency
	outerRadii := corner.Uniform(outerRadius)

	// Apply skin-specific glass material to the card frame:
	//   - Solid: ZERO backdrop-filter on card body (60fps scroll-safe!)
	//   - Liquid: native Clear glass (glass.Glass)
	//   - Lens: goglass Liquid Glass Clear refraction optics (liquid.Material.Enhanced)
	//   - LiquidWith: caller-supplied ui.Material
	var frameMat ui.Material
	switch cfg.skin {
	case skinLiquid:
		frameMat = glass.Glass{Style: glass.Clear, Tint: liquidFrameTint(t, hov, sel)}
		el.Material(frameMat)
	case skinLens:
		opt := resolveOptics(cfg)
		var fresnel float32
		var specTint ui.Color
		angle := cfg.lightAngle
		if angle == 0 {
			angle = -135
		}
		if cfg.lighting && sel > 0.01 {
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
			LightAngle:   angle,
			SpecularTint: specTint,
			Specular:     true,
			AdaptiveRim:  true,
			SoftwareLens: opt.SoftwareLens,
		}
		el.Material(frameMat)
	case skinCustom:
		if cfg.liquidWith != nil {
			frameMat = cfg.liquidWith
		} else {
			frameMat = glass.Glass{Style: glass.Clear}
		}
		el.Material(frameMat)
	}

	// Soft bottom contact shadow; reserve the wide 16px ambient blur shadow for
	// hovered/selected cards so large scrolling photo grids stay smooth.
	el.Shadow(0, 1, 2, 0, t.Contact)
	if hov > 0.01 || sel > 0.01 {
		el.Shadow(0, 6, 16, -8, t.Shade.Alpha(0.55*max(hov, sel)))
	}

	// Card body draw:
	//   - Solid: smoked micro-glass fill + subtle vertical sheen + top 1px
	//     specular hairline + outer hairline border + pointer micro-glow.
	//     Uses mygo's native GPU rounded-rect primitives (Fill/FillGradient/Stroke)
	//     to avoid per-card CPU path rasterization and offscreen clip masks.
	//   - Liquid / Lens / Custom: material paints the optical glass backdrop;
	//     Draw adds subtle pointer micro-glow on the frame & .photo-info strip.
	fill, rim, edge := frameColors(c, t, hov, sel, reduceTrans)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if cfg.skin == skinSolid {
			p.Fill(r, fill, outerRadius)
			if !reduceTrans {
				sheenTop := ui.RGB(255, 255, 255).Alpha(0.032 + 0.025*hov + 0.035*sel)
				if !t.Dark {
					sheenTop = ui.RGB(255, 255, 255).Alpha(0.24 + 0.10*hov + 0.12*sel)
				}
				p.FillGradient(r, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: sheenTop, At: 0},
						{Color: ui.Transparent, At: 0.42},
					},
				}, outerRadius)
			}
			if rim.A > 0 && r.W > outerRadius*1.5 {
				insetX := outerRadius * 0.65
				p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y + t.Hairline, W: r.W - 2*insetX, H: t.Hairline}, rim, 0)
			}
			p.Stroke(r, edge, outerRadius, t.Hairline)
		}

		// Pointer-following micro-glow on frame & bottom .photo-info strip.
		if gs > 0.004 {
			strength := gs * 0.56
			if pressed {
				strength = gs * 0.85
			}
			glow.DrawRadii(p, r, outerRadii, r.X+gx, r.Y+gy, strength, t.Dark)
		}
	})

	// Edge lighting (internal/light) and keyboard focus ring painted over the
	// card perimeter:
	//   - Explicit Light(...) mode: renders the caller's chosen internal/light effect.
	//   - LightAuto (default):
	//       * Lens skin renders its restrained Fresnel + SpecularTint lighting
	//         natively inside liquid.Material when selected.
	//       * Solid / Liquid skins fall back to a tight 2 DIP Specular rim when
	//         selected so all skins share the same restrained selected-only look.
	drawPerimeterLight := cfg.lighting && cfg.lightEffect != LightNone &&
		(cfg.lightEffect != LightAuto || (cfg.skin != skinLens && sel > 0.01))

	if drawPerimeterLight || foc > 0.01 {
		th := c.Theme()
		fw := th.FocusRingWidth
		if fw <= 0 {
			fw = 2
		}
		foff := th.FocusRingOffset
		outerFocus := t.FocusLine.Alpha(foc)

		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if drawPerimeterLight {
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
	}

	var checkClicked, favClicked bool

	el.Children(func() {
		// Concentric photo viewport: 8px continuous squircle inside 4px inset.
		// The photo itself has zero scale, zero filter, zero blur in all skins.
		photoBox := ui.Box(c).FillWidth().Radius(innerRadius).ZIndex(1)
		if cfg.photoHeight > 0 {
			photoBox.Height(cfg.photoHeight)
		} else {
			photoBox.AspectRatio(cfg.aspectRatio)
		}

		photoBg := photoMatColor(t)
		photoEdge := ui.RGB(255, 255, 255).Alpha(0.06)
		if !t.Dark {
			photoEdge = ui.RGB(0, 0, 0).Alpha(0.08)
		}

		photoBox.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, innerRadius, func() {
				p.Fill(r, photoBg, 0)
				if src != nil {
					p.Image(src, r, cfg.fit)
				} else if cfg.placeholder == nil {
					drawPlaceholderIcon(p, r, t)
				}
			})
			// Subtle inner seating hairline around the photo thumbnail.
			p.Stroke(r, photoEdge, innerRadius, t.Hairline)
		})

		// Corner overlays: callers may override any of the four corners via
		// TopLeft, TopRight, BottomLeft, BottomRight, or rely on the built-in
		// selection, favorite, Badge, and Meta badges.
		showCheck := cfg.topLeft == nil && (cfg.selected || (cfg.selectable && !cfg.disabled && (hovered || hov > 0.05)))
		showFav := cfg.topRight == nil && (cfg.favorite || (cfg.onFavorite != nil && !cfg.disabled && (hovered || hov > 0.05)))
		hasCustomPlaceholder := src == nil && cfg.placeholder != nil
		hasOverlays := cfg.topLeft != nil || cfg.topRight != nil || cfg.bottomLeft != nil || cfg.bottomRight != nil ||
			showCheck || showFav || cfg.badge != "" || cfg.meta != "" || cfg.overlay != nil || hasCustomPlaceholder

		if hasOverlays {
			photoBox.Children(func() {
				if hasCustomPlaceholder {
					ui.Box(c).Fill().AlignItems(ui.Center).Justify(ui.Center).ZIndex(1).Children(cfg.placeholder)
				}
				if cfg.topLeft != nil {
					ui.Row(c).Absolute().Top(m.cornerInset).Left(m.cornerInset).
						AlignItems(ui.Center).Gap(4).ZIndex(2).Children(cfg.topLeft)
				} else if showCheck {
					checkClicked = buildCheckBadge(c, t, cfg, m, hov, sel)
				}
				if cfg.topRight != nil {
					ui.Row(c).Absolute().Top(m.cornerInset).Right(m.cornerInset).
						AlignItems(ui.Center).Gap(4).ZIndex(2).Children(cfg.topRight)
				} else if showFav {
					favClicked = buildFavoriteBadge(c, t, cfg, m, hov)
				}
				if cfg.bottomLeft != nil {
					ui.Row(c).Absolute().Bottom(m.cornerInset).Left(m.cornerInset).
						AlignItems(ui.Center).Gap(4).ZIndex(2).Children(cfg.bottomLeft)
				} else if cfg.badge != "" {
					buildCornerTextBadge(c, t, cfg, m, cfg.badge, true)
				}
				if cfg.bottomRight != nil {
					ui.Row(c).Absolute().Bottom(m.cornerInset).Right(m.cornerInset).
						AlignItems(ui.Center).Gap(4).ZIndex(2).Children(cfg.bottomRight)
				} else if cfg.meta != "" {
					buildCornerTextBadge(c, t, cfg, m, cfg.meta, false)
				}
				if cfg.overlay != nil {
					ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(2).Children(cfg.overlay)
				}
			})
		}

		// Optional bottom info strip (.photo-info) and/or custom Footer slot.
		if hasInfo {
			hasHeaderRow := cfg.title != "" || cfg.subtitle != "" || cfg.trailing != nil
			ui.Column(c).FillWidth().Gap(4).
				Padding(m.infoPadY+1, m.infoPadX, m.infoPadY-1, m.infoPadX).
				ZIndex(1).Children(func() {
				if hasHeaderRow {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(m.infoGap).Children(func() {
							if cfg.title != "" {
								ui.Text(c, cfg.title).
									FontSize(m.titleFont).FontWeight(500).LineHeight(1.3).
									TextColor(t.Foreground).
									SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
							}
							if cfg.subtitle != "" {
								ui.Text(c, cfg.subtitle).
									FontSize(m.subFont).LineHeight(1.25).
									TextColor(t.MutedText).
									SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
							}
						})
						if cfg.trailing != nil {
							ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(cfg.trailing)
						}
					})
				}
				if cfg.footer != nil {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(cfg.footer)
				}
			})
		}
	})

	// Route clicks cleanly: overlay buttons handle their own actions without
	// double-firing the card's click handler.
	if checkClicked && cfg.onSelect != nil && !cfg.disabled {
		c.AnimationFrame()
		cfg.onSelect(!cfg.selected)
	} else if favClicked && cfg.onFavorite != nil && !cfg.disabled {
		c.AnimationFrame()
		cfg.onFavorite(!cfg.favorite)
	} else if interactive && el.Clicked() {
		if cfg.onClick != nil {
			cfg.onClick()
		} else if cfg.onSelect != nil {
			c.AnimationFrame()
			cfg.onSelect(!cfg.selected)
		}
	}

	return PhotoCard{Element: el}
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

	// LightAuto fallback for Solid / Liquid skins: tight 2 DIP Fresnel Specular
	// rim shown ONLY when selected. (Lens skin renders this natively via
	// liquid.Material's Fresnel + SpecularTint + AdaptiveRim shader.)
	if sel <= 0.01 || cfg.skin == skinLens {
		return
	}
	selColor := selectedLightColor(t, cfg)
	intensity := float32(0.78) * sel
	if cfg.lightIntensity > 0 {
		intensity = cfg.lightIntensity * sel
	}
	angle := cfg.lightAngle
	if angle == 0 {
		angle = -135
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

func selectedLightColor(t theme.Theme, cfg config) ui.Color {
	if cfg.lightColor.A > 0 {
		return cfg.lightColor
	}
	if cfg.tint.A > 0 {
		return cfg.tint
	}
	return t.Progress
}

func neutralLightColor(t theme.Theme, cfg config) ui.Color {
	if cfg.lightColor.A > 0 {
		return cfg.lightColor
	}
	if cfg.tint.A > 0 {
		return cfg.tint
	}
	if t.Dark {
		return ui.RGB(248, 250, 255)
	}
	return ui.Oklch(0.32, 0.01, 265)
}

func liquidFrameTint(t theme.Theme, hov, sel float32) ui.Color {
	if t.Dark {
		return ui.RGB(255, 255, 255).Alpha(0.032 + 0.024*hov + 0.042*sel)
	}
	return ui.RGB(255, 255, 255).Alpha(0.18 + 0.08*hov + 0.12*sel)
}

func frameColors(c *ui.Context, t theme.Theme, hov, sel float32, reduceTrans bool) (fill, rim, edge ui.Color) {
	if t.Dark {
		// Darkroom micro-glass: ultra-restrained smoked glass rgba(255,255,255,0.032)
		baseAlpha := float32(0.032) + 0.024*hov + 0.038*sel
		fill = ui.RGB(255, 255, 255).Alpha(baseAlpha)
		rim = ui.RGB(255, 255, 255).Alpha(0.14 + 0.14*hov + 0.34*sel)
		edge = ui.RGB(255, 255, 255).Alpha(0.11 + 0.13*hov + 0.12*sel)
	} else {
		baseAlpha := float32(0.56) + 0.14*hov + 0.18*sel
		fill = ui.Oklch(0.985, 0.003, 265).Alpha(min(baseAlpha, 0.94))
		rim = ui.RGB(255, 255, 255).Alpha(0.82 + 0.12*hov + 0.06*sel)
		edge = t.Edge.Alpha(0.85 + 0.15*hov)
	}
	if reduceTrans {
		fill = face.FlatFill(c, fill)
	}
	return fill, rim, edge
}

func photoMatColor(t theme.Theme) ui.Color {
	if t.Dark {
		return ui.RGB(14, 15, 22)
	}
	return ui.Oklch(0.89, 0.006, 265)
}

func badgeSkinOption(cfg config) badge.Option {
	switch cfg.skin {
	case skinLiquid:
		return badge.Liquid(true)
	case skinLens:
		return badge.Lens(true)
	case skinCustom:
		if cfg.liquidWith != nil {
			return badge.LiquidWith(cfg.liquidWith)
		}
		return badge.Solid(true)
	default:
		return badge.Solid(true)
	}
}

// buildSolidTextBadge draws a zero-blur GPU pill badge over the photo viewport
// for Solid skin so large scrolling photo grids avoid per-badge Backdrop Blur passes.
func buildSolidTextBadge(c *ui.Context, t theme.Theme, m metrics, label string) ui.Element {
	h, padX, font := float32(20), float32(7), float32(11)
	if m.badgeSize == badge.MD {
		h, padX, font = 24, 9, 12
	}
	fill := ui.RGB(14, 16, 24).Alpha(0.72)
	border := ui.RGB(255, 255, 255).Alpha(0.18)
	textCol := ui.RGB(246, 248, 252)
	el := ui.Row(c).Shrink(0).Height(h).Padding(0, padX).Radius(h / 2).
		AlignItems(ui.Center).Justify(ui.Center)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		rad := r.H / 2
		p.Fill(r, fill, rad)
		p.Stroke(r, border, rad, t.Hairline)
	})
	el.Children(func() {
		ui.Text(c, label).FontSize(font).FontWeight(500).TextColor(textCol).SingleLine()
	})
	return el
}

// buildSolidIconBadge draws a zero-blur GPU circular icon pill over the photo
// viewport for Solid skin (check / favorite badges).
func buildSolidIconBadge(c *ui.Context, t theme.Theme, m metrics, icon *ui.SVG, tint ui.Color) ui.Element {
	iconSize := float32(11)
	if m.badgeSize == badge.MD {
		iconSize = 12
	}
	fill := ui.RGB(14, 16, 24).Alpha(0.68)
	border := ui.RGB(255, 255, 255).Alpha(0.20)
	if tint.A > 0 {
		fill = tint.Alpha(0.90)
		border = ui.RGB(255, 255, 255).Alpha(0.28)
	}
	iconCol := ui.RGB(255, 255, 255)
	el := ui.Row(c).Shrink(0).Width(m.iconBtn).Height(m.iconBtn).Radius(m.iconBtn / 2).
		AlignItems(ui.Center).Justify(ui.Center)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		rad := r.H / 2
		p.Fill(r, fill, rad)
		p.Stroke(r, border, rad, t.Hairline)
	})
	el.Children(func() {
		ui.Icon(c, icon).Size(iconSize, iconSize).TextColor(iconCol).Shrink(0)
	})
	return el
}

func buildCornerTextBadge(c *ui.Context, t theme.Theme, cfg config, m metrics, label string, left bool) {
	var b ui.Element
	if cfg.skin == skinSolid {
		b = buildSolidTextBadge(c, t, m, label).Absolute().Bottom(m.cornerInset).ZIndex(2)
	} else {
		b = badge.New(c, label, m.badgeSize, badge.Pill(true), badgeSkinOption(cfg)).
			Absolute().Bottom(m.cornerInset).ZIndex(2)
	}
	if left {
		b.Left(m.cornerInset)
	} else {
		b.Right(m.cornerInset)
	}
}

type togglePopState struct {
	initialized bool
	lastActive  bool
}

// overlayButtonScale computes the combined hover-lift, press-shrink, and
// activation spring-pop scale for an interactive corner overlay button.
func overlayButtonScale(btn ui.Element, key string, active, animated bool) float32 {
	if !animated || !btn.Valid() {
		return 1
	}
	b, held := btn.PressedButton()
	pressed := held && b == 0
	pressScale := motion.PressScale(btn, key+":press", pressed, 0.86)

	hoverTarget := float32(1)
	if btn.Hovered() && !pressed {
		hoverTarget = 1.08
	}
	hoverScale := btn.AnimateTo(key+":hov", hoverTarget, motion.Toggle)

	st := ui.Local(btn, key+":pop-state", func() togglePopState { return togglePopState{} })
	popScale := float32(1)
	if st != nil {
		if !st.initialized {
			st.initialized = true
			st.lastActive = active
			btn.Jump(key+":pop", 1)
		} else if st.lastActive != active {
			st.lastActive = active
			if active {
				btn.Jump(key+":pop", 1.24)
			} else {
				btn.Jump(key+":pop", 0.90)
			}
		}
		popScale = btn.AnimateTo(key+":pop", 1, motion.Toggle)
	}
	enter := 0.86 + 0.14*motion.Enter(btn, key+":enter", motion.Pop)
	return enter * pressScale * hoverScale * popScale
}

func buildCheckBadge(c *ui.Context, t theme.Theme, cfg config, m metrics, hov, sel float32) bool {
	alpha := max(sel, hov*0.92)
	if alpha <= 0.01 {
		return false
	}

	var ic *ui.SVG
	var tint ui.Color
	if cfg.selected {
		ic = checkIcon
		if cfg.checkIcon != nil {
			ic = cfg.checkIcon
		}
		if cfg.tint.A > 0 {
			tint = cfg.tint
		} else {
			tint = t.Progress
		}
	} else {
		ic = circleIcon
	}

	renderBadge := func() ui.Element {
		if cfg.skin == skinSolid {
			return buildSolidIconBadge(c, t, m, ic, tint)
		}
		opts := []badge.Option{
			m.badgeSize,
			badge.Pill(true),
			badgeSkinOption(cfg),
			badge.Leading(ic),
		}
		if cfg.selected {
			if cfg.tint.A > 0 {
				opts = append(opts, badge.Tint(cfg.tint))
			} else {
				opts = append(opts, badge.Primary)
			}
		}
		return badge.New(c, "", opts...).Padding(0).Width(m.iconBtn).Height(m.iconBtn)
	}

	if cfg.onSelect != nil && !cfg.disabled {
		lbl := "Select photo"
		if cfg.selected {
			lbl = "Deselect photo"
		}
		btn := ui.ButtonBase(c).Absolute().Top(m.cornerInset).Left(m.cornerInset).
			Radius(m.iconBtn / 2).AlignItems(ui.Center).Justify(ui.Center).
			Cursor(ui.CursorPointer).FocusRing(false).ZIndex(2).
			Label(lbl).AccessSelected(cfg.selected)
		if alpha < 0.99 {
			btn.Opacity(alpha)
		}
		sc := overlayButtonScale(btn, "gg:pc-sel-btn", cfg.selected, cfg.animated)
		if sc != 1 {
			btn.Scale(sc, sc)
		}
		btn.Children(func() {
			renderBadge()
		})
		return btn.Clicked()
	}

	b := renderBadge().Absolute().Top(m.cornerInset).Left(m.cornerInset).ZIndex(2)
	if alpha < 0.99 {
		b.Opacity(alpha)
	}
	return false
}

func buildFavoriteBadge(c *ui.Context, t theme.Theme, cfg config, m metrics, hov float32) bool {
	alpha := hov * 0.95
	if cfg.favorite {
		alpha = 1
	}
	if alpha <= 0.01 {
		return false
	}

	var ic *ui.SVG
	var tint ui.Color
	if cfg.favorite {
		ic = heartFilledIcon
		if cfg.heartFilled != nil {
			ic = cfg.heartFilled
		}
		tint = cfg.favoriteColor
		if tint.A == 0 {
			tint = ui.Oklch(0.68, 0.21, 18)
		}
	} else {
		ic = heartOutlineIcon
		if cfg.heartOutline != nil {
			ic = cfg.heartOutline
		}
	}

	renderBadge := func() ui.Element {
		if cfg.skin == skinSolid {
			return buildSolidIconBadge(c, t, m, ic, tint)
		}
		opts := []badge.Option{
			m.badgeSize,
			badge.Pill(true),
			badgeSkinOption(cfg),
			badge.Leading(ic),
		}
		if cfg.favorite {
			opts = append(opts, badge.Tint(tint))
		}
		return badge.New(c, "", opts...).Padding(0).Width(m.iconBtn).Height(m.iconBtn)
	}

	if cfg.onFavorite != nil && !cfg.disabled {
		lbl := "Favorite photo"
		if cfg.favorite {
			lbl = "Unfavorite photo"
		}
		btn := ui.ButtonBase(c).Absolute().Top(m.cornerInset).Right(m.cornerInset).
			Radius(m.iconBtn / 2).AlignItems(ui.Center).Justify(ui.Center).
			Cursor(ui.CursorPointer).FocusRing(false).ZIndex(2).
			Label(lbl).AccessSelected(cfg.favorite)
		if alpha < 0.99 {
			btn.Opacity(alpha)
		}
		sc := overlayButtonScale(btn, "gg:pc-fav-btn", cfg.favorite, cfg.animated)
		if sc != 1 {
			btn.Scale(sc, sc)
		}
		btn.Children(func() {
			renderBadge()
		})
		return btn.Clicked()
	}

	b := renderBadge().Absolute().Top(m.cornerInset).Right(m.cornerInset).ZIndex(2)
	if alpha < 0.99 {
		b.Opacity(alpha)
	}
	return false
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
