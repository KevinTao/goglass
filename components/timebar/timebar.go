// Package timebar draws a date scrubber along an edge of the page: a row of
// short ticks, one a day, the first of a month longer than the rest, that the
// pointer previews and a press or a drag chooses, scrolling a page to the day.
//
//	day := ui.NewSignal(time.Now())
//	timebar.New(day,
//		timebar.Range{Start: jan1, End: dec31},
//		timebar.Right,
//		timebar.Scroll(app.feed),
//		timebar.Label("Timeline"),
//	)
//
// The rail has no pane of its own: the marks sit on whatever is behind them,
// flush with the border the bar is docked to, and grow inward from it. Its box
// is still a control's: it takes the pointer, the keys and the wheel, and it is
// as thick as its Size says (SM 36 DIPs, MD 48, LG 60; timebar.Thickness
// overrides them).
//
// timebar.Left and timebar.Right run the rail up and down with a fixed width,
// timebar.Top and timebar.Bottom across with a fixed height, and it fills the
// other axis; timebar.Floating leaves that axis to the caller.
//
// The marks spread toward the ends while the pointer is on the rail, widening
// the gaps between them, and draw back when it goes.
//
// A tick marks every day the range holds, or every few when the rail has no
// room for them all. The marks keep an even distance apart: the first of a
// month takes the mark nearest it, rather than opening a gap in the row, and
// stands a little longer than the days around it. The day under the pointer is only previewed: its mark
// grows to a share of the rail's thickness, so that it stands clear of a rail
// of any size, and the marks beside it swell along a curve that falls fast at
// first and gently after, gone seven marks away, so the rail reads as one wave
// rather than a row of steps. The date rolls over a frosted preview beside
// the rail. Preview and TickStyle customize the two parts independently.
// A press, drag, key or wheel chooses a day and moves the page;
// once the pointer goes, the swell falls back onto the day the bar is on, whose
// mark stays a little longer and thicker than the rest, 16 DIPs tall.
//
// A bar given a *ui.ScrollState scrolls that container to the day it is on,
// and follows the container when the user scrolls it instead: a page of dated
// entries and a rail at its edge stay one thing in both directions. Without a
// ScrollState the bar is a ruler that reports the day it is on, through OnSeek,
// for a list or a virtual feed of the app's own.
//
// NewDiscrete builds a controlled rail from an ordered list of labeled ticks.
// It reports navigation and drag gestures by tick ID. The caller supplies the
// highlighted ID, for example from the center of a gallery's viewport.
//
//	timebar.NewDiscrete(app.ticks, app.centerTickID,
//		timebar.OnSeekID(app.seekToTick),
//		timebar.OnDrag(app.scrubToTick),
//		timebar.OnWheel(app.scrollPhotos),
//	)
//
// A bar in a busy page can keep out of the way: timebar.AutoHide fades it in
// while the pointer is on it, while its page scrolls, or while it holds the
// focus, and fades it out two seconds after all three have stopped.
//
// The marks are drawn in the three faces of the glass: timebar.Solid, the
// stylesheet's ink; timebar.Liquid, mygo's glass plugin; and timebar.Lens,
// goglass's own Liquid Glass. timebar.LiquidWith supplies custom materials for
// the marks and the date label.
package timebar

import (
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Dock is the edge of the page a bar runs along. A Dock is an Option itself, as
// a Size is.
type Dock int

const (
	// Right runs the bar down the right edge: vertical, its width fixed.
	// It is the default.
	Right Dock = iota
	// Left runs it down the left edge.
	Left
	// Top runs it across the top: horizontal, its height fixed.
	Top
	// Bottom runs it across the bottom.
	Bottom
)

func (d Dock) String() string {
	switch d {
	case Right:
		return "right"
	case Left:
		return "left"
	case Top:
		return "top"
	case Bottom:
		return "bottom"
	}
	return "dock(" + strconv.Itoa(int(d)) + ")"
}

// vertical reports whether the bar's long axis runs up and down.
func (d Dock) vertical() bool { return d == Left || d == Right }

func (d Dock) apply(cfg *config) { cfg.dock = d }

// Axis is the axis of a scroll container a bar drives: the window's own scroll
// on a vertical rail and a sideways one on a horizontal rail, unless the app
// says otherwise. A page that scrolls down with a bar across its top is the
// case AxisY is for.
type Axis int

const (
	// AxisAuto follows the bar: Y on a vertical rail, X on a horizontal one.
	AxisAuto Axis = iota
	// AxisX scrolls the container sideways.
	AxisX
	// AxisY scrolls it up and down.
	AxisY
)

// apply makes an Axis an Option, as a Dock is one: pass it to New to take the
// bar from the axis its edge picks.
func (a Axis) apply(cfg *config) { cfg.axis = a }

// scrollAxis is the axis a bar drives, resolved.
func (cfg config) scrollAxis() Axis {
	if cfg.axis != AxisAuto {
		return cfg.axis
	}
	if cfg.dock.vertical() {
		return AxisY
	}
	return AxisX
}

// Size selects a bar's thickness, its short axis.
type Size int

const (
	// SM is 36 DIPs thick.
	SM Size = iota
	// MD is 48 DIPs thick: the default.
	MD
	// LG is 60 DIPs thick.
	LG
)

// Sizes lists the thicknesses of a bar.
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

// apply makes a Size an Option, as a button's size is one.
func (s Size) apply(cfg *config) { cfg.size = s }

// Range is the days a bar shows, from Start to End inclusive, in the window's
// local time. A range written the other way round is read as written, and only
// the date of each edge is kept: the bar reads and writes midnights.
type Range struct {
	Start, End time.Time
}

// Option configures a bar before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

type skin int

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. Auto keeps glass on the active mark, today and the pointer
// wave on dense rails. SurfaceGlass gives every mark its own glass sampling.
// A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Feedback configures decorative hover wave swell intensity along the rail.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource feedback.Source
	policy    face.SurfacePolicy
	dock      Dock
	size      Size
	thickness float32
	floating  bool
	skin      skin
	skinFunc  func() theme.Skin
	face      Face
	scroll    *ui.ScrollState
	axis      Axis
	onSeek    func(time.Time)
	onSeekID  func(string)
	onDrag    func(DragEvent)
	onWheel   func(ui.ScrollEvent) bool
	label     func() string
	format    func(time.Time) string
	tint      sty.Color
	disabled  func() bool
	today     bool
	autoHide  bool

	preview                 Preview
	previewBlur, previewGap func() float32
	showPreview             func() bool
	marks                   TickStyle
	appearance              func(TickContext) TickOverride
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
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

func (cfg config) isDisabled() bool { return cfg.disabled != nil && cfg.disabled() }

// Solid draws the marks as the design system does: the ink of its text, toned
// by how far each stands from the day under the pointer. It is the default, so
// it is only needed to take a bar back from another face. Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the marks with mygo's glass plugin: highlights use clear
// glass, tinted in the day's ink, so that what is behind the rail reads
// through it. See Surface for dense rails. Lengths and days are unchanged. Supports
// reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the marks with goglass's own Liquid Glass, the reference
// implementation's optics, tinted in the day's ink: a tiny lens on the page
// rather than a line of it. See Surface for dense rails. Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the timebar's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face specifies the materials for the marks and the date label. Tick receives
// the current mark's ink, including the active and today colors. A nil field
// or a nil material returned by Tick uses the Solid drawing for that part.
type Face struct {
	Tick  func(ink sty.Color) ui.Material
	Label ui.Material
}

// LiquidWith selects custom materials for the marks and date label.
func LiquidWith(custom Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = custom
	})
}

