package photocard

import (
	"strconv"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// Anchor selects where an overlay layer is positioned within a photo viewport.
type Anchor uint8

const (
	AnchorTopLeft Anchor = iota
	AnchorTopCenter
	AnchorTopRight
	AnchorCenterLeft
	AnchorCenter
	AnchorCenterRight
	AnchorBottomLeft
	AnchorBottomCenter
	AnchorBottomRight
	// AnchorFill stretches the layer across the entire photo viewport.
	AnchorFill
)

func (a Anchor) String() string {
	switch a {
	case AnchorTopLeft:
		return "top-left"
	case AnchorTopCenter:
		return "top-center"
	case AnchorTopRight:
		return "top-right"
	case AnchorCenterLeft:
		return "center-left"
	case AnchorCenter:
		return "center"
	case AnchorCenterRight:
		return "center-right"
	case AnchorBottomLeft:
		return "bottom-left"
	case AnchorBottomCenter:
		return "bottom-center"
	case AnchorBottomRight:
		return "bottom-right"
	case AnchorFill:
		return "fill"
	default:
		return "anchor(" + strconv.Itoa(int(a)) + ")"
	}
}

// Visibility selects how an overlay layer or scrim reacts to card interaction
// state.
type Visibility uint8

const (
	// Always keeps the overlay visible at full opacity.
	Always Visibility = iota
	// OnHover fades the overlay in when the card is hovered or keyboard-focused.
	OnHover
	// OnSelected fades the overlay in when the card is selected.
	OnSelected
	// OnHoverOrSelected fades the overlay in when the card is hovered, focused,
	// or selected.
	OnHoverOrSelected
)

func (v Visibility) String() string {
	switch v {
	case Always:
		return "always"
	case OnHover:
		return "on-hover"
	case OnSelected:
		return "on-selected"
	case OnHoverOrSelected:
		return "on-hover-or-selected"
	default:
		return "visibility(" + strconv.Itoa(int(v)) + ")"
	}
}

func visibilityAlpha(v Visibility, st *State) func() float32 {
	if st == nil || v == Always {
		return nil
	}
	switch v {
	case OnHover:
		return func() float32 {
			return max(st.HoverProgress(), st.FocusProgress())
		}
	case OnSelected:
		return st.SelectionProgress
	case OnHoverOrSelected:
		return func() float32 {
			return max(st.HoverProgress(), max(st.FocusProgress(), st.SelectionProgress()))
		}
	default:
		return nil
	}
}

// LayerOption configures an overlay layer added via Layer or OverlaySlot.
type LayerOption interface{ applyLayer(*layerConfig) }

type layerOptionFunc func(*layerConfig)

func (f layerOptionFunc) applyLayer(c *layerConfig) { f(c) }

type layerConfig struct {
	anchor      Anchor
	build       func(*State)
	insetX      *float32
	insetY      *float32
	zIndex      *int
	clip        *bool
	visibility  Visibility
	when        func(*State) bool
	gap         *float32
	vertical    bool
	interactive bool
}

// LayerInset sets uniform horizontal and vertical edge inset in DIPs.
// Defaults to the card's CornerInset (or 0 for AnchorFill).
func LayerInset(dips float32) LayerOption {
	return layerOptionFunc(func(c *layerConfig) {
		if dips >= 0 {
			x, y := dips, dips
			c.insetX, c.insetY = &x, &y
		}
	})
}

// LayerInsetXY sets independent horizontal and vertical edge insets in DIPs.
func LayerInsetXY(x, y float32) LayerOption {
	return layerOptionFunc(func(c *layerConfig) {
		if x >= 0 {
			vx := x
			c.insetX = &vx
		}
		if y >= 0 {
			vy := y
			c.insetY = &vy
		}
	})
}

// LayerZIndex overrides the overlay layer's z-index (default 2).
func LayerZIndex(z int) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.zIndex = &z })
}

// LayerClip clips the overlay layer to the viewport's inner corner radius.
// AnchorFill defaults to clipped; anchored corner slots default to unclipped so
// focus rings and spring pops are not cut off.
func LayerClip(clip bool) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.clip = &clip })
}

