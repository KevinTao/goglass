// Package segmented draws a segmented control — a glass tray with a spring-animated
// capsule that switches between 2–4 mutually exclusive modes or states — for mygo's
// native UI.
//
// Unlike tabs, a segmented control is controlled by the application and designed for
// asynchronous or fallible state transitions:
//
//	currentIdx := ui.NewSignal(0)
//	pendingIdx := ui.NewSignal(-1)
//	rejectSeq := ui.NewSignal(0)
//	segmented.New(currentIdx, []segmented.Item{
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
// The moving capsule highlights the content it covers during
// a drag. The checked state still follows the application's selection.
// Clicking or pressing Enter/Space never mutates selected; it only invokes OnSelect.
// While Pending(index) is non-negative, the capsule springs to the target segment as
// a preview with a soft breathing glow and miniature spinner. When the backend commits
// selected, the capsule settles smoothly; if Pending returns to -1 without selected
// advancing, the capsule springs back to the true selected segment. Incrementing
// Rejected(seq) triggers a brief ~220ms horizontal shake and destructive red edge flash.
//
// The frosted tray, Liquid and Lens default to a flat fill beneath the
// selected label. Item.Tint follows the selected or pending segment. Only
// a raised capsule refracts the labels beneath it.
//
// Assistive technology sees a RoleRadioGroup containing RoleRadio items inside a
// single horizontal FocusGroup tab stop.
package segmented

import (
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
	// LabelFunc optionally supplies a reactive label that updates in place
	// without rebuilding the control or interrupting its slide spring. When
	// non-nil, it takes precedence over Label.
	LabelFunc func() string
	// Name is what screen readers call a segment shown as an icon alone.
	Name string
	// Leading is an optional icon shown before the label.
	Leading *ui.SVG
	// LeadingIcon is a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
	// before the label. When set it takes precedence over Leading.
	LeadingIcon icon.Spec
	// Badge is an optional short status or count pill shown beside the label.
	Badge string
	// BadgeFunc optionally supplies a reactive badge string that updates in
	// place without rebuilding the control or interrupting its slide spring.
	// When non-nil, it takes precedence over Badge.
	BadgeFunc func() string
	// Tint colors this segment's selection. An unset or transparent tint
	// keeps the neutral fill.
	Tint sty.Color
	// Disabled leaves the segment out of pointer and keyboard interaction at
	// half opacity.
	Disabled bool
	// DisabledFunc optionally supplies a reactive disabled state that updates
	// in place. When non-nil, it takes precedence over Disabled.
	DisabledFunc func() bool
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
// returns it to the default. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
	})
}

// Liquid draws a clear mygo glass tray with a flat resting selection.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLiquid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinDefault)
	})
}

// Lens uses Liquid Glass optics for the tray and the raised capsule.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinDefault)
	})
}

// HighlightMode is shared with the other navigation controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws a borderless fill beneath the selected label.
	Flat = theme.HighlightFlat
	// Glass draws a glass pane beneath the selected label.
	Glass = theme.HighlightGlass
)

// Highlight sets the resting selection independently of the tray and press
// animation. Built-in glass trays default to Flat. Omit Highlight to keep
// the original Solid or LiquidWith treatment. A signal changes it in place.
//
//	segmented.Highlight(segmented.Glass)
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
}

// Skin selects the segmented control's surface material family (Default/Frosted,
// Solid, Liquid, or Lens) and updates it in place without rebuilding the bar or
// interrupting slide animations when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinFrost
		cfg.skinFunc = read
	})
}

// Face builds the two materials a glass segmented control is drawn with: the
// bar's and the sliding capsule's, given the current animated segment tint.
type Face func(t theme.Theme, tint sty.Color) (bar, pane ui.Material)

// LiquidWith draws the bar and its capsule with caller-provided materials.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Equal distributes segments evenly across the control's width.
func Equal(equal bool) Option {
	return optionFunc(func(cfg *config) { cfg.equal = equal })
}

