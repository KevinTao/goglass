package timebar

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// TickLevel controls how prominently a discrete tick is drawn.
type TickLevel uint8

const (
	TickDay TickLevel = iota
	TickMonth
)

// Tick is a labeled mark in a discrete rail. IDs must be unique in the list
// and stable across builds. The rail uses them as supplied, including IDs
// for entries such as photos without a capture date.
type Tick struct {
	ID    string
	Label string
	Level TickLevel
}

// DragPhase describes one stage of a discrete scrub.
type DragPhase uint8

const (
	DragStart DragPhase = iota
	DragUpdate
	DragEnd
	DragCancel
)

// DragEvent carries the target tick ID at this stage of the scrub. On
// cancellation, ID is the last target of the interrupted scrub.
type DragEvent struct {
	Phase DragPhase
	ID    string
}

// OnSeekID receives the target of a click or navigation key on a discrete
// rail. Update the highlighted ID separately, from the resulting view state.
func OnSeekID(f func(id string)) Option {
	return optionFunc(func(cfg *config) { cfg.onSeekID = f })
}

// OnDrag receives discrete scrub events. A drag starts at the pressed tick
// after the pointer moves, updates when the target changes, and ends or
// cancels exactly once. Escape, loss of pointer capture, and changes to the
// tick list cancel a drag. The handler is held for the duration of that drag.
func OnDrag(f func(DragEvent)) Option {
	return optionFunc(func(cfg *config) { cfg.onDrag = f })
}

// OnWheel hands wheel input over the discrete rail to the caller. Return
// true to consume it, or false to let enclosing scroll containers handle it.
// Without this option, wheel events pass through to the enclosing containers.
func OnWheel(f func(ui.ScrollEvent) bool) Option {
	return optionFunc(func(cfg *config) { cfg.onWheel = f })
}

// NewDiscrete builds a controlled rail in the supplied tick order. The caller
// owns activeID. An ID absent from ticks leaves the rail without a highlight.
// An empty list has no marks or input. A single tick supports clicks and keys
// with drag disabled.
// The discrete rail defaults to SM and uses the labels and levels in ticks.
// When ticks share a mark, nearby month boundaries use shorter strokes to
// keep the longer marks distinct. All dates remain selectable.
// Range-based options Scroll, OnSeek, Format, and ShowToday apply to New.
func NewDiscrete(ticks []Tick, activeID *ui.Signal[string], opts ...Option) TimeBar {
	c := ui.Current()

	cfg := options(SM, opts)
	cfg.scroll = nil
	b := TimeBar{cfg: cfg, days: len(ticks)}
	b.mount(c)
	if b.st != nil {
		if activeID == nil {
			activeID = ui.NewSignal("")
		}
		b.initDiscrete(ticks, activeID.Peek())
		loop := b.listen(c)
		if cfg.appearance != nil && b.days > 0 {
			b.bindAppearance(c)
		}
		type selection struct {
			id       string
			disabled bool
		}
		ui.Watch(func() selection { return selection{activeID.Get(), b.cfg.isDisabled()} }, func(v, _ selection) {
			b.updateDiscrete(v.id)
			loop.Start()
		})
	}
	return b
}

type discreteState struct {
	items       []Tick
	indices     map[string]int
	count       *ui.Signal[int]
	interaction *ui.Signal[tickInteraction]
	styles      *ui.Memo[tickStyles]
	months      []int
	active      int
	activeMoved bool
	keyIndex    int
	metrics     metrics
	press       discretePress
	waitRelease bool
}

type discretePress struct {
	x, y   float32
	target int
	down   bool
	moved  bool
	onDrag func(DragEvent)
}

// The list is a mount-time snapshot. A new list gets a new rail and the
// previous rail cancels its own drag on cleanup. Active changes only look up
// the new ID, even on long compressed timelines.
func (b *TimeBar) initDiscrete(items []Tick, activeID string) {
	d := &discreteState{items: slices.Clone(items), active: -1, keyIndex: -1}
	b.st.discrete = d
	if len(items) > 0 {
		d.indices = make(map[string]int, len(items))
	}
	for i, tick := range items {
		d.indices[tick.ID] = i
		if tick.Level == TickMonth {
			d.months = append(d.months, i)
		}
	}
	b.updateDiscrete(activeID)
	d.activeMoved = false
}