// LayerVisibility links the overlay layer's opacity to card interaction state
// (Always, OnHover, OnSelected, OnHoverOrSelected).
func LayerVisibility(v Visibility) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.visibility = v })
}

// LayerWhen conditionally mounts the overlay layer when fn returns true.
func LayerWhen(fn func(*State) bool) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.when = fn })
}

// LayerGap sets the spacing between multiple children placed in an anchored
// overlay layer (default 4 DIP).
func LayerGap(dips float32) LayerOption {
	return layerOptionFunc(func(c *layerConfig) {
		if dips >= 0 {
			g := dips
			c.gap = &g
		}
	})
}

// LayerVertical stacks multiple children inside the overlay layer vertically
// instead of horizontally.
func LayerVertical(vertical bool) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.vertical = vertical })
}

// LayerInteractive marks the layer as containing focusable/clickable controls
// so an interactive PhotoCard keeps a container role (RoleCell) for nested
// accessibility reachability. Purely decorative layers default to false.
func LayerInteractive(interactive bool) LayerOption {
	return layerOptionFunc(func(c *layerConfig) { c.interactive = interactive })
}

// Layer appends a custom overlay layer over the photo viewport in New.
// Unlike TopLeft/TopRight/BottomLeft/BottomRight/Overlay, Layer is repeatable:
// multiple Layer options stack in declaration order without replacing built-in
// corner controls.
func Layer(anchor Anchor, build func(*State), opts ...LayerOption) Option {
	spec := layerConfig{anchor: anchor, build: build}
	for _, o := range opts {
		if o != nil {
			o.applyLayer(&spec)
		}
	}
	return optionFunc(func(cfg *config) {
		if spec.build != nil {
			cfg.layers = append(cfg.layers, spec)
		}
	})
}

// OverlaySlot mounts an anchored overlay layer inside a Viewport (or any
// positioned container). It reads the enclosing PhotoCard State via
// Use(ui.Current()) and passes it to build.
func OverlaySlot(anchor Anchor, build func(*State), opts ...LayerOption) ui.Element {
	spec := layerConfig{anchor: anchor, build: build}
	for _, o := range opts {
		if o != nil {
			o.applyLayer(&spec)
		}
	}
	st := Use(ui.Current())
	return mountLayer(spec, st)
}

func mountLayer(spec layerConfig, st *State) ui.Element {
	if spec.build == nil {
		return ui.Element{}
	}
	ix, iy := float32(0), float32(0)
	if spec.anchor != AnchorFill {
		ix, iy = st.CornerInset(), st.CornerInset()
	}
	if spec.insetX != nil {
		ix = *spec.insetX
	}
	if spec.insetY != nil {
		iy = *spec.insetY
	}
	z := 2
	if spec.zIndex != nil {
		z = *spec.zIndex
	}
	gap := float32(4)
	if spec.gap != nil {
		gap = *spec.gap
	}
	clip := spec.anchor == AnchorFill
	if spec.clip != nil {
		clip = *spec.clip
	}

	buildBox := func() ui.Element {
		var el ui.Element
		if spec.anchor == AnchorFill {
			el = ui.Box().Style(sty.Position(sty.Absolute), sty.Top(iy), sty.Left(ix), sty.Right(ix), sty.Bottom(iy), sty.ZIndex(z))
		} else {
			if spec.vertical {
				el = ui.Column().Style(sty.Position(sty.Absolute), sty.Gap(gap), sty.ZIndex(z))
			} else {
				el = ui.Row().Style(sty.Position(sty.Absolute), sty.Gap(gap), sty.ZIndex(z))
			}
			applyAnchorStyle(el, spec.anchor, ix, iy, spec.vertical)
		}
		if clip {
			rad := st.InnerRadius()
			el.Style(sty.Radius(rad), sty.Overflow(sty.Clip))
		}
		if alpha := visibilityAlpha(spec.visibility, st); alpha != nil {
			el.Style(sty.Opacity(alpha))
		}
		el.Children(func() { spec.build(st) })
		return el
	}

	if spec.when != nil {
		var last ui.Element
		ui.Show(func() bool { return spec.when(st) }, func() {
			last = buildBox()
		})
		return last
	}
	return buildBox()
}

