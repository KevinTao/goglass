// Package pagination draws Solid Glass's pagination bar — previous/next controls
// and numbered buttons with smart ellipsis collapsing — for mygo's native UI.
// Liquid and Lens use a flat highlight at rest. Highlight(Glass) restores
// a glass surface beneath the current page. Both keep the draggable slider.
//
//	pagination.New(app.page, 12,
//		pagination.OnChange(func(p int) { ... }),
//	)
package pagination

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the pagination button height and typography.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists all pagination sizes.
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

// Option configures a pagination bar before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Siblings sets how many pages are shown on each side of the current page
// before collapsing with an ellipsis (1 by default).
func Siblings(n int) Option {
	return optionFunc(func(cfg *config) { cfg.siblings = n })
}

// OnChange runs fn whenever the active 1-based page changes.
func OnChange(fn func(page int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid draws the pagination bar as the stylesheet's glass pill (default).
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
	})
}

// Liquid draws the pagination bar on mygo's glass plugin.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLiquid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
	})
}

// Lens draws the pagination bar with goglass's Liquid Glass.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
	})
}

// HighlightMode is shared with the other selection controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat fills the current page without a separate glass surface.
	Flat = theme.HighlightFlat
	// Glass paints a glass surface beneath the current page.
	Glass = theme.HighlightGlass
)

// Highlight sets the resting current page style. Liquid and Lens default
// to Flat. Omit it to preserve Solid and LiquidWith styling. A signal
// changes the highlight in place without affecting selection or gestures.
//
//	pagination.Highlight(pagination.Glass)
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
}

// Skin selects the pagination bar's surface material family (Solid, Liquid, or
// Lens) and updates it in place without rebuilding the bar when given a
// reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = read
	})
}

// LiquidWith draws the pagination bar with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = m
	})
}

// Feedback configures the pagination bar's hover and decorative accent intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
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