func (b *TimeBar) updateDiscrete(activeID string) {
	s, d := b.st, b.st.discrete
	if ui.Untrack(b.cfg.isDisabled) {
		d.waitRelease = s.cancelDiscrete() || d.waitRelease
	}
	if !ui.Untrack(b.Focused) || ui.Untrack(b.cfg.isDisabled) {
		d.keyIndex = -1
	}
	active, ok := d.indices[activeID]
	if !ok {
		active = -1
	}
	d.activeMoved = active != d.active
	d.active = active
	if b.cfg.dock.vertical() {
		b.Orientation(ui.Vertical)
	} else {
		b.Orientation(ui.Horizontal)
	}
	if active >= 0 {
		b.Element.Range(0, float64(b.days-1), float64(active)).Step(1).Value(d.items[active].Label)
	} else {
		b.Element.Value("")
	}
}

func (s *state) cancelDiscrete() bool {
	d := s.discrete
	p := d.press
	if !p.down {
		return false
	}
	d.press = discretePress{}
	s.preview = false
	if p.moved && len(d.items) > 1 && p.onDrag != nil {
		p.onDrag(DragEvent{Phase: DragCancel, ID: d.items[p.target].ID})
	}
	return true
}

func (b *TimeBar) inputDiscrete(ev ui.PointerEvent) bool {
	s := b.st
	d := s.discrete
	if d == nil {
		return false
	}
	if d.waitRelease {
		if ev.Kind == ui.PointerPress || ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
			d.waitRelease = false
		} else {
			return false
		}
	}
	if ui.Untrack(b.cfg.isDisabled) || len(d.items) == 0 {
		return false
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 && d.metrics.length > 0 {
			d.keyIndex = -1
			d.press = discretePress{x: ev.X, y: ev.Y, target: d.pointerTick(ev), down: true, onDrag: b.cfg.onDrag}
			return true
		}
	case ui.PointerMove:
		if ev.Button == 0 && d.press.down {
			d.movePointer(ev)
			return true
		}
	case ui.PointerRelease, ui.PointerCancel:
		if ev.Button == 0 && d.press.down {
			if ev.Kind == ui.PointerCancel {
				return s.cancelDiscrete()
			}
			p := d.press
			d.press = discretePress{}
			id := d.items[d.pointerTick(ev)].ID
			if !p.moved && b.cfg.onSeekID != nil {
				b.cfg.onSeekID(id)
			} else if p.moved && len(d.items) > 1 && p.onDrag != nil {
				p.onDrag(DragEvent{Phase: DragEnd, ID: id})
			}
			return true
		}
	}
	return false
}

func (d *discreteState) pointerTick(ev ui.PointerEvent) int {
	main := ev.X
	if d.metrics.vertical {
		main = ev.Y
	}
	return d.metrics.tickAt(main)
}

func (m metrics) tickAt(main float32) int {
	return int(math.Round(float64(m.day(main))))
}

func (d *discreteState) movePointer(ev ui.PointerEvent) {
	p := &d.press
	if !p.moved {
		const dragSlop = 3
		if abs(ev.X-p.x)+abs(ev.Y-p.y) < dragSlop {
			return
		}
		p.moved = true
		if len(d.items) > 1 && p.onDrag != nil {
			p.onDrag(DragEvent{Phase: DragStart, ID: d.items[p.target].ID})
		}
	}
	if !p.down || len(d.items) == 1 {
		return
	}
	if target := d.pointerTick(ev); target != p.target {
		p.target = target
		if p.onDrag != nil {
			p.onDrag(DragEvent{Phase: DragUpdate, ID: d.items[target].ID})
		}
	}
}