// Tint is the ink the day under the pointer takes: the theme's foreground by
// default, or a product's own. A transparent tint keeps the default.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Thickness sets the bar's short axis, in DIPs, overriding its Size. A bar
// narrower than a hairline is read as hairline-thin rather than rejected.
func Thickness(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.thickness = dip })
}

// Floating leaves the bar's long axis to the caller instead of filling its
// parent, for a rail that lies in a page rather than on its edge. The width or
// the height is still the one the Size gives.
func Floating(floating bool) Option {
	return optionFunc(func(cfg *config) { cfg.floating = floating })
}

// Scroll makes the bar drive and follow s, the state of a scroll container of
// the page (ui.ScrollView and TrackScroll). A press, a drag, the keys or the wheel
// scroll the container to the day chosen; scrolling the container moves the
// bar, without either echoing the other.
func Scroll(s *ui.ScrollState) Option {
	return optionFunc(func(cfg *config) { cfg.scroll = s })
}

// OnSeek reports the day a press, a drag, the keys or the wheel choose, for an
// app that scrolls something a ScrollState does not: a list of its own, a video
// whose playhead follows the bar, a feed that is not laid out. A pointer
// resting on the rail only previews a day and reports nothing.
func OnSeek(f func(day time.Time)) Option {
	return optionFunc(func(cfg *config) { cfg.onSeek = f })
}

// Label is what screen readers call the bar. Supports reactive ui.StringValue.
func Label[V ui.StringValue](name V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(name) })
}

// Format writes the day in the label and to assistive technology: the window's
// language's long date by default ("Mon, Nov 30, 2026"), or a product's own,
// as a media timeline writes 15:04.
func Format(f func(t time.Time) string) Option {
	return optionFunc(func(cfg *config) { cfg.format = f })
}

// ShowToday draws the mark of the day the window is on in the progress color,
// so that the rail says where today stands. A rail that has thinned the days
// down takes the mark nearest today. It is on by default.
func ShowToday(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.today = show })
}

// AutoHide keeps the rail out of the way until it is wanted: it fades in while
// the pointer is on it, while its page scrolls, or while it holds the keyboard
// focus, and fades out two seconds after all three have stopped.
//
//	timebar.New(day, r, timebar.Right, timebar.Scroll(feed), timebar.AutoHide(true))
func AutoHide(auto bool) Option {
	return optionFunc(func(cfg *config) { cfg.autoHide = auto })
}

// Disabled leaves the bar drawn but takes no input: no pointer, no keys, no
// wheel, and half the opacity. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// TimeBar is a built bar. It is a ui.Element, so Style, Focused
// and the rest of mygo's API still apply to it.
type TimeBar struct {
	ui.Element
	cfg       config
	value     *ui.Signal[time.Time]
	start     time.Time
	end       time.Time
	days      int
	st        *state
	readTheme func() theme.Theme
}

// Value returns the day the range bar is on, or the zero time for a discrete bar.
func (b TimeBar) Value() time.Time {
	if b.value == nil {
		return time.Time{}
	}
	return b.value.Get()
}

// Days returns how many days the range holds, or how many ticks were supplied
// to a discrete bar.
func (b TimeBar) Days() int { return b.days }

// The springs of the rail: the wave settles back when the pointer leaves, and
// a day chosen by a press, a key, a wheel or the app takes its page with a
// longer one.
var (
	previewSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 120 * time.Millisecond}}
	seekSpring    = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.04}}
)

// transition is how long the focus takes to follow its state, labelFade how
// long the day's label takes to come and go, keyLabelHold how long keyboard or
// wheel navigation keeps the label up, and idleAfter how long a bar that hides
// itself waits after the last thing that woke it.
const (
	transition   = 120 * time.Millisecond
	labelFade    = 100 * time.Millisecond
	keyLabelHold = 800 * time.Millisecond
	idleAfter    = 2 * time.Second
)

// hoverPadShare is how much of the rail's end padding the marks take while the
// pointer is on it, widening the gaps between them. All of it: the rail already
// runs border to border, so the padding is the only room it has to stretch.
const hoverPadShare = 1

// The distances a bar is laid out by, in DIPs: the room its ends keep, the
// least distance two ticks may stand apart, the length of a day's mark, of the
// first of a month's, the share of the rail the day under the pointer fills,
// and how far out the wave still lifts the marks around it.
const (
	endPad     = 16
	minGap     = 4
	tickLen    = 6
	monthLen   = 8
	peakShare  = 0.62 // of the rail's thickness, under the pointer
	waveSpan   = 7    // marks each way the wave reaches
	dayLen     = 16   // the day the bar is on, once the pointer has gone
	tickWidth  = 1.6
	liveWidth  = 2.6
	monthShare = 0.60
	dayShare   = 0.36
	labelGap   = 12
)

// tick is one mark of the rail. Its day is a date index on a range bar
// and an evenly spaced drawing position on a discrete bar.
type tick struct {
	day   int
	month bool
}

// coreTick tracks the animated resting highlight weight (0..1) of a tick day
// so the previous active tick shrinks while the new active tick grows.
type coreTick struct {
	day    int
	weight float32
}

// state is what a bar remembers from one frame to the next: where the wave is,
// where the page is, the label, and the cache of the months and the ticks the
// frame's span allows.
type state struct {
	anim         railMotion
	pointer      ui.Point
	hover, held  bool
	scrollExtent float32

	init        bool
	wave        float32 // the day the marks swell around: the pointer's on hover, the day's otherwise
	seek        float32 // the day the page is at, as the bar drives it
	heldLast    bool
	scrub       bool    // a press has moved: the rail rides the pointer at once
	swell       float32 // how far the wave around the pointer stands, 1 on it, 0 once it goes
	spread      float32 // how far the marks spread toward the ends while the pointer is on them
	anchor      float32 // last pointer position along the rail, kept across leave so spread settles smoothly
	idleAt      time.Time
	lastScroll  float32
	haveScroll  bool
	wroteScroll float32
	haveWrote   bool
	labelText   string
	labelPrev   string
	labelIndex  int
	labelShown  bool
	keyNav      bool
	keyNavAt    time.Time
	labelUntil  time.Time
	roll        float32
	rollDir     float32
	rollAt      time.Time
	preview     bool // the pointer is previewing; a key or the wheel takes it back
	lastMain    float32
	haveMain    bool
	wasOver     bool
	driving     bool // the bar owns the scroll: it writes, and does not read back
	needSync    bool // the scroll has not taken the day yet
	fromScroll  bool
	report      bool
	focus       float32
	textDay     time.Time
	text        string
	valTextDay  time.Time
	valText     string
	lastValue   time.Time
	lastIndex   int
	indexSet    bool
	activeDay   int
	coreTicks   []coreTick
	coreAt      time.Time
	ticks       []tick
	months      []int
	start       time.Time
	end         time.Time
	span        float32
	n           int
	discrete    *discreteState
}