func applyAnchorStyle(el ui.Element, anchor Anchor, ix, iy float32, vertical bool) {
	switch anchor {
	case AnchorTopLeft:
		el.Style(sty.Top(iy), sty.Left(ix), sty.Align(sty.Center))
	case AnchorTopCenter:
		if vertical {
			el.Style(sty.Top(iy), sty.Left(ix), sty.Right(ix), sty.Align(sty.Center))
		} else {
			el.Style(sty.Top(iy), sty.Left(ix), sty.Right(ix), sty.Align(sty.Center), sty.Justify(sty.Center))
		}
	case AnchorTopRight:
		el.Style(sty.Top(iy), sty.Right(ix), sty.Align(sty.Center))
	case AnchorCenterLeft:
		if vertical {
			el.Style(sty.Top(iy), sty.Bottom(iy), sty.Left(ix), sty.Justify(sty.Center))
		} else {
			el.Style(sty.Top(iy), sty.Bottom(iy), sty.Left(ix), sty.Align(sty.Center))
		}
	case AnchorCenter:
		el.Style(sty.Top(iy), sty.Bottom(iy), sty.Left(ix), sty.Right(ix), sty.Align(sty.Center), sty.Justify(sty.Center))
	case AnchorCenterRight:
		if vertical {
			el.Style(sty.Top(iy), sty.Bottom(iy), sty.Right(ix), sty.Justify(sty.Center))
		} else {
			el.Style(sty.Top(iy), sty.Bottom(iy), sty.Right(ix), sty.Align(sty.Center))
		}
	case AnchorBottomLeft:
		el.Style(sty.Bottom(iy), sty.Left(ix), sty.Align(sty.Center))
	case AnchorBottomCenter:
		if vertical {
			el.Style(sty.Bottom(iy), sty.Left(ix), sty.Right(ix), sty.Align(sty.Center))
		} else {
			el.Style(sty.Bottom(iy), sty.Left(ix), sty.Right(ix), sty.Align(sty.Center), sty.Justify(sty.Center))
		}
	case AnchorBottomRight:
		el.Style(sty.Bottom(iy), sty.Right(ix), sty.Align(sty.Center))
	}
}

// ScrimPosition selects which edge of the photo viewport a Scrim covers.
type ScrimPosition uint8

const (
	// ScrimBottom paints a bottom-up dark gradient for legible lower captions.
	ScrimBottom ScrimPosition = iota
	// ScrimTop paints a top-down dark gradient for legible upper controls.
	ScrimTop
	// ScrimFull paints a uniform translucent veil across the viewport.
	ScrimFull
)

// ScrimOption configures a photo viewport gradient Scrim.
type ScrimOption interface{ applyScrim(*scrimConfig) }

type scrimOptionFunc func(*scrimConfig)

func (f scrimOptionFunc) applyScrim(c *scrimConfig) { f(c) }

type scrimConfig struct {
	edge       ScrimPosition
	fraction   float32
	opacity    float32
	color      sty.Color
	zIndex     int
	radius     *float32
	visibility Visibility
	when       func(*State) bool
}

// ScrimEdge chooses whether the scrim covers the bottom, top, or full viewport.
func ScrimEdge(edge ScrimPosition) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) { c.edge = edge })
}

// ScrimHeight sets the gradient height as a fraction of the viewport height in
// (0, 1] (default 0.48; ignored for ScrimFull).
func ScrimHeight(fraction float32) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) {
		if fraction > 0 {
			c.fraction = min(fraction, 1)
		}
	})
}

// ScrimOpacity sets the peak opacity of the scrim in [0, 1] (default 0.62).
func ScrimOpacity(alpha float32) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) {
		if alpha >= 0 {
			c.opacity = min(alpha, 1)
		}
	})
}

// ScrimColor overrides the base scrim color (default darkroom ink RGB(8, 10, 16)).
func ScrimColor(color sty.Color) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) { c.color = color })
}

// ScrimZIndex overrides the scrim's z-index (default 1, beneath ZIndex 2 badges
// and interactive controls).
func ScrimZIndex(z int) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) { c.zIndex = z })
}

