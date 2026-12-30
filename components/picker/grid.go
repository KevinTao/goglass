package picker

import (
	"fmt"
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

type gridOptions struct {
	colors, palette func() []Color
	columns         func() int
	gap, diameter   func() float32
	group           func(int) string
	label, hex      func() bool
	indicator       Indicator
}

// Columns opts ColorTag into a grid with at least one column. Omit this
// option to retain the original strip. New and Rating ignore grid options.
func Columns[V values.IntValue](v V) Option {
	return option(func(c *config) { c.columns = values.Int(v) })
}

// Palette replaces the ColorTag grid data only. The application owns
// filtering and remaps selected to the visible slice. Nil/empty means empty.
func Palette[V ui.ListValue[Color]](v V) Option {
	return option(func(c *config) { c.palette = values.List[Color](v) })
}

// RowGap sets the vertical grid gap in DIPs (default 6, clamped to 0..128).
func RowGap[V values.Float32Value](v V) Option {
	return option(func(c *config) { c.gap = values.Float32(v) })
}

// SwatchSize sets the grid sample diameter (default size preset, 12..128 DIPs).
func SwatchSize[V values.Float32Value](v V) Option {
	return option(func(c *config) { c.diameter = values.Float32(v) })
}

// Group starts a new row whenever the group name changes. Empty names omit
// the heading. Indices always address colors, never headings.
func Group(fn func(index int) string) Option { return option(func(c *config) { c.group = fn }) }

// ShowLabel displays each grid color's accessible name below the sample.
// The committed name is always shown separately.
func ShowLabel[V ui.BoolValue](v V) Option {
	return option(func(c *config) { c.label = values.Bool(v) })
}

// ShowHex displays the resolved sRGB value below each sample (default false).
func ShowHex[V ui.BoolValue](v V) Option { return option(func(c *config) { c.hex = values.Bool(v) }) }

// Indicator selects a non-color cue for the current swatch.
type Indicator uint8

const (
	// Check overlays a contrasting check mark (default).
	Check Indicator = iota
	// Ring draws an outline outside the sample.
	Ring
)

// SelectedIndicator sets the grid's selection shape. Unknown modes use Check.
func SelectedIndicator(i Indicator) Option { return option(func(c *config) { c.indicator = i }) }

type gridPos struct {
	row, col int
	y        float32
}
type heading struct {
	text string
	y    float32
}
type paletteLayout struct {
	pos           []gridPos
	start         []int
	titles        []heading
	w, h, d, cell float32
}

func dimension(read func() float32, fallback, low float32) float32 {
	if read == nil {
		return fallback
	}
	v := read()
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return min(128, max(low, v))
}

func (c config) arrange(n int, m metrics) *paletteLayout {
	cols := max(1, min(c.columns(), n))
	d := dimension(c.diameter, m.icon, 12)
	gap := dimension(c.gap, 6, 0)
	w := max(m.slot, c.width, d+16)
	h := d + 12
	if c.label() {
		w = max(w, 84)
		h += 17
	}
	if c.hex() {
		w = max(w, 78)
		h += 17
	}
	l := &paletteLayout{pos: make([]gridPos, n), w: w*float32(cols) + 16, d: d, cell: w}
	if n == 0 {
		l.w = 0
		return l
	}
	y := float32(8)
	var prev string
	col := 0
	for i := range n {
		group := ""
		if c.group != nil {
			group = c.group(i)
		}
		if i == 0 || group != prev || col == cols {
			if i > 0 {
				y += h + gap
			}
			if group != prev && group != "" {
				l.titles = append(l.titles, heading{group, y})
				y += 22
			}
			l.start = append(l.start, i)
			col = 0
		}
		l.pos[i] = gridPos{len(l.start) - 1, col, y}
		prev = group
		col++
	}
	l.start = append(l.start, n)
	l.h = y + h + 30
	return l
}

func (l *paletteLayout) neighbor(i int, key ui.Key, rtl bool) (int, bool) {
	if i < 0 || i >= len(l.pos) {
		return i, false
	}
	p := l.pos[i]
	switch key {
	case ui.KeyHome:
		return 0, true
	case ui.KeyEnd:
		return len(l.pos) - 1, true
	case ui.KeyLeft, ui.KeyRight:
		if (key == ui.KeyRight) != rtl {
			return min(i+1, l.start[p.row+1]-1), true
		}
		return max(i-1, l.start[p.row]), true
	case ui.KeyUp, ui.KeyDown:
		r := p.row - 1
		if key == ui.KeyDown {
			r = p.row + 1
		}
		if r < 0 || r >= len(l.start)-1 {
			return i, true
		}
		return min(l.start[r]+p.col, l.start[r+1]-1), true
	}
	return i, false
}

type swatchEntry struct {
	i     int
	color Color
}

func colorGrid(selected *ui.Signal[int], cfg config) Picker {
	c := ui.Current()
	if cfg.palette != nil {
		cfg.colors = cfg.palette
	}
	if cfg.label == nil {
		cfg.label = values.Bool(false)
	}
	if cfg.hex == nil {
		cfg.hex = values.Bool(false)
	}
	cfg.label = ui.NewMemo(cfg.label).Get
	cfg.hex = ui.NewMemo(cfg.hex).Get
	m := metricsFor(cfg.size)
	colors := ui.NewMemoFunc(func() []swatchEntry {
		p := cfg.colors()
		entries := make([]swatchEntry, len(p))
		for i, x := range p {
			entries[i] = swatchEntry{i, x}
		}
		return entries
	}, nil)
	layout := ui.NewMemo(func() *paletteLayout { return cfg.arrange(len(colors.Get()), m) })
	glass := func() bool { return cfg.variant() == Glass }
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.material != nil)
	root := ui.Column().Role(ui.RoleRadioGroup).Label(cfg.name).FocusGroup(ui.Horizontal|ui.Vertical).Disabled(cfg.disabled).
		Style(sty.Width(func() float32 { return layout.Get().w }), sty.Height(func() float32 { return layout.Get().h }), sty.Shrink(0), sty.Radius(14))
	solid := mountTray(root, cfg, readTheme, glass)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if solid() {
			face.TrayEdge(p, r, corner.Uniform(14), ui.Untrack(readTheme))
		}
	})
	if cfg.onChange != nil {
		root.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	commit := func(i int) {
		if ui.Untrack(cfg.disabled) || i >= len(colors.Peek()) {
			return
		}
		if cfg.clearable && selected.Peek() == i {
			i = -1
		}
		if selected.Peek() != i {
			selected.Set(i)
			root.SetChanged()
		}
	}
	cells := make(map[int]ui.Element)
	root.Children(func() {
		readUI := theme.TrackUI(c)
		ui.For(func() []heading { return layout.Get().titles }, func(h heading) float32 { return h.y }, func(h heading) {
			ui.Text(h.text).Style(sty.Position(sty.Absolute), sty.Left(10), sty.Right(10), sty.Top(h.y), sty.SingleLine(true), sty.FontSize(12), sty.FontWeight(600))
		})
		ui.For(colors.Get, func(e swatchEntry) int { return e.i }, func(e swatchEntry) {
			i := e.i
			pos := func() gridPos {
				l := layout.Get()
				if i < len(l.pos) {
					return l.pos[i]
				}
				return gridPos{}
			}
			chosen := func() bool { return selected.Get() == i }
			hover, press := ui.NewSignal(false), ui.NewSignal(false)
			btn := ui.ButtonBase().Role(ui.RoleRadio).Label(e.color.Label).Checked(chosen).Tooltip(e.color.Label).
				Style(sty.Position(sty.Absolute), sty.Top(func() float32 { return pos().y }), sty.Left(func() float32 {
					l := layout.Get()
					left := 8 + float32(pos().col)*l.cell
					if c.Direction() == ui.RightToLeft {
						return l.w - left - l.cell
					}
					return left
				}), sty.Width(func() float32 { return layout.Get().cell }), sty.Padding(6, 2), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Radius(8), sty.Cursor(sty.CursorPointer))
			cells[i] = btn
			ui.OnCleanup(func() {
				if cells[i] == btn {
					delete(cells, i)
				}
			})
			btn.OnHover(hover.Set).OnPress(press.Set).OnClick(func() { commit(i) })
			btn.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				next, ok := layout.Peek().neighbor(i, ev.Key, c.Direction() == ui.RightToLeft)
				if ok {
					cells[next].Focus(ui.FocusOptions{FocusVisible: true})
				}
				return ok
			})
			btn.Style(sty.Background(func() sty.Color {
				if hover.Get() && feedback.Resolve(feedback.Read(cfg.feedback), feedback.Medium, feedback.Medium, true, c.Preferences()).Hover != feedback.None {
					return readTheme().Hover
				}
				return sty.Transparent
			}))
			btn.Children(func() {
				ui.Column().IgnoreInput(true).AccessHidden(true).Style(sty.Align(sty.Center), sty.Width(sty.Fill)).Children(func() {
					side := func() float32 { return layout.Get().d }
					sample := ui.Box().Style(sty.Width(side), sty.Height(side), sty.Align(sty.Center), sty.Justify(sty.Center))
					if cfg.content != nil {
						sample.Children(func() {
							cfg.content(Item{Index: i, Label: e.color.Label, Size: m.icon, Selected: chosen, Active: chosen, Hovered: hover.Get, Pressed: press.Get,
								Preview: selected.Get, Glass: glass, Highlight: func() float32 { return motion.Bool(chosen()) }, Lift: func() float32 { return 0 }})
						})
					} else {
						sample.Style(sty.Background(e.color.Color), sty.Radius(func() float32 { return side() / 3 }))
					}
					ui.Effect(func() { chosen(); readTheme(); sample.Repaint() })
					sample.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if !ui.Untrack(chosen) {
							return
						}
						ink := theme.FromUI(p.Theme()).Foreground
						if cfg.indicator == Ring || cfg.content != nil {
							p.Border(centered(r.Center().X, r.Center().Y, r.W+6, r.H+6), ink, 2, r.W/3+3)
							return
						}
						x, y, d := r.Center().X, r.Center().Y, r.W
						var path ui.Path
						path.MoveTo(x-.23*d, y).LineTo(x-.07*d, y+.17*d).LineTo(x+.24*d, y-.17*d)
						p.StrokePath(&path, d*.17, sty.RGB(0, 0, 0))
						p.StrokePath(&path, d*.09, sty.RGB(255, 255, 255))
					})
					labelStyle := sty.Of(sty.FontSize(11), sty.Height(17), sty.SingleLine(true), sty.MaxWidth(func() float32 { return layout.Get().cell - 6 }))
					ui.Show(cfg.label, func() { ui.Text(e.color.Label).Style(labelStyle) })
					ui.Show(cfg.hex, func() {
						ui.Text(func() string {
							v := readUI().Resolve(e.color.Color)
							return fmt.Sprintf("#%02X%02X%02X", v.R, v.G, v.B)
						}).Style(labelStyle, sty.FontFeatures("tnum"))
					})
				})
			})
		})
		ui.Show(func() bool { return len(colors.Get()) > 0 }, func() {
			ui.Text(func() string {
				i := selected.Get()
				p := colors.Get()
				if i < 0 || i >= len(p) {
					i = -1
				}
				if cfg.format != nil {
					return cfg.format(i)
				}
				if i < 0 {
					return "—"
				}
				return p[i].color.Label
			}).Style(sty.Position(sty.Absolute), sty.Left(10), sty.Right(10), sty.Bottom(7), sty.FontSize(12), sty.FontWeight(600), sty.SingleLine(true))
		})
	})
	return Picker{root}
}