// New builds a bar over range r, on the day value, with opts applied in order.
// A value
// outside the range is kept at its nearer end, and the day is written back to
// value at its start.
func New(value *ui.Signal[time.Time], r Range, opts ...Option) TimeBar {
	c := ui.Current()

	if value == nil {
		return TimeBar{}
	}

	cfg := options(MD, opts)
	start := startOfDay(r.Start)
	end := startOfDay(r.End.In(start.Location()))
	if end.Before(start) {
		start, end = end, start
	}
	days := int(dayNumber(end)-dayNumber(start)) + 1
	if days < 1 {
		days = 1
	}
	ui.Watch(value.Get, func(day, _ time.Time) {
		if d := clampDay(day, start, end); d != day {
			value.Set(d)
		}
	})
	if cfg.format == nil {
		locale := c.Locale()
		cfg.format = func(d time.Time) string {
			return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMMMEd"})
		}
	}

	b := TimeBar{cfg: cfg, value: value, start: start, end: end, days: days}
	b.mount(c)
	if b.st != nil {
		b.Range(0, float64(days-1), float64(dayIndex(start, value.Peek())))
		b.listen(c)
	}
	return b
}

func options(size Size, opts []Option) config {
	cfg := config{dock: Right, size: size, label: func() string { return "Timeline" }, today: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	return cfg
}

func (b *TimeBar) mount(c *ui.Context) {
	if b.cfg.policy.Mode == nil {
		b.cfg.policy.Mode = theme.SurfaceDefault(ui.Untrack(c.Theme))
	}
	b.readTheme = b.cfg.policy.Track(c, face.InlineSurface, b.cfg.skin == skinCustom)
	el := ui.Box()
	b.Element = el
	if !el.Valid() {
		return
	}
	cfg := b.cfg
	thickness := cfg.thicknessOf()
	if cfg.dock.vertical() {
		el.Style(sty.Width(thickness))
		if !cfg.floating {
			el.Style(sty.Height(sty.Fill))
		}
	} else {
		el.Style(sty.Height(thickness))
		if !cfg.floating {
			el.Style(sty.Width(sty.Fill))
		}
	}
	el.FocusRing(false).
		DimDisabled(false).Style(sty.ZIndex(1))
	if b.days > 0 {
		el.Focusable().Role(ui.RoleSlider).Disabled(cfg.isDisabled)
		if cfg.label != nil {
			el.Label(cfg.label)
		}
		el.Style(sty.Dynamic(func() sty.Attr {
			if cfg.isDisabled() {
				return sty.Cursor(sty.CursorDefault)
			}
			return sty.Cursor(sty.CursorPointer)
		}))
	} else {
		el.IgnoreInput(true).AccessHidden(true)
	}

	b.st = &state{lastIndex: -1, activeDay: -1, anchor: 0.5}
}

type railMotion struct {
	wave, seek, spread, swell, fade, focus, label, roll, active, entry *ui.Animated
	position                                                           *ui.Signal[float32]
	current                                                            *ui.Signal[PreviewValue]
	previous                                                           *ui.Signal[string]
	direction                                                          *ui.Signal[float32]
	show                                                               *ui.Signal[bool]
}

func (b *TimeBar) listen(c *ui.Context) *ui.FrameLoop {
	b.cfg.marks = b.cfg.marks.resolve(b.st.discrete != nil)
	el, s := b.Element, b.st
	a := &s.anim
	a.entry = motion.Enter(el, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	a.wave = ui.NewAnimated(0, seekSpring)
	a.seek = ui.NewAnimated(0, seekSpring)
	a.active = ui.NewAnimated(1, ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut})
	a.roll = ui.NewAnimated(1, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut})
	a.spread = ui.NewAnimated(0, ui.Animation{})
	a.swell = ui.NewAnimated(0, ui.Animation{})
	a.focus = ui.NewAnimated(0, ui.Animation{})
	a.label = ui.NewAnimated(0, ui.Animation{})
	a.fade = ui.NewAnimated(motion.Bool(!b.cfg.autoHide), ui.Animation{})
	a.position = ui.NewSignal(float32(0))
	a.current = ui.NewSignal(PreviewValue{})
	a.previous = ui.NewSignal("")
	a.direction = ui.NewSignal(float32(1))
	a.show = ui.NewSignal(false)
	el.Style(sty.Opacity(func() float32 {
		v := a.entry.Get() * a.fade.Get()
		if b.cfg.isDisabled() {
			return v * .5
		}
		return v
	}))

	el.Children(func() {
		ui.Show(func() bool {
			return a.show.Get() && (b.cfg.showPreview == nil || b.cfg.showPreview())
		}, func() { b.label(c) })
	})
	// The rail keeps one drawing surface. Only its geometry and the bound
	// position and text of its label change during an interaction.
	loop := ui.OnFrame(func(ui.Frame) bool {
		b.paint(c, ui.Untrack(b.readTheme))
		return !a.wave.Settled() || !a.seek.Settled() || !a.spread.Settled() || !a.swell.Settled() || !a.focus.Settled() || !a.label.Settled() || !a.roll.Settled() || !a.active.Settled()
	})
	el.OnHover(func(over bool) { s.hover = over; loop.Start() }).OnFocus(func(bool) { loop.Start() })
	el.OnPointerMove(func(x, y float32) { s.pointer = ui.Point{X: x, Y: y}; loop.Start() })
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		s.pointer = ui.Point{X: ev.X, Y: ev.Y}
		switch ev.Kind {
		case ui.PointerPress:
			s.held = true
		case ui.PointerMove:
			if s.held {
				s.scrub = true
			}
		case ui.PointerRelease, ui.PointerCancel:
			s.held = false
		}
		if s.discrete != nil {
			b.inputDiscrete(ev)
		}
		loop.Start()
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		if ui.Untrack(b.cfg.isDisabled) {
			return false
		}
		loop.Start()
		if d := s.discrete; d != nil {
			if k.Key == ui.KeyEscape && k.Mods == 0 && d.press.down {
				d.waitRelease = true
				return s.cancelDiscrete()
			}
			return !d.press.down && b.seekDiscreteKey(k)
		}
		return b.key(k)
	})
	el.OnScroll(func(ev ui.ScrollEvent) bool {
		if ui.Untrack(b.cfg.isDisabled) {
			return false
		}
		if d := s.discrete; d != nil {
			d.keyIndex = -1
			return b.cfg.onWheel != nil && b.cfg.onWheel(ev)
		}
		loop.Start()
		return b.wheel(ev)
	})
	bounds := el.Size()
	ui.Effect(func() {
		bounds.Get()
		if b.cfg.policy.Mode != nil {
			b.cfg.policy.Mode() // Auto and Glass can share a skin but differ in tick sampling.
		}
		b.cfg.resolveSkin()
		b.readTheme()
		c.Preferences()
		if b.value != nil {
			b.value.Get()
		}
		scrollPos(b.cfg)
		loop.Start()
	})
	if s.discrete != nil {
		ui.OnCleanup(func() { s.cancelDiscrete() })
	}
	return loop
}

