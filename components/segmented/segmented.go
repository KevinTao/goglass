// Package segmented draws a segmented control — a glass tray with a spring-animated
// capsule that switches between 2–4 mutually exclusive modes or states — for mygo's
// native UI.
//
// Unlike tabs, a segmented control is strictly controlled by value and designed for
// asynchronous or fallible state transitions:
//
//	segmented.New(c, currentIdx, []segmented.Item{
//		{Label: "关闭"},
//		{Label: "系统代理", Tint: green},
//		{Label: "TUN", Tint: purple},
//	},
//		segmented.SM,
//		segmented.Equal(true),
//		segmented.Pending(pendingIdx),
//		segmented.Rejected(rejectSeq),
//		segmented.Liquid(true),
//		segmented.Name("接管方式"),
//		segmented.OnSelect(func(i int) {
//			// Start async switch without mutating currentIdx directly.
//		}),
//	)
//
// Clicking or pressing Enter/Space never mutates selected; it only invokes OnSelect.
// While Pending(index) is non-negative, the capsule springs to the target segment as
// a preview with a soft breathing glow and miniature spinner. When the backend commits
// selected, the capsule settles smoothly; if Pending returns to -1 without selected
// advancing, the capsule springs back to the true selected segment. Incrementing
// Rejected(seq) triggers a brief ~220ms horizontal shake and destructive red edge flash.
//
// Each Item may set a semantic Tint color; the sliding glass capsule smoothly
// cross-fades its liquid glass tint and luminous rim to match the active segment.
//
// Assistive technology sees a RoleRadioGroup containing RoleRadio items inside a
// single horizontal FocusGroup tab stop.
package segmented

import (
	"math"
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

// Size selects a segmented control's height, typography and padding.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
)

// Sizes lists the sizes of a segmented control.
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

// apply makes a Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

// Item is one segment option in a segmented control.
type Item struct {
	// Label is what the segment shows and what screen readers call it.
	Label string
	// Name is what screen readers call a segment shown as an icon alone.
	Name string
	// Leading is an optional icon shown before the label.
	Leading *ui.SVG
	// Badge is an optional short status or count pill shown beside the label.
	Badge string
	// Tint is an optional semantic color for this segment's active glass capsule
	// and luminous edge. A zero value (or ui.Transparent) uses neutral glass.
	Tint ui.Color
	// Disabled leaves the segment out of pointer and keyboard interaction at
	// half opacity.
	Disabled bool
}

// Labels creates items from label strings alone.
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return items
}

// Option configures a segmented control before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the control as the stylesheet's muted tray with a solid glass
// capsule lying in it. The control is frosted glass by default; Solid(false)
// returns it to the default.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		} else {
			cfg.skin = skinFrost
		}
	})
}

// Liquid draws the bar and its capsule with mygo's clear glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinFrost
		}
	})
}

// Lens draws the bar and its capsule with goglass's Liquid Glass optics.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinFrost
		}
	})
}

// Face builds the two materials a glass segmented control is drawn with: the
// bar's and the sliding capsule's, given the current animated segment tint.
type Face func(t theme.Theme, tint ui.Color) (bar, pane ui.Material)

// LiquidWith draws the bar and its capsule with caller-provided materials.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// Equal distributes segments evenly across the control's width.
func Equal(equal bool) Option {
	return optionFunc(func(cfg *config) { cfg.equal = equal })
}

// Disabled disables the entire segmented control.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Pending marks an asynchronous switch in flight toward index. Pass -1 (the
// default) when idle. While Pending >= 0, the capsule glides to the target
// segment as a preview with a soft breathing glow and miniature spinner, and
// springs back to selected if Pending returns to -1 without selected changing.
func Pending(index int) Option {
	return optionFunc(func(cfg *config) { cfg.pending = index })
}