// Disabled disables the entire segmented control. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	read := values.Bool(disabled)
	return optionFunc(func(cfg *config) { cfg.disabled = read })
}

type indexValue interface{ int | *ui.Signal[int] }

func readIndex[V indexValue](v V) func() int {
	if sig, ok := any(v).(*ui.Signal[int]); ok {
		return sig.Get
	}
	n := any(v).(int)
	return func() int { return n }
}

// Pending marks an asynchronous switch in flight toward index. Pass -1 (the
// default) when idle. While Pending >= 0, the capsule glides to the target
// segment as a preview with a soft breathing glow and miniature spinner, and
// springs back to selected if Pending returns to -1 without selected changing.
func Pending[V indexValue](index V) Option {
	return optionFunc(func(cfg *config) { cfg.pending = readIndex(index) })
}

// Rejected triggers a brief horizontal shake (~220ms) and destructive red rim
// flash whenever seq changes to a new positive value (for example, incrementing
// a counter when an asynchronous switch fails). Pass 0 while idle.
func Rejected[V indexValue](seq V) Option {
	return optionFunc(func(cfg *config) { cfg.rejected = readIndex(seq) })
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
	// skinFrost is the default frosted tray.
	skinFrost skin = iota
	skinSolid
	skinLiquid
	skinLens
	skinCustom
)

// Feedback configures the segmented control's hover and decorative accent intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy         face.SurfacePolicy
	size           Size
	name           string
	skin           skin
	skinFunc       func() theme.Skin
	highlight      func() theme.HighlightMode
	face           Face
	equal          bool
	disabled       func() bool
	pill           bool
	pillSet        bool
	pending        func() int
	rejected       func() int
	feedbackSource feedback.Source
	onSelect       func(int)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	return cfg.requestedSkin()
}

// Keep the configured corner geometry while only the paint policy changes.
func (cfg config) requestedSkin() skin {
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
			return skinFrost
		}
	}
	return cfg.skin
}

func (cfg config) isDisabled() bool {
	if cfg.disabled != nil {
		return cfg.disabled()
	}
	return false
}

func (cfg config) isCapsule() bool {
	if cfg.pillSet {
		return cfg.pill
	}
	return cfg.requestedSkin() != skinSolid
}

func itemLabel(it Item) func() string {
	if it.LabelFunc != nil {
		return it.LabelFunc
	}
	s := it.Label
	return func() string { return s }
}

func itemBadge(it Item) func() string {
	if it.BadgeFunc != nil {
		return it.BadgeFunc
	}
	s := it.Badge
	return func() string { return s }
}

func itemDisabled(it Item) func() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc
	}
	d := it.Disabled
	return func() bool { return d }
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
	pane *state
	ui.Element
	cfg      config
	selected *ui.Signal[int]
	pending  func() int
}

// Selected returns the controlled selected index passed to New.
func (s Segmented) Selected() int {
	if s.selected == nil {
		return -1
	}
	return s.selected.Get()
}

// Pending returns the pending index passed to New (-1 when idle).
func (s Segmented) Pending() int {
	if s.pending == nil {
		return -1
	}
	return s.pending()
}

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
	breathPeriod        = 1400 * time.Millisecond
	rejectShakeDuration = 220 * time.Millisecond
	rejectFlashDuration = 340 * time.Millisecond
	rejectShakeAmp      = 5.0
)

