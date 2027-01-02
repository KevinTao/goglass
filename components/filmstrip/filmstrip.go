// Package filmstrip draws a floating liquid-glass horizontal thumbnail preview
// strip for photo viewers and asset lightboxes in mygo's native UI.
//
//	filmstrip.New(activeIdx, len(photos), func(i int) filmstrip.Item {
//		return filmstrip.Item{
//			Image: photos[i].Thumb,
//			Badge: photos[i].Format,
//			Label: photos[i].Name,
//		}
//	},
//		filmstrip.OnChange(func(i int) { ... }),
//		filmstrip.Header(func() { ... }),
//		filmstrip.Footer(func() { ... }),
//	)
//
// A Filmstrip follows goglass's darkroom liquid-glass layering:
//
//   - Outer tray owns the glass surface: Lens (default, Clear optical bezel
//     refraction over the main photo canvas), Liquid (mygo Clear glass), or
//     Solid (zero-backdrop-blur darkroom tray).
//   - Thumbnails stay Tier 0 (zero per-item backdrop blur) and are horizontally
//     virtualized so 2,400+ photo libraries scrub at 60-120 fps. The active
//     thumbnail stays 100% untouched (zero filter, zero blur) with concentric
//     darkroom rim lighting and breathing space, while inactive neighbors dim
//     gently so the current photo stands out immediately.
//   - Scrubbing across the strip lifts a transient clear aspheric glass lens
//     (internal/lifted) with velocity-driven jelly deformation (internal/motion)
//     that blooms past the tray's top/bottom edges and settles elastically back
//     on release.
package filmstrip

import (
	"image"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the filmstrip thumbnail height, tray padding, and corner scale.
type Size int

const (
	// SM uses compact 38 DIP thumbnails inside a 48 DIP tall glass tray.
	SM Size = iota
	// MD uses balanced 48 DIP thumbnails inside a 60 DIP tall glass tray (default).
	MD
	// LG uses spacious 60 DIP thumbnails inside a 74 DIP tall glass tray.
	LG
)

// Sizes lists all preset filmstrip sizes.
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

// Item describes a single thumbnail rendered in the filmstrip. The item callback
// is only invoked for thumbnails inside the visible horizontal viewport plus a
// small overscan window, allowing lazy decoding for large photo collections.
type Item struct {
	// Image is the thumbnail source. When nil, a quiet darkroom placeholder is drawn.
	Image ui.ImageSource
	// DarkImage optionally overrides Image in dark themes.
	DarkImage ui.ImageSource
	// Badge is an optional compact tag drawn at the bottom-left corner (e.g. "RAW").
	Badge string
	// Label is the accessible name for this item.
	Label string
	// Tone optionally supplies the average or bottom-region color of the photo
	// (compute via AverageColor). In Frameless mode, the left/right glass arrow
	// buttons automatically adapt their icon ink and rim contrast against the
	// active item's Tone so arrows stay legible on both bright and dark photos.
	Tone sty.Color
}

// AverageColor computes the average sRGB color of img using a fast grid
// subsample (at most 32×32 points) weighted toward the lower half where the
// filmstrip typically floats. Returns sty.Transparent when img is nil or empty.
func AverageColor(img image.Image) sty.Color {
	if img == nil {
		return sty.Transparent
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return sty.Transparent
	}
	// Sample the lower 45% of the photograph (where the bottom filmstrip sits)
	// so sky brightness doesn't mislead contrast over a dark foreground or vice versa.
	yStart := b.Min.Y + int(float64(h)*0.55)
	if yStart >= b.Max.Y {
		yStart = b.Min.Y
	}
	sh := b.Max.Y - yStart
	stepX := max(1, w/32)
	stepY := max(1, sh/16)

	var sr, sg, sb float64
	var count float64
	for y := yStart; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r, g, bl, _ := img.At(x, y).RGBA()
			sr += float64(r >> 8)
			sg += float64(g >> 8)
			sb += float64(bl >> 8)
			count++
		}
	}
	if count == 0 {
		return sty.Transparent
	}
	return sty.RGB(uint8(sr/count+0.5), uint8(sg/count+0.5), uint8(sb/count+0.5))
}

// relativeLuminance computes WCAG perceptual relative luminance in [0, 1].
func relativeLuminance(c sty.Color) float32 {
	lin := func(u uint8) float64 {
		v := float64(u) / 255.0
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return float32(0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B))
}

// OpticsSpec configures the Liquid Glass Optics parameters used by the Lens
// skin for the outer glass tray and Frameless circular arrow buttons.
// Zero-valued numeric fields fall back to calibrated defaults returned by
// DefaultOptics; set Dispersion < 0 to disable chromatic dispersion.
type OpticsSpec struct {
	// Refraction is the curved bezel refraction strength in DIPs (<= 0 uses default).
	Refraction float32
	// Bezel is the curved bezel width in DIPs (<= 0 uses default).
	Bezel float32
	// Dispersion sets chromatic bezel dispersion in [0, 1] (0 uses default; < 0 disables).
	Dispersion float32
	// Tint optionally overrides the glass material tint color.
	Tint sty.Color
	// SoftwareLens forces full optical lens rendering on software renderers.
	SoftwareLens bool
}

// DefaultOptics returns the calibrated Liquid Glass Optics defaults for a
// Filmstrip. Callers may tweak individual fields and pass the result to Optics.
func DefaultOptics() OpticsSpec {
	return OpticsSpec{
		Refraction: 26,
		Bezel:      16,
		Dispersion: 0.18,
	}
}

// Filmstrip is a built horizontal thumbnail preview element. It embeds
// ui.Element so Width, MaxWidth, Margin, and positioning modifiers chain onto it.
type Filmstrip struct {
	ui.Element
}

// Option configures a Filmstrip before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// OnChange runs fn whenever the active 0-based index changes.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// OnHover runs fn whenever the hovered thumbnail index changes (-1 when the
// pointer leaves the thumbnail track).
func OnHover(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onHover = fn })
}

// OnScrubStart runs fn when pointer dragging enters scrubbing mode.
func OnScrubStart(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onScrubStart = fn })
}

// OnScrubEnd runs once when a scrubbing drag ends, including cancellation,
// disabling the strip, or clearing its items during the drag.
func OnScrubEnd(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onScrubEnd = fn })
}

// Header builds an optional floating slot above the glass tray (for example,
// camera EXIF metadata). Hidden automatically in Curved mode unless
// CurvedMinimal(false) is set.
func Header(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.header = build })
}

// Footer builds an optional floating slot below the glass tray (for example,
// range counter pill and keyboard shortcut hints). Hidden automatically in
// Curved mode unless CurvedMinimal(false) is set.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Pill controls whether the outer glass tray uses capsule ends (true by
// default) or concentric continuous rounded corners matching the thumbnails.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// ThumbHeight overrides the base height of inactive thumbnails in DIPs
// (defaults to 38/48/60 DIP for SM/MD/LG).
func ThumbHeight(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.thumbHeight = &dips
		}
	})
}

// ThumbAspect sets the width/height ratio of each thumbnail slot (default 4/3).
func ThumbAspect(ratio float32) Option {
	return optionFunc(func(cfg *config) {
		if ratio > 0 {
			cfg.aspect = ratio
		}
	})
}

// ThumbGap overrides the horizontal gap between inactive thumbnails in DIPs.
func ThumbGap(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.thumbGap = &dips
		}
	})
}

// ThumbRadius overrides the corner radius of thumbnails in DIPs.
func ThumbRadius(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.thumbRadius = &dips
		}
	})
}

// TrayPadding overrides the padding inside the outer glass tray in DIPs.
func TrayPadding(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.trayPad = &dips
		}
	})
}

// Fit selects how each thumbnail fills its rounded viewport (default ui.Cover).
func Fit(fit ui.Fit) Option {
	return optionFunc(func(cfg *config) { cfg.fit = fit })
}

// Tint overrides the active thumbnail rim highlight color. The zero value keeps
// a darkroom neutral luminous rim with zero color cast.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// RimWidth overrides the active thumbnail rim border width in DIPs (default 1.5).
func RimWidth(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.rimWidth = &dips
		}
	})
}

// InactiveDim overrides the dimming veil opacity in [0, 1] applied to inactive
// thumbnails (defaults to 0.24 in straight mode and 0.48 in Curved mode).
func InactiveDim(opacity float32) Option {
	return optionFunc(func(cfg *config) {
		v := clamp32(opacity, 0, 1)
		cfg.inactiveDim = &v
	})
}

// ShowBadges controls whether Item.Badge micro-tags are rendered over
// thumbnails (true by default).
func ShowBadges(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showBadges = show })
}

// Placeholder sets a custom painter drawn inside a thumbnail slot when
// Item.Image is nil.
func Placeholder(draw func(p *ui.Painter, r ui.Rect)) Option {
	return optionFunc(func(cfg *config) { cfg.placeholder = draw })
}

