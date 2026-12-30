// Package gallery displays a virtualized horizontal sequence of equal-height
// images. New writes the current zero-based index back to active, so a
// filmstrip can share it without forwarding change events.
//
//	gallery.New(active, nil, gallery.Items(photos), gallery.ItemHeight(210),
//		gallery.OnVisibleRange(prefetch), gallery.Snap(true))
package gallery

import (
	"fmt"
	"slices"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// Item holds lightweight metadata. Supply unique, nonempty IDs for stable
// anchors. Label defaults to ID or the one-based position. AspectRatio is
// width divided by height. Image must already be available for painting.
type Item struct {
	ID, Label   string
	AspectRatio float32
	Image       ui.ImageSource
}

// Slot exposes the latest data of a retained item. Call the readers from
// bindings, including after a reorder. Mounted slots include the buffer.
type Slot struct {
	Item     func() Item
	Index    func() int
	Selected func() bool
}

// Gallery embeds the focusable list box and owns no image cache.
type Gallery struct {
	ui.Element
	scroll func(string) bool
}

// ScrollToID selects and centers the first matching ID without OnChange.
// Call from the UI thread. Missing IDs and unmounted galleries return false.
func (g Gallery) ScrollToID(id string) bool {
	return g.Valid() && id != "" && g.scroll(id)
}

// Size sets the default item height.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists the supported height presets.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "SM"
	case LG:
		return "LG"
	}
	return "MD"
}
func (s Size) apply(c *config) { c.size = s }

// Option configures a gallery.
type Option interface{ apply(*config) }
type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

type config struct {
	size                     Size
	items                    func() []Item
	height, gap              func() float32
	direction                func() ui.Direction
	snap, keyboard, disabled func() bool
	name                     string
	change                   func(int)
	visible                  func(int, int)
	content, overlay         func(Slot)
}

// Items replaces the initial slice. Publish a new list after edits.
func Items[V ui.ListValue[Item]](v V) Option {
	return optionFunc(func(c *config) { c.items = values.List[Item](v) })
}

// ItemHeight overrides SM/MD/LG (120/180/260 DIPs). Nonpositive or nonfinite
// values fall back to 180. Valid heights are clamped to 1..4096.
func ItemHeight[V values.Float32Value](v V) Option {
	return optionFunc(func(c *config) { c.height = values.Float32(v) })
}

// ItemGap sets the space between items (default 8, clamped to 0..4096 DIPs).
func ItemGap[V values.Float32Value](v V) Option {
	return optionFunc(func(c *config) { c.gap = values.Float32(v) })
}

// Direction sets visual reading order, defaulting to the window's direction.
// A change mirrors coordinates without reversing the data or active index.
func Direction[V interface {
	ui.Direction | func() ui.Direction | *ui.Signal[ui.Direction] | *ui.Memo[ui.Direction] | *ui.Async[ui.Direction]
}](v V) Option {
	return optionFunc(func(c *config) {
		switch x := any(v).(type) {
		case ui.Direction:
			c.direction = func() ui.Direction { return x }
		case ui.Reader[ui.Direction]:
			c.direction = x.Get
		case func() ui.Direction:
			c.direction = x
		}
	})
}

// Snap centers the current image after a drag or wheel pause. Default false.
func Snap[V ui.BoolValue](v V) Option { return optionFunc(func(c *config) { c.snap = values.Bool(v) }) }

// KeyboardNav enables arrow, Home and End keys (default true).
func KeyboardNav[V ui.BoolValue](v V) Option {
	return optionFunc(func(c *config) { c.keyboard = values.Bool(v) })
}

// Disabled blocks user input while still allowing programmatic positioning.
func Disabled[V ui.BoolValue](v V) Option {
	return optionFunc(func(c *config) { c.disabled = values.Bool(v) })
}

// Name sets the accessible list name, default "Gallery".
func Name(name string) Option { return optionFunc(func(c *config) { c.name = name }) }

// OnChange runs after each user-initiated index change, never during sync.
func OnChange(fn func(int)) Option { return optionFunc(func(c *config) { c.change = fn }) }

// OnVisibleRange reports the half-open visible data range, excluding the
// two-item buffer on either side. An empty viewport reports (0,0).
func OnVisibleRange(fn func(first, end int)) Option {
	return optionFunc(func(c *config) { c.visible = fn })
}

// Content replaces the default image for valid ratios. Builders run once per
// mount and may register ui.OnCleanup to cancel application work.
func Content(fn func(Slot)) Option { return optionFunc(func(c *config) { c.content = fn }) }

// Overlay adds non-interactive, clipped content above the image or placeholder.
func Overlay(fn func(Slot)) Option { return optionFunc(func(c *config) { c.overlay = fn }) }