// New builds a controlled segmented control from items, where selected is the
// signal holding the committed active index.
func New(selected *ui.Signal[int], items []Item, opts ...Option) Segmented {
	c := ui.Current()
	cfg := config{size: MD, name: "Options", pending: func() int { return -1 }, rejected: func() int { return 0 }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	pending := func() int {
		i := cfg.pending()
		if i >= 0 && i < len(items) {
			return i
		}
		return -1
	}
	if selected == nil {
		selected = ui.NewSignal(-1)
	}
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size, ui.Untrack(readTheme), ui.Untrack(cfg.isCapsule))

	list := ui.Row().Style(sty.Shrink(0), sty.Height(m.bar), sty.Padding(m.pad), sty.Radius(func() float32 { return metricsFor(cfg.size, readTheme(), cfg.isCapsule()).radius }), sty.Align(sty.Center)).
		FocusGroup(ui.Horizontal).
		FocusRing(false).Style(sty.Origin(0.5, 0.5), sty.Overflow(sty.Clip))
	if !list.Valid() {
		return Segmented{Element: list, cfg: cfg, selected: selected, pending: pending}
	}
	list.Role(ui.RoleRadioGroup).Label(cfg.name)

	s := &state{motion: lifted.NewPane(), press: -1, focusIdx: -1}
	// Determine the visual target segment for semantic tint animation.
	tint := ui.AnimateColorTo(func() sty.Color {
		idx := selected.Get()
		if i := pending(); i >= 0 {
			idx = i
		}
		if idx >= 0 && idx < len(items) {
			return items[idx].Tint
		}
		return sty.Color{}
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	s.tint = tint.Peek()
	curSkin := ui.Untrack(cfg.resolveSkin)
	t0 := ui.Untrack(readTheme)
	bar, pane := materialsFor(t0, curSkin, cfg.face, s.tint)
	bar = liquid.PreserveInteraction(bar, nil)
	solidPane := func(t theme.Theme, sk skin) ui.Material {
		if sk == skinSolid {
			fill := t.Panel
			if t.Dark {
				fill = t.Card
			}
			return face.Pane(t.Blur, fill)
		}
		return nil
	}
	if bar != nil {
		list.Material(bar)
	} else if sp := solidPane(t0, curSkin); sp != nil {
		list.Material(sp)
	}
	hasBar := ui.NewSignal(bar != nil)
	list.Style(sty.Dynamic(func() sty.Attr {
		if hasBar.Get() {
			return sty.Of(sty.Background(sty.Color{}), sty.Shadow(sty.BoxShadow{}))
		}
		t := readTheme()
		return sty.Of(
			sty.Background(sty.Color{}),
			sty.Shadow(
				sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact},
				sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade},
			),
		)
	}))
	type skinTheme struct {
		t         theme.Theme
		s         skin
		highlight theme.HighlightMode
	}
	ui.Watch(func() skinTheme {
		v := skinTheme{t: readTheme(), s: cfg.resolveSkin()}
		if cfg.highlight != nil {
			v.highlight = cfg.highlight()
		}
		return v
	}, func(next, prev skinTheme) {
		s.highlight = next.highlight
		if next.s == prev.s && next.t == prev.t {
			list.Repaint()
			return
		}
		curSkin = next.s
		b, p := materialsFor(next.t, next.s, cfg.face, tint.Peek())
		pane = p
		if next.s != prev.s || next.s == skinCustom || (next.s == skinSolid && (next.t.Dark != prev.t.Dark || next.t.Blur != prev.t.Blur || next.t.Card != prev.t.Card)) {
			b = liquid.PreserveInteraction(b, bar)
			bar = b
			if b != nil {
				list.Material(b)
			} else {
				list.Material(solidPane(next.t, next.s))
			}
			hasBar.Set(b != nil)
		}
		list.Repaint()
	})

	s.disabled = make([]func() bool, len(items))
	for i, item := range items {
		itDis := itemDisabled(item)
		s.disabled[i] = func() bool { return cfg.isDisabled() || itDis() }
	}

	choose := func(chosen int) {
		if chosen < 0 || chosen >= len(items) || ui.Untrack(s.disabled[chosen]) {
			return
		}
		if preview := pending(); preview == chosen || (preview < 0 && chosen == selected.Peek()) {
			return
		}
		list.SetChanged()
		if cfg.onSelect != nil {
			cfg.onSelect(chosen)
		}
	}
	elems := make([]ui.Element, 0, len(items))

	strip := lifted.NewStrip()
	list.Children(func() {
		for i, item := range items {
			labelFn := itemLabel(item)
			badgeFn := itemBadge(item)
			disFn := s.disabled[i]
			seg := ui.ButtonBase().Style(sty.Height(m.tab), sty.Padding(0, m.padX), sty.Radius(func() float32 { return metricsFor(cfg.size, readTheme(), cfg.isCapsule()).tabRadius }), sty.Align(sty.Center), sty.Justify(sty.Center)).
				FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
			seg.Role(ui.RoleRadio).Checked(func() bool { return i == selected.Get() })
			if cfg.equal {
				seg.Style(sty.Grow(1))
			}
			if cfg.disabled != nil || item.DisabledFunc != nil {
				seg.Disabled(disFn)
			} else if item.Disabled {
				seg.Disabled(true)
			}
			if item.LabelFunc != nil {
				name := item.Name
				seg.Label(func() string {
					if s := labelFn(); s != "" {
						return s
					}
					return name
				})
			} else {
				switch {
				case item.Label != "":
					seg.Label(item.Label)
				case item.Name != "":
					seg.Label(item.Name)
				}
			}

			isPending := func() bool { return i == pending() }
			seg.Busy(isPending)
			leadSpec := icon.Resolve(item.LeadingIcon, item.Leading)
			strip.Label(seg, readTheme, disFn, selected.Peek() == i || ui.Untrack(isPending), false, leadSpec.IsSet(), m.gap, func() {
				ui.Show(isPending, func() {
					spinSize := max(m.icon-1, 11)
					motion.BusyIndicator(c).Style(sty.Width(spinSize), sty.Height(spinSize)).AccessHidden(true)
				}, func() {
					if leadSpec.IsSet() {
						leadSpec.Mount(icon.MountOptions{Size: m.icon, Within: seg, Feedback: cfg.feedbackSource})
					}
				})
				if item.LabelFunc != nil {
					ui.Show(func() bool { return labelFn() != "" }, func() {
						ui.Text(labelFn).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
					})
				} else if item.Label != "" {
					ui.Text(item.Label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
				}
				if item.BadgeFunc != nil {
					ui.Show(func() bool { return badgeFn() != "" }, func() {
						ui.Box().Style(sty.Padding(1, 5), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
							ui.Text(badgeFn).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
						})
					})
				} else if item.Badge != "" {
					ui.Box().Style(sty.Padding(1, 5), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text(item.Badge).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
					})
				}
			})

			seg.OnClick(func() { choose(i) })
			elems = append(elems, seg)
		}
	})

	b := &Segmented{Element: list, cfg: cfg, selected: selected, pane: s, pending: pending}

	shake := ui.NewSignal(float32(0))
	list.Style(sty.X(shake))
	list.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if s.rejectFlash > 0.004 {
			t := ui.Untrack(readTheme)
			mt := metricsFor(cfg.size, t, cfg.isCapsule())
			p.Border(r, t.Destructive.Alpha(0.85*s.rejectFlash), 1.5, mt.radius)
		}
	})
	list.Style(sty.Scale(strip.Lift.Get))
	weight := func(p *ui.Painter) float32 {
		if !s.ready || s.w <= 0 || s.h <= 0 {
			return 0
		}
		if (curSkin != skinCustom || s.highlight != theme.HighlightDefault) && p.Preferences().HighContrast {
			return 0
		}
		return lifted.Weight(p, lifted.LensSeed(pane), s.glass)
	}
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		mt := metricsFor(cfg.size, t, cfg.isCapsule())
		b.draw(p, r, t, mt, s, pane, weight(p), pending() >= 0)
	})
	s.motion.Mount(list, elems, func() { selected.Get(); pending(); cfg.rejected(); tint.Get() }, func(now time.Time) bool {
		rects := s.rects
		if len(rects) != len(elems) {
			rects = make([]ui.Rect, len(elems))
		}
		ready := len(elems) > 0
		for i, el := range elems {
			r, ok := localBounds(el, list)
			ready = ready && ok
			rects[i] = r
		}
		res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !cfg.isDisabled(), c.Preferences())
		reduce := c.Preferences().ReduceMotion || res.Gain == 0
		if ready {
			s.rects = rects
			s.ready = true
			if i, ok := b.track(s, elems, rects, now, reduce); ok {
				choose(i)
			}
			if res.Gain < 1 {
				s.stretch *= res.Gain
				s.lead *= res.Gain
			}
			if s.tint != tint.Peek() {
				s.tint = tint.Peek()
				b, p := materialsFor(ui.Untrack(readTheme), curSkin, cfg.face, s.tint)
				pane = p
				if curSkin == skinCustom {
					b = liquid.PreserveInteraction(b, bar)
					bar = b
					hasBar.Set(bar != nil)
					list.Material(bar)
				}
			}
			seq := cfg.rejected()
			if seq != s.lastReject && seq > 0 {
				s.rejectAt = now
				s.rejectActive = true
			}
			s.lastReject = seq
			shift := float32(0)
			reduceMotion := c.Preferences().ReduceMotion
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
						shift = shakeX
					}
					// Quick ramp up over 40ms, then smooth ease-out decay.
					if elapsed < 40*time.Millisecond {
						s.rejectFlash = float32(elapsed) / float32(40*time.Millisecond)
					} else {
						rem := float32(rejectFlashDuration-elapsed) / float32(rejectFlashDuration-40*time.Millisecond)
						s.rejectFlash = rem * rem
					}

				} else {
					s.rejectActive = false
				}
			}

			shake.Set(shift)
		}
		near := true
		if ready {
			idx := selected.Peek()
			if p := pending(); p >= 0 && p < len(rects) {
				idx = p
			}
			if idx < 0 || idx >= len(rects) {
				idx = 0
			}
			t := rects[idx]
			near = lifted.NearSlot(s.x+s.w/2, t.X+t.W/2, t.W)
		}
		moving := strip.AnimateAt(now, s.motion, list, elems, s.dragging, near, s.rejectActive, reduce)
		s.light, s.glass = strip.Light.Peek(), strip.Glass.Peek()
		s.bloom = strip.Bloom.Peek()
		if ready {
			bounds := list.LayoutBounds()
			box := paneBox(ui.Rect{W: bounds.W, H: bounds.H}, s)
			strip.UpdateLabels(rects, box, s.motion)
		}
		s.glow, s.glowX, s.glowY = strip.Glow.Peek(), strip.X, strip.Y
		s.focusIdx = -1
		for i, el := range elems {
			if el.FocusVisible() {
				s.focusIdx = i
			}
		}
		s.motion.Focus.Animate(boolFloat(s.focusIdx >= 0), ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
		s.focus = s.motion.Focus.Peek()
		return moving || s.rejectActive || !s.flex.Settled()
	}, func(p *ui.Painter) {
		if weight(p) > 0 {
			t := ui.Untrack(readTheme)
			mt := metricsFor(cfg.size, t, cfg.isCapsule())
			b.paintLiftedLens(p, list, t, mt, s, pane)
		}
	})
	return *b
}