// ShowArrows controls whether previous/next arrow buttons flank the horizontal
// thumbnail track (true by default).
func ShowArrows(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showArrows = show })
}

// ArrowIcons overrides the previous and next SVG icons rendered inside the
// arrow buttons. Passing nil for either icon keeps its built-in default.
func ArrowIcons(prev, next *ui.SVG) Option {
	return optionFunc(func(cfg *config) {
		if prev != nil {
			cfg.prevIcon = prev
			cfg.prevIconSpec = icon.Spec{}
		}
		if next != nil {
			cfg.nextIcon = next
			cfg.nextIconSpec = icon.Spec{}
		}
	})
}

// ArrowIconSpecs overrides the previous and next arrow icons with unified
// icon.Spec values (SVG, SF Symbol, or animated PulsoIcon).
func ArrowIconSpecs(prev, next icon.Spec) Option {
	return optionFunc(func(cfg *config) {
		if prev.IsSet() {
			cfg.prevIconSpec = prev
		}
		if next.IsSet() {
			cfg.nextIconSpec = next
		}
	})
}

// ArrowSize overrides the circular glass arrow button diameter in Frameless
// mode (defaults to 30/36/42 DIP for SM/MD/LG).
func ArrowSize(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.orbSize = &dips
		}
	})
}

// EdgeFade controls whether thumbnails gently soften as they slide into the
// left and right edges of the scroll track in straight mode (true by default).
func EdgeFade(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.edgeFade = enabled })
}

// EdgeFadeWidth overrides the horizontal fade zone width in DIPs at each end of
// the track when EdgeFade is enabled.
func EdgeFadeWidth(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.edgeFadeW = &dips
		}
	})
}

// ActiveGap sets extra horizontal breathing space in DIPs inserted on each side
// of the active thumbnail (default 5 DIP; set 0 for uniform spacing).
func ActiveGap(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.activeGap = &dips
		}
	})
}

// ActiveScale sets the size multiplier for the active thumbnail relative to
// inactive neighbors in straight mode (default 1.16; values <= 1 keep uniform
// thumbnail sizes).
func ActiveScale(scale float32) Option {
	return optionFunc(func(cfg *config) {
		if scale > 0 {
			cfg.activeScale = &scale
		}
	})
}

// CurvedActiveScale sets the size multiplier for the active apex thumbnail in
// Curved mode (defaults to ActiveScale + 0.16, i.e. 1.32).
func CurvedActiveScale(scale float32) Option {
	return optionFunc(func(cfg *config) {
		if scale > 0 {
			cfg.curvedActiveScale = &scale
		}
	})
}

// ClearGlass switches the outer tray and Frameless arrow orbs between clear
// optical glass (true by default, letting the main photo refract crisply with
// minimal frost) and frosted Regular glass (false). Applies across Lens,
// Liquid, and Solid skins, and supports reactive ui.BoolValue.
func ClearGlass[V ui.BoolValue](clear V) Option {
	return optionFunc(func(cfg *config) { cfg.clearGlass = values.Bool(clear) })
}

// Optics customizes the Liquid Glass Optics parameters (refraction, bezel,
// dispersion, tint, software lens) used by the Lens skin.
func Optics(spec OpticsSpec) Option {
	return optionFunc(func(cfg *config) {
		cfg.optics = spec
		cfg.opticsSet = true
	})
}

// ScrubLens enables or disables the lifted clear aspheric glass lens during
// pointer scrubbing (true by default). Supports reactive ui.BoolValue.
func ScrubLens[V ui.BoolValue](enabled V) Option {
	return optionFunc(func(cfg *config) { cfg.scrubLens = values.Bool(enabled) })
}

// WheelScroll enables or disables mouse wheel / trackpad horizontal scrolling
// over the thumbnail track (true by default).
func WheelScroll(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.wheelScroll = enabled })
}

// KeyboardNav enables or disables Left/Right/Home/End keyboard navigation when
// the filmstrip is focused (true by default).
func KeyboardNav(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.keyboardNav = enabled })
}

// Frameless removes the outer glass tray behind the thumbnails and promotes the
// previous/next arrows to standalone circular liquid-glass buttons, letting the
// main photo canvas breathe directly behind the thumbnail strip. Supports
// reactive ui.BoolValue.
func Frameless[V ui.BoolValue](frameless V) Option {
	return optionFunc(func(cfg *config) { cfg.frameless = values.Bool(frameless) })
}

// Curved bends the horizontal thumbnail strip into a bottom-hugging circular
// wheel arc, keeping the center active thumbnail level at the apex while
// flanking thumbnails follow the wheel's curvature. Supports reactive
// ui.BoolValue.
func Curved[V ui.BoolValue](curved V) Option {
	return optionFunc(func(cfg *config) { cfg.curved = values.Bool(curved) })
}

// CurvedMinimal controls whether Curved mode automatically hides arrows,
// Header, and Footer for an ultra-minimal bottom wheel (true by default).
func CurvedMinimal(minimal bool) Option {
	return optionFunc(func(cfg *config) { cfg.curvedMinimal = minimal })
}

// ArcDrop sets the vertical drop in DIPs at the left and right edges of the
// thumbnail track when Curved is enabled (defaults to 48/62/76 DIP for SM/MD/LG).
func ArcDrop(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.arcDrop = &dips
		}
	})
}

// AutoHide gently lowers the strip's resting opacity when the pointer is
// outside the strip and no keyboard navigation is active, keeping the main
// photo canvas unobstructed. Supports reactive ui.BoolValue.
func AutoHide[V ui.BoolValue](enabled V) Option {
	return optionFunc(func(cfg *config) { cfg.autoHide = values.Bool(enabled) })
}

// QuietOpacity sets the resting opacity in [0, 1] used when AutoHide is active
// and the pointer is outside the strip (default 0.72).
func QuietOpacity(opacity float32) Option {
	return optionFunc(func(cfg *config) {
		v := clamp32(opacity, 0, 1)
		cfg.quietOpacity = &v
	})
}

// Disabled turns off interaction and dims the filmstrip. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Animated enables or disables spring scroll, scrubbing lens bloom, and jelly
// deformation (true by default; always respects ReduceMotion).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Feedback configures hover and tactile deformation intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

// Name sets the accessible name of the filmstrip (default "Filmstrip").
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Solid draws the outer tray as a scroll-safe darkroom glass pill with zero
// per-item backdrop blur. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the outer tray with mygo's native Clear glass plugin.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	read := values.Bool(liq)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the outer tray with goglass's Liquid Glass Optics (bezel
// refraction, chromatic dispersion, and adaptive Fresnel specular rim). This
// is the default. Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the filmstrip's surface material family (Solid, Liquid, or Lens)
// and updates it in place without rebuilding when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith applies a caller-provided ui.Material to the outer glass tray.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.liquidWith = m
	})
}

// Surface selects automatic inheritance, a flat fill, or the configured glass
// skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	policy            face.SurfacePolicy
	size              Size
	pill              bool
	thumbHeight       *float32
	aspect            float32
	thumbGap          *float32
	thumbRadius       *float32
	trayPad           *float32
	fit               ui.Fit
	tint              sty.Color
	rimWidth          *float32
	inactiveDim       *float32
	showBadges        bool
	itemOverlay       func(*ui.Painter, ui.Rect, int)
	chapterStart      func(int) bool
	itemsVersion      func() int
	placeholder       func(p *ui.Painter, r ui.Rect)
	showArrows        bool
	prevIcon          *ui.SVG
	nextIcon          *ui.SVG
	prevIconSpec      icon.Spec
	nextIconSpec      icon.Spec
	orbSize           *float32
	edgeFade          bool
	edgeFadeW         *float32
	activeGap         *float32
	activeScale       *float32
	curvedActiveScale *float32
	clearGlass        func() bool
	optics            OpticsSpec
	opticsSet         bool
	scrubLens         func() bool
	wheelScroll       bool
	keyboardNav       bool
	frameless         func() bool
	curved            func() bool
	curvedMinimal     bool
	arcDrop           *float32
	autoHide          func() bool
	quietOpacity      *float32
	disabled          func() bool
	animated          bool
	feedbackSource    feedback.Source
	name              string
	onChange          func(int)
	onHover           func(int)
	onScrubStart      func(int)
	onScrubEnd        func(int)
	header            func()
	footer            func()
	skin              skin
	skinFunc          func() theme.Skin
	liquidWith        ui.Material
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