// Rejected triggers a brief horizontal shake (~220ms) and destructive red rim
// flash whenever seq changes to a new positive value (for example, incrementing
// a counter when an asynchronous switch fails). Pass 0 while idle.
func Rejected(seq int) Option {
	return optionFunc(func(cfg *config) { cfg.rejected = seq })
}

// Name sets the accessible name of the radio group ("Options" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OnSelect runs fn with the requested segment index when the user clicks,
// drags to, or activates a segment with the keyboard. New never mutates
// selected directly.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

type skin int

const (
	// skinFrost is the default: a frosted bar of mygo's glass with a clear
	// glass capsule on it.
	skinFrost skin = iota
	skinSolid
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size     Size
	name     string
	skin     skin
	face     Face
	equal    bool
	disabled bool
	pill     bool
	pillSet  bool
	pending  int
	rejected int
	onSelect func(int)
}

func (cfg config) isCapsule() bool {
	if cfg.pillSet {
		return cfg.pill
	}
	return cfg.skin != skinSolid
}

// Pill controls whether the control and its sliding thumb are rounded into
// capsules (true) or rounded rectangles (false). When omitted, glass skins use
// capsules and Solid uses rounded rectangles.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.pill = pill
		cfg.pillSet = true
	})
}

// Segmented is a built segmented control. It embeds ui.Element so layout and
// styling methods apply directly.
type Segmented struct {
	ui.Element
	cfg      config
	selected int
	pending  int
}

// Selected returns the controlled selected index passed to New.
func (s Segmented) Selected() int { return s.selected }

// Pending returns the pending index passed to New (-1 when idle).
func (s Segmented) Pending() int { return s.pending }

type metrics struct {
	bar, tab, pad, radius, tabRadius, padX, gap, font, icon float32
}

func metricsFor(s Size, t theme.Theme, capsule bool) metrics {
	m := metrics{bar: 32, tab: 26, pad: 3, padX: 10, gap: 6, font: 14, icon: 15}
	switch s {
	case SM:
		m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 28, 22, 8, 4, 12.8, 13
	case LG:
		m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 36, 30, 12, 6, 14, 16
	}
	if capsule {
		m.radius, m.tabRadius = m.bar/2, m.tab/2
	} else {
		m.radius, m.tabRadius = t.Radius, t.ControlRadius
	}
	return m
}

const (
	transition          = 150 * time.Millisecond
	pressScale          = 1.03
	pressHold           = 140 * time.Millisecond
	bloomDelay          = 40 * time.Millisecond
	paneOverhang        = 9
	stretchMax          = 0.38
	stretchFactor       = 0.0007
	leadFactor          = 0.008
	leadMax             = 6
	breathPeriod        = 1400 * time.Millisecond
	rejectShakeDuration = 220 * time.Millisecond
	rejectFlashDuration = 340 * time.Millisecond
	rejectShakeAmp      = 5.0
)

var (
	trackSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond}}
	barSpring       = ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond}}
	barBackSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}
	bloomSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 150 * time.Millisecond, Bounce: 0.10}}
	bloomBackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.42}}
)

func slideSpring(distance float32) ui.Animation {
	ms := 220 + 0.5*clamp(distance, 0, 320)
	return ui.Animation{Spring: ui.SpringOptions{Duration: time.Duration(ms * float32(time.Millisecond))}}
}