// New follows active and automatically writes back navigation and index
// repairs. With nil active it uses private state. Empty lists reset to zero.
// Reordering keeps the active ID unless the caller also changes the index.
// Deletion takes the successor at the old index or the new last item.
// Missing/duplicate IDs after the first use positional identity. Widths
// outside 1..32768 DIPs or nonfinite ratios render square placeholders.
func New(active *ui.Signal[int], items []Item, opts ...Option) Gallery {
	c := ui.Current()
	cfg := config{size: MD, name: "Gallery", direction: c.Direction, gap: values.Float32(8), keyboard: values.Bool(true), snap: values.Bool(false), disabled: values.Bool(false)}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if cfg.items == nil {
		cfg.items = values.List[Item](slices.Clone(items))
	}
	if active == nil {
		active = ui.NewSignal(0)
	}
	if cfg.height == nil {
		h := float32(180)
		switch cfg.size {
		case SM:
			h = 120
		case LG:
			h = 260
		}
		cfg.height = values.Float32(h)
	}
	data := ui.NewMemo(func() *layout { return measure(cfg.items(), cfg.height(), cfg.gap()) })
	root := ui.Box().Role(ui.RoleListBox).Label(cfg.name).Focusable().Disabled(cfg.disabled).
		Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Height(func() float32 { return data.Get().height }), sty.Shrink(0), sty.Overflow(sty.Clip))
	size := root.Size()
	rtl := func() bool { return cfg.direction() == ui.RightToLeft }
	center := ui.NewAnimated(0, motion.Timed(160*time.Millisecond, ui.EaseOut))
	var stop func()
	var down, dragging, gesture bool
	cancel := func() {
		if stop != nil {
			stop()
			stop = nil
		}
	}
	ui.OnCleanup(cancel)
	// Keep user scroll and programmatic changes distinct. The tracked
	// index is updated before Set, including during synchronous callbacks.
	anchored := -1
	type anchor struct {
		l             *layout
		i             int
		disabled, rtl bool
	}
	ui.Watch(func() anchor {
		return anchor{data.Get(), active.Get(), cfg.disabled(), rtl()}
	}, func(next, prev anchor) {
		if next.l == prev.l && next.i == anchored && next.disabled == prev.disabled && next.rtl == prev.rtl {
			return
		}
		cancel()
		down, gesture = false, false
		l, i := next.l, next.i
		if prev.l != nil && prev.l != l && i == prev.i && i >= 0 && i < len(prev.l.rows) {
			if pos, ok := l.index[prev.l.rows[i].key]; ok {
				i = pos
			}
		}
		i = max(0, min(i, len(l.rows)-1))
		anchored = i
		if len(l.rows) > 0 {
			center.Jump(l.rows[i].center())
		} else {
			center.Jump(0)
		}
		if next.i != i {
			active.Set(i)
		}
	})
	choose := func(i int, user bool) {
		if i < 0 || i >= len(data.Peek().rows) {
			return
		}
		anchored = i
		if i != active.Peek() {
			active.Set(i)
			if user {
				root.SetChanged()
				if cfg.change != nil {
					cfg.change(i)
				}
			}
		}
	}
	position := func(i int, user bool) {
		cancel()
		down, gesture = false, false
		l := data.Peek()
		if i < 0 || i >= len(l.rows) {
			return
		}
		center.Jump(l.rows[i].center())
		choose(i, user)
	}
	settle := func() {
		cancel()
		l := data.Peek()
		if i := l.nearest(center.Peek()); i >= 0 && ui.Untrack(cfg.snap) {
			center.Set(l.rows[i].center())
		}
	}
	move := func(x float32) bool {
		l := data.Peek()
		x = l.limit(x)
		if !finite(x) || len(l.rows) == 0 || x == center.Peek() {
			return false
		}
		center.Jump(x)
		choose(l.nearest(x), true)
		return true
	}
	root.OnScroll(func(ev ui.ScrollEvent) bool {
		if down || ui.Untrack(cfg.disabled) {
			return false
		}
		switch ev.Phase {
		case ui.ScrollBegan, ui.ScrollMoved:
			gesture = true
			cancel()
		case ui.ScrollEnded, ui.ScrollCanceled:
			gesture = false
			cancel()
			if ui.Untrack(cfg.snap) {
				stop = c.After(120*time.Millisecond, settle)
			}
		}
		d := ev.DX
		if d == 0 {
			d = ev.DY
		} else if ui.Untrack(rtl) {
			d = -d
		}
		if d == 0 || !move(center.Peek()+d) {
			return false
		}
		cancel()
		if !gesture && ui.Untrack(cfg.snap) {
			stop = c.After(120*time.Millisecond, settle)
		}
		return true
	})
	var start, origin float32
	root.OnPointer(func(e ui.PointerEvent) {
		if e.Button != 0 || ui.Untrack(cfg.disabled) {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			cancel()
			center.Stop()
			gesture = false
			start, origin = e.X, center.Peek()
			down, dragging = true, false
			root.Focus(ui.FocusOptions{PreventScroll: true})
		case ui.PointerMove:
			if !down {
				return
			}
			d := start - e.X
			if !dragging && d < 4 && d > -4 {
				return
			}
			dragging = true
			if ui.Untrack(rtl) {
				d = -d
			}
			move(origin + d)
		case ui.PointerRelease, ui.PointerCancel:
			if !down {
				return
			}
			down = false
			if dragging || e.Kind == ui.PointerCancel {
				settle()
				return
			}
			b := root.LayoutBounds()
			if e.X < 0 || e.X >= b.W || e.Y < 0 || e.Y >= b.H {
				return
			}
			d := e.X - b.W/2
			if ui.Untrack(rtl) {
				d = -d
			}
			x := center.Peek() + d
			l := data.Peek()
			if i := l.nearest(x); i >= 0 && x >= l.rows[i].left && x < l.rows[i].right {
				position(i, true)
			}
		}
	})
	root.OnKey(func(e ui.KeyEvent) bool {
		if e.Mods != 0 || !ui.Untrack(cfg.keyboard) || ui.Untrack(cfg.disabled) {
			return false
		}
		n := len(data.Peek().rows)
		if n == 0 {
			return false
		}
		i := active.Peek()
		switch e.Key {
		case ui.KeyLeft, ui.KeyRight:
			if (e.Key == ui.KeyRight) != ui.Untrack(rtl) {
				i++
			} else {
				i--
			}
		case ui.KeyHome:
			i = 0
		case ui.KeyEnd:
			i = n - 1
		default:
			return false
		}
		position(min(n-1, max(0, i)), true)
		return true
	})
	visible := ui.NewMemo(func() interval { return data.Get().visible(center.Get(), size.Get().Width) })
	if cfg.visible != nil {
		ui.Watch(visible.Get, func(v, _ interval) { cfg.visible(v.first, v.end) })
	}
	readTheme := theme.Track(c)
	root.Children(func() {
		keys := ui.NewMemoFunc(func() []key {
			l, v := data.Get(), visible.Get()
			if size.Get().Width <= 0 {
				return nil
			}
			first, end := max(0, v.first-2), min(len(l.rows), v.end+2)
			out := make([]key, 0, end-first)
			for i := first; i < end; i++ {
				out = append(out, l.rows[i].key)
			}
			return out
		}, slices.Equal)
		ui.For(keys.Get, func(k key) key { return k }, func(k key) {
			index := func() int {
				if i, ok := data.Get().index[k]; ok {
					return i
				}
				return -1
			}
			row := func() entry {
				if i := index(); i >= 0 {
					return data.Get().rows[i]
				}
				return entry{}
			}
			slot := Slot{Item: func() Item { return row().item }, Index: index, Selected: func() bool { return active.Get() == index() }}
			cell := ui.Box().IgnoreInput(true).Role(ui.RoleOption).OnClick(func() {
				if !ui.Untrack(cfg.disabled) {
					position(ui.Untrack(index), true)
				}
			}).Checked(slot.Selected).Label(func() string {
				it := slot.Item()
				if it.Label != "" {
					return it.Label
				}
				if it.ID != "" {
					return it.ID
				}
				return fmt.Sprintf("Photo %d", index()+1)
			}).Style(sty.Position(sty.Absolute), sty.Top(0), sty.Height(sty.Fill), sty.Overflow(sty.Clip), sty.Radius(8),
				sty.Width(func() float32 { e := row(); return e.right - e.left }), sty.Left(func() float32 {
					e := row()
					if rtl() {
						return size.Get().Width/2 + center.Get() - e.right
					}
					return size.Get().Width/2 + e.left - center.Get()
				}))
			ui.Effect(func() {
				if slot.Selected() {
					root.ActiveDescendant(cell)
				}
				cell.PositionInSet(index()+1, len(data.Get().rows))
				readTheme()
				cell.Repaint()
			})
			cell.Draw(func(p *ui.Painter, r ui.Rect) {
				e := ui.Untrack(row)
				if !e.valid || e.item.Image == nil {
					p.Fill(r, ui.Untrack(readTheme).MutedText.Alpha(.16), 8)
				}
				if cfg.content == nil && e.valid && e.item.Image != nil {
					p.Clip(r, 8, func() { p.Image(e.item.Image, r, ui.Contain) })
				}
			})
			cell.Children(func() {
				if cfg.content != nil {
					ui.Show(func() bool { return row().valid }, func() { cfg.content(slot) })
				}
				if cfg.overlay != nil {
					cfg.overlay(slot)
				}
			})
			cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if ui.Untrack(slot.Selected) {
					p.Border(r, ui.Untrack(readTheme).Progress, 2, 8)
				}
			})
		})
	})
	return Gallery{root, func(id string) bool {
		i, ok := data.Peek().index[key{id: id}]
		if ok {
			position(i, false)
		}
		return ok
	}}
}