type config struct {
	policy         face.SurfacePolicy
	highlight      func() theme.HighlightMode
	size           Size
	siblings       int
	onChange       func(int)
	pill           bool
	skin           skin
	skinFunc       func() theme.Skin
	face           ui.Material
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

// Pill controls whether the pagination bar and its page buttons are rounded
// into capsules (true by default) or concentric rounded rectangles (false).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Pagination is a built pagination element.
type Pagination struct {
	ui.Element
}

var (
	prevIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	nextIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

const (
	paneOverhang float32 = 8.5 // DIPs the pressed glass lens blooms past each side
	pressScale   float32 = 1.02
)

type sliderState struct {
	motion   *lifted.Pane
	feedback *lifted.Feedback
	ready    bool
	started  bool
	x, y     float32
	w, h     float32
	rects    []ui.Rect
	pages    []int

	press    int // index into page buttons currently pressed, -1 for none
	dragging bool
	startX   float32
	pointerX float32
	grab     float32

	slideX, slideW float32
	slide          ui.Animation
	slideSet       bool

	bloom        float32
	glass        float32
	stretch      float32
	lead         float32
	flex         motion.FlexTracker
	glow         float32
	glowX, glowY float32
}

// New builds a glass pagination bar bound to 1-based page in 1..totalPages.
// Clicking a page button or arrow automatically writes the new page back to
// page and invokes OnChange. totalPages accepts a static int or reactive
// values.IntValue (signal, memo, or getter).
func New[V values.IntValue](page *ui.Signal[int], totalPages V, opts ...Option) Pagination {
	c := ui.Current()
	cfg := config{size: MD, siblings: 1, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	readTotal := values.Int(totalPages)
	total := func() int {
		if n := readTotal(); n >= 1 {
			return n
		}
		return 1
	}
	if cfg.siblings < 0 {
		cfg.siblings = 0
	}

	if page == nil {
		page = ui.NewSignal(1)
	}
	type pageBound struct{ cur, max int }
	ui.Watch(func() pageBound { return pageBound{page.Get(), total()} }, func(v, _ pageBound) {
		if clamped := clampPage(v.cur, v.max); clamped != v.cur {
			page.Set(clamped)
		}
	})
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	btnH, btnW, fontSize, iconSize, pad := sizeMetrics(cfg.size)
	itemRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return btnH / 2
		}
		return t.ControlRadius * 0.75
	}
	barRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return (btnH + 2*pad) / 2
		}
		return itemRadiusFor(t) + pad
	}

	// No Clip() on the bar so the pressed/dragged glass slider can bloom and
	// overflow past the bar's edges cleanly.
	el := ui.Row().Style(sty.Padding(pad), sty.Gap(3), sty.Align(sty.Center), sty.Radius(func() float32 { return barRadiusFor(readTheme()) })).Role(ui.RoleNavigation).Label("Pagination").Style(sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !el.Valid() {
		return Pagination{Element: el}
	}

	s := &sliderState{motion: lifted.NewPane(), feedback: lifted.NewFeedback(), press: -1}
	el.Style(sty.Scale(s.feedback.Lift.Get))

	if cfg.onChange != nil {
		el.OnChange(func() { cfg.onChange(page.Peek()) })
	}
	setPage := func(next int) {
		next = clampPage(next, ui.Untrack(total))
		if page.Peek() != next {
			page.Set(next)
			el.SetChanged()
		}
	}
	items := ui.NewMemoFunc(func() []int { return pageItems(page.Get(), total(), cfg.siblings) }, slices.Equal[[]int])
	button := func() ui.Element {
		return ui.ButtonBase().Style(sty.Height(btnH), sty.Radius(func() float32 { return itemRadiusFor(readTheme()) }), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false)
	}
	background := func(btn ui.Element, hidden func() bool) *ui.Signal[bool] {
		hover := ui.NewSignal(false)
		btn.OnHover(hover.Set)
		mix := ui.AnimateTo(func() float32 {
			return motion.Bool(hover.Get() && !hidden() && feedback.Read(cfg.feedbackSource).Hover != feedback.None)
		}, motion.Color)
		btn.Style(sty.Background(func() sty.Color { return readTheme().Hover.Alpha(mix.Get()) }))
		return hover
	}
	arrow := func(label string, icon *ui.SVG, delta int, disabled func() bool) {
		btn := button().Style(sty.Width(btnW)).Label(label).Disabled(disabled)
		background(btn, disabled)
		scale := motion.PressFeedback(btn, .9, cfg.feedbackSource)
		btn.Style(sty.Scale(scale), sty.TextColor(func() sty.Color {
			t := readTheme()
			if disabled() {
				return t.MutedText.Alpha(.45)
			}
			return t.Foreground
		}))
		btn.Children(func() { ui.Icon(icon).Style(sty.Width(iconSize), sty.Height(iconSize)) })
		btn.OnClick(func() { setPage(page.Peek() + delta) })
	}
	el.Children(func() {
		arrow("Previous page", prevIcon, -1, func() bool { return page.Get() <= 1 })
		ui.Dynamic(func() {
			s.motion.Held = -1
			s.press = -1
			s.dragging = false
			var pageElems []ui.Element
			var pageNums []int
			for _, pNum := range items.Get() {
				if pNum < 0 {
					ui.Row().Cache().Style(sty.Width(btnW*.8), sty.Height(btnH), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text("…").Style(sty.FontSize(fontSize), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					})
					continue
				}
				label := strconv.Itoa(pNum)
				active := func() bool { return page.Get() == pNum }
				btn := button().Style(sty.MinWidth(btnW), sty.Padding(0, 6)).Label("Page " + label).AccessSelected(active)
				hover := background(btn, active)
				color := ui.AnimateColorTo(func() sty.Color {
					t := readTheme()
					if active() || hover.Get() && feedback.Read(cfg.feedbackSource).Hover != feedback.None {
						return t.Foreground
					}
					return theme.Solid(t.Foreground, 65)
				}, motion.Color)
				btn.Style(sty.TextColor(color.Get))
				// Keep the label and icons on one raster layer through the scale spring.
				btn.Cache().Children(func() {
					ui.Text(label).Style(sty.FontSize(fontSize), sty.FontWeight(func() sty.Weight {
						if active() {
							return 600
						}
						return 500
					}), sty.SingleLine(true))
				})
				btn.OnClick(func() {
					if !s.dragging {
						setPage(pNum)
					}
				})
				pageElems = append(pageElems, btn)
				pageNums = append(pageNums, pNum)
			}
			s.motion.Mount(el, pageElems, func() { page.Get() }, func(now time.Time) bool {
				res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, true, c.Preferences())
				updateSlider(c, el, s, pageElems, pageNums, slices.Index(pageNums, page.Peek()), setPage, now, res.Gain)
				return s.feedback.Moving() || !s.flex.Settled()
			}, nil)
		})
		arrow("Next page", nextIcon, 1, func() bool { return page.Get() >= total() })
	})
	drawSlider(el, readTheme, cfg, barRadiusFor, itemRadiusFor, s)
	return Pagination{Element: el}
}