// New builds a controlled segmented control from items, where selected is the
// committed active index passed by value. Use c.Key(id) before construction
// when the control needs a stable identity across frames.
func New(c *ui.Context, selected int, items []Item, opts ...Option) Segmented {
	cfg := config{size: MD, name: "Options", pending: -1}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	pending := cfg.pending
	if pending < 0 || pending >= len(items) {
		pending = -1
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size, t, cfg.isCapsule())

	list := ui.Row(c).
		Shrink(0).
		Height(m.bar).
		Padding(m.pad).
		Radius(m.radius).
		AlignItems(ui.Center).
		FocusGroup(ui.Horizontal).
		FocusRing(false).
		TransformOrigin(0.5, 0.5).
		Clip()
	if !list.Valid() {
		return Segmented{Element: list, cfg: cfg, selected: selected, pending: pending}
	}
	list.Role(ui.RoleRadioGroup).Label(cfg.name)

	s := ui.Local(list, "gg:seg", func() state {
		return state{press: -1, scale: 1, focusIdx: -1}
	})
	if s == nil {
		return Segmented{Element: list, cfg: cfg, selected: selected, pending: pending}
	}

	// Determine the visual target segment for semantic tint animation.
	visualIdx := selected
	if pending >= 0 {
		visualIdx = pending
	}
	var targetTint ui.Color
	if visualIdx >= 0 && visualIdx < len(items) && items[visualIdx].Tint.A > 0 {
		targetTint = items[visualIdx].Tint
	}
	tintAnim := ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	s.tint = list.AnimateColor("gg:seg-tint", targetTint, tintAnim)

	bar, pane := materials(t, cfg, s.tint)
	if bar != nil {
		list.Material(bar)
	} else {
		list.Background(t.Muted).
			InsetShadow(0, 1, 2, 0, t.WellShade).
			InsetShadow(0, -t.Hairline, 0, 0, t.WellRim)
	}

	if cap(s.disabled) < len(items) {
		s.disabled = make([]bool, len(items))
	}
	s.disabled = s.disabled[:len(items)]
	for i, item := range items {
		s.disabled[i] = cfg.disabled || item.Disabled
	}

	// Detect rejected trigger (one-shot on seq change to a positive value).
	now := c.Now()
	if cfg.rejected > 0 && cfg.rejected != s.lastReject {
		s.rejectAt = now
		s.rejectActive = true
	}
	s.lastReject = cfg.rejected

	elems := make([]ui.Element, 0, len(items))
	clickedIdx := -1
	list.Children(func() {
		for i, item := range items {
			disabled := s.disabled[i]
			seg := ui.ButtonBase(c).
				Height(m.tab).
				Padding(0, m.padX).
				Radius(m.tabRadius).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Gap(m.gap).
				FocusRing(false).
				Cursor(ui.CursorPointer)
			seg.Role(ui.RoleRadio).Checked(i == selected)
			if cfg.equal {
				seg.Grow(1)
			}
			if disabled {
				seg.Disabled(true)
			}
			switch {
			case item.Label != "":
				seg.Label(item.Label)
			case item.Name != "":
				seg.Label(item.Name)
			}

			isPending := i == pending
			seg.Busy(isPending)
			seg.Children(func() {
				if isPending {
					spinSize := max(m.icon-1, 11)
					motion.BusyIndicator(c).Size(spinSize, spinSize).AccessHidden(true)
				} else if item.Leading != nil {
					ui.Icon(c, item.Leading).Size(m.icon, m.icon)
				}
				if item.Label != "" {
					ui.Text(c, item.Label).FontSize(m.font).FontWeight(500).SingleLine()
				}
				if item.Badge != "" {
					ui.Box(c).Padding(1, 5).Radius(999).Background(t.Secondary).
						AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, item.Badge).FontSize(max(m.font-3, 10)).FontWeight(600).SingleLine()
					})
				}
			})

			if seg.Clicked() && !disabled {
				clickedIdx = i
			}
			elems = append(elems, seg)
		}
	})

	// Text color follows active selection, pending preview, and hover.
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true}
	for i, seg := range elems {
		color := theme.Solid(t.Foreground, 60)
		if i == selected || i == pending || (seg.Hovered() && !s.disabled[i]) {
			color = t.Foreground
		}
		seg.TextColor(seg.AnimateColor("gg:text", color, a))
	}

	b := &Segmented{Element: list, cfg: cfg, selected: selected, pending: pending}
	dragChosen, dragFired := b.paint(c, t, m, s, elems, pane, now)

	if b.cfg.skin != skinSolid && pane != nil && s.ready && s.w > 0 && s.h > 0 && s.bloom > 0.004 {
		b.paintLiftedLens(c, list, t, m, s, pane)
	}

	// Emit OnSelect without mutating selected.
	chosen := -1
	if dragFired {
		chosen = dragChosen
	} else if clickedIdx >= 0 {
		chosen = clickedIdx
	}
	if chosen >= 0 && chosen < len(items) && !s.disabled[chosen] {
		// Suppress redundant clicks on the already-active item when idle, or on
		// the currently pending target.
		redundant := (pending < 0 && chosen == selected) || (pending >= 0 && chosen == pending)
		if !redundant {
			list.SetChanged()
			if cfg.onSelect != nil {
				cfg.onSelect(chosen)
			}
		}
	}

	return *b
}

