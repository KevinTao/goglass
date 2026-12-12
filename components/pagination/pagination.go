// Package pagination draws Solid Glass's pagination bar — previous/next controls
// and numbered page pills with smart ellipsis collapsing and a draggable glass
// slider that blooms into a clear magnifying lens while pressed — for mygo's
// native UI.
//
//	pagination.New(c, &app.page, 12,
//		pagination.OnChange(func(p int) { ... }),
//	)
package pagination

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the pagination bar on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the pagination bar with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the pagination bar with a caller-provided material.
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
	size     Size
	siblings int
	onChange func(int)
	pill     bool
	skin     skin
	face     ui.Material
}

// Pill controls whether the pagination bar and its page buttons are rounded
// into capsules (true by default) or concentric rounded rectangles (false).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Pagination is a built pagination element.
type Pagination struct {
	ui.Element
	changed bool
}

// Changed reports whether the page changed in this frame.
func (p Pagination) Changed() bool { return p.changed }

var (
	prevIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	nextIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

	trackSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 140 * time.Millisecond}}
	bloomSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 150 * time.Millisecond, Bounce: 0.10}}
	bloomBackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.42}}
	barSpring       = ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.14}}
	barBackSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}
)

const (
	paneOverhang  float32 = 8.5 // DIPs the pressed glass lens blooms past each side
	pressScale    float32 = 1.02
	stretchMax    float32 = 0.16
	stretchFactor float32 = 0.00018
	leadMax       float32 = 10
	leadFactor    float32 = 0.012
)

type sliderState struct {
	ready   bool
	started bool
	x, y    float32
	w, h    float32
	rects   []ui.Rect
	pages   []int

	press    int // index into page buttons currently pressed, -1 for none
	dragging bool
	startX   float32
	pointerX float32
	grab     float32

	slideX, slideW float32
	slide          ui.Animation
	slideSet       bool

	bloom        float32
	scale        float32
	stretch      float32
	lead         float32
	glow         float32
	glowX, glowY float32
}

