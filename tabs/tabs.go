// Package tabs draws a glass tab bar: a tray of glass holding a row of tabs,
// with a selection pane that slides to the chosen tab. The pane is painted
// under the labels, as the reference implementation's GlassTabsIndicator is,
// and it is a material of its own: the stylesheet's solid pane, mygo's glass
// plugin, or goglass's own Liquid Glass.
//
//	selected := 0
//	bar := tabs.New(c, &selected, []tabs.Item{
//		{Label: "Overview"},
//		{Label: "Activity"},
//		{Label: "Settings"},
//	}, tabs.MD, tabs.Lens(true), tabs.Name("Sections"))
//
// The tabs keep mygo's tab behaviour: a click chooses one, and while one has
// the focus Left, Right, Home and End move the choice, past disabled tabs.
package tabs

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Style is the glass the bar is drawn with.
type Style uint8

const (
	// styleSolid is the stylesheet's pane: a translucent fill, a backdrop
	// blur, a line of light along the top and a hairline round it.
	styleSolid Style = iota
	// styleLiquid is mygo's glass plugin: a frosted pane whose edge bends
	// what is behind it, lit along its rim.
	styleLiquid
	// styleLens is goglass's Liquid Glass: a clear lens with the reference
	// implementation's optics.
	styleLens
)

// Size is the height of the tray.
type Size uint8

const (
	// SM is a bar 28 DIPs tall.
	SM Size = iota
	// MD is a bar 32 DIPs tall: the default.
	MD
	// LG is a bar 36 DIPs tall.
	LG
)

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case LG:
		return "lg"
	}
	return "md"
}

// height returns the bar's height in DIPs.
func (s Size) height() float32 {
	switch s {
	case SM:
		return 28
	case LG:
		return 36
	}
	return 32
}

// Item is one tab.
type Item struct {
	// Label is what the tab reads, and its accessible name.
	Label string
	// Name is the accessible name of a tab showing only an icon.
	Name string
	// Leading is an icon shown before the label.
	Leading *ui.SVG
	// Disabled leaves the tab out of the pointer's and the keys' way.
	Disabled bool
}

// Option configures a tab bar before New builds it. A Style helper and a Size
// are options too.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the stylesheet's pane, or the next style when it is false.
func Solid(on bool) Option {
	return optionFunc(func(c *config) {
		if on {
			c.style = styleSolid
		}
	})
}

// Liquid draws the bar on mygo's glass plugin.
func Liquid(on bool) Option {
	return optionFunc(func(c *config) {
		if on {
			c.style = styleLiquid
		}
	})
}

// Lens draws the bar on goglass's Liquid Glass, with its own optics.
func Lens(on bool) Option {
	return optionFunc(func(c *config) {
		if on {
			c.style = styleLens
		}
	})
}

// LiquidWith draws the bar on materials of your own: one for the tray and one
// for the pane lying in it.
func LiquidWith(face func(theme.Theme) (tray, pane ui.Material)) Option {
	return optionFunc(func(c *config) {
		c.style = styleLiquid
		c.face = face
	})
}

// apply makes a Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

// Labels makes an item of each label, for a bar that needs nothing else:
//
//	tabs.New(c, &selected, tabs.Labels("One", "Two", "Three"))
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i] = Item{Label: label}
	}
	return items
}

// Name is the tab list's accessible name, as ARIA's aria-label gives it.
func Name(name string) Option {
	return optionFunc(func(c *config) { c.label = name })
}

// OnChange runs fn after the view builds when the choice changed, as
// Element.OnChange does.
func OnChange(fn func(int)) Option {
	return optionFunc(func(c *config) { c.onChange = fn })
}

type config struct {
	style    Style
	size     Size
	label    string
	face     func(theme.Theme) (ui.Material, ui.Material)
	onChange func(int)
}