// ScrimRadius overrides the rounded clip radius in DIPs (defaults to the
// enclosing PhotoCard's InnerRadius).
func ScrimRadius(radius float32) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) {
		if radius >= 0 {
			r := radius
			c.radius = &r
		}
	})
}

// ScrimVisibility links the scrim's opacity to card interaction state (for
// example ScrimVisibility(OnHover)).
func ScrimVisibility(v Visibility) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) { c.visibility = v })
}

// ScrimWhen conditionally mounts the scrim when fn returns true.
func ScrimWhen(fn func(*State) bool) ScrimOption {
	return scrimOptionFunc(func(c *scrimConfig) { c.when = fn })
}

// Scrim renders a zero-blur, inner-radius-clipped gradient overlay over a photo
// viewport so overlaid captions and icons remain readable against bright areas.
func Scrim(opts ...ScrimOption) ui.Element {
	cfg := scrimConfig{
		edge:     ScrimBottom,
		fraction: 0.48,
		opacity:  0.62,
		color:    sty.RGB(8, 10, 16),
		zIndex:   1,
	}
	for _, o := range opts {
		if o != nil {
			o.applyScrim(&cfg)
		}
	}
	st := Use(ui.Current())
	rad := st.InnerRadius()
	if cfg.radius != nil {
		rad = *cfg.radius
	}

	build := func() ui.Element {
		el := ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0), sty.ZIndex(cfg.zIndex))
		if alpha := visibilityAlpha(cfg.visibility, st); alpha != nil {
			el.Style(sty.Opacity(alpha))
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			peak := cfg.opacity
			if p.Preferences().HighContrast {
				peak = min(max(peak, 0.78), 1)
			}
			if peak <= 0.001 || r.W <= 0 || r.H <= 0 {
				return
			}
			p.Clip(r, rad, func() {
				switch cfg.edge {
				case ScrimFull:
					p.Fill(r, cfg.color.Alpha(peak), 0)
				case ScrimTop:
					h := r.H * cfg.fraction
					box := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}
					p.FillGradient(box, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: cfg.color.Alpha(peak), At: 0},
							{Color: cfg.color.Alpha(peak * 0.42), At: 0.55},
							{Color: sty.Transparent, At: 1},
						},
					}, 0)
				default: // ScrimBottom
					h := r.H * cfg.fraction
					box := ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}
					p.FillGradient(box, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: sty.Transparent, At: 0},
							{Color: cfg.color.Alpha(peak * 0.42), At: 0.45},
							{Color: cfg.color.Alpha(peak), At: 1},
						},
					}, 0)
				}
			})
		})
		return el
	}

	if cfg.when != nil {
		var last ui.Element
		ui.Show(func() bool { return cfg.when(st) }, func() {
			last = build()
		})
		return last
	}
	return build()
}

// PillOption configures a photo overlay Pill badge.
type PillOption interface{ applyPill(*pillConfig) }

type pillOptionFunc func(*pillConfig)

func (f pillOptionFunc) applyPill(c *pillConfig) { f(c) }

type pillConfig struct {
	content func()
	tint    sty.Color
	numeric bool
	size    *Size
}

// PillContent replaces the pill's text label with custom children (for example
// an icon + text pair).
func PillContent(build func()) PillOption {
	return pillOptionFunc(func(c *pillConfig) { c.content = build })
}

// PillTint applies a semantic accent fill to the pill.
func PillTint(color sty.Color) PillOption {
	return pillOptionFunc(func(c *pillConfig) { c.tint = color })
}

// PillNumeric enables tabular numerals (tnum, calt=0) for durations, counts,
// and EXIF values so digits do not jitter as values update.
func PillNumeric(numeric bool) PillOption {
	return pillOptionFunc(func(c *pillConfig) { c.numeric = numeric })
}

// PillSize overrides the pill size preset (defaults to the enclosing card's Size).
func PillSize(s Size) PillOption {
	return pillOptionFunc(func(c *pillConfig) { c.size = &s })
}