func (b *Segmented) paintLiftedLens(c *ui.Context, list ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) {
	lb := list.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return
	}
	wx0, wy0 := list.LocalToWindow(0, 0)
	wx1, wy1 := list.LocalToWindow(lb.W, lb.H)
	winW, winH := wx1-wx0, wy1-wy0
	if winW <= 0 || winH <= 0 {
		return
	}
	sx, sy := winW/lb.W, winH/lb.H
	localBox := paneBox(ui.Rect{W: lb.W, H: lb.H}, s)
	box := ui.Rect{
		X: wx0 + localBox.X*sx,
		Y: wy0 + localBox.Y*sy,
		W: localBox.W * sx,
		H: localBox.H * sy,
	}
	radii := paneRadii(box, ui.Rect{X: wx0, Y: wy0, W: winW, H: winH}, m, s, b.cfg.isCapsule(), min(sx, sy))
	shadowRadius := max(radii[0], radii[1], radii[2], radii[3])
	lean := clamp(-s.lead*1.5, -18, 18)

	_, isLiquid := pane.(liquid.Material)
	bloom := clamp(s.bloom, 0, 1)
	base := pane
	if base == nil {
		base = liquid.Material{Style: liquid.Clear, Specular: true, Tint: paneGlassTint(t, s.tint)}
	}
	lm := liquid.LiftedLens(base, bloom)

	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Left(0).Top(0).Fill().PassThrough().Draw(func(p *ui.Painter, _ ui.Rect) {
			if !isLiquid && !p.Accelerated() {
				return
			}
			paint := func() {
				p.Shadow(box, shadowRadius, 0, 4*bloom, 12*bloom, -2, t.Shade.Alpha(0.32*bloom))
				lm.PaintMaterial(p, box, radii)
			}
			if lean != 0 {
				p.Transform(ui.Skewing(lean, 0), box.X+box.W/2, box.Y+box.H/2, paint)
			} else {
				paint()
			}
		})
	})
}

func paneGlassTint(t theme.Theme, tint ui.Color) ui.Color {
	if tint.A == 0 {
		return ui.Transparent
	}
	a := float32(0.24)
	if t.Dark {
		a = 0.32
	}
	return tint.Alpha(a * float32(tint.A) / 255)
}

func materials(t theme.Theme, cfg config, tint ui.Color) (ui.Material, ui.Material) {
	gt := paneGlassTint(t, tint)
	switch cfg.skin {
	case skinFrost:
		return glass.Glass{Style: glass.Regular, Interactive: true}, glass.Glass{Style: glass.Regular, Tint: gt}
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Interactive: true}, glass.Glass{Style: glass.Regular, Tint: gt}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Tint: gt, Refraction: 22, Bezel: 14, Specular: true, Nested: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t, tint)
		}
	}
	return nil, nil
}