// New builds a glass pagination bar bound to 1-based *page in 1..totalPages.
func New(c *ui.Context, page *int, totalPages int, opts ...Option) Pagination {
	cfg := config{size: MD, siblings: 1, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if totalPages < 1 {
		totalPages = 1
	}
	if cfg.siblings < 0 {
		cfg.siblings = 0
	}

	cur := 1
	if page != nil {
		cur = clampPage(*page, totalPages)
		*page = cur
	}

	t := theme.Resolve(c)
	btnH, btnW, fontSize, iconSize, pad := sizeMetrics(cfg.size)
	itemRadius := btnH / 2
	radius := (btnH + 2*pad) / 2
	if !cfg.pill {
		itemRadius = t.ControlRadius * 0.75
		radius = itemRadius + pad
	}

	// No Clip() on the bar so the pressed/dragged glass slider can bloom and
	// overflow past the bar's edges cleanly.
	el := ui.Row(c).Padding(pad).Gap(3).AlignItems(ui.Center).
		Radius(radius).Role(ui.RoleNavigation).Label("Pagination").
		TextColor(t.Foreground)
	if !el.Valid() {
		return Pagination{Element: el}
	}

	s := ui.Local(el, "gg:pg-state", func() sliderState { return sliderState{press: -1, scale: 1} })

	barMat, restPaneMat := materials(cfg)
	if barMat != nil {
		el.Material(barMat)
	} else {
		face.ApplyPane(c, el, t.ControlBlur, t.Control)
	}

	changed := false
	setPage := func(next int) {
		if page == nil {
			return
		}
		next = clampPage(next, totalPages)
		if next != cur {
			*page = next
			cur = next
			changed = true
		}
	}

	items := pageItems(cur, totalPages, cfg.siblings)
	var pageElems []ui.Element
	var pageNums []int
	activeIdx := 0

	el.Children(func() {
		// Previous button
		prevDisabled := cur <= 1
		prev := ui.ButtonBase(c).Size(btnW, btnH).Radius(itemRadius).
			AlignItems(ui.Center).Justify(ui.Center).
			FocusRing(false).Label("Previous page")
		prevHov := prev.AnimateTo("gg:pg-prev-hov", motion.Bool(!prevDisabled && prev.Hovered()), motion.Color)
		prevSc := motion.PressScale(prev, "gg:pg-prev-press", !prevDisabled && prev.Pressed(), 0.90)
		if prevDisabled {
			prev.Disabled(true).TextColor(t.MutedText.Alpha(0.45))
		} else {
			prev.Cursor(ui.CursorPointer).TextColor(t.Foreground)
			if prevHov > 0.01 {
				prev.Background(t.Hover.Alpha(prevHov))
			}
			if prevSc != 1 {
				prev.Scale(prevSc, prevSc)
			}
		}
		prev.Children(func() {
			ui.Icon(c, prevIcon).Size(iconSize, iconSize)
		})
		if !prevDisabled && prev.Clicked() {
			setPage(cur - 1)
		}

		// Page numbers and ellipses
		for _, pNum := range items {
			if pNum < 0 {
				ui.Row(c).Size(btnW*0.8, btnH).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, "…").FontSize(fontSize).TextColor(t.MutedText)
				})
				continue
			}
			if pNum == cur {
				activeIdx = len(pageElems)
			}
			label := strconv.Itoa(pNum)
			btn := ui.ButtonBase(c).MinWidth(btnW).Height(btnH).Padding(0, 6).Radius(itemRadius).
				AlignItems(ui.Center).Justify(ui.Center).
				FocusRing(false).Cursor(ui.CursorPointer).Label("Page " + label)

			active := pNum == cur
			hovMix := btn.AnimateTo("gg:pg-hov", motion.Bool(!active && btn.Hovered() && (s == nil || !s.dragging)), motion.Color)
			if hovMix > 0.01 {
				btn.Background(t.Hover.Alpha(hovMix))
			}
			txtTarget := theme.Solid(t.Foreground, 65)
			if active || btn.Hovered() {
				txtTarget = t.Foreground
			}
			btn.TextColor(btn.AnimateColor("gg:pg-txt", txtTarget, motion.Color))
			btn.Children(func() {
				fw := 500
				if active {
					fw = 600
				}
				ui.Text(c, label).FontSize(fontSize).FontWeight(fw).SingleLine()
			})
			if btn.Clicked() && (s == nil || !s.dragging) {
				setPage(pNum)
			}
			pageElems = append(pageElems, btn)
			pageNums = append(pageNums, pNum)
		}

		// Next button
		nextDisabled := cur >= totalPages
		next := ui.ButtonBase(c).Size(btnW, btnH).Radius(itemRadius).
			AlignItems(ui.Center).Justify(ui.Center).
			FocusRing(false).Label("Next page")
		nextHov := next.AnimateTo("gg:pg-next-hov", motion.Bool(!nextDisabled && next.Hovered()), motion.Color)
		nextSc := motion.PressScale(next, "gg:pg-next-press", !nextDisabled && next.Pressed(), 0.90)
		if nextDisabled {
			next.Disabled(true).TextColor(t.MutedText.Alpha(0.45))
		} else {
			next.Cursor(ui.CursorPointer).TextColor(t.Foreground)
			if nextHov > 0.01 {
				next.Background(t.Hover.Alpha(nextHov))
			}
			if nextSc != 1 {
				next.Scale(nextSc, nextSc)
			}
		}
		next.Children(func() {
			ui.Icon(c, nextIcon).Size(iconSize, iconSize)
		})
		if !nextDisabled && next.Clicked() {
			setPage(cur + 1)
		}
	})

	// Update activeIdx in case a click changed cur during Children.
	for i, pNum := range pageNums {
		if pNum == cur {
			activeIdx = i
			break
		}
	}

	if s != nil {
		updateSlider(c, el, s, pageElems, pageNums, activeIdx, setPage)
		drawSlider(el, t, cfg, radius, itemRadius, s, barMat == nil, restPaneMat)
	}

	if changed && cfg.onChange != nil {
		cfg.onChange(cur)
	}
	return Pagination{Element: el, changed: changed}
}