type metrics struct {
	thumbH      float32
	trayPad     float32
	thumbGap    float32
	innerRadius float32
	arrowW      float32
	orbSize     float32
	iconSize    float32
	activeGap   float32
	edgeFadeW   float32
	bloomOver   float32
	arcDrop     float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{
			thumbH:      38,
			trayPad:     5,
			thumbGap:    6,
			innerRadius: 6,
			arrowW:      26,
			orbSize:     30,
			iconSize:    14,
			activeGap:   4,
			edgeFadeW:   22,
			bloomOver:   6,
			arcDrop:     48,
		}
	case LG:
		return metrics{
			thumbH:      60,
			trayPad:     7,
			thumbGap:    8,
			innerRadius: 10,
			arrowW:      34,
			orbSize:     42,
			iconSize:    17,
			activeGap:   6,
			edgeFadeW:   30,
			bloomOver:   9,
			arcDrop:     76,
		}
	default: // MD
		return metrics{
			thumbH:      48,
			trayPad:     6,
			thumbGap:    7,
			innerRadius: 8,
			arrowW:      30,
			orbSize:     36,
			iconSize:    15,
			activeGap:   5,
			edgeFadeW:   26,
			bloomOver:   7.5,
			arcDrop:     62,
		}
	}
}

var (
	prevIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	nextIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

type stripState struct {
	scrollX    *ui.Animated
	curGapIdx  int
	curGapW    *ui.Animated
	prevGapIdx int
	prevGapW   *ui.Animated
	lensCX     *ui.Animated
	lensW      *ui.Animated
	bloom      *ui.Animated
	glass      *ui.Animated
	lift       *ui.Animated
	flex       motion.FlexTracker

	initialized bool
	trackRect   ui.Rect // track bounds relative to tray
	viewW       float32

	hoveredIdx int
	hoverX     float32
	hoverY     float32
	inTrack    bool

	pressed   bool
	scrubbing bool
	pressIdx  int
	startX    float32
	pointerX  float32

	stretch float32
	lead    float32

	badgeCache map[string]*ui.TextLayout
	loop       *ui.FrameLoop
}

// New builds a floating liquid-glass horizontal thumbnail preview strip bound
// to 0-based active index in [0, count-1]. Clicking a thumbnail, clicking the
// previous/next arrows, scrubbing with the pointer, or pressing Left/Right/
// Home/End automatically writes the new index back to active and invokes
// OnChange.
func New[V values.IntValue](active *ui.Signal[int], count V, item func(index int) Item, opts ...Option) Filmstrip {
	c := ui.Current()
	cfg := config{
		size:          MD,
		pill:          true,
		aspect:        4.0 / 3.0,
		fit:           ui.Cover,
		showBadges:    true,
		showArrows:    true,
		prevIcon:      prevIcon,
		nextIcon:      nextIcon,
		edgeFade:      true,
		clearGlass:    values.Bool(true),
		scrubLens:     values.Bool(true),
		wheelScroll:   true,
		keyboardNav:   true,
		frameless:     values.Bool(false),
		curved:        values.Bool(false),
		curvedMinimal: true,
		autoHide:      values.Bool(false),
		disabled:      values.Bool(false),
		animated:      true,
		name:          "Filmstrip",
		skin:          skinLens,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if active == nil {
		active = ui.NewSignal(0)
	}
	readCount := values.Int(count)
	total := func() int {
		if n := readCount(); n > 0 {
			return n
		}
		return 0
	}

	// Keep active clamped whenever count or active changes.
	type bound struct{ cur, n int }
	ui.Watch(func() bound { return bound{active.Get(), total()} }, func(v, _ bound) {
		if v.n <= 0 {
			if v.cur != 0 {
				active.Set(0)
			}
			return
		}
		if clamped := clampIndex(v.cur, v.n); clamped != v.cur {
			active.Set(clamped)
		}
	})

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	if cfg.thumbHeight != nil {
		m.thumbH = *cfg.thumbHeight
	}
	if cfg.thumbGap != nil {
		m.thumbGap = *cfg.thumbGap
	}
	if cfg.thumbRadius != nil {
		m.innerRadius = *cfg.thumbRadius
	}
	if cfg.trayPad != nil {
		m.trayPad = *cfg.trayPad
	}
	if cfg.orbSize != nil {
		m.orbSize = *cfg.orbSize
	}
	if cfg.edgeFadeW != nil {
		m.edgeFadeW = *cfg.edgeFadeW
	}
	activeGap := m.activeGap
	if cfg.activeGap != nil {
		activeGap = *cfg.activeGap
	}
	activeScale := float32(1.16)
	if cfg.activeScale != nil {
		activeScale = max(float32(1), *cfg.activeScale)
	}
	arcDrop := m.arcDrop
	if cfg.arcDrop != nil {
		arcDrop = *cfg.arcDrop
	}
	thumbW := m.thumbH * cfg.aspect
	activeH := m.thumbH * activeScale
	curvedScale := activeScale + 0.16
	if cfg.curvedActiveScale != nil {
		curvedScale = max(float32(1), *cfg.curvedActiveScale)
	}
	curvedActiveH := m.thumbH * curvedScale
	quietAlpha := float32(0.72)
	if cfg.quietOpacity != nil {
		quietAlpha = *cfg.quietOpacity
	}
	hideChrome := func() bool { return cfg.curvedMinimal && cfg.curved() }
	trayH := activeH + 2*m.trayPad
	curveAnim := motion.SlideSize
	if !cfg.animated {
		curveAnim = ui.Animation{}
	}
	curveTarget := ui.NewMemo(func() float32 {
		return motion.Bool(cfg.curved())
	})
	curveMix := ui.AnimateTo(curveTarget.Get, curveAnim)
	liveScale := func() float32 {
		return activeScale + (curvedScale-activeScale)*curveMix.Peek()
	}
	liveTrayH := func() float32 {
		// Keep the curved wheel low and close to the bottom edge while leaving
		// enough vertical room for the larger apex active thumbnail.
		cm := curveMix.Get()
		extraApexH := (curvedActiveH - activeH) * cm
		return trayH + extraApexH + arcDrop*0.28*cm
	}
	trayRadius := func() float32 {
		if cfg.pill {
			return trayH / 2
		}
		return m.innerRadius + m.trayPad
	}

	// layoutFor returns the live animated layout with smoothly interpolated
	// enlargement and opening/closing gaps around the active and previous thumbnails.
	layoutFor := func(n, cur int, st *stripState) stripLayout {
		curved := ui.Untrack(cfg.curved)
		lead := float32(4)
		if curved {
			lead = 0
		} else if cfg.pill && !cfg.showArrows {
			lead = m.trayPad + 6
		}
		lay := stripLayout{
			count:         n,
			thumbW:        thumbW,
			thumbH:        m.thumbH,
			gap:           m.thumbGap,
			activeIdx:     cur,
			activeWeight:  1,
			prevActiveIdx: -1,
			prevWeight:    0,
			activeGap:     activeGap,
			activeScale:   liveScale(),
			leadPad:       lead,
			centerEnds:    curved,
		}
		if st != nil {
			lay.activeIdx = st.curGapIdx
			lay.activeWeight = clamp32(st.curGapW.Peek(), 0, 1)
			lay.prevActiveIdx = st.prevGapIdx
			lay.prevWeight = clamp32(st.prevGapW.Peek(), 0, 1)
		}
		return lay
	}

	// Root wrapper holds optional Header, the floating glass tray, and optional Footer.
	root := ui.Column().Style(
		sty.Align(sty.Center),
		sty.Gap(8),
		sty.Shrink(0),
	).Role(ui.RoleGroup)
	if !root.Valid() {
		return Filmstrip{Element: root}
	}

	// Quiet / AutoHide opacity envelope.
	hoveredRoot := ui.NewSignal(false)
	root.OnHover(hoveredRoot.Set)
	trayFocused := ui.NewSignal(false)

	quietTarget := ui.NewMemo(func() float32 {
		if cfg.disabled() {
			return 0.48
		}
		if cfg.autoHide() && !hoveredRoot.Get() && !trayFocused.Get() {
			return quietAlpha
		}
		return 1
	})
	quietOpacity := ui.AnimateTo(quietTarget.Get, motion.Color)
	root.Style(sty.Opacity(quietOpacity.Get))

	// Outer glass tray (no Clip so the scrubbing lifted lens can bloom past top/bottom).
	// In Frameless mode the tray carries no backdrop material; the arrows become
	// standalone circular glass orbs instead.
	var tray, track ui.Element
	root.Children(func() {
		if cfg.header != nil {
			ui.Show(func() bool { return !hideChrome() }, func() {
				ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(8)).Children(cfg.header)
			})
		}

		tray = ui.Row().Focusable().Role(ui.RoleNavigation).Label(cfg.name).FocusRing(false).Style(
			sty.Width(sty.Fill),
			sty.Height(liveTrayH),
			sty.Dynamic(func() sty.Attr {
				if hideChrome() {
					return sty.Of(sty.Padding(0), sty.Gap(0))
				}
				if cfg.frameless() || cfg.curved() {
					return sty.Of(sty.Padding(0, 4), sty.Gap(10))
				}
				return sty.Of(sty.Padding(m.trayPad), sty.Gap(4))
			}),
			sty.Align(sty.Center),
			sty.Radius(trayRadius),
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
		).Disabled(cfg.disabled)

		if cfg.footer != nil {
			ui.Show(func() bool { return !hideChrome() }, func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(10)).Children(cfg.footer)
			})
		}
	})

	tray.OnFocus(trayFocused.Set)

	if cfg.onChange != nil {
		tray.OnChange(func() { cfg.onChange(active.Peek()) })
	}

	initIdx := clampIndex(active.Peek(), ui.Untrack(total))
	st := &stripState{
		scrollX:    ui.NewAnimated(0, ui.Animation{}),
		curGapIdx:  initIdx,
		curGapW:    ui.NewAnimated(1, motion.SlideSize),
		prevGapIdx: -1,
		prevGapW:   ui.NewAnimated(0, motion.SlideSize),
		lensCX:     ui.NewAnimated(0, ui.Animation{}),
		lensW:      ui.NewAnimated(thumbW, ui.Animation{}),
		bloom:      ui.NewAnimated(0, motion.Bloom),
		glass:      ui.NewAnimated(0, motion.Bloom),
		lift:       ui.NewAnimated(1, motion.BarLift),
		hoveredIdx: -1,
		pressIdx:   -1,
		badgeCache: make(map[string]*ui.TextLayout),
	}
	type stripFeedback struct {
		enabled, lens bool
		response      feedback.Result
	}
	fx := ui.NewMemo(func() stripFeedback {
		prefs := c.Preferences()
		enabled := !cfg.disabled() && total() > 0
		res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, enabled, prefs)
		return stripFeedback{enabled, enabled && cfg.animated && cfg.scrubLens() && !res.Static && res.Gain > 0, res}
	})
	tray.Style(sty.Scale(func() float32 {
		f := fx.Get()
		if !f.lens {
			return 1
		}
		return 1 + (st.lift.Get()-1)*f.response.Gain
	}))

	transitionGap := func(next int, immediate bool) {
		if next == st.curGapIdx {
			return
		}
		if immediate || !cfg.animated || c.Preferences().ReduceMotion {
			st.curGapIdx = next
			st.curGapW.Jump(1)
			st.prevGapIdx = -1
			st.prevGapW.Jump(0)
			return
		}
		if next == st.prevGapIdx {
			// Seamless reversal when toggling back mid-transition.
			curW := clamp32(st.curGapW.Peek(), 0, 1)
			prevW := clamp32(st.prevGapW.Peek(), 0, 1)
			st.prevGapIdx = st.curGapIdx
			st.curGapIdx = next
			st.prevGapW.Jump(curW)
			st.prevGapW.Animate(0, motion.SlideSize)
			st.curGapW.Jump(prevW)
			st.curGapW.Animate(1, motion.SlideSize)
		} else {
			st.prevGapIdx = st.curGapIdx
			st.prevGapW.Jump(clamp32(st.curGapW.Peek(), 0, 1))
			st.prevGapW.Animate(0, motion.SlideSize)
			st.curGapIdx = next
			st.curGapW.Jump(0)
			st.curGapW.Animate(1, motion.SlideSize)
		}
		if st.loop != nil {
			st.loop.Start()
		}
	}

	centerOn := func(idx int, immediate bool) {
		n := ui.Untrack(total)
		if n <= 0 || st.viewW <= 0 {
			return
		}
		// Compute target scroll against the settled layout so the spring lands
		// dead-center once the active gap finishes opening.
		lay := layoutFor(n, idx, nil)
		target := lay.centerScrollFor(idx, st.viewW)
		if immediate || !cfg.animated || c.Preferences().ReduceMotion {
			st.scrollX.Jump(target)
		} else {
			dist := abs32(target - st.scrollX.Peek())
			st.scrollX.Animate(target, motion.SlideSpring(dist))
		}
		if st.loop != nil {
			st.loop.Start()
		}
	}

	setActive := func(next int, center bool) {
		if ui.Untrack(cfg.disabled) {
			return
		}
		n := ui.Untrack(total)
		if n <= 0 {
			return
		}
		next = clampIndex(next, n)
		changed := active.Peek() != next
		if changed {
			active.Set(next)
			tray.SetChanged()
		}
		if center {
			centerOn(next, false)
		}
		tray.Repaint()
	}

	// Keyboard navigation: Left/Right/Home/End.
	tray.OnKey(func(ev ui.KeyEvent) bool {
		if !cfg.keyboardNav || ui.Untrack(cfg.disabled) {
			return false
		}
		n := ui.Untrack(total)
		if n <= 0 {
			return false
		}
		cur := active.Peek()
		switch ev.Key {
		case ui.KeyLeft:
			setActive(cur-1, true)
			return true
		case ui.KeyRight:
			setActive(cur+1, true)
			return true
		case ui.KeyHome:
			setActive(0, true)
			return true
		case ui.KeyEnd:
			setActive(n-1, true)
			return true
		}
		return false
	})

	// Material binding for the outer glass tray (disabled in Frameless or Curved
	// mode so only the circular arrow buttons and transient scrubbing lens sample glass).
	var trayMat, lensSeedMat ui.Material
	var activeSkin skin
	var lastTheme theme.Theme
	var lastClear bool
	var lastNoTray bool
	matInit := false
	ui.Effect(func() {
		t := readTheme()
		next := cfg.resolveSkin()
		clear := cfg.clearGlass()
		noTray := cfg.frameless() || cfg.curved()
		if !matInit || next != activeSkin || clear != lastClear || noTray != lastNoTray || (next == skinSolid && t != lastTheme) || (next == skinLens && t.Dark != lastTheme.Dark) {
			lastTheme = t
			lastClear = clear
			lastNoTray = noTray
			activeSkin, matInit = next, true
			tm, lm := materialsFor(next, clear, cfg, t)
			lensSeedMat = lm
			if noTray {
				trayMat = nil
				tray.Material(nil)
			} else {
				trayMat = liquid.PreserveInteraction(tm, trayMat)
				if trayMat != nil {
					tray.Material(trayMat)
				} else {
					face.ApplySurfacePane(tray, readTheme, func(th theme.Theme) (float32, sty.Color) {
						if clear {
							return 0, th.Control.Alpha(0.32)
						}
						return th.ControlBlur, th.Control
					})
				}
			}
		}
		tray.Repaint()
	})

	// Resolve whether the active photo's background is bright (for Frameless
	// arrow contrast adaptation). Falls back to !theme.Dark when Item.Tone is unset.
	activePhotoLight := func() bool {
		if cfg.itemsVersion != nil {
			cfg.itemsVersion()
		}
		n := total()
		cur := active.Get()
		if item != nil && n > 0 && cur >= 0 && cur < n {
			if tone := item(cur).Tone; tone.A > 0 {
				return relativeLuminance(tone) >= 0.34
			}
		}
		return !readTheme().Dark
	}

	// Arrow button helper:
	//   - Tray mode: Tier 0 (zero backdrop blur — never stack glass on glass).
	//   - Frameless or Curved mode: standalone circular liquid-glass orb button
	//     whose icon ink and subtle contrast rim adapt automatically to the active
	//     photo's Tone, dropping smoothly along the wheel shoulders when Curved.
	buildArrow := func(label string, spec icon.Spec, delta int, isDisabled func() bool) {
		isOrb := func() bool { return cfg.frameless() || cfg.curved() }
		btn := ui.ButtonBase().Style(
			sty.Dynamic(func() sty.Attr {
				if isOrb() {
					return sty.Of(sty.Width(m.orbSize), sty.Height(m.orbSize), sty.Radius(m.orbSize/2))
				}
				return sty.Of(sty.Width(m.arrowW), sty.Height(m.thumbH), sty.Radius(m.arrowW/2))
			}),
			sty.Y(func() float32 { return arcDrop * 0.42 * curveMix.Get() }),
			sty.Align(sty.Center),
			sty.Justify(sty.Center),
			sty.Shrink(0),
			sty.Cursor(sty.CursorPointer),
		).FocusRing(false).Label(label).Disabled(func() bool {
			return cfg.disabled() || isDisabled()
		})

		var orbMat ui.Material
		var orbInit bool
		var orbSkin skin
		var orbClear bool
		var orbMode bool
		var orbLightPhoto bool
		var orbTheme theme.Theme
		ui.Effect(func() {
			t := readTheme()
			next := cfg.resolveSkin()
			clear := cfg.clearGlass()
			orb := isOrb()
			lightPhoto := activePhotoLight()
			if !orbInit || next != orbSkin || clear != orbClear || orb != orbMode || (orb && lightPhoto != orbLightPhoto) || (next == skinSolid && t != orbTheme) || (next == skinLens && t.Dark != orbTheme.Dark) {
				orbTheme, orbSkin, orbClear, orbMode, orbLightPhoto, orbInit = t, next, clear, orb, lightPhoto, true
				if !orb {
					orbMat = nil
					btn.Material(nil)
				} else {
					om := arrowMaterialFor(next, clear, lightPhoto, cfg, t)
					orbMat = liquid.PreserveInteraction(om, orbMat)
					if orbMat != nil {
						btn.Material(orbMat)
					} else {
						face.ApplySurfacePane(btn, readTheme, func(th theme.Theme) (float32, sty.Color) {
							if clear {
								if lightPhoto {
									return 0, sty.RGB(255, 255, 255).Alpha(0.36)
								}
								return 0, sty.RGB(14, 18, 24).Alpha(0.38)
							}
							return th.ControlBlur, th.Control
						})
					}
				}
			}
			btn.Repaint()
		})

		hov := ui.NewSignal(false)
		btn.OnHover(hov.Set)
		mix := ui.AnimateTo(func() float32 {
			return motion.Bool(hov.Get() && !isDisabled() && !cfg.disabled() && feedback.Read(cfg.feedbackSource).Hover != feedback.None)
		}, motion.Color)
		iconColor := ui.AnimateColorTo(func() sty.Color {
			t := readTheme()
			dis := isDisabled() || cfg.disabled()
			if isOrb() {
				if activePhotoLight() {
					if dis {
						return sty.RGB(18, 22, 28).Alpha(0.30)
					}
					return sty.RGB(16, 20, 26).Alpha(0.92)
				}
				if dis {
					return sty.RGB(248, 250, 255).Alpha(0.32)
				}
				return sty.RGB(248, 250, 255).Alpha(0.94)
			}
			if dis {
				return t.MutedText.Alpha(0.38)
			}
			return t.Foreground.Alpha(0.88)
		}, motion.Color)
		scale := motion.PressFeedback(btn, 0.9, cfg.feedbackSource)
		btn.Style(
			sty.Scale(scale),
			sty.Background(func() sty.Color {
				if isOrb() {
					return sty.Transparent
				}
				return readTheme().Hover.Alpha(mix.Get())
			}),
			sty.TextColor(iconColor.Get),
		)
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if !ui.Untrack(isOrb) {
				return
			}
			t := ui.Untrack(readTheme)
			lightPhoto := ui.Untrack(activePhotoLight)
			rad := min(r.W, r.H) / 2
			p.Shadow(r, rad, 0, 2, 8, 0, t.Shade.Alpha(0.30))
			if ui.Untrack(cfg.resolveSkin) == skinSolid {
				face.TrayEdge(p, r, corner.Uniform(rad), t)
			}
			// Subtle adaptive contrast ring so the circular glass orb stays
			// clearly legible on bright snow/sand as well as dark scenes.
			if lightPhoto {
				p.Border(r, sty.RGB(0, 0, 0).Alpha(0.16), t.Hairline, rad)
			} else {
				p.Border(r, sty.RGB(255, 255, 255).Alpha(0.18), t.Hairline, rad)
			}
			if hm := mix.Get(); hm > 0.004 {
				if lightPhoto {
					p.Fill(r, sty.RGB(0, 0, 0).Alpha(0.08*hm), rad)
				} else {
					p.Fill(r, sty.RGB(255, 255, 255).Alpha(0.12*hm), rad)
				}
			}
		})
		btn.Children(func() {
			spec.Mount(icon.MountOptions{Size: m.iconSize, Hovered: hov.Get, Feedback: cfg.feedbackSource})
		})
		btn.OnClick(func() {
			setActive(active.Peek()+delta, true)
		})
	}

	// Build tray children: optional prev arrow + virtualized horizontal track + optional next arrow.
	// In Curved mode, arrows are hidden for an ultra-minimal bottom wheel.
	tray.Children(func() {
		if cfg.showArrows {
			ui.Show(func() bool { return !hideChrome() }, func() {
				buildArrow("Previous photo", icon.Resolve(cfg.prevIconSpec, cfg.prevIcon), -1, func() bool {
					return total() <= 0 || active.Get() <= 0
				})
			})
		}
		track = ui.Box().Style(
			sty.Grow(1),
			sty.Shrink(1),
			sty.MinWidth(0),
			sty.Height(liveTrayH),
			sty.Dynamic(func() sty.Attr {
				if cfg.disabled() {
					return sty.Cursor(sty.CursorDefault)
				}
				return sty.Cursor(sty.CursorPointer)
			}),
		)
		if cfg.showArrows {
			ui.Show(func() bool { return !hideChrome() }, func() {
				buildArrow("Next photo", icon.Resolve(cfg.nextIconSpec, cfg.nextIcon), 1, func() bool {
					return total() <= 0 || active.Get() >= total()-1
				})
			})
		}
	})

	setHovered := func(next int) {
		if next == st.hoveredIdx {
			return
		}
		st.hoveredIdx = next
		track.Repaint()
		if cfg.onHover != nil {
			cfg.onHover(next)
		}
	}

	// Hover tracking on the track for per-thumbnail highlight and micro-glow.
	track.OnHover(func(h bool) {
		st.inTrack = h
		if !h {
			setHovered(-1)
		} else {
			track.Repaint()
		}
		if !ui.Untrack(cfg.frameless) && !ui.Untrack(cfg.curved) {
			tray.Repaint()
		}
	})
	track.OnPointerMove(func(x, y float32) {
		st.inTrack = true
		st.hoverX, st.hoverY = x, y
		if st.pressed {
			return
		}
		if !ui.Untrack(cfg.disabled) {
			n := ui.Untrack(total)
			if n > 0 {
				lay := layoutFor(n, active.Peek(), st)
				offX := lay.contentOffsetX(st.scrollX.Peek(), st.viewW)
				setHovered(lay.indexAtContentX(x - offX))
			}
		}
		if !ui.Untrack(cfg.frameless) && !ui.Untrack(cfg.curved) {
			tray.Repaint()
		}
	})

	setLens := func(raised bool) {
		if raised {
			st.bloom.Animate(1, motion.Bloom)
			st.glass.Animate(1, motion.Bloom)
			st.lift.Animate(motion.StripScale, motion.BarLift)
		} else {
			// Shape may recoil, optical strength must only fall on release.
			st.bloom.Animate(0, motion.BloomBack)
			st.glass.Animate(0, motion.FastFade)
			st.lift.Animate(1, motion.BarLiftBack)
		}
	}
	finishPress := func(release bool) {
		if !st.pressed {
			return
		}
		wasScrub, idx := st.scrubbing, st.pressIdx
		st.pressed, st.scrubbing, st.pressIdx = false, false, -1
		if wasScrub {
			setLens(false)
			if release {
				centerOn(active.Peek(), false)
			}
			if cfg.onScrubEnd != nil {
				cfg.onScrubEnd(active.Peek())
			}
		} else if release && idx >= 0 {
			setActive(idx, true)
		}
		if st.loop != nil {
			st.loop.Start()
		}
	}
	// A disabled or empty track may never receive its captured release.
	ui.Watch(fx.Get, func(next, prev stripFeedback) {
		if !next.enabled {
			finishPress(false)
			setHovered(-1)
		} else if st.scrubbing && next.lens != prev.lens {
			setLens(next.lens)
			if st.loop != nil {
				st.loop.Start()
			}
		}
		track.Repaint()
		tray.Repaint()
	})

	// Pointer interactions on the track: click-to-select and drag-to-scrub.
	track.OnPointer(func(ev ui.PointerEvent) {
		if ui.Untrack(cfg.disabled) {
			return
		}
		n := ui.Untrack(total)
		if n <= 0 {
			return
		}
		lay := layoutFor(n, active.Peek(), st)
		switch ev.Kind {
		case ui.PointerMove:
			st.inTrack = true
			st.hoverX, st.hoverY = ev.X, ev.Y
			if st.pressed {
				st.pointerX = ev.X
				if !st.scrubbing && abs32(st.pointerX-st.startX) > 3 {
					st.scrubbing = true
					if cfg.onScrubStart != nil {
						cfg.onScrubStart(active.Peek())
					}
					if fx.Peek().lens {
						setLens(true)
					}
				}
				if st.scrubbing {
					offX := lay.contentOffsetX(st.scrollX.Peek(), st.viewW)
					contentX := ev.X - offX
					idx := lay.indexAtContentX(contentX)
					if idx >= 0 {
						setActive(idx, false)
						targetCX := st.trackRect.X + offX + lay.itemCenterX(idx)
						if fx.Peek().lens {
							st.lensCX.Animate(targetCX, motion.Track)
						} else {
							st.lensCX.Jump(targetCX)
						}
					}
					if st.loop != nil {
						st.loop.Start()
					}
				}
			}
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			st.pressed = true
			st.scrubbing = false
			st.startX = ev.X
			st.pointerX = ev.X
			offX := lay.contentOffsetX(st.scrollX.Peek(), st.viewW)
			contentX := ev.X - offX
			idx := lay.indexAtContentX(contentX)
			st.pressIdx = idx
			if idx >= 0 {
				cx := st.trackRect.X + offX + lay.itemCenterX(idx)
				st.lensCX.Jump(cx)
				st.lensW.Jump(thumbW)
			}
			if st.loop != nil {
				st.loop.Start()
			}
		case ui.PointerRelease, ui.PointerCancel:
			finishPress(ev.Kind == ui.PointerRelease)
		}
	})

	// Mouse wheel / trackpad horizontal scrolling (maps vertical wheel to
	// horizontal scroll when horizontal delta is zero).
	track.OnScroll(func(ev ui.ScrollEvent) bool {
		if !cfg.wheelScroll || ui.Untrack(cfg.disabled) {
			return false
		}
		n := ui.Untrack(total)
		if n <= 0 || st.viewW <= 0 {
			return false
		}
		delta := ev.DX
		if delta == 0 {
			delta = ev.DY
		}
		if delta == 0 {
			return false
		}
		lay := layoutFor(n, active.Peek(), st)
		minS, maxS := lay.minScroll(st.viewW), lay.maxScroll(st.viewW)
		if maxS <= minS {
			return false
		}
		next := clamp32(st.scrollX.Peek()+delta, minS, maxS)
		st.scrollX.Jump(next)
		track.Repaint()
		if st.glass.Peek() > 0.005 {
			tray.Repaint()
		}
		return true
	})

	// Animation loop: drives scroll centering, edge auto-scroll while scrubbing,
	// lens spring travel, and velocity-driven jelly stretch/lean.
	st.loop = ui.OnFrame(func(frame ui.Frame) bool {
		if !tray.Valid() || !track.Valid() {
			return false
		}
		tb, ok := localBounds(track, tray)
		if ok {
			st.trackRect = tb
			st.viewW = tb.W
			if !st.initialized {
				st.initialized = true
				centerOn(active.Peek(), true)
			}
		}

		// A stationary drag needs frames only while the edge can scroll
		// or the geometry is settling. The next pointer move wakes the loop.
		scrolling := false
		if st.scrubbing && st.viewW > 0 {
			n := ui.Untrack(total)
			lay := layoutFor(n, active.Peek(), st)
			minS, maxS := lay.minScroll(st.viewW), lay.maxScroll(st.viewW)
			const edgeZone = float32(44)
			// Match 10 DIP/frame at 60 Hz and cap catch-up after a long pause.
			edgeSpeed := 600 * float32(min(frame.Delta, 50*time.Millisecond).Seconds())
			if st.pointerX < edgeZone && st.scrollX.Peek() > minS {
				scrolling = true
				factor := (edgeZone - max(float32(0), st.pointerX)) / edgeZone
				next := max(minS, st.scrollX.Peek()-edgeSpeed*factor)
				st.scrollX.Jump(next)
				offX := lay.contentOffsetX(next, st.viewW)
				if idx := lay.indexAtContentX(st.pointerX - offX); idx >= 0 {
					setActive(idx, false)
				}
			} else if st.pointerX > st.viewW-edgeZone && st.scrollX.Peek() < maxS {
				scrolling = true
				factor := (min(st.viewW, st.pointerX) - (st.viewW - edgeZone)) / edgeZone
				next := min(maxS, st.scrollX.Peek()+edgeSpeed*factor)
				st.scrollX.Jump(next)
				offX := lay.contentOffsetX(next, st.viewW)
				if idx := lay.indexAtContentX(st.pointerX - offX); idx >= 0 {
					setActive(idx, false)
				}
			}
		}

		// Keep the settling lens locked to the active thumbnail's live screen X
		// as the strip scrolls to center after release.
		f := fx.Peek()
		visible := f.lens && (st.scrubbing || st.glass.Peek() > 0.005)
		if visible && !st.scrubbing && st.viewW > 0 {
			n := ui.Untrack(total)
			if n > 0 {
				cur := active.Peek()
				lay := layoutFor(n, cur, st)
				offX := lay.contentOffsetX(st.scrollX.Peek(), st.viewW)
				liveCX := st.trackRect.X + offX + lay.itemCenterX(cur)
				st.lensCX.Jump(liveCX)
			}
		}

		// Jump retains its last velocity. Retire the deformation with the
		// lens so an invisible, nonzero velocity cannot keep the frame loop alive.
		st.stretch, st.lead = st.flex.Step(frame.Now, st.lensCX.Velocity(), thumbW, motion.PaginationFlex, !visible)
		st.stretch *= f.response.Gain
		st.lead *= f.response.Gain

		track.Repaint()
		if st.scrubbing || st.glass.Peek() > 0.005 || !st.lift.Settled() {
			tray.Repaint()
		}
		return scrolling || !st.scrollX.Settled() || !st.curGapW.Settled() || !st.prevGapW.Settled() || !st.lensCX.Settled() || !st.bloom.Settled() || !st.glass.Settled() || !st.lift.Settled() || !st.flex.Settled()
	})

	// Wake and re-center when external signal changes active or count.
	ui.Watch(func() bound { return bound{active.Get(), total()} }, func(cur, prev bound) {
		if cur.n != prev.n {
			transitionGap(cur.cur, true)
			if st.initialized {
				centerOn(cur.cur, true)
			}
		} else {
			transitionGap(cur.cur, false)
			if st.initialized && !st.scrubbing {
				centerOn(cur.cur, false)
			}
		}
		if st.loop != nil {
			st.loop.Start()
		}
		track.Repaint()
		tray.Repaint()
	})

	if cfg.itemsVersion != nil {
		ui.Watch(ui.NewMemo(cfg.itemsVersion).Get, func(_, _ int) {
			track.Repaint()
			tray.Repaint()
		})
	}

	// Repaint and re-center smoothly as curveMix animates.
	ui.Effect(func() {
		curveMix.Get()
		if st.initialized && !st.scrubbing {
			centerOn(active.Peek(), true)
		}
		track.Repaint()
		tray.Repaint()
	})

	// Pass 1 on tray: Solid tray edge and subtle pointer micro-glow (skipped in Frameless/Curved mode).
	tray.Draw(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(cfg.frameless) || ui.Untrack(cfg.curved) {
			return
		}
		t := ui.Untrack(readTheme)
		rad := trayRadius()
		if activeSkin == skinSolid {
			face.TrayEdge(p, r, corner.Uniform(rad), t)
		}
		if st.inTrack && fx.Peek().response.Hover >= feedback.Medium {
			glow.Draw(p, r, rad, r.X+st.trackRect.X+st.hoverX, r.Y+st.trackRect.Y+st.hoverY, 0.42, t.Dark)
		}
	})

	// Virtualized thumbnail strip draw (Tier 0: zero backdrop blur per thumbnail).
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		n := ui.Untrack(total)
		cur := active.Peek()
		if r.W <= 0 || r.H <= 0 || n <= 0 {
			return
		}
		widthChanged := st.initialized && abs32(r.W-st.viewW) > 0.5
		st.viewW = r.W
		if !st.initialized || widthChanged {
			st.initialized = true
			st.curGapIdx = cur
			st.curGapW.Jump(1)
			st.prevGapIdx = -1
			st.prevGapW.Jump(0)
			st.scrollX.Jump(layoutFor(n, cur, nil).centerScrollFor(cur, r.W))
		}
		cm := curveMix.Peek()
		liveDrop := arcDrop * cm
		curved := cm > 0.01
		frameless := ui.Untrack(cfg.frameless) || curved
		lay := layoutFor(n, cur, st)
		scroll := clamp32(st.scrollX.Peek(), lay.minScroll(r.W), lay.maxScroll(r.W))
		offsetX := lay.contentOffsetX(scroll, r.W)
		centerX := r.X + r.W/2
		halfW := r.W / 2
		// In straight mode thumbnails center vertically in r; in curved mode the
		// apex sits low near the top of the compact wheel band while flanking
		// thumbnails curve downward into the bottom edge.
		liveApexH := activeH + (curvedActiveH-activeH)*cm
		apexCenterY := r.Y + m.trayPad + liveApexH/2 + 4*cm

		start, end := lay.visibleWindow(scroll, r.W)
		drawIndex := func(i int) {
			tw := lay.itemW(i)
			th := lay.itemH(i)
			tx := r.X + offsetX + lay.itemX(i)
			marginX := float32(16)
			if curved {
				marginX = tw + 24
			}
			if tx+tw < r.X-marginX || tx > r.X+r.W+marginX {
				return
			}
			cx := tx + tw/2
			dy, angleDeg := arcPose(cx-centerX, halfW, liveDrop)
			ty := apexCenterY - th/2 + dy
			tr := ui.Rect{X: tx, Y: ty, W: tw, H: th}
			var it Item
			if item != nil {
				it = item(i)
			}
			activeMix := lay.itemActiveWeight(i)
			isHovered := i == st.hoveredIdx && !st.scrubbing && fx.Peek().response.Hover != feedback.None

			// Compute edge fade factor near left/right boundaries when overflowing
			// (disabled in Curved mode so thumbnails extend cleanly into the bottom edge).
			edgeDim := float32(0)
			if !curved && cfg.edgeFade && lay.totalWidth() > r.W && m.edgeFadeW > 0 {
				if distL := cx - r.X; distL < m.edgeFadeW {
					edgeDim = max(edgeDim, clamp32(1-distL/m.edgeFadeW, 0, 1))
				}
				if distR := (r.X + r.W) - cx; distR < m.edgeFadeW {
					edgeDim = max(edgeDim, clamp32(1-distR/m.edgeFadeW, 0, 1))
				}
			}

			rotated := abs32(angleDeg) > 0.05
			var rotation ui.Matrix
			if rotated {
				rotation = ui.Rotation(angleDeg).Around(cx, ty+th/2)
			}
			index := -1
			if cfg.itemOverlay != nil || cfg.chapterStart != nil {
				bounds := tr
				if rotated {
					bounds.W = abs32(rotation.A)*tw + abs32(rotation.C)*th
					bounds.H = abs32(rotation.B)*tw + abs32(rotation.D)*th
					bounds.X = cx - bounds.W/2
					bounds.Y = ty + (th-bounds.H)/2
				}
				if !bounds.Intersect(r).Empty() {
					index = i
				}
			}
			paint := func() {
				drawThumb(p, tr, index, m.innerRadius+1.5*activeMix, it, t, cfg, activeMix, isHovered, edgeDim, frameless, curved, rotated, st.badgeCache)
			}
			if rotated {
				p.Transform(rotation, paint)
			} else {
				paint()
			}
		}

		paintAll := func() {
			// Draw inactive thumbnails first, then active thumbnail on top so the
			// enlarged apex card never gets overlapped by adjacent curved cards.
			for i := start; i < end; i++ {
				if i == cur {
					continue
				}
				drawIndex(i)
			}
			if cur >= start && cur < end {
				drawIndex(cur)
			}
		}

		// In Curved mode, skip track-level clipping so outer thumbnails extend
		// cleanly all the way into the bottom edge of the photo canvas without
		// premature horizontal or corner truncation.
		if curved {
			paintAll()
		} else {
			p.Clip(r, m.innerRadius, paintAll)
		}
	})

	// Pass 2 on tray (unclipped): keyboard focus ring + lifted scrubbing lens!
	tray.DrawOver(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		// Keyboard focus ring on outer tray.
		if tray.FocusVisible() {
			th := p.Theme()
			fw := th.FocusRingWidth
			if fw <= 0 {
				fw = 2
			}
			foff := th.FocusRingOffset
			rad := trayRadius()
			box := ui.Rect{
				X: r.X - foff - fw,
				Y: r.Y - foff - fw,
				W: r.W + 2*(foff+fw),
				H: r.H + 2*(foff+fw),
			}
			corner.Stroke(p, box, corner.Uniform(rad+foff+fw), fw, t.FocusLine)
		}

		// Lifted clear aspheric lens while scrubbing.
		f := fx.Peek()
		b := st.glass.Peek() * f.response.Gain
		if !f.lens || b <= 0.01 {
			return
		}
		bloom := st.bloom.Peek() * f.response.Gain
		grow := 2 * m.bloomOver * bloom
		cm := curveMix.Peek()
		ls := liveScale()
		w, h := motion.StretchSize(thumbW*ls+grow, m.thumbH*ls+grow, st.stretch)
		cx := clamp32(st.lensCX.Peek(), st.trackRect.X+w/2, st.trackRect.X+st.trackRect.W-w/2)
		liveDrop := arcDrop * cm
		trackCenterX := st.trackRect.X + st.trackRect.W/2
		dy, arcAngle := arcPose(cx-trackCenterX, st.trackRect.W/2, liveDrop)
		liveApexH := activeH + (curvedActiveH-activeH)*cm
		cy := st.trackRect.Y + m.trayPad + liveApexH/2 + 4*cm + dy
		box := ui.Rect{
			X: r.X + cx - w/2,
			Y: r.Y + cy - h/2,
			W: w,
			H: h,
		}
		rad := m.innerRadius + m.bloomOver*bloom*0.45
		radii := corner.Uniform(rad)

		// Paint pure clear aspheric glass refraction loupe over the real
		// thumbnails underneath (never duplicate the thumbnail bitmap so there
		// is zero ghosting during scrub or release centering).
		paintLoupe := func() {
			lifted.FloatingShadow(p, box, radii, lifted.ShadowFor(p, t.Shade), b, lifted.OpticalGap*b)
			lifted.PaintThinLens(p, box, radii, lensSeedMat, b, sty.Transparent)
		}

		lean := clamp32(-st.lead*1.4, -14, 14)
		mxf := ui.Matrix{A: 1, D: 1}
		if lean != 0 {
			mxf = mxf.Then(ui.Skewing(lean, 0))
		}
		if abs32(arcAngle) > 0.05 {
			mxf = mxf.Then(ui.Rotation(arcAngle))
		}
		if lean != 0 || abs32(arcAngle) > 0.05 {
			p.Transform(mxf.Around(box.X+box.W/2, box.Y+box.H/2), paintLoupe)
		} else {
			paintLoupe()
		}
	})

	return Filmstrip{Element: root}
}