func updateSlider(
	c *ui.Context,
	bar ui.Element,
	s *sliderState,
	elems []ui.Element,
	pages []int,
	activeIdx int,
	setPage func(int),
	now time.Time,
	gain float32,
) {
	rects := s.rects
	if len(rects) != len(elems) {
		rects = make([]ui.Rect, len(elems))
	}
	ready := len(elems) > 0
	for i := range elems {
		r, ok := localBounds(elems[i], bar)
		if !ok {
			ready = false
		}
		rects[i] = r
	}

	if ready {
		s.rects = rects
		s.pages = pages
		pressed := s.motion.Held

		switch {
		case s.press < 0:
			if pressed >= 0 {
				s.press = pressed
				px := s.motion.Point.X
				s.startX = rects[pressed].X + px
				s.pointerX = s.startX
				s.grab = 0
				if pressed == activeIdx {
					x, w := s.x, s.w
					if !s.started {
						x, w = rects[pressed].X, rects[pressed].W
					}
					s.grab = s.startX - (x + w/2)
				}
				s.dragging = false
			}
		case s.press >= len(elems) || s.motion.Canceled:
			s.press = -1
			s.dragging = false
		case s.motion.Held < 0:
			if s.dragging {
				s.pointerX = rects[s.press].X + s.motion.Point.X
				if idx, ok := nearestRect(rects, s.pointerX-s.grab); ok && idx < len(pages) {
					setPage(pages[idx])
					activeIdx = idx
				}
			}
			s.press = -1
			s.dragging = false
		default:
			px := s.motion.Point.X
			s.pointerX = rects[s.press].X + px
			if !s.dragging && abs32(s.pointerX-s.startX) > 3 {
				s.dragging = true
			}
		}

		// Determine slider target rect
		idx := activeIdx
		if idx < 0 || idx >= len(rects) {
			idx = 0
		}
		if s.press >= 0 && !s.dragging {
			if !s.started {
				s.motion.JumpRect(rects[idx])
				s.x, s.y, s.w, s.h = s.motion.RectBounds()
			}
			idx = s.press
		}
		target := rects[idx]
		var spring ui.Animation
		if s.dragging {
			if n, ok := nearestRect(rects, s.pointerX-s.grab); ok {
				target = rects[n]
			}
			if len(rects) > 0 {
				center := clamp32(
					s.pointerX-s.grab,
					rects[0].X+target.W/2,
					rects[len(rects)-1].X+rects[len(rects)-1].W-target.W/2,
				)
				target.X = center - target.W/2
			}
			s.slideSet = false
			spring = motion.Track
		} else {
			if !s.slideSet || target.X != s.slideX || target.W != s.slideW {
				dist := max(abs32((target.X+target.W/2)-(s.x+s.w/2)), abs32(target.W-s.w))
				s.slide = motion.SlideSpring(dist)
				s.slideX, s.slideW = target.X, target.W
				s.slideSet = true
			}
			spring = s.slide
		}

		if !s.started {
			s.motion.JumpRect(target)
			s.flex.Reset(now)
		} else {
			s.motion.MoveRect(target, spring, motion.SlideSize)
		}
		s.x, s.y, s.w, s.h = s.motion.RectBounds()
		s.started = true
		s.ready = true

		vel := s.motion.CX.Velocity()
		s.stretch, s.lead = s.flex.Step(now, vel, s.w, motion.PaginationFlex, c.Preferences().ReduceMotion || gain == 0)
		s.stretch *= gain
		s.lead *= gain
	}

	active := (s.press >= 0 || s.dragging) && !c.Preferences().ReduceMotion && gain > 0
	s.feedback.Update(s.motion, bar, elems, active, active, pressScale)
	s.bloom, s.glass = s.feedback.Bloom.Peek(), s.feedback.Glass.Peek()
	s.glow, s.glowX, s.glowY = s.feedback.Glow.Peek(), s.feedback.X, s.feedback.Y
}