// thicknessOf is the bar's short axis: its Size, or the caller's override.
func (cfg config) thicknessOf() float32 {
	thickness := float32(48)
	switch cfg.size {
	case SM:
		thickness = 36
	case LG:
		thickness = 60
	}
	if cfg.thickness > 0 {
		thickness = cfg.thickness
	}
	return max(thickness, 1)
}

// metrics are the distances one frame lays the rail out by, in DIPs.
type metrics struct {
	vertical  bool
	thickness float32
	length    float32 // the long axis
	maxWidth  float32 // widest tick at the end of a spread rail
	pad       float32 // the room the first and the last tick keep
	span      float32 // the distance between them
	spread    float32 // how far the marks spread toward the ends, 0 to 1
	anchor    float32 // the place on the rail the spread is anchored at
	days      int
}

// band is where the marks start and how far they run, in DIPs: the rail's own
// band, stretched toward the ends while the pointer is on it, and anchored so
// that the day under the pointer stays under it without pushing marks outside
// the rail's bounds.
func (m metrics) band() (start, span float32) {
	edgePad := min(m.pad, m.maxWidth/2+0.7)
	maxExpand := max(m.pad-edgePad, 0)
	extra := clamp(maxExpand*hoverPadShare*m.spread, -maxExpand*0.15, maxExpand)
	span = m.span + extra
	start = m.pad - m.anchor*extra
	return start, span
}

// pos places a day between the ends of the rail.
func (m metrics) pos(day float32) float32 {
	if m.days <= 1 || m.span <= 0 {
		return m.length / 2
	}
	start, span := m.band()
	return start + day/float32(m.days-1)*span
}

// day reads a place on the rail as a day, continuously: 3.4 is two fifths of
// the way from the fourth day to the fifth.
func (m metrics) day(at float32) float32 {
	if m.days <= 1 || m.span <= 0 {
		return 0
	}
	start, span := m.band()
	return clamp((at-start)/span, 0, 1) * float32(m.days-1)
}

// tickStep groups only the painted marks. Pointer and keyboard input
// continue to use the entire range even when adjacent marks would overlap.
func (m metrics) tickStep(gap float32) int {
	if m.span <= 0 {
		return m.days
	}
	stride := float64(gap) * float64(m.days-1) / float64(m.span)
	return max(1, int(math.Ceil(min(float64(m.days), stride))))
}

// metricsFor lays a bar out in the bounds the frame gave it.
func metricsFor(cfg config, bounds ui.Rect, days int) metrics {
	thickness := cfg.thicknessOf()
	length := bounds.W
	if cfg.dock.vertical() {
		length = bounds.H
	}
	pad := min(float32(endPad), max(float32(4), length*0.06))
	span := max(length-2*pad, 0)
	return metrics{
		vertical:  cfg.dock.vertical(),
		thickness: thickness,
		length:    length,
		pad:       pad,
		maxWidth:  max(cfg.marks.Width, cfg.marks.ActiveWidth),
		span:      span,
		anchor:    0.5,
		days:      max(days, 1),
	}
}

// paint follows the pointer, the day, the scroll and the focus, then sets the
// draw callback that paints the rail's marks and the label that writes the day.
func (b *TimeBar) paint(c *ui.Context, t theme.Theme) {
	el, s := b.Element, b.st
	bounds := el.LayoutBounds()
	m := metricsFor(b.cfg, bounds, b.days)
	if s.discrete != nil {
		s.discrete.metrics = m
	}
	if bounds.W <= 0 || bounds.H <= 0 || (m.span <= 0 && s.discrete == nil) {
		return
	}
	if s.discrete != nil {
		b.paintDiscrete(c, t, m)
		return
	}
	disabled := ui.Untrack(b.cfg.isDisabled)
	held := s.held && !disabled
	if !held {
		s.scrub = false
	}
	over := s.hover && !disabled
	main := s.pointer.X
	if m.vertical {
		main = s.pointer.Y
	}

	s.trackSpread(el, &m, main, over || held)
	s.trackHover(main, over)

	// ScrollState stops its animation when the user takes over.
	if b.cfg.scroll != nil && s.init && !held && s.driving && s.haveWrote && !b.cfg.scroll.Scrolling() && !s.report && sameDay(b.value.Peek(), s.lastValue) {
		s.driving = false
		s.haveWrote = false
	}
	// MyGo preserves the offset in pixels on resize. Keep the selected
	// day instead by mapping its position onto the new scroll range.
	if b.cfg.scroll != nil {
		if _, extent, ok := scrollPos(b.cfg); ok {
			if s.scrollExtent > 0 && extent != s.scrollExtent {
				s.driving, s.needSync, s.haveWrote = true, true, false
			}
			s.scrollExtent = extent
		}
	}

	// A scroll the bar is not driving is the user's own: read the day it
	// shows, and let the rail follow it. A newly selected date from the
	// app takes precedence over the previous frame's scroll offset.
	if b.cfg.scroll != nil && s.init && !held && !s.driving && sameDay(b.value.Peek(), s.lastValue) {
		if at, max, ok := scrollPos(b.cfg); ok && max > 0 {
			day := dayAt(b.start, b.days, clamp(at/max, 0, 1)*float32(b.days-1))
			if !sameDay(day, b.value.Peek()) {
				b.value.Set(day)
				s.seek = clamp(at/max, 0, 1) * float32(b.days-1)
				s.anim.seek.Jump(s.seek)
				s.fromScroll = true
			}
		}
	}

	// The pointer previews the day under it; a press, a drag, the keys or the
	// wheel choose one, and only a chosen day takes the page with it.
	chosen := false
	started := held && !s.heldLast
	s.heldLast = held
	if held {
		f := m.day(main)
		if started || s.scrub {
			if day := dayAt(b.start, b.days, f); !sameDay(day, b.value.Peek()) {
				b.value.Set(day)
				s.report = true
			}
			s.lastValue = b.value.Peek()
			chosen = true
		}
		s.driving = true
	}
	if !sameDay(b.value.Peek(), s.lastValue) {
		s.lastValue = b.value.Peek()
		if !s.fromScroll {
			s.driving = true
			chosen = true
			if !held {
				// A key, the wheel or the app took the bar from the pointer;
				// it previews again once the pointer moves.
				s.preview = false
			}
		}
	}
	s.fromScroll = false

	rangeChanged := s.init && (!s.start.Equal(b.start) || !s.end.Equal(b.end))
	if !s.init || rangeChanged {
		s.init = true
		s.wave = float32(dayIndex(b.start, b.value.Peek()))
		s.seek = s.wave
		s.anim.wave.Jump(s.wave)
		s.anim.seek.Jump(s.seek)
		s.driving = b.cfg.scroll != nil
		s.needSync = b.cfg.scroll != nil
		s.haveWrote = false
	} else {
		if (over || held) && (s.preview || held) {
			f := m.day(main)
			if s.scrub || !held {
				s.wave = f
				s.anim.wave.Jump(f)
			} else {
				s.anim.wave.Animate(f, previewSpring)
				s.wave = s.anim.wave.Peek()
			}
		} else {
			s.anim.wave.Animate(float32(dayIndex(b.start, b.value.Peek())), seekSpring)
			s.wave = s.anim.wave.Peek()
		}
		if held && s.scrub {
			s.seek = m.day(main)
			s.anim.seek.Jump(s.seek)
		} else if s.driving || chosen {
			s.anim.seek.Animate(float32(dayIndex(b.start, b.value.Peek())), seekSpring)
			s.seek = s.anim.seek.Peek()
		}
	}

	previewing := (over || held) && (s.preview || held)

	if b.cfg.scroll != nil && (s.driving || s.needSync) {
		if _, max, ok := scrollPos(b.cfg); ok && max > 0 {
			if chosen || s.needSync || held || !s.haveWrote {
				at := float32(dayIndex(b.start, b.value.Peek()))
				var animation []ui.Animation
				if s.scrub && held {
					at = s.seek
				} else if !s.needSync {
					animation = []ui.Animation{seekSpring}
				}
				if target, wrote := writeScroll(b.cfg, at, b.days, animation...); wrote {
					s.wroteScroll = target
					s.haveWrote = true
				}
				s.needSync = false
			}
		}
	}
	b.paintChrome(c, over, held, previewing, false)
	b.paintLabel(c, previewing, false, m.pos(s.wave), func() PreviewValue {
		day := b.value.Peek()
		if previewing {
			day = dayAt(b.start, b.days, s.wave)
		}
		text, _ := b.dayText(&s.textDay, &s.text, day)
		return PreviewValue{Text: text, Index: dayIndex(b.start, day), Day: day, Dragging: held && s.scrub}
	})

	index := dayIndex(b.start, b.value.Peek())
	if !s.indexSet || index != s.lastIndex {
		s.indexSet = true
		s.lastIndex = index
		el.Range(0, float64(max(b.days-1, 0)), float64(index))
	}
	if text, changed := b.dayText(&s.valTextDay, &s.valText, b.value.Peek()); changed {
		el.Value(text)
	}

	b.fillTicks(s, m)

	today := -1
	if b.cfg.today {
		day := startOfDay(c.Now().In(b.start.Location()))
		if !day.Before(b.start) && !day.After(b.end) && len(s.ticks) > 0 {
			// The rail draws a thinned grid: today takes the mark nearest it,
			// as a month's first does, so that the row keeps its even spacing.
			today = nearestTick(s.ticks, int(dayNumber(day)-dayNumber(b.start)))
		}
	}

	target := -1
	if len(s.ticks) > 0 {
		target = nearestTick(s.ticks, index)
	}
	b.paintTicks(c, t, m, target, today, rangeChanged)

	if s.report {
		s.report = false
		if b.cfg.onSeek != nil {
			b.cfg.onSeek(b.value.Peek())
		}
	}
}