func (b *TimeBar) seekDiscreteKey(ev ui.KeyEvent) bool {
	if ev.Mods&^ui.Shift != 0 {
		return false
	}
	s := b.st
	d := s.discrete
	last := len(d.items) - 1
	next := d.keyIndex
	if next < 0 {
		next = d.active
	}
	step := 0
	switch ev.Key {
	case ui.KeyLeft, ui.KeyUp:
		step = -1
	case ui.KeyRight, ui.KeyDown:
		step = 1
	case ui.KeyPageUp:
		step = -3
	case ui.KeyPageDown:
		step = 3
	case ui.KeyHome:
		next = 0
	case ui.KeyEnd:
		next = last
	default:
		return false
	}
	switch {
	case next < 0 && step < 0:
		next = last
	case next < 0:
		next = 0
	default:
		next = min(max(next+step, 0), last)
	}
	d.keyIndex = next
	s.keyNav = true
	s.preview = false
	if b.cfg.onSeekID != nil {
		b.cfg.onSeekID(d.items[next].ID)
	}
	return true
}

func (b *TimeBar) paintDiscrete(c *ui.Context, t theme.Theme, m metrics) {
	el, s := b.Element, b.st
	d := s.discrete
	x, y, over := s.pointer.X, s.pointer.Y, s.hover
	over = over && !ui.Untrack(b.cfg.isDisabled)
	main := x
	if m.vertical {
		main = y
	}
	held := d.press.down
	dragging := held && d.press.moved && b.days > 1
	s.trackSpread(el, &m, main, over || held)
	s.trackHover(main, over)
	previewing := !d.waitRelease && (held || (over && s.preview))
	labelIndex := d.active
	if d.keyIndex >= 0 {
		labelIndex = d.keyIndex
	}
	if previewing {
		labelIndex = d.metrics.tickAt(main)
		if dragging {
			labelIndex = d.press.target
			s.anim.wave.Jump(float32(labelIndex))
		} else {
			s.anim.wave.Animate(float32(labelIndex), previewSpring)
		}
	} else {
		s.anim.wave.Animate(float32(max(d.active, 0)), seekSpring)
	}
	at := m.pos(float32(max(labelIndex, 0)))
	if dragging {
		at = main
	}
	b.paintChrome(c, over, held, previewing, d.activeMoved)
	if labelIndex >= 0 {
		b.paintLabel(c, previewing, dragging, at, func() PreviewValue {
			tick := d.items[labelIndex]
			return PreviewValue{Text: tick.Label, Index: labelIndex, Tick: tick, Dragging: dragging}
		})
	} else if s.labelShown {
		s.hideLabel()
	}
	if d.interaction != nil {
		preview := -1
		if previewing {
			preview = labelIndex
		}
		d.interaction.Set(tickInteraction{d.active, preview, dragging})
	}
	b.paintDiscreteTicks(c, t, m, dragging)
}

// Only the drawing uses the smaller grid. The pointer, label and wave spring
// keep their positions in the full list, even when several IDs share a mark.
func (b *TimeBar) paintDiscreteTicks(c *ui.Context, t theme.Theme, m metrics, dragging bool) {
	s, d := b.st, b.st.discrete
	count := min(b.days, 1+int(m.span/b.cfg.marks.MinGap))
	last := max(b.days-1, 1)
	slot := func(index int) int {
		return slotOf(index, count, b.days)
	}

	// Neither the active ID nor a drag changes the spacing or month marks.
	resized := len(s.ticks) != count
	if resized {
		s.ticks = s.ticks[:0]
		for i := range count {
			s.ticks = append(s.ticks, tick{day: i})
		}
		// On a compressed rail, a month boundary in every slot would turn
		// the whole grid into long marks. Only emphasize real boundaries,
		// leaving room for short marks between them.
		stride := 1
		if count < b.days {
			const monthGap = 20 // DIPs, five default tick intervals
			stride = max(2, int(math.Ceil(monthGap/float64(b.cfg.marks.MinGap))))
		}
		next := 0
		for _, index := range d.months {
			if i := slot(index); i >= next {
				s.ticks[i].month = true
				next = i + stride
			}
		}
	}

	if d.count != nil {
		d.count.Set(count)
	}
	active := -1
	if d.active >= 0 {
		active = slot(d.active)
	}
	s.wave = s.anim.wave.Peek() * float32(count-1) / float32(last)
	if dragging {
		s.wave = float32(slot(d.press.target))
	}
	m.days = count
	b.paintTicks(c, t, m, active, -1, resized)
}