func (b *Segmented) paintLiftedLens(p *ui.Painter, list ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) bool {
	lb := list.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	lifted.Paint(p, lifted.OverlaySpec{
		Resolve: func() (lifted.Geometry, bool) {
			lb := list.LayoutBounds()
			if lb.W <= 0 || lb.H <= 0 {
				return lifted.Geometry{}, false
			}
			bar := ui.Rect{W: lb.W, H: lb.H}
			box := paneBox(bar, s)
			return lifted.Geometry{
				Host:  list,
				Box:   box,
				Radii: paneRadii(box, bar, m, s, b.cfg.isCapsule(), 1),
			}, true
		},
		Strip:  true,
		Bloom:  s.glass,
		Lean:   clamp(-s.lead*1.5, -18, 18),
		Pane:   pane,
		Shadow: true,
		Shade:  t.Shade,
	})
	return true
}

func paneGlassTint(t theme.Theme, tint sty.Color) sty.Color {
	if tint.A == 0 {
		return sty.Transparent
	}
	a := float32(0.24)
	if t.Dark {
		a = 0.32
	}
	return tint.Alpha(a * float32(tint.A) / 255)
}

func materialsFor(t theme.Theme, s skin, custom Face, tint sty.Color) (ui.Material, ui.Material) {
	gt := paneGlassTint(t, tint)
	switch s {
	case skinFrost:
		return face.Liquid{Style: glass.Regular, Interactive: true}, face.Liquid{Style: glass.Regular, Tint: gt}
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Interactive: true}, face.Liquid{Style: glass.Regular, Tint: gt}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Tint: gt, Refraction: 22, Bezel: 14, Specular: true, Nested: true,
		}
	case skinCustom:
		if custom != nil {
			return custom(t, tint)
		}
	}
	return nil, nil
}