// Pill renders a darkroom overlay pill badge that automatically inherits the
// enclosing PhotoCard's Skin (Solid zero-blur GPU pill vs Liquid/Lens optical
// glass badge), Size, and ReduceTransparency fallback.
func Pill[V ui.StringValue](label V, opts ...PillOption) ui.Element {
	cfg := pillConfig{}
	for _, o := range opts {
		if o != nil {
			o.applyPill(&cfg)
		}
	}
	c := ui.Current()
	st := Use(c)
	readTheme := st.themeReader(c)
	sz := st.Size()
	if cfg.size != nil {
		sz = *cfg.size
	}
	m := metricsFor(sz)
	readLabel := values.String(label)

	var host ui.Element
	host = ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center)).Children(func() {
		ui.Show(func() bool { return st.resolvedSkin() == skinSolid }, func() {
			b := buildSolidPill(readTheme, m, readLabel, cfg.content, cfg.tint)
			if cfg.numeric {
				b.Style(sty.FontFeatures("tnum, calt=0"))
			}
		}, func() {
			bOpts := []badge.Option{m.badgeSize, badge.Pill(true), st.badgeSkinOption()}
			if cfg.tint.A > 0 {
				bOpts = append(bOpts, badge.Tint(cfg.tint))
			}
			var b badge.Badge
			if cfg.content != nil {
				b = badge.New("", bOpts...)
				b.Children(cfg.content)
			} else {
				b = badge.New(readLabel, bOpts...)
			}
			if cfg.numeric {
				b.Style(sty.FontFeatures("tnum, calt=0"))
			}
		})
	})
	return host
}

func buildSolidPill(readTheme func() theme.Theme, m metrics, label func() string, content func(), tint sty.Color) ui.Element {
	h, padX, font := float32(20), float32(7), float32(11)
	if m.badgeSize == badge.MD {
		h, padX, font = 24, 9, 12
	}
	fill := sty.RGB(14, 16, 24).Alpha(0.72)
	border := sty.RGB(255, 255, 255).Alpha(0.18)
	if tint.A > 0 {
		fill = tint.Alpha(0.88)
		border = sty.RGB(255, 255, 255).Alpha(0.28)
	}
	textCol := sty.RGB(246, 248, 252)
	el := ui.Row().Style(sty.Shrink(0), sty.Height(h), sty.Padding(0, padX), sty.Radius(h/2), sty.Gap(4), sty.Align(sty.Center), sty.Justify(sty.Center), sty.TextColor(textCol))
	ui.Effect(func() { readTheme(); el.Repaint() })
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rad := r.H / 2
		drawFill := fill
		if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
			bg := p.Theme().Background
			bg.A = 255
			drawFill = drawFill.Over(bg)
		}
		p.Fill(r, drawFill, rad)
		face.FlatEdge(p, r, rad, t, border, border)
	})
	if content != nil {
		el.Children(content)
	} else {
		el.Children(func() {
			ui.Text(label).Style(sty.FontSize(font), sty.FontWeight(500), sty.TextColor(textCol), sty.SingleLine(true))
		})
	}
	return el
}

// IconButtonOption configures a circular darkroom overlay IconButton.
type IconButtonOption interface{ applyIconButton(*iconButtonConfig) }

type iconButtonOptionFunc func(*iconButtonConfig)

func (f iconButtonOptionFunc) applyIconButton(c *iconButtonConfig) { f(c) }

type iconButtonConfig struct {
	label    func() string
	active   func() bool
	disabled func() bool
	tint     sty.Color
	onClick  func()
	size     float32
	iconSize float32
}

// IconButtonLabel sets the accessible name of the overlay icon button.
func IconButtonLabel[V ui.StringValue](label V) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) { c.label = values.String(label) })
}

// IconButtonActive binds a reactive active/selected state to the icon button.
func IconButtonActive[V ui.BoolValue](active V) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) { c.active = values.Bool(active) })
}

// IconButtonDisabled overrides the button's disabled state (defaults to the
// enclosing PhotoCard's Disabled state).
func IconButtonDisabled[V ui.BoolValue](disabled V) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) { c.disabled = values.Bool(disabled) })
}

// IconButtonTint sets the accent tint painted when the button is active (or
// always if IconButtonActive is not set).
func IconButtonTint(color sty.Color) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) { c.tint = color })
}

// IconButtonOnClick registers the click handler for the overlay icon button.
// Clicks on the button are isolated from the enclosing card's OnClick handler.
func IconButtonOnClick(fn func()) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) { c.onClick = fn })
}