// Tabs is a built tab bar. It is a ui.Element, so Grow, Width and the rest of
// mygo's API still apply to it.
type Tabs struct {
	ui.Element
	selected *int
}

// Selected reports the tab chosen, or 0 for a bar that was never built.
func (t Tabs) Selected() int {
	if t.selected == nil {
		return 0
	}
	return *t.selected
}

// The tray's padding, in DIPs: the pane inside it is the bar's height less this
// on each side.
const listPad = 3

// New builds a tab bar choosing *selected among items. *selected must point to
// an int; the bar clamps it into the items' range. The style defaults to Solid
// and the size to MD.
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Tabs {
	cfg := config{style: styleSolid, size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	parts := ui.TabsBase(c, selected, len(items))
	list := parts.List
	if !list.Valid() {
		return Tabs{}
	}
	label := cfg.label
	if label == "" {
		label = "Sections"
	}
	list.Label(label)
	height := cfg.size.height()
	tabHeight := height - 2*listPad
	radius := height / 2
	list.Padding(listPad).Gap(0).Shrink(0).AlignItems(ui.Center).Radius(radius)
	styleTray(list, cfg, t)

	tabs := make([]ui.Element, len(items))
	// The tabs are the list's children: built inside Children, the context's
	// parent is the list, so parts.Tab(i) puts each one in it.
	list.Children(func() {
		for i, item := range items {
			tab := parts.Tab(i).Height(tabHeight).Padding(0, 10).Radius(tabHeight / 2)
			tab.Shrink(0).Center()
			name := item.Label
			if name == "" {
				name = item.Name
			}
			if name != "" {
				tab.Label(name)
			}
			if item.Disabled {
				tab.Disabled(true)
			}
			weight := 500
			color := t.MutedText
			if i == *selected {
				weight = 600
				color = t.Foreground
			}
			tab.TextColor(color)
			tab.Children(func() {
				tabContent(c, item, weight)
			})
			tabs[i] = tab
		}
	})

	// A press holds the bar down; a drag that moves between tabs chooses the
	// one it is over. mygo reports the press on the tab it started on, and the
	// drag through Dragged, which lasts until the pointer lets go.
	pointerX, _, _ := list.PointerPosition()
	pressedIndex, dragging := -1, false
	for i := range tabs {
		if pressedIndex < 0 && tabs[i].Pressed() {
			pressedIndex = i
		}
		if _, _, ok := tabs[i].Dragged(); ok {
			dragging = true
		}
	}
	down := pressedIndex >= 0 || dragging
	hold := ui.Local(list, "gg:tabs-hold", func() time.Time { return time.Time{} })
	if down {
		*hold = c.Now().Add(80 * time.Millisecond)
	}
	// A click, which lets go at once, still gives the bar its bump.
	grown := down || c.Now().Before(*hold)
	grow := list.AnimateTo("gg:tabs-grow", boolFloat(grown), ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut})

	press := ui.Local(list, "gg:tabs-press", func() drag { return drag{from: *selected} })
	switch {
	case pressedIndex >= 0 && !press.active:
		press.active, press.moved = true, false
		press.from, press.start, press.x = pressedIndex, pointerX, pointerX
	case press.active && (dragging || pressedIndex >= 0):
		press.x = pointerX
		if abs(pointerX-press.start) > 4 {
			press.moved = true
		}
		if press.moved {
			if i := tabAt(tabs, list.LayoutBounds().X, pointerX); i >= 0 && i != *selected && !items[i].Disabled {
				*selected = i
			}
		}
	case press.active:
		// The pointer let go: the tab it settled on takes the focus.
		press.active = false
		if press.moved && *selected >= 0 && *selected < len(tabs) {
			tabs[*selected].Focus()
		}
	}

	reduceMotion := c.Preferences().ReduceMotion
	if grow > 0 && !reduceMotion {
		scale := 1 + 0.06*grow
		list.Scale(scale, scale)
		if press.active {
			// The bar leans after the pointer, a little and no further.
			lean := max(-8, min((pointerX-press.start)*0.12*grow, 8))
			list.Translate(lean, 0)
		}
	}
	// The highlight the bar wears while it is held, at the pointer, as the
	// reference's interactive glass does.
	light, lightX, lightY := glow.Apply(list, down)

	state := ui.Local(list, "gg:tabs-pane", func() indicator { return indicator{} })
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		if cfg.style == styleSolid && cfg.face == nil {
			p.Stroke(r, t.Edge, radius, 1)
		}
		drawPane(p, r, tabs, *selected, cfg, t, state, press)
		glow.Draw(p, r, radius, r.X+lightX, r.Y+lightY, light, t.Dark)
	})

	if cfg.onChange != nil {
		last := ui.Local(list, "gg:tabs-last", func() int { return *selected })
		if *last != *selected {
			chosen := *selected
			*last = chosen
			list.OnChange(func() { cfg.onChange(chosen) })
		}
	}
	return Tabs{Element: list, selected: selected}
}