// trackSpread widens the rail around the pointer without moving the mark
// beneath it.
func (s *state) trackSpread(el ui.Element, m *metrics, main float32, engaged bool) {
	if engaged {
		s.anchor = clamp((main-m.pad)/max(m.span, 1), 0, 1)
	}
	m.anchor = s.anchor
	spreadTo := float32(0)
	spreadAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.38}}
	if engaged {
		spreadTo = 1
		spreadAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08}}
	}
	s.anim.spread.Animate(spreadTo, spreadAnim)
	s.spread = s.anim.spread.Peek()
	m.spread = s.spread
}

func (s *state) trackHover(main float32, over bool) {
	if entered := over && !s.wasOver; entered {
		s.preview = true
	}
	if moved := over && s.haveMain && abs(main-s.lastMain) > 0.01; moved {
		s.preview = true
	}
	s.haveMain, s.lastMain, s.wasOver = over, main, over
}

func (b *TimeBar) paintChrome(c *ui.Context, over, held, previewing, activity bool) {
	el, s := b.Element, b.st
	now := c.Now()
	swellAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.38}}
	if previewing {
		swellAnim = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}
	}
	s.anim.swell.Animate(motion.Bool(previewing), swellAnim)
	s.swell = s.anim.swell.Peek()

	s.anim.focus.Animate(motion.Bool(el.FocusVisible() && !ui.Untrack(b.cfg.isDisabled)), ui.Animation{
		Duration: transition, Ease: ui.EaseOut, NonMotion: true,
	})
	s.focus = s.anim.focus.Peek()

	if b.cfg.autoHide {
		// A rail that keeps out of the way: the pointer, the page's own
		// scrolling and the focus keep it up, and it goes two seconds after
		// the last of them stops. The wait is the animation's own delay, so
		// the rail comes back the moment it is woken and no timer outlives
		// the window.
		up := over || held || activity || el.FocusVisible()
		if up {
			s.idleAt = now
		}
		if at, _, ok := scrollPos(b.cfg); ok {
			if s.haveScroll && abs(at-s.lastScroll) > 0.25 && (!s.haveWrote || abs(at-s.wroteScroll) > 1) && !(s.idleAt.IsZero() && abs(at-s.wroteScroll) < 1) {
				s.idleAt = now
				up = true
			}
			s.lastScroll, s.haveScroll = at, true
		}
		fade := ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
		if up {
			s.anim.fade.Animate(1, fade)
			if !over && !held && !activity && !el.FocusVisible() {
				fade.Delay = idleAfter
				s.anim.fade.Animate(0, fade)
			}
		} else {
			if wait := s.idleAt.Add(idleAfter).Sub(now); wait > 0 {
				fade.Delay = wait
			}
			s.anim.fade.Animate(0, fade)
		}
	}
}