type state struct {
	motion    *lifted.Pane
	highlight theme.HighlightMode

	ready    bool
	started  bool
	x, y     float32
	w, h     float32
	rects    []ui.Rect
	disabled []func() bool

	focus    float32
	focusIdx int

	dragging bool
	press    int
	startX   float32
	pointerX float32
	grab     float32

	stretch float32
	lead    float32
	flex    motion.FlexTracker

	slideX, slideW float32
	slide          ui.Animation
	slideSet       bool

	light, glass float32
	bloom        float32
	glow         float32
	glowX, glowY float32
	tint         sty.Color

	lastReject   int
	rejectAt     time.Time
	rejectActive bool
	rejectFlash  float32
}

func (b *Segmented) track(s *state, elems []ui.Element, rects []ui.Rect, now time.Time, reduceMotion bool) (dragChosen int, dragFired bool) {
	dragChosen = -1
	pressed := s.motion.Held

	activeIdx := b.selected.Get()
	if b.pending() >= 0 {
		activeIdx = b.pending()
	}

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
	case s.press >= len(elems):
		s.press = -1
		s.dragging = false
	case s.motion.Canceled:
		s.press = -1
		s.dragging = false
	case s.motion.Held < 0:
		if s.dragging {
			s.pointerX = rects[s.press].X + s.motion.Point.X
			if i, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
				dragChosen = i
				dragFired = true
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
	default:
		px := s.motion.Point.X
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
			s.motion.JumpRect(rects[i])
			s.x, s.y, s.w, s.h = s.motion.RectBounds()
			s.started = true
		}
		i = s.press
	}
	target := rects[i]
	if !s.started {
		s.motion.JumpRect(target)
		s.flex.Reset(now)
		s.x, s.y, s.w, s.h = s.motion.RectBounds()
		s.stretch, s.lead = 0, 0
		s.started = true
		return dragChosen, dragFired
	}
	if s.dragging {
		if n, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
			target = rects[n]
		}
		if len(rects) > 0 {
			lo := rects[0].X + target.W/2
			hi := rects[len(rects)-1].X + rects[len(rects)-1].W - target.W/2
			raw := s.pointerX - s.grab
			const maxSlip = float32(6)
			center := raw
			if raw < lo {
				d := lo - raw
				center = lo - maxSlip*(d/(d+maxSlip*2.5))
			} else if raw > hi {
				d := raw - hi
				center = hi + maxSlip*(d/(d+maxSlip*2.5))
			}
			target.X = center - target.W/2
		}
		s.slideSet = false
		spring = motion.Track
	} else {
		if !s.slideSet || target.X != s.slideX || target.W != s.slideW {
			distance := max(abs((target.X+target.W/2)-(s.x+s.w/2)), abs(target.W-s.w))
			s.slide = motion.SlideSpring(distance)
			s.slideX, s.slideW = target.X, target.W
			s.slideSet = true
		}
		spring = s.slide
	}

	s.motion.MoveRect(target, spring, motion.SlideSize)
	s.x, s.y, s.w, s.h = s.motion.RectBounds()

	s.started = true
	velocity := s.motion.CX.Velocity()
	s.stretch, s.lead = s.flex.Step(now, velocity, s.w, motion.TabsFlex, reduceMotion)
	return dragChosen, dragFired
}