// tabContent builds a tab's icon and label.
func tabContent(c *ui.Context, item Item, weight int) {
	row := ui.Row(c).Gap(6).AlignItems(ui.Center)
	row.Children(func() {
		if item.Leading != nil {
			ui.Icon(c, item.Leading).Size(14, 14)
		}
		if item.Label != "" {
			ui.Text(c, item.Label).FontSize(12).FontWeight(weight).SingleLine()
		}
	})
}

// styleTray gives the tray its glass and its finish.
func styleTray(list ui.Element, cfg config, t theme.Theme) {
	if cfg.face != nil {
		tray, _ := cfg.face(t)
		list.Material(tray)
		return
	}
	switch cfg.style {
	case styleLiquid:
		list.Material(glass.Glass{Style: glass.Clear, Tint: t.Control.Alpha(0.22)})
	case styleLens:
		list.Material(liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true,
			Tint: t.Control.Alpha(0.18),
		})
	default:
		// The tray is the muted fill over the page, with the line of light
		// along its top edge; its hairline is painted in the pane's Draw, so
		// that it takes no room from the tabs inside it.
		list.Material(solidPane{fill: t.Muted, blur: t.ControlBlur}).
			InsetShadow(0, 1, 0, 0, t.ControlRim).
			Shadow(0, 1, 2, 0, t.Contact)
	}
}

// solidPane paints a backdrop blur and then a translucent fill, as a control
// of the stylesheet does.
type solidPane struct {
	fill ui.Color
	blur float32
}

func (m solidPane) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if m.blur > 0 {
		glass.Blur{Radius: m.blur}.PaintMaterial(p, box, radii)
	}
	p.FillRadii(box, radii, m.fill)
}

// indicator is where the selection pane is drawn, eased from one tab to the
// next. It lives on the list element, so it survives the view being built anew.
type indicator struct {
	x, y, w, h float32
	last       time.Time
	ready      bool
}

// step moves the pane toward a target and reports whether it is still moving.
func (s *indicator) step(now time.Time, x, y, w, h float32, snap bool) bool {
	if !s.ready || snap {
		s.x, s.y, s.w, s.h = x, y, w, h
		s.last, s.ready = now, true
		return false
	}
	dt := now.Sub(s.last).Seconds()
	if dt <= 0 || dt > 0.1 {
		dt = 1.0 / 60
	}
	s.last = now
	// An exponential approach, about 60 ms to settle: quick enough to read as
	// the pane following the choice, without the overshoot of a spring on a
	// control this small.
	k := float32(1 - math.Exp(-dt/0.06))
	s.x += (x - s.x) * k
	s.y += (y - s.y) * k
	s.w += (w - s.w) * k
	s.h += (h - s.h) * k
	moving := abs(x-s.x) > 0.05 || abs(y-s.y) > 0.05 || abs(w-s.w) > 0.05 || abs(h-s.h) > 0.05
	if !moving {
		s.x, s.y, s.w, s.h = x, y, w, h
	}
	return moving
}