// IconButtonSize overrides the circular button diameter in DIPs.
func IconButtonSize(dips float32) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) {
		if dips > 0 {
			c.size = dips
		}
	})
}

// IconButtonIconSize overrides the inner icon size in DIPs.
func IconButtonIconSize(dips float32) IconButtonOption {
	return iconButtonOptionFunc(func(c *iconButtonConfig) {
		if dips > 0 {
			c.iconSize = dips
		}
	})
}

// IconButton renders a circular darkroom glass icon button over a photo
// viewport, matching the card's Skin, Size, and animation preferences.
func IconButton(ic icon.Spec, opts ...IconButtonOption) ui.Element {
	cfg := iconButtonConfig{}
	for _, o := range opts {
		if o != nil {
			o.applyIconButton(&cfg)
		}
	}
	c := ui.Current()
	st := Use(c)
	readTheme := st.themeReader(c)
	m := metricsFor(st.Size())
	btnSize := st.IconButtonSize()
	if cfg.size > 0 {
		btnSize = cfg.size
	}
	iconSize := float32(11)
	if m.badgeSize == badge.MD {
		iconSize = 12
	}
	if cfg.iconSize > 0 {
		iconSize = cfg.iconSize
	}
	disabledFn := func() bool {
		if cfg.disabled != nil {
			return cfg.disabled()
		}
		return st.Disabled()
	}
	activeFn := cfg.active
	if activeFn == nil {
		activeFn = func() bool { return false }
	}
	tintFor := func(t theme.Theme) sty.Color {
		if cfg.active != nil {
			if !ui.Untrack(cfg.active) {
				return sty.Color{}
			}
			if cfg.tint.A > 0 {
				return cfg.tint
			}
			return t.Progress
		}
		return cfg.tint
	}

	btn := ui.ButtonBase().
		Style(sty.Shrink(0), sty.Width(btnSize), sty.Height(btnSize), sty.Radius(btnSize/2), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).
		FocusRing(true).
		Disabled(disabledFn).
		AccessSelected(activeFn)
	if cfg.label != nil {
		btn.Label(cfg.label)
	}
	if cfg.onClick != nil {
		btn.OnClick(func() {
			if !ui.Untrack(disabledFn) {
				cfg.onClick()
			}
		})
	}
	if st.Animated() {
		pressed := motion.PressScale(btn, .86)
		hover := ui.NewAnimated(1, motion.Toggle)
		btn.OnHover(func(in bool) {
			if in {
				hover.Set(1.08)
			} else {
				hover.Set(1)
			}
		})
		scale := func() float32 {
			s := pressed.Get()
			if s >= 1 {
				s *= hover.Get()
			}
			return s
		}
		btn.Style(sty.ScaleX(scale), sty.ScaleY(scale))
	}

	btnMetrics := m
	btnMetrics.iconBtn = btnSize
	content := func() {
		if ic.IsSet() {
			ic.Mount(icon.MountOptions{Size: iconSize})
		}
	}
	btn.Children(func() {
		ui.Show(func() bool { return st.resolvedSkin() == skinSolid }, func() {
			solid := buildSolidIconBadge(readTheme, btnMetrics, tintFor)
			if cfg.active != nil {
				ui.Effect(func() { cfg.active(); solid.Repaint() })
			}
			solid.Children(content)
		}, func() {
			ui.Show(activeFn, func() {
				opts := []badge.Option{m.badgeSize, badge.Pill(true), st.badgeSkinOption()}
				if tint := tintFor(ui.Untrack(readTheme)); tint.A > 0 {
					opts = append(opts, badge.Tint(tint))
				}
				badge.New("", opts...).Style(sty.Padding(0), sty.Width(btnSize), sty.Height(btnSize)).Children(content)
			}, func() {
				opts := []badge.Option{m.badgeSize, badge.Pill(true), st.badgeSkinOption()}
				if tint := tintFor(ui.Untrack(readTheme)); tint.A > 0 {
					opts = append(opts, badge.Tint(tint))
				}
				badge.New("", opts...).Style(sty.Padding(0), sty.Width(btnSize), sty.Height(btnSize)).Children(content)
			})
		})
	})
	return btn
}