type state struct {
	ready    bool
	started  bool
	x, y     float32
	w, h     float32
	rects    []ui.Rect
	disabled []bool

	focus    float32
	focusIdx int

	dragging bool
	press    int
	startX   float32
	pointerX float32
	grab     float32

	stretch float32
	lead    float32

	slideX, slideW float32
	slide          ui.Animation
	slideSet       bool

	scale        float32
	bloom        float32
	bloomAt      time.Time
	glow         float32
	glowX, glowY float32
	tint         ui.Color

	pressUntil  time.Time
	lastTarget  int
	targetKnown bool

	lastReject   int
	rejectAt     time.Time
	rejectActive bool
	rejectFlash  float32
}

func (b *Segmented) paint(c *ui.Context, t theme.Theme, m metrics, s *state, elems []ui.Element, pane ui.Material, now time.Time) (dragChosen int, dragFired bool) {
	list := b.Element

	rects := make([]ui.Rect, len(elems))
	ready := len(elems) > 0
	for i := range elems {
		r, ok := localBounds(elems[i], list)
		if !ok {
			ready = false
		}
		rects[i] = r
	}

	if ready {
		s.rects = rects
		dragChosen, dragFired = b.track(c, s, elems, rects, now)
		s.ready = true
	}

	reduceMotion := c.Preferences().ReduceMotion
	if reduceMotion {
		if s.scale != 1 {
			s.scale = 1
			list.Scale(1, 1)
		}
		s.bloom = 0
	} else {
		target := float32(1)
		scaleAnim := barBackSpring
		if s.press >= 0 || s.dragging || now.Before(s.pressUntil) {
			target = pressScale
			scaleAnim = barSpring
		}
		s.scale = list.AnimateTo("gg:seg-scale", target, scaleAnim)
		list.Scale(s.scale, s.scale)

		bloom := float32(0)
		bloomAnim := bloomBackSpring
		if s.press >= 0 && !now.Before(s.bloomAt) {
			bloom = 1
			bloomAnim = bloomSpring
		}
		s.bloom = clamp(list.AnimateTo("gg:seg-bloom", bloom, bloomAnim), -0.25, 1.15)
	}

	// Horizontal shake + destructive red edge flash on rejection.
	s.rejectFlash = 0
	if s.rejectActive {
		elapsed := now.Sub(s.rejectAt)
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed < rejectFlashDuration {
			if !reduceMotion && elapsed < rejectShakeDuration {
				u := float64(elapsed) / float64(rejectShakeDuration)
				shakeX := float32(math.Sin(u*2.5*2*math.Pi) * (1 - u) * rejectShakeAmp)
				list.Translate(shakeX, 0)
			}
			// Quick ramp up over 40ms, then smooth ease-out decay.
			if elapsed < 40*time.Millisecond {
				s.rejectFlash = float32(elapsed) / float32(40*time.Millisecond)
			} else {
				rem := float32(rejectFlashDuration-elapsed) / float32(rejectFlashDuration-40*time.Millisecond)
				s.rejectFlash = rem * rem
			}
			c.After(16 * time.Millisecond)
		} else {
			s.rejectActive = false
		}
	}

	s.glow, s.glowX, s.glowY = glow.Apply(list, s.press >= 0)

	s.focusIdx = -1
	for i := range elems {
		if elems[i].FocusVisible() {
			s.focusIdx = i
		}
	}
	s.focus = list.AnimateTo("gg:focus", boolFloat(s.focusIdx >= 0),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})

	pendingActive := b.pending >= 0
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		b.draw(p, r, t, m, s, pane, pendingActive)
	})
	if s.rejectFlash > 0.004 {
		flash := s.rejectFlash
		list.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, t.Destructive.Alpha(0.85*flash), m.radius, 1.5)
		})
	}
	return dragChosen, dragFired
}