func drawSlider(
	bar ui.Element,
	readTheme func() theme.Theme,
	cfg config,
	barRadiusFor, pillRadiusFor func(theme.Theme) float32,
	s *sliderState,
) {
	var barMat, restPaneMat ui.Material
	var activeSkin skin
	var highlight theme.HighlightMode
	initialized := false
	var lastTheme theme.Theme
	ui.Effect(func() {
		t := readTheme()
		if cfg.highlight != nil {
			highlight = cfg.highlight()
		}
		if next := cfg.resolveSkin(); !initialized || next != activeSkin || next == skinSolid && t != lastTheme {
			lastTheme = t
			activeSkin, initialized = next, true
			bm, pm := materialsFor(next, cfg.face)
			barMat, restPaneMat = liquid.PreserveInteraction(bm, barMat), pm
			if barMat != nil {
				bar.Material(barMat)
			} else {
				face.ApplySurfacePane(bar, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.ControlBlur, t.Control })
			}
		}
		bar.Repaint()
	})

	// Only fade the base when the same lens can be drawn over the numbers.
	weight := func(p *ui.Painter) float32 {
		if !s.ready || s.w <= 0 || s.h <= 0 || p.Preferences().HighContrast {
			return 0
		}
		return lifted.Weight(p, lifted.LensSeed(restPaneMat), s.glass)
	}

	// Pass 1 draws the tray, resting highlight and pointer glow.
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		barRadius := barRadiusFor(t)
		pillRadius := pillRadiusFor(t)
		if activeSkin == skinSolid {
			face.TrayEdge(p, r, corner.Uniform(barRadius), t)
		}

		if w := weight(p); s.ready && s.w > 0 && s.h > 0 && w < 1 {
			box := sliderBox(r, s)
			rad := sliderRadius(box, s, pillRadius, cfg.pill)
			radii := corner.Uniform(rad)

			paintRest := func() {
				if activeSkin == skinSolid && !t.FlatSurface && highlight != Glass {
					rest := 1 - w
					b := s.glass
					// Solid skin keeps its tactile frosted-glass character at
					// rest and fades smoothly as the lifted Lens takes over.
					p.Shadow(box, rad, 0, 1, 3, 0, t.Contact.Alpha(rest))
					fillAlpha := (1 - 0.52*b) * rest
					fill, rim := face.SelectionColors(t)
					face.LiftedControl(p, box, radii, t, fill.Alpha(fillAlpha), t.Edge.Alpha(rest), rim.Alpha(rest), b)
				} else {
					mode := highlight
					if activeSkin == skinCustom && mode == theme.HighlightDefault {
						mode = Glass
					}
					lifted.PaintHighlight(p, box, radii, mode, restPaneMat, sty.Transparent, w)
				}
			}

			lean := clamp32(-s.lead*1.4, -16, 16)
			if lean != 0 {
				p.Transform(ui.Skewing(lean, 0).Around(box.X+box.W/2, box.Y+box.H/2), paintRest)
			} else {
				paintRest()
			}
		}

		if s.glow > 0.004 {
			glow.Draw(p, r, barRadius, r.X+s.glowX, r.Y+s.glowY, s.glow, t.Dark)
		}
	})

	// Pass 2 (over page numbers, unclipped): on glass skins, when pressed or
	// dragged, the slider blooms into a transparent clear refracting glass lens
	// that refracts the rim and overflows the pagination bar.
	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		b := weight(p)
		if b <= 0 {
			return
		}
		t := ui.Untrack(readTheme)
		pillRadius := pillRadiusFor(t)
		box := sliderBox(r, s)
		rad := sliderRadius(box, s, pillRadius, cfg.pill)
		radii := corner.Uniform(rad)

		paintLens := func() {
			lifted.PaintThinLens(p, box, radii, restPaneMat, b, lifted.ShadowFor(p, t.Shade))
		}

		lean := clamp32(-s.lead*1.5, -18, 18)
		if lean != 0 {
			p.Transform(ui.Skewing(lean, 0).Around(box.X+box.W/2, box.Y+box.H/2), paintLens)
		} else {
			paintLens()
		}
	})
}