func (b *TimeBar) paintLabel(c *ui.Context, previewing, instant bool, at float32, label func() PreviewValue) {
	s := b.st
	now := c.Now()
	// The label rests on the page's side of the rail and writes the day the
	// pointer is on, or the day chosen via keyboard/wheel for a brief moment.
	if s.keyNav {
		s.keyNav = false
		s.keyNavAt = now
		s.labelUntil = now.Add(keyLabelHold)
	}
	labelAnim := ui.Animation{Duration: labelFade, Ease: ui.EaseOut, NonMotion: true}
	labelTarget := float32(0)
	if previewing {
		labelTarget = 1
		s.labelUntil = time.Time{}
	} else if !s.labelUntil.IsZero() {
		if now.Sub(s.keyNavAt) < labelFade {
			labelTarget = 1
		} else if wait := s.labelUntil.Sub(now); wait > 0 {
			labelTarget = 0
			labelAnim.Delay = wait
		} else {
			s.labelUntil = time.Time{}
		}
	}
	if instant {
		s.anim.label.Jump(1)
	}
	s.anim.label.Animate(labelTarget, labelAnim)
	labelOn := s.anim.label.Peek()
	if labelOn > 0.01 {
		current := label()
		text, index := current.Text, current.Index
		if instant {
			s.labelPrev = ""
			s.anim.roll.Jump(1)
		} else if s.labelShown && text != s.labelText {
			if now.Sub(s.rollAt) > 90*time.Millisecond {
				s.labelPrev = s.labelText
				s.rollDir = 1
				if index < s.labelIndex {
					s.rollDir = -1
				}
				s.rollAt = now
				s.anim.roll.Jump(0)
			}
		}
		s.labelText = text
		s.labelIndex = index
		s.labelShown = true
		s.anim.roll.Animate(1, ui.Animation{
			Duration: 120 * time.Millisecond, Ease: ui.EaseOut,
		})
		s.roll = s.anim.roll.Peek()
		s.anim.current.Set(current)
		s.anim.previous.Set(s.labelPrev)
		s.anim.position.Set(at)
		s.anim.direction.Set(s.rollDir)
		s.anim.show.Set(true)
	} else {
		s.hideLabel()
	}
}

func (s *state) hideLabel() {
	s.anim.show.Set(false)
	s.labelShown = false
	s.labelPrev = ""
	s.roll = 1
}

func (b *TimeBar) paintTicks(c *ui.Context, t theme.Theme, m metrics, targetDay, today int, reset bool) {
	el, s := b.Element, b.st
	now := c.Now()
	var coreSnapshot []coreTick
	if targetDay < 0 {
		s.activeDay = -1
		s.coreTicks = s.coreTicks[:0]
	} else {
		if !s.coreAt.IsZero() && !reset && s.activeDay >= 0 && !c.Preferences().ReduceMotion {
			dt := float32(now.Sub(s.coreAt).Seconds())
			if dt < 0 {
				dt = 0
			} else if dt > 0.05 {
				dt = 0.016
			}
			k := float32(1) - float32(math.Exp(float64(-dt/0.048)))
			found := false
			n := 0
			for _, ct := range s.coreTicks {
				if ct.day == targetDay {
					ct.weight += (1 - ct.weight) * k
					if 1-ct.weight < 0.005 {
						ct.weight = 1
					}
					found = true
					s.coreTicks[n] = ct
					n++
				} else {
					ct.weight *= 1 - k
					if ct.weight >= 0.005 {
						s.coreTicks[n] = ct
						n++
					}
				}
			}
			s.coreTicks = s.coreTicks[:n]
			if !found {
				w := k
				if 1-w < 0.005 {
					w = 1
				}
				s.coreTicks = append(s.coreTicks, coreTick{day: targetDay, weight: w})
			}
			if targetDay != s.activeDay {
				s.activeDay = targetDay
				s.anim.active.Jump(0)
			}
		} else {
			s.activeDay = targetDay
			s.coreTicks = append(s.coreTicks[:0], coreTick{day: targetDay, weight: 1})
			s.anim.active.Jump(1)
		}
		s.coreAt = now
		s.anim.active.Set(1)
		coreSnapshot = make([]coreTick, len(s.coreTicks))
		copy(coreSnapshot, s.coreTicks)
	}

	frame := frame{
		t: t, m: m, ticks: s.ticks, core: coreSnapshot,
		wave: s.wave, swell: s.swell, focus: s.focus, marks: b.cfg.marks,
		tint: b.ink(t), today: today,
		radius: min(float32(14), m.thickness/2),
		skin:   ui.Untrack(b.cfg.resolveSkin), tickFace: b.cfg.face.Tick, dock: b.cfg.dock,
	}
	if b.cfg.policy.Mode != nil {
		frame.surface = ui.Untrack(b.cfg.policy.Mode)
	}
	if d := s.discrete; d != nil {
		frame.styles = d.styles
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		f := frame
		if b.cfg.feedbackSource != nil {
			f.swell *= feedback.Resolve(ui.Untrack(func() feedback.Policy { return feedback.Read(b.cfg.feedbackSource) }), feedback.Medium, feedback.Strong, true, p.Preferences()).Gain
		}
		f.draw(p, r)
	})
}

// ink is the color the day under the pointer takes.
func (b *TimeBar) ink(t theme.Theme) sty.Color {
	if b.cfg.tint.A != 0 {
		return b.cfg.tint
	}
	return t.Foreground
}

// dayText writes the day, in the app's format, once a day rather than a frame.
func (b *TimeBar) dayText(cachedDay *time.Time, cachedText *string, day time.Time) (string, bool) {
	if cachedDay.Equal(day) {
		return *cachedText, false
	}
	*cachedDay = day
	*cachedText = b.cfg.format(day)
	return *cachedText, true
}

// fillTicks rebuilds the marks the rail's length has room for: an even grid of
// days, thinned to every few when the range is long, with each month's first
// drawn on the grid's nearest mark and standing a little longer than the days
// around it. The grid alone decides where the marks go, so the distance between
// them never changes; a month moves to the mark beside it rather than opening a
// gap in the row.
func (b *TimeBar) fillTicks(s *state, m metrics) {
	if !s.start.Equal(b.start) || !s.end.Equal(b.end) {
		s.start, s.end = b.start, b.end
		s.months = s.months[:0]
		for month := time.Date(b.start.Year(), b.start.Month(), 1, 0, 0, 0, 0, time.UTC); dayNumber(month) <= dayNumber(b.end); month = month.AddDate(0, 1, 0) {
			if dayNumber(month) < dayNumber(b.start) {
				continue
			}
			s.months = append(s.months, int(dayNumber(month)-dayNumber(b.start)))
		}
		s.span = -1
	}
	if s.span == m.span && s.n == m.days {
		return
	}
	s.span, s.n = m.span, m.days
	s.ticks = s.ticks[:0]

	if m.days <= 1 {
		s.ticks = append(s.ticks, tick{day: 0, month: true})
		return
	}
	step := m.tickStep(b.cfg.marks.MinGap)

	last := m.days - 1
	for day := 0; day <= last; day += step {
		s.ticks = append(s.ticks, tick{day: day})
	}
	if prev := s.ticks[len(s.ticks)-1].day; prev != last {
		if last-prev < (step+1)/2 && len(s.ticks) > 1 {
			s.ticks[len(s.ticks)-1].day = last
		} else {
			s.ticks = append(s.ticks, tick{day: last})
		}
	}

	// The month's first takes the mark nearest it: the grid stays even, and a
	// month is at most half a step from where it truly falls.
	for _, idx := range s.months {
		i := sort.Search(len(s.ticks), func(i int) bool { return s.ticks[i].day >= idx })
		switch {
		case i == 0:
			s.ticks[0].month = true
		case i == len(s.ticks):
			s.ticks[len(s.ticks)-1].month = true
		case s.ticks[i].day == idx:
			s.ticks[i].month = true
		case s.ticks[i].day-idx < idx-s.ticks[i-1].day:
			s.ticks[i].month = true
		default:
			s.ticks[i-1].month = true
		}
	}
}