// drag is a press that may move between tabs: where it started, where the
// pointer is, and whether it moved far enough to be a drag rather than a click.
type drag struct {
	active bool
	moved  bool
	from   int
	start  float32
	x      float32
}

// drawPane paints the pane under the labels of the chosen tab.
// tabs[i].LayoutBounds is the layout of this frame, while r is the list's box.
func drawPane(p *ui.Painter, r ui.Rect, items []ui.Element, selected int, cfg config, t theme.Theme, s *indicator, d *drag) {
	if s == nil || selected < 0 || selected >= len(items) {
		return
	}
	if d != nil && d.active && d.moved {
		if band(d, r, items) {
			paintPane(p, bandBox(d, r, items), cfg, t)
			p.AnimationFrame()
			return
		}
	}
	b := items[selected].LayoutBounds()
	if b.W <= 0 || b.H <= 0 || r.W <= 0 || r.H <= 0 {
		p.AnimationFrame()
		return
	}
	moving := s.step(p.Now(), b.X-r.X, b.Y-r.Y, b.W, b.H, p.Preferences().ReduceMotion)
	box := ui.Rect{X: r.X + s.x, Y: r.Y + s.y, W: s.w, H: s.h}
	if box.W <= 0 || box.H <= 0 {
		return
	}
	paintPane(p, box, cfg, t)
	if moving {
		p.AnimationFrame()
	}
}

// band reports whether a drag has a pane to draw between the tab it started on
// and the pointer.
func band(d *drag, r ui.Rect, items []ui.Element) bool {
	if d.from < 0 || d.from >= len(items) || r.W <= 0 {
		return false
	}
	b := items[d.from].LayoutBounds()
	return b.W > 0 && b.H > 0
}

// bandBox is the pane while a drag moves it: a band from the tab the press
// started on to the pointer, so the bar shows what would be chosen, rather than
// a pane that jumps when the press is let go.
func bandBox(d *drag, r ui.Rect, items []ui.Element) ui.Rect {
	b := items[d.from].LayoutBounds()
	w := b.W
	left := b.X - r.X
	right := left + b.W
	if d.x > left+b.W/2 {
		right = max(right, d.x+w/2)
	} else {
		left = min(left, d.x-w/2)
	}
	left = max(0, min(left, r.W))
	right = max(0, min(right, r.W))
	return ui.Rect{X: r.X + left, Y: b.Y, W: max(right-left, w*0.5), H: b.H}
}

// paintPane paints the pane of the chosen tab in the bar's style.
func paintPane(p *ui.Painter, box ui.Rect, cfg config, t theme.Theme) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	radius := box.H / 2
	radii := [4]float32{radius, radius, radius, radius}
	if cfg.face != nil {
		_, pane := cfg.face(t)
		pane.PaintMaterial(p, box, radii)
	} else {
		switch cfg.style {
		case styleLiquid:
			glass.Glass{Style: glass.Clear, Tint: t.Card.Alpha(0.38)}.PaintMaterial(p, box, radii)
		case styleLens:
			liquid.Material{
				Style: liquid.Clear, Refraction: 16, Bezel: 10, Specular: true,
				Tint: t.Card.Alpha(0.30),
			}.PaintMaterial(p, box, radii)
		default:
			face.Draw(p, box, radius, 1, t.Control, t.Edge,
				[]face.Line{{Y: 1, C: t.ControlRim}}, 1)
		}
	}
}

// tabAt returns the tab under the pointer, whose x is relative to the list's
// box, or -1 when it is past the bar.
func tabAt(items []ui.Element, listX, x float32) int {
	at := listX + x
	for i, tab := range items {
		b := tab.LayoutBounds()
		if at >= b.X && at < b.X+b.W {
			return i
		}
	}
	return -1
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