func updateSlider(
	c *ui.Context,
	bar ui.Element,
	s *sliderState,
	elems []ui.Element,
	pages []int,
	activeIdx int,
	setPage func(int),
) {
	rects := make([]ui.Rect, len(elems))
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

		pressed := -1
		for i := range elems {
			if button, held := elems[i].PressedButton(); held && button == 0 {
				pressed = i
			}
		}

		if s.press < 0 {
			if pressed >= 0 {
				s.press = pressed
				px, _, _ := elems[pressed].PointerPosition()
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
		} else if s.press >= len(elems) || elems[s.press].PressCanceled() {
			s.press = -1
			s.dragging = false
		} else if _, held := elems[s.press].PressedButton(); !held {
			if s.dragging {
				if idx, ok := nearestRect(rects, s.pointerX-s.grab); ok && idx < len(pages) {
					setPage(pages[idx])
					activeIdx = idx
				}
			}
			s.press = -1
			s.dragging = false
		} else {
			px, _, _ := elems[s.press].PointerPosition()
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
				s.x = bar.Jump("gg:pg-x", rects[idx].X)
				s.w = bar.Jump("gg:pg-w", rects[idx].W)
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
			spring = trackSpring
		} else {
			if !s.slideSet || target.X != s.slideX || target.W != s.slideW {
				dist := max(abs32((target.X+target.W/2)-(s.x+s.w/2)), abs32(target.W-s.w))
				s.slide = slideSpring(dist)
				s.slideX, s.slideW = target.X, target.W
				s.slideSet = true
			}
			spring = s.slide
		}

		s.x = bar.AnimateTo("gg:pg-x", target.X, spring)
		s.y = bar.AnimateTo("gg:pg-y", target.Y, spring)
		s.w = bar.AnimateTo("gg:pg-w", target.W, spring)
		s.h = bar.AnimateTo("gg:pg-h", target.H, spring)
		s.started = true
		s.ready = true

		vel := bar.Velocity("gg:pg-x") + bar.Velocity("gg:pg-w")/2
		s.stretch = min(stretchMax, abs32(vel)*stretchFactor)
		s.lead = clamp32(vel*leadFactor, -leadMax, leadMax)
	}

	if c.Preferences().ReduceMotion {
		s.bloom = motion.Bool(s.press >= 0 || s.dragging)
		if s.scale != 1 {
			s.scale = 1
			bar.Scale(1, 1)
		}
	} else {
		bloomTarget := motion.Bool(s.press >= 0 || s.dragging)
		bloomAnim := bloomBackSpring
		if bloomTarget > 0 {
			bloomAnim = bloomSpring
		}
		s.bloom = clamp32(bar.AnimateTo("gg:pg-bloom", bloomTarget, bloomAnim), -0.25, 1.15)

		scaleTarget := float32(1)
		scaleAnim := barBackSpring
		if s.press >= 0 || s.dragging {
			scaleTarget = pressScale
			scaleAnim = barSpring
		}
		s.scale = bar.AnimateTo("gg:pg-scale", scaleTarget, scaleAnim)
		if s.scale != 1 {
			bar.Scale(s.scale, s.scale)
		}
	}

	s.glow, s.glowX, s.glowY = glow.Apply(bar, s.press >= 0)
}