// frame is one frame's paint: the rail as the frame laid it out, and where the
// wave and the marks are on it.
type frame struct {
	t        theme.Theme
	m        metrics
	ticks    []tick
	styles   *ui.Memo[tickStyles]
	core     []coreTick
	wave     float32
	swell    float32
	focus    float32
	marks    TickStyle
	tint     sty.Color
	today    int
	radius   float32
	skin     skin
	surface  theme.SurfaceMode
	tickFace func(sty.Color) ui.Material
	dock     Dock
}

// coreWeight returns the animated resting highlight weight (0..1) for tickDay.
func (f frame) coreWeight(tickDay int) float32 {
	for _, ct := range f.core {
		if ct.day == tickDay {
			return ct.weight
		}
	}
	return 0
}

// draw paints the marks, the day's dot and the focus mark, flush with the
// border the rail is docked to. The rail itself has no pane: what lies behind
// it reads between the marks.
func (f frame) draw(p *ui.Painter, r ui.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	ord := ordinal(f.ticks, f.wave)
	peak := peakLength(f.m.thickness)
	dayL := min(f.marks.ActiveLength, peak)
	monthL := min(f.marks.MonthLength, peak)
	tickL := min(f.marks.Length, peak)
	inkFor := func(color, fallback sty.Color) sty.Color {
		if color.A == 0 {
			return fallback
		}
		return p.Theme().Resolve(color)
	}
	dayInk := inkFor(f.marks.Color, f.t.MutedText.Alpha(dayShare))
	monthInk := inkFor(f.marks.MonthColor, f.t.MutedText.Alpha(monthShare))
	todayInk := inkFor(f.marks.TodayColor, f.t.Progress)
	var styles tickStyles
	if f.styles != nil {
		styles = f.styles.Peek()
	}
	for i, tick := range f.ticks {
		at := f.m.pos(float32(tick.day))
		base := tickL
		ink := dayInk
		if tick.month {
			base = monthL
			ink = monthInk
		}
		var local TickOverride
		if i < len(styles.slots) {
			local = styles.at(i)
			ink = inkFor(local.Color, ink)
			if local.Length > 0 && !math.IsInf(float64(local.Length), 0) {
				base = min(local.Length, peak, max(1, dayL-1))
			}
		}
		// The wave: the mark under the pointer is the longest, and the marks
		// beside it fall away along a curve, back to their own day's length
		// seven marks out. Once the pointer goes, the swell falls away and the
		// active day's mark animates in while the previous day's mark shrinks.
		d := abs(float32(i) - ord)
		waveW := waveWeight(d)
		core := f.coreWeight(tick.day)
		length := max(1, f.swell*(base+(peak-base)*waveW)+
			(1-f.swell)*(base+(dayL-base)*core))
		w := f.swell*waveW + (1-f.swell)*core
		width := max(0.5, f.marks.Width+(f.marks.ActiveWidth-f.marks.Width)*w)
		color := ink.MixOklab(f.tint, clamp(w, 0, 1))
		if tick.day == f.today {
			// Today's own mark, in the progress color rather than the day's ink.
			color = todayInk
		}
		f.mark(p, f.box(r, at, length, width, p.Scale()), color, f.markSkin(w, tick.day == f.today))
		if local.Marker {
			diameter := min(f.marks.MinGap-1, max(width, 3), f.m.thickness)
			tip := f.box(r, at, min(length+diameter, f.m.thickness), diameter, p.Scale())
			if f.m.vertical {
				if f.dock != Right {
					tip.X += tip.W - diameter
				}
				tip.W = diameter
			} else {
				if f.dock != Bottom {
					tip.Y += tip.H - diameter
				}
				tip.H = diameter
			}
			p.Fill(tip, color, diameter/2)
		}
	}

	if f.focus > 0.01 {
		const inset = 2
		ring := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
		p.Border(ring, f.t.Ring.Alpha(f.focus), 2, max(0, f.radius-inset))
	}
}

// peakLength is how long the day under the pointer stands: a share of the
// rail's thickness, so that the wave fills the rail at every size, never so
// long that it runs out of it.
func peakLength(thickness float32) float32 {
	if thickness <= 0 {
		return 0
	}
	peak := thickness * peakShare
	if thickness > 16 {
		peak = min(peak, thickness-6)
		peak = max(peak, monthLen+2)
	}
	return min(peak, thickness)
}

// waveWeight is how far a mark d marks from the day under the pointer is
// lifted toward the longest: one at the day, and the first marks beside it
// falling away quickly before the curve eases, gone seven marks out. The day
// stands clear of its neighbours and the swell trails into the rail, rather
// than stepping down evenly.
func waveWeight(d float32) float32 {
	if d >= waveSpan {
		return 0
	}
	r := 1 - d/waveSpan
	return r * r * r
}

// nearestTick is the day of the mark drawn nearest day.
func nearestTick(ticks []tick, day int) int {
	i := sort.Search(len(ticks), func(i int) bool { return ticks[i].day >= day })
	switch {
	case i == 0:
		return ticks[0].day
	case i == len(ticks):
		return ticks[len(ticks)-1].day
	case ticks[i].day == day:
		return day
	case ticks[i].day-day < day-ticks[i-1].day:
		return ticks[i].day
	default:
		return ticks[i-1].day
	}
}

// ordinal is where day, a continuous place on the rail, falls among the marks
// drawn there: 3 is the fourth mark, 3.5 halfway to the fifth.
func ordinal(ticks []tick, day float32) float32 {
	if len(ticks) == 0 {
		return 0
	}
	if len(ticks) == 1 || day <= float32(ticks[0].day) {
		return 0
	}
	last := len(ticks) - 1
	if day >= float32(ticks[last].day) {
		return float32(last)
	}
	k := sort.Search(len(ticks), func(i int) bool { return float32(ticks[i].day) >= day }) - 1
	a, b := float32(ticks[k].day), float32(ticks[k+1].day)
	return float32(k) + (day-a)/(b-a)
}

// Snap the stroke width before positioning it. Rounding both edges
// independently would give identical marks different pixel widths.
func (f frame) box(r ui.Rect, at, length, width, scale float32) ui.Rect {
	pixels := max(1, float32(math.Round(float64(width*scale))))
	width = pixels / scale
	start := func(origin float32) float32 {
		return float32(math.Round(float64((origin+at)*scale-pixels/2))) / scale
	}
	if f.m.vertical {
		x := r.X
		if f.dock == Right {
			x = r.X + r.W - length
		}
		return ui.Rect{X: x, Y: start(r.Y), W: length, H: width}
	}
	y := r.Y
	if f.dock == Bottom {
		y = r.Y + r.H - length
	}
	return ui.Rect{X: start(r.X), Y: y, W: width, H: length}
}