func sliderRadius(box ui.Rect, s *sliderState, pillRadius float32, pill bool) float32 {
	capR := min(box.W, box.H) / 2
	if pill {
		return capR
	}
	grow := max(float32(0), (box.H-s.h)/2)
	return min(pillRadius+grow, capR)
}

func sliderBox(r ui.Rect, s *sliderState) ui.Rect {
	grow := 2 * paneOverhang * s.bloom
	w, h := motion.StretchSize(s.w+grow, s.h+grow, s.stretch)
	center := s.x + s.w/2
	if n := len(s.rects); n > 0 {
		first, last := s.rects[0], s.rects[n-1]
		center = clamp32(center, first.X+first.W/2, last.X+last.W/2)
	}
	box := ui.Rect{
		X: r.X + center - w/2,
		Y: r.Y + s.y + s.h/2 - h/2,
		W: w,
		H: h,
	}
	// While pressed/bloomed, allow overflowing the bar; at rest, keep inside.
	if s.press < 0 && s.bloom <= 0.02 && r.W > 0 {
		if w > r.W {
			w = r.W
			box.W = w
		}
		box.X = clamp32(box.X, r.X, r.X+r.W-w)
	}
	return box
}

func sizeMetrics(s Size) (btnH, btnW, fontSize, iconSize, pad float32) {
	switch s {
	case SM:
		return 24, 24, 12, 13, 3
	case LG:
		return 34, 34, 14, 16, 4
	default:
		return 28, 28, 13, 14, 3.5
	}
}

func clampPage(p, total int) int {
	if p < 1 {
		return 1
	}
	if p > total {
		return total
	}
	return p
}

// pageItems returns the sequence of page numbers to render, with -1 denoting an
// ellipsis.
func pageItems(cur, total, siblings int) []int {
	if total <= 5+2*siblings {
		out := make([]int, total)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	left := max(cur-siblings, 2)
	right := min(cur+siblings, total-1)

	out := []int{1}
	if left > 2 {
		out = append(out, -1)
	}
	for p := left; p <= right; p++ {
		out = append(out, p)
	}
	if right < total-1 {
		out = append(out, -1)
	}
	out = append(out, total)
	return out
}

func materialsFor(s skin, custom ui.Material) (bar, restPane ui.Material) {
	switch s {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Interactive: true}, face.Liquid{Style: glass.Regular}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Refraction: 20, Bezel: 12, Specular: true, Nested: true,
		}
	case skinCustom:
		return custom, face.Liquid{Style: glass.Regular}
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

func nearestRect(rects []ui.Rect, x float32) (int, bool) {
	best, found := -1, false
	dist := float32(0)
	for i, r := range rects {
		if r.W <= 0 {
			continue
		}
		d := abs32(r.X + r.W/2 - x)
		if !found || d < dist {
			best, dist, found = i, d, true
		}
	}
	return best, found
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp32(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}