func drawThumbPhotoOnly(p *ui.Painter, r ui.Rect, radius float32, it Item, t theme.Theme, cfg config) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	src := it.Image
	if p.Theme().Dark && it.DarkImage != nil {
		src = it.DarkImage
	}
	p.Clip(r, radius, func() {
		if src != nil {
			// Skip painting a dark mat behind Cover images so anti-aliased
			// rotated edges on bright thumbnails never pick up a dark fringe.
			if cfg.fit != ui.Cover {
				matBg := sty.RGB(18, 20, 24)
				if !t.Dark {
					matBg = sty.RGB(228, 232, 238)
				}
				p.Fill(r, matBg, 0)
			}
			p.Image(src, r, cfg.fit)
		} else {
			matBg := sty.RGB(18, 20, 24)
			if !t.Dark {
				matBg = sty.RGB(228, 232, 238)
			}
			p.Fill(r, matBg, 0)
			if cfg.placeholder != nil {
				cfg.placeholder(p, r)
			} else {
				drawPlaceholder(p, r, t)
			}
		}
	})
}

func drawThumb(p *ui.Painter, r ui.Rect, index int, radius float32, it Item, t theme.Theme, cfg config, activeMix float32, hovered bool, edgeDim float32, frameless, curved, rotated bool, badgeCache map[string]*ui.TextLayout) {
	// Active thumbnail smoothly insets into a crisp darkroom mat + luminous
	// specular ring while keeping the photo pixels 100% untouched.
	matInset := 2 * activeMix
	photoRect := ui.Rect{
		X: r.X + matInset,
		Y: r.Y + matInset,
		W: max(0, r.W-2*matInset),
		H: max(0, r.H-2*matInset),
	}
	photoRad := max(0, radius-matInset)

	// In straight Frameless mode, ground each floating thumbnail with a soft
	// contact shadow; skip shadows in Curved mode so the wheel stays clean.
	if frameless && !curved {
		p.Shadow(photoRect, photoRad, 0, 2, 6, 0, sty.RGB(0, 0, 0).Alpha(0.30+0.16*activeMix))
	}

	drawThumbPhotoOnly(p, photoRect, photoRad, it, t, cfg)

	if index >= 0 && !photoRect.Empty() {
		drawDecorations(p, photoRect, photoRad, index, cfg)
	}

	// Optional compact format badge (e.g. "RAW") on thumbnail without extra DOM nodes.
	if cfg.showBadges && it.Badge != "" && photoRect.W >= 40 && photoRect.H >= 28 {
		drawMicroBadge(p, photoRect, it.Badge, t, badgeCache)
	}

	// Darkroom focus hierarchy: inactive thumbnails dim gently so the active
	// photo pops immediately, cross-fading smoothly with activeMix.
	// In Curved mode, dim unselected thumbnails deeper so the enlarged apex
	// photograph stands out unmistakably.
	baseVeil := float32(0.24)
	if curved {
		baseVeil = 0.48
	}
	if cfg.inactiveDim != nil {
		baseVeil = *cfg.inactiveDim
	}
	if hovered {
		if curved {
			baseVeil = min(baseVeil, 0.20)
		} else {
			baseVeil = min(baseVeil, 0.06)
		}
	}
	veil := (1 - activeMix) * baseVeil
	if edgeDim > 0 {
		veil = min(0.72, veil+0.42*edgeDim)
	}
	if veil > 0.004 {
		veilColor := sty.RGB(6, 8, 12).Alpha(veil)
		if !curved && !t.Dark {
			veilColor = sty.RGB(240, 244, 248).Alpha(veil * 0.72)
		}
		p.Fill(photoRect, veilColor, photoRad)
	}

	// Skip subpixel hairline borders on rotated thumbnails to prevent moire
	// and stair-stepping against the rotated rounded clip boundary.
	if activeMix < 0.99 && !rotated && !curved {
		edge := sty.RGB(255, 255, 255).Alpha(0.08 * (1 - activeMix))
		if !t.Dark {
			edge = sty.RGB(0, 0, 0).Alpha(0.10 * (1 - activeMix))
		}
		if hovered {
			if t.Dark {
				edge = sty.RGB(255, 255, 255).Alpha(0.32 * (1 - activeMix))
			} else {
				edge = sty.RGB(0, 0, 0).Alpha(0.26 * (1 - activeMix))
			}
		}
		p.Border(r, edge, t.Hairline, radius)
	}
	if activeMix > 0.01 {
		rimW := float32(1.5)
		if cfg.rimWidth != nil {
			rimW = *cfg.rimWidth
		}
		if rimW > 0 {
			rimColor := cfg.tint
			if rimColor.A == 0 {
				if t.Dark {
					rimColor = sty.RGB(248, 250, 255).Alpha(0.92 * activeMix)
				} else {
					rimColor = sty.Oklch(0.24, 0.01, 265).Alpha(0.86 * activeMix)
				}
			} else {
				rimColor = rimColor.Alpha(activeMix)
			}
			// Pure GPU rounded-rect luminous double rim (zero CPU path rasterization).
			p.Border(r, rimColor, rimW, radius)
			innerRim := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: max(0, r.W-2), H: max(0, r.H-2)}
			p.Border(innerRim, rimColor.Alpha(0.28), 1, max(0, radius-1))
		}
	}
}