func drawSlider(
	bar ui.Element,
	t theme.Theme,
	cfg config,
	barRadius, pillRadius float32,
	s *sliderState,
	drawSolidBar bool,
	restPaneMat ui.Material,
) {
	// Pass 1 (under page numbers): bar border/rim + at-rest glass slider + pointer glow.
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		if drawSolidBar {
			face.Draw(p, r, barRadius, t.Hairline, ui.Color{}, t.Border, []face.Line{
				{Y: t.Hairline, C: t.Rim},
			}, 1)
		}

		if s.ready && s.w > 0 && s.h > 0 && (cfg.skin == skinSolid || s.bloom <= 0.04) {
			box := sliderBox(r, s)
			rad := sliderRadius(box, s, pillRadius, cfg.pill)
			radii := corner.Uniform(rad)
			b := motion.Clamp01(s.bloom)

			paintRest := func() {
				if cfg.skin == skinSolid {
					// Solid skin keeps its tactile frosted-glass character (no
					// backdrop refraction shader): a semi-translucent lifted body,
					// top dome highlight + bottom bounce light, and a crisp rim.
					p.Shadow(box, rad, 0, 1, 3, 0, t.Contact)
					if b > 0.01 {
						p.Shadow(box, rad, 0, 2+4*b, 6+10*b, -1, t.Shade.Alpha(0.28*b))
					}
					fillAlpha := 1 - 0.52*b
					face.DrawRadii(p, box, radii, t.Hairline,
						t.Control.Alpha(fillAlpha),
						t.Edge,
						[]face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
					if b > 0.01 {
						topSheen, botBounce, rimAlpha := float32(0.32), float32(0.14), float32(0.72)
						if t.Dark {
							topSheen, botBounce, rimAlpha = 0.22, 0.10, 0.48
						}
						corner.Clip(p, box, radii, func() {
							p.FillGradient(box, ui.LinearGradient{
								Angle: 180,
								Stops: []ui.GradientStop{
									{Color: ui.RGB(255, 255, 255).Alpha(topSheen * b), At: 0},
									{Color: ui.RGB(255, 255, 255).Alpha(topSheen * 0.24 * b), At: 0.36},
									{Color: ui.Transparent, At: 0.62},
									{Color: ui.RGB(255, 255, 255).Alpha(botBounce * b), At: 1},
								},
							}, 0)
						})
						corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), t.Rim.Alpha(rimAlpha*b))
					}
				} else if restPaneMat != nil {
					restPaneMat.PaintMaterial(p, box, radii)
				}
			}

			lean := clamp32(-s.lead*1.4, -16, 16)
			if lean != 0 {
				p.Transform(ui.Skewing(lean, 0), box.X+box.W/2, box.Y+box.H/2, paintRest)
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
	// that magnifies and overflows the pagination bar.
	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if cfg.skin == skinSolid || !s.ready || s.w <= 0 || s.h <= 0 || s.bloom <= 0.02 {
			return
		}
		box := sliderBox(r, s)
		rad := sliderRadius(box, s, pillRadius, cfg.pill)
		radii := corner.Uniform(rad)

		b := motion.Clamp01(s.bloom)
		paintLens := func() {
			// Soft elevated drop shadow as the glass lens lifts off the bar.
			p.Shadow(box, rad, 0, 4*b, 14*b, -2, t.Shade.Alpha(0.55*b))

			if p.Preferences().ReduceTransparency {
				face.Draw(p, box, rad, t.Hairline,
					t.Control.Alpha(0.35*b),
					t.Rim.Alpha(0.9*b),
					[]face.Line{{Y: t.Hairline, C: t.Rim.Alpha(b)}}, 1)
				return
			}

			switch cfg.skin {
			case skinLiquid:
				glass.Glass{Style: glass.Clear}.PaintMaterial(p, box, radii)
			default:
				// High-transparency refracting lens so page numbers underneath
				// stay sharp and legible while pressed or dragged.
				liquid.LiftedLens(restPaneMat, b).PaintMaterial(p, box, radii)
			}
			// Crisp specular edge rim so the magnified transparent lens reads clearly
			// even over uniform backdrops.
			rim := ui.RGB(255, 255, 255).Alpha(0.55 * b)
			if t.Dark {
				rim = ui.RGB(255, 255, 255).Alpha(0.38 * b)
			}
			p.Stroke(box, rim, rad, max(t.Hairline, 1))
		}

		lean := clamp32(-s.lead*1.5, -18, 18)
		if lean != 0 {
			p.Transform(ui.Skewing(lean, 0), box.X+box.W/2, box.Y+box.H/2, paintLens)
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
	stretch := 1 + s.stretch
	grow := 2 * paneOverhang * s.bloom
	w := (s.w + grow) * stretch
	h := (s.h + grow) / (1 + 0.65*s.stretch)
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

func slideSpring(distance float32) ui.Animation {
	ms := clamp32(220+distance*0.35, 220, 360)
	return ui.Animation{Spring: ui.SpringOptions{
		Duration: time.Duration(ms) * time.Millisecond,
		Bounce:   0.14,
	}}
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

func materials(cfg config) (bar, restPane ui.Material) {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Interactive: true}, glass.Glass{Style: glass.Regular}
	case skinLens:
		return liquid.Material{
				Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true, Interactive: true,
			}, liquid.Material{
				Style: liquid.Regular, Refraction: 20, Bezel: 12, Specular: true, Nested: true,
			}
	case skinCustom:
		return cfg.face, glass.Glass{Style: glass.Regular}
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