// A rail with more marks than the full pointer wave would otherwise
// interrupt the render pass for every hairline. Ordinary marks keep the
// same ink, geometry and glint. Custom materials own all their marks.
func (f frame) markSkin(weight float32, today bool) skin {
	if f.surface == theme.SurfaceAuto && (f.skin == skinLens || f.skin == skinLiquid) &&
		len(f.ticks) > 2*waveSpan+1 && !today && weight <= 0 {
		return skinSolid
	}
	return f.skin
}

func (f frame) mark(p *ui.Painter, box ui.Rect, color sty.Color, sk skin) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	radius := min(box.W, box.H) / 2
	radii := [4]float32{radius, radius, radius, radius}
	switch sk {
	case skinLiquid:
		face.Liquid{Style: glass.Clear, Tint: color}.
			PaintMaterial(p, box, radii)
		return
	case skinLens:
		liquid.Material{
			Style: liquid.Clear, Tint: color, Specular: true,
			Refraction: min(box.W, box.H) * 0.8,
			Bezel:      min(box.W, box.H) * 0.45,
		}.PaintMaterial(p, box, radii)
		return
	case skinCustom:
		if f.tickFace != nil && !p.Preferences().ReduceTransparency {
			if material := f.tickFace(color); material != nil {
				material.PaintMaterial(p, box, radii)
				return
			}
		}
	}
	// A tick is a single line. Retain its ink and the stronger center
	// of the shared glint without an outline around each mark.
	face.Glint(p, box, radius, color, 0.90)
}

// input takes the keys and the wheel that choose a day.
func (b *TimeBar) key(ev ui.KeyEvent) bool {
	if ui.Untrack(b.cfg.isDisabled) || b.value == nil {
		return false
	}
	step := 1
	if ev.Mods&ui.Shift != 0 {
		step = 7
	}

	if ev.Mods&^ui.Shift != 0 {
		return false
	}
	var next time.Time
	switch ev.Key {
	case ui.KeyLeft, ui.KeyUp:
		next = addDays(b.value.Peek(), -step)
	case ui.KeyRight, ui.KeyDown:
		next = addDays(b.value.Peek(), step)
	case ui.KeyPageUp:
		next = addMonths(b.value.Peek(), -1)
	case ui.KeyPageDown:
		next = addMonths(b.value.Peek(), 1)
	case ui.KeyHome:
		next = b.start
	case ui.KeyEnd:
		next = b.end
	default:
		return false
	}
	b.set(next)
	return true
}
func (b *TimeBar) wheel(ev ui.ScrollEvent) bool {
	step := 1
	if ev.Mods&ui.Shift != 0 {
		step = 7
	}
	delta := ev.DY
	if !b.cfg.dock.vertical() && abs(ev.DX) > abs(ev.DY) {
		delta = ev.DX
	} else if delta == 0 {
		delta = ev.DX
	}
	if delta == 0 {
		return false
	}
	dir := 1
	if delta < 0 {
		dir = -1
	}
	b.set(addDays(b.value.Peek(), dir*step))
	return true
}

// set moves the bar to a day, and takes the page with it.
func (b *TimeBar) set(day time.Time) {
	day = clampDay(day, b.start, b.end)
	if sameDay(day, b.value.Peek()) {
		return
	}
	b.value.Set(day)
	b.st.report = true
	b.st.driving = true
	b.st.keyNav = true
}

// scrollPos reads the offset and the extent of the container a bar drives.
func scrollPos(cfg config) (at, max float32, ok bool) {
	s := cfg.scroll
	if s == nil {
		return 0, 0, false
	}
	if cfg.scrollAxis() == AxisX {
		return s.X(), s.MaxX(), true
	}
	return s.Y(), s.MaxY(), true
}

// writeScroll puts a place on the rail, in days, on the container, in DIPs.
func writeScroll(cfg config, at float32, days int, animation ...ui.Animation) (float32, bool) {
	s := cfg.scroll
	if s == nil || days <= 1 {
		return 0, false
	}
	pos, max, ok := scrollPos(cfg)
	if !ok || max <= 0 {
		return 0, false
	}
	target := clamp(at/float32(days-1), 0, 1) * max
	if abs(target-pos) < 0.01 {
		return pos, true
	}
	if cfg.scrollAxis() == AxisX {
		s.ScrollTo(target, s.Y(), animation...)
		return target, true
	}
	s.ScrollTo(s.X(), target, animation...)
	return target, true
}

// localStart resolves a civil day even where a zone transition skips midnight.
// Date can return a time on the preceding evening in that case. The instant
// of the transition is the first valid time on the requested date.
func localStart(day time.Time, loc *time.Location) time.Time {
	y, m, d := day.Date()
	t := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if !sameDay(t, day) {
		if _, next := t.ZoneBounds(); !next.IsZero() && sameDay(next, day) {
			return next
		}
		return time.Date(y, m, d, 12, 0, 0, 0, loc)
	}
	return t
}

func startOfDay(t time.Time) time.Time { return localStart(t, t.Location()) }

// Do calendar arithmetic in UTC before resolving local clock transitions.
func addDays(t time.Time, n int) time.Time {
	y, m, d := t.Date()
	return localStart(time.Date(y, m, d+n, 0, 0, 0, 0, time.UTC), t.Location())
}

func addMonths(t time.Time, n int) time.Time {
	y, m, d := t.Date()
	last := time.Date(y, m+time.Month(n)+1, 0, 0, 0, 0, 0, time.UTC)
	return localStart(time.Date(last.Year(), last.Month(), min(d, last.Day()), 0, 0, 0, 0, time.UTC), t.Location())
}

// dayNumber is t's day as a count of days since the epoch, by the proleptic
// Gregorian calendar (Howard Hinnant's days_from_civil), so that a range's
// length is exact across daylight-saving changes and leap years alike.
func dayNumber(t time.Time) int64 {
	y, m, d := t.Date()
	year := int64(y)
	month := int64(m)
	if month <= 2 {
		year--
	}
	era := year / 400
	if year < 0 {
		era = (year - 399) / 400
	}
	yoe := year - era*400
	mp := month + 9
	if month > 2 {
		mp = month - 3
	}
	doy := (153*mp+2)/5 + int64(d) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// dayIndex is day's place in the range that starts at start.
func dayIndex(start, day time.Time) int {
	return int(dayNumber(day) - dayNumber(start))
}

// dayAt is the day i days after start, clamped to the days the range holds.
func dayAt(start time.Time, days int, at float32) time.Time {
	if days <= 1 {
		return start
	}
	i := int(math.Round(float64(at)))
	i = min(max(i, 0), days-1)
	return addDays(start, i)
}

// clampDay keeps day inside the range, on the range's own midnight.
func clampDay(day, start, end time.Time) time.Time {
	day = startOfDay(day.In(start.Location()))
	if day.Before(start) {
		return start
	}
	if day.After(end) {
		return end
	}
	return day
}

// sameDay reports whether two times fall on the same date.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	if am != b.Month() || ad != b.Day() {
		return false
	}
	return ay == b.Year()
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