func drawPlaceholder(p *ui.Painter, r ui.Rect, t theme.Theme) {
	col := sty.RGB(255, 255, 255).Alpha(0.14)
	if !t.Dark {
		col = sty.RGB(0, 0, 0).Alpha(0.14)
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	s := min(r.W, r.H) * 0.28
	box := ui.Rect{X: cx - s, Y: cy - s*0.75, W: 2 * s, H: 1.5 * s}
	p.Border(box, col, 1, 2)
}

func drawMicroBadge(p *ui.Painter, r ui.Rect, label string, t theme.Theme, cache map[string]*ui.TextLayout) {
	layout := cache[label]
	if layout == nil {
		layout = p.ShapeText(label, sty.Of(sty.FontSize(8.5), sty.FontWeight(600), sty.SingleLine(true)), 0)
		if layout == nil {
			return
		}
		if len(cache) < 64 {
			cache[label] = layout
		}
	}
	w, h := layout.Width, layout.Height
	padX, padY := float32(3.5), float32(1.5)
	box := ui.Rect{
		X: r.X + 3,
		Y: r.Y + r.H - h - 2*padY - 3,
		W: w + 2*padX,
		H: h + 2*padY,
	}
	bg := sty.RGB(10, 12, 16).Alpha(0.68)
	fg := sty.RGB(248, 250, 255).Alpha(0.92)
	if !t.Dark {
		bg = sty.RGB(250, 252, 255).Alpha(0.78)
		fg = sty.RGB(20, 24, 30).Alpha(0.90)
	}
	p.Fill(box, bg, 3.5)
	p.Text(layout, box.X+padX, box.Y+padY, fg)
}

func resolveOptics(cfg config, defRefraction, defBezel, defDispersion float32) (refraction, bezel, dispersion float32, tint sty.Color, swLens bool) {
	refraction, bezel, dispersion = defRefraction, defBezel, defDispersion
	if !cfg.opticsSet {
		return
	}
	if cfg.optics.Refraction > 0 {
		refraction = cfg.optics.Refraction
	}
	if cfg.optics.Bezel > 0 {
		bezel = cfg.optics.Bezel
	}
	if cfg.optics.Dispersion < 0 {
		dispersion = 0
	} else if cfg.optics.Dispersion > 0 {
		dispersion = cfg.optics.Dispersion
	}
	tint = cfg.optics.Tint
	swLens = cfg.optics.SoftwareLens
	return
}

func arrowMaterialFor(s skin, clear, lightPhoto bool, cfg config, t theme.Theme) ui.Material {
	switch s {
	case skinLiquid:
		st := glass.Clear
		if !clear {
			st = glass.Regular
		}
		tint := sty.RGB(10, 14, 20).Alpha(0.16)
		if lightPhoto {
			tint = sty.RGB(255, 255, 255).Alpha(0.24)
		}
		if cfg.opticsSet && cfg.optics.Tint.A > 0 {
			tint = cfg.optics.Tint
		}
		return face.Liquid{Style: st, Tint: tint, Interactive: true}
	case skinLens:
		if clear {
			refraction, bezel, dispersion, customTint, swLens := resolveOptics(cfg, 20, 12, 0.22)
			tint := sty.RGB(10, 14, 20).Alpha(0.16)
			if lightPhoto {
				tint = sty.RGB(255, 255, 255).Alpha(0.24)
			}
			if customTint.A > 0 {
				tint = customTint
			}
			return liquid.Material{
				Style:        liquid.Clear,
				Tint:         tint,
				Refraction:   refraction,
				Bezel:        bezel,
				Dispersion:   dispersion,
				Specular:     true,
				AdaptiveRim:  true,
				Interactive:  true,
				SoftwareLens: swLens,
			}
		}
		refraction, bezel, dispersion, customTint, swLens := resolveOptics(cfg, 18, 11, 0.14)
		tint := sty.RGB(14, 16, 22).Alpha(0.34)
		if lightPhoto {
			tint = sty.RGB(255, 255, 255).Alpha(0.38)
		}
		if customTint.A > 0 {
			tint = customTint
		}
		return liquid.Material{
			Style:        liquid.Regular,
			Tint:         tint,
			Refraction:   refraction,
			Bezel:        bezel,
			Dispersion:   dispersion,
			Specular:     true,
			AdaptiveRim:  true,
			Interactive:  true,
			SoftwareLens: swLens,
		}
	case skinCustom:
		if cfg.liquidWith != nil {
			return cfg.liquidWith
		}
		return face.Liquid{Style: glass.Clear, Interactive: true}
	}
	return nil
}

func materialsFor(s skin, clear bool, cfg config, t theme.Theme) (tray, lensSeed ui.Material) {
	switch s {
	case skinLiquid:
		st := glass.Clear
		if !clear {
			st = glass.Regular
		}
		return face.Liquid{Style: st, Interactive: true}, face.Liquid{Style: glass.Regular}
	case skinLens:
		if clear {
			refraction, bezel, dispersion, customTint, swLens := resolveOptics(cfg, 26, 16, 0.18)
			// Clear optical glass: zero frost so the full-bleed photo refracts
			// crisply through the curved bezel.
			return liquid.Material{
				Style:        liquid.Clear,
				Tint:         customTint,
				Refraction:   refraction,
				Bezel:        bezel,
				Dispersion:   dispersion,
				Specular:     true,
				AdaptiveRim:  true,
				Interactive:  true,
				SoftwareLens: swLens,
			}, liquid.Material{
				Style:      liquid.Clear,
				Refraction: 22,
				Bezel:      12,
				Specular:   true,
				Nested:     true,
			}
		}
		refraction, bezel, dispersion, customTint, swLens := resolveOptics(cfg, 20, 14, 0.12)
		// Frosted Regular liquid glass: 7.33 DIP frost + subtle darkroom tone.
		tint := sty.RGB(14, 16, 22).Alpha(0.34)
		if !t.Dark {
			tint = sty.RGB(255, 255, 255).Alpha(0.32)
		}
		if customTint.A > 0 {
			tint = customTint
		}
		return liquid.Material{
			Style:        liquid.Regular,
			Tint:         tint,
			Refraction:   refraction,
			Bezel:        bezel,
			Dispersion:   dispersion,
			Specular:     true,
			AdaptiveRim:  true,
			Interactive:  true,
			SoftwareLens: swLens,
		}, liquid.Material{
			Style:      liquid.Regular,
			Refraction: 20,
			Bezel:      12,
			Specular:   true,
			Nested:     true,
		}
	case skinCustom:
		if cfg.liquidWith != nil {
			return cfg.liquidWith, face.Liquid{Style: glass.Regular}
		}
		return face.Liquid{Style: glass.Clear, Interactive: true}, face.Liquid{Style: glass.Regular}
	}
	return nil, nil
}

func localBounds(e, of ui.Element) (ui.Rect, bool) {
	b, o := e.LayoutBounds(), of.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || o.W <= 0 || o.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - o.X, Y: b.Y - o.Y, W: b.W, H: b.H}, true
}