func (b *Segmented) track(c *ui.Context, s *state, elems []ui.Element, rects []ui.Rect, now time.Time) (dragChosen int, dragFired bool) {
	dragChosen = -1
	pulse := func() {
		if until := now.Add(pressHold); s.pressUntil.Before(until) {
			s.pressUntil = until
			c.After(pressHold)
		}
	}

	pressed := -1
	for i := range elems {
		if button, held := elems[i].PressedButton(); held && button == 0 {
			pressed = i
		}
	}

	activeIdx := b.selected
	if b.pending >= 0 {
		activeIdx = b.pending
	}

	if s.press < 0 {
		if pressed >= 0 {
			s.press = pressed
			pulse()
			s.bloomAt = now.Add(bloomDelay)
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
	} else if s.press >= len(elems) {
		s.press = -1
		s.dragging = false
	} else if elems[s.press].PressCanceled() {
		s.press = -1
		s.dragging = false
	} else if _, held := elems[s.press].PressedButton(); !held {
		if s.dragging {
			if i, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
				dragChosen = i
				dragFired = true
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
	} else {
		px, _, _ := elems[s.press].PointerPosition()
		s.pointerX = rects[s.press].X + px
		if !s.dragging && abs(s.pointerX-s.startX) > 4 {
			s.dragging = true
		}
	}

	var spring ui.Animation
	i := activeIdx
	if i < 0 || i >= len(rects) {
		i = 0
	}
	if s.press >= 0 && !s.dragging {
		if !s.started {
			s.x = b.Element.Jump("gg:seg-x", rects[i].X)
			s.w = b.Element.Jump("gg:seg-w", rects[i].W)
		}
		i = s.press
	}
	target := rects[i]
	if s.dragging {
		if n, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
			target = rects[n]
		}
		if len(rects) > 0 {
			center := clamp(s.pointerX-s.grab,
				rects[0].X+target.W/2,
				rects[len(rects)-1].X+rects[len(rects)-1].W-target.W/2)
			target.X = center - target.W/2
		}
		s.slideSet = false
		spring = trackSpring
	} else {
		if !s.slideSet || target.X != s.slideX || target.W != s.slideW {
			distance := max(abs((target.X+target.W/2)-(s.x+s.w/2)), abs(target.W-s.w))
			s.slide = slideSpring(distance)
			s.slideX, s.slideW = target.X, target.W
			s.slideSet = true
		}
		spring = s.slide
	}

	s.x = b.Element.AnimateTo("gg:seg-x", target.X, spring)
	s.y = b.Element.AnimateTo("gg:seg-y", target.Y, spring)
	s.w = b.Element.AnimateTo("gg:seg-w", target.W, spring)
	s.h = b.Element.AnimateTo("gg:seg-h", target.H, spring)

	s.started = true
	velocity := b.Element.Velocity("gg:seg-x") + b.Element.Velocity("gg:seg-w")/2
	s.stretch = min(stretchMax, abs(velocity)*stretchFactor)
	s.lead = clamp(velocity*leadFactor, -leadMax, leadMax)
	if !s.targetKnown {
		s.lastTarget, s.targetKnown = activeIdx, true
	} else if activeIdx != s.lastTarget {
		s.lastTarget = activeIdx
		pulse()
	}
	return dragChosen, dragFired
}

func paneBox(r ui.Rect, s *state) ui.Rect {
	stretch := 1 + s.stretch
	grow := 2 * paneOverhang * s.bloom
	w := (s.w + grow) * stretch
	h := (s.h + grow) / (1 + 0.65*s.stretch)
	center := s.x + s.w/2
	if n := len(s.rects); n > 0 {
		first, last := s.rects[0], s.rects[n-1]
		center = clamp(center, first.X+first.W/2, last.X+last.W/2)
	}
	box := ui.Rect{
		X: r.X + center - w/2,
		Y: r.Y + s.y + s.h/2 - h/2,
		W: w,
		H: h,
	}
	if s.press < 0 && r.W > 0 {
		if w > r.W {
			w = r.W
			box.W = w
		}
		box.X = clamp(box.X, r.X, r.X+r.W-w)
	}
	return box
}

func paneRadii(box, container ui.Rect, m metrics, s *state, capsule bool, scale float32) [4]float32 {
	inner := ui.Rect{X: box.X - container.X, Y: box.Y - container.Y, W: box.W, H: box.H}
	var own [4]float32
	if capsule || m.tabRadius >= m.tab/2-0.5 {
		own = corner.Capsule(box.W, box.H)
	} else {
		grow := max(float32(0), (box.H-s.h*scale)/2)
		own = corner.Uniform(min(m.tabRadius*scale+grow, min(box.W, box.H)/2))
	}
	return corner.ConcentricRadii(inner, container.W, container.H, corner.Uniform(m.radius*scale), own)
}

func (b *Segmented) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, pane ui.Material, pendingActive bool) {
	if !s.ready || s.w <= 0 || s.h <= 0 {
		return
	}
	box := paneBox(r, s)
	radii := paneRadii(box, r, m, s, b.cfg.isCapsule(), 1)
	shadowRadius := max(radii[0], radii[1], radii[2], radii[3])

	ta := float32(s.tint.A) / 255
	breath := float32(0)
	if pendingActive {
		if p.Preferences().ReduceMotion {
			breath = 0.55
		} else {
			phase := float64(p.Now().UnixNano()%int64(breathPeriod)) / float64(breathPeriod)
			breath = 0.25 + 0.75*float32(0.5+0.5*math.Sin(phase*2*math.Pi))
			p.AnimationFrame()
		}
	}

	_, isLiquid := pane.(liquid.Material)
	lifted := b.cfg.skin != skinSolid && (isLiquid || p.Accelerated()) && s.bloom > 0.004
	if !lifted {
		paint := func() {
			switch b.cfg.skin {
			case skinSolid:
				fill := t.Control
				edge := t.Edge
				rim := t.ControlRim
				if ta > 0.004 {
					mixAmt := float32(0.22)
					if t.Dark {
						mixAmt = 0.30
					}
					fill = fill.MixOklab(s.tint, mixAmt*ta)
					edge = edge.MixOklab(s.tint.Alpha(0.62), ta)
					rim = rim.MixOklab(s.tint.Alpha(0.80), 0.45*ta)
					p.Shadow(box, shadowRadius, 0, 1, 5, 0, s.tint.Alpha(0.22*ta))
				}
				bloom := clamp(s.bloom, 0, 1)
				// Solid skin keeps its tactile frosted-glass character (no
				// backdrop refraction shader): a semi-translucent lifted body,
				// top dome highlight + bottom bounce light, and a crisp rim.
				fill = fill.Alpha(1 - 0.52*bloom)
				p.Shadow(box, shadowRadius, 0, 1, 2, 0, t.Contact)
				if bloom > 0.01 {
					p.Shadow(box, shadowRadius, 0, 2+4*bloom, 6+10*bloom, -1, t.Shade.Alpha(0.28*bloom))
				}
				face.DrawRadii(p, box, radii, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: rim}}, 1)
				if bloom > 0.01 {
					topSheen, botBounce, rimAlpha := float32(0.32), float32(0.14), float32(0.72)
					if t.Dark {
						topSheen, botBounce, rimAlpha = 0.22, 0.10, 0.48
					}
					corner.Clip(p, box, radii, func() {
						p.FillGradient(box, ui.LinearGradient{
							Angle: 180,
							Stops: []ui.GradientStop{
								{Color: ui.RGB(255, 255, 255).Alpha(topSheen * bloom), At: 0},
								{Color: ui.RGB(255, 255, 255).Alpha(topSheen * 0.24 * bloom), At: 0.36},
								{Color: ui.Transparent, At: 0.62},
								{Color: ui.RGB(255, 255, 255).Alpha(botBounce * bloom), At: 1},
							},
						}, 0)
					})
					specRim := t.Rim.Alpha(rimAlpha * bloom)
					if ta > 0.004 {
						specRim = specRim.MixOklab(s.tint.Alpha(0.70*bloom), 0.45*ta)
					}
					corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), specRim)
				}
			default:
				if pane != nil {
					pane.PaintMaterial(p, box, radii)
				}
				if ta > 0.004 {
					// Soft liquid glass tint wash and luminous colored rim.
					washAlpha := float32(0.12)
					rimAlpha := float32(0.42)
					if t.Dark {
						washAlpha = 0.16
						rimAlpha = 0.52
					}
					p.FillRadii(box, radii, s.tint.Alpha(washAlpha*ta))
					p.Stroke(box, s.tint.Alpha(rimAlpha*ta), shadowRadius, 1)
				}
			}

			// Pending breathing micro-glow on the preview capsule.
			if breath > 0.004 {
				glowColor := t.Foreground
				if ta > 0.004 {
					glowColor = s.tint
				} else if t.Dark {
					glowColor = ui.RGB(255, 255, 255)
				}
				p.FillRadii(box, radii, glowColor.Alpha(0.08*breath))
				p.Stroke(box, glowColor.Alpha(0.32*breath), shadowRadius, 1)
			}
		}
		lean := clamp(-s.lead*1.5, -18, 18)
		if lean != 0 {
			p.Transform(ui.Skewing(lean, 0), box.X+box.W/2, box.Y+box.H/2, paint)
		} else {
			paint()
		}
	}

	if lit := (s.scale - 1) / (pressScale - 1); lit > 0.01 {
		lit = min(lit, 1)
		p.Fill(r, ui.RGB(255, 255, 255).Alpha(0.03*lit), m.radius)
		a := float32(0.07)
		if t.Dark {
			a = 0.06
		}
		p.FillGradient(r, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: ui.RGB(255, 255, 255).Alpha(a * lit), At: 0},
				{Color: ui.RGB(255, 255, 255).Alpha(a * 0.35 * lit), At: 0.45},
				{Color: ui.Transparent, At: 0.75},
			},
		}, m.radius)
	}

	if s.glow > 0.004 {
		glow.Draw(p, r, m.radius, r.X+s.glowX, r.Y+s.glowY, s.glow, t.Dark)
	}

	if s.rejectFlash > 0.004 {
		p.Fill(r, t.Destructive.Alpha(0.10*s.rejectFlash), m.radius)
	}

	if s.focus <= 0.01 || s.focusIdx < 0 || s.focusIdx >= len(s.rects) {
		return
	}
	fr := s.rects[s.focusIdx]
	fbox := ui.Rect{X: r.X + fr.X, Y: r.Y + fr.Y, W: fr.W, H: fr.H}
	if b.cfg.skin == skinSolid {
		off, width := float32(1), float32(2)
		p.Stroke(ui.Rect{X: fbox.X - off - width, Y: fbox.Y - off - width,
			W: fbox.W + 2*(off+width), H: fbox.H + 2*(off+width)},
			t.FocusLine.Alpha(s.focus), m.tabRadius+off+width, width)
		p.Stroke(ui.Rect{X: fbox.X - off, Y: fbox.Y - off, W: fbox.W + 2*off, H: fbox.H + 2*off},
			t.Background.Alpha(s.focus), m.tabRadius+off, off)
		return
	}
	p.Fill(fbox, t.Foreground.Alpha(0.08*s.focus), m.tabRadius)
}

func localBounds(e, of ui.Element) (ui.Rect, bool) {
	b, o := e.LayoutBounds(), of.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || o.W <= 0 || o.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - o.X, Y: b.Y - o.Y, W: b.W, H: b.H}, true
}

func nearest(rects []ui.Rect, disabled []bool, x float32) (int, bool) {
	best, found := -1, false
	distance := float32(0)
	for i, r := range rects {
		if r.W <= 0 || i < len(disabled) && disabled[i] {
			continue
		}
		d := abs(r.X + r.W/2 - x)
		if !found || d < distance {
			best, distance, found = i, d, true
		}
	}
	return best, found
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