func paneBox(r ui.Rect, s *state) ui.Rect {
	base := ui.Rect{X: s.x, Y: s.y, W: s.w, H: s.h}
	return lifted.StripBox(r, s.rects, base, s.stretch, s.bloom, s.glass, s.press >= 0)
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

func (b *Segmented) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, pane ui.Material, weight float32, pendingActive bool) {
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
		trayR := corner.Uniform(m.radius)
		if b.cfg.isCapsule() {
			trayR = corner.Capsule(r.W, r.H)
		}
		face.TrayEdge(p, r, trayR, t)
	}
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
			p.RepaintNext()
		}
	}

	activeSkin := ui.Untrack(b.cfg.resolveSkin)
	if weight < 1 {
		paint := func() {
			switch {
			case activeSkin == skinSolid && !t.FlatSurface && s.highlight != Glass:
				fill, rim := face.SelectionColors(t)
				edge := t.Edge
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
				rest := 1 - weight
				bloom := s.glass
				// Solid skin keeps its tactile frosted-glass character at rest
				// and fades smoothly as the lifted Lens overlay takes over.
				fill = fill.Alpha((1 - 0.52*bloom) * rest)
				p.Shadow(box, shadowRadius, 0, 1, 2, 0, t.Contact.Alpha(rest))
				face.LiftedControl(p, box, radii, t, fill, edge.Alpha(rest), rim.Alpha(rest), bloom)
			case activeSkin == skinCustom && s.highlight == theme.HighlightDefault:
				lifted.PaintBase(p, pane, box, radii, weight)
				if ta > 0.004 {
					// Soft semantic tint wash without an extra border ring so
					// tinted and untinted selections share the same silhouette.
					washAlpha := float32(0.12)
					if t.Dark {
						washAlpha = 0.16
					}
					p.FillRadii(box, radii, s.tint.Alpha(washAlpha*ta*(1-weight)))
				}
			default:
				lifted.PaintHighlight(p, box, radii, s.highlight, pane, s.tint, weight)
			}

			// Pending breathing micro-glow on the preview capsule.
			if breath > 0.004 {
				glowColor := t.Foreground
				if ta > 0.004 {
					glowColor = s.tint
				} else if t.Dark {
					glowColor = sty.RGB(255, 255, 255)
				}
				p.FillRadii(box, radii, glowColor.Alpha(0.08*breath*(1-weight)))
				p.Border(box, glowColor.Alpha(0.32*breath*(1-weight)), 1, shadowRadius)
			}
		}
		lean := clamp(-s.lead*1.5, -18, 18)
		if lean != 0 {
			p.Transform(ui.Skewing(lean, 0).Around(box.X+box.W/2, box.Y+box.H/2), paint)
		} else {
			paint()
		}
	}

	if lit := s.light; lit > 0.01 {
		lit = min(lit, 1)
		p.Fill(r, sty.RGB(255, 255, 255).Alpha(0.03*lit), m.radius)
		a := float32(0.07)
		if t.Dark {
			a = 0.06
		}
		p.FillGradient(r, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: sty.RGB(255, 255, 255).Alpha(a * lit), At: 0},
				{Color: sty.RGB(255, 255, 255).Alpha(a * 0.35 * lit), At: 0.45},
				{Color: sty.Transparent, At: 0.75},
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
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
		off, width := float32(1), float32(2)
		p.Border(ui.Rect{X: fbox.X - off - width, Y: fbox.Y - off - width,
			W: fbox.W + 2*(off+width), H: fbox.H + 2*(off+width)}, t.FocusLine.Alpha(s.focus), width, m.tabRadius+off+width)
		p.Border(ui.Rect{X: fbox.X - off, Y: fbox.Y - off, W: fbox.W + 2*off, H: fbox.H + 2*off}, t.Background.Alpha(s.focus), off, m.tabRadius+off)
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

func nearest(rects []ui.Rect, disabled []func() bool, x float32) (int, bool) {
	best, found := -1, false
	distance := float32(0)
	for i, r := range rects {
		if r.W <= 0 || i < len(disabled) && ui.Untrack(disabled[i]) {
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
