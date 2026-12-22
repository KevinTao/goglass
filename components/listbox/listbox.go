// Package listbox draws a high-density, multi-column selectable grid for
// large item collections — such as proxy nodes, regions, presets, or devices —
// in mygo's native UI.
//
//	listbox.New(app.selected, items,
//		listbox.MD,
//		listbox.MaxHeight(320),
//		listbox.OnSelect(func(i int) { app.switchNode(i) }),
//	)
//
// Unselected items render without borders or card chrome to keep visual noise
// low at high density. Hovering reveals a subtle glass tint, and the selected
// item receives a crisp tinted glass pill/squircle with a leading checkmark
// and outer accent border.
//
// Columns adapt automatically to the available width (controlled by
// MinColumnWidth) or can be pinned with Columns. When MaxHeight is positive,
// the list scrolls vertically and virtualizes off-screen rows so collections
// with hundreds of entries remain fast.
package listbox

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a preset row height, typography scale, and default column width.
type Size int

const (
	// SM is a tight 28 DIP row for maximum density.
	SM Size = iota
	// MD is the default 34 DIP compact row.
	MD
	// LG is a 40 DIP comfortable row.
	LG
)

// Sizes lists the preset sizes of a listbox.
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

// apply makes Size an Option, allowing listbox.SM / listbox.MD / listbox.LG.
func (s Size) apply(cfg *config) { cfg.size = s }

// Item describes one selectable entry in a listbox grid.
type Item struct {
	ID        string              // optional stable identity across filters and reorders
	Section   string              // optional section header title; consecutive items with the same Section are grouped together
	Label     string              // primary single-line label (ellipsized when narrow)
	Icon      *ui.SVG             // optional leading vector icon
	RawIcon   bool                // draw Icon in its own SVG colors (e.g. country flags) via ui.Image
	IconColor sty.Color           // optional tint for Icon when RawIcon is false
	Badge     string              // optional short leading text/emoji when Icon is nil (e.g. "SG")
	Meta      string              // optional right-aligned metric/value (e.g. "366 ms")
	MetaColor sty.Color           // optional color for Meta; zero uses theme MutedText
	Leading   func()              // optional custom leading content (overrides Icon and Badge)
	Trailing  func()              // optional custom trailing content rendered after Meta (e.g. badge, dot, action button)
	Render    func(selected bool) // optional custom cell body renderer (keeps grid, highlight, press physics, and keyboard nav)
	Tooltip   string              // optional hover tooltip
	Disabled  bool
}

// Option configures a listbox before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Columns pins the number of columns in the grid. A non-positive value (default)
// computes columns automatically from the container width and MinColumnWidth.
func Columns(n int) Option {
	return optionFunc(func(cfg *config) { cfg.columns = n })
}

// MinColumnWidth sets the minimum width in DIPs of each column in auto-column
// mode (defaults: SM 160, MD 190, LG 220).
func MinColumnWidth(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.minColW = dips
		}
	})
}

// RowHeight overrides the preset row height in DIPs (useful when Item.Render
// draws multi-line or taller custom content while preserving exact virtual
// scroll geometry).
func RowHeight(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.rowH = dips
		}
	})
}

// MaxHeight caps the scrollable viewport height in DIPs and enables virtualized
// vertical scrolling for large collections. Non-positive values render all rows
// without a scroll container.
func MaxHeight(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.maxHeight = dips })
}

// Scroll binds a caller-managed ScrollState to the vertical scroll viewport
// used when MaxHeight > 0.
func Scroll(s *ui.ScrollState) Option {
	return optionFunc(func(cfg *config) { cfg.scroll = s })
}

// Filter hides items whose Label, Meta, or Badge does not contain query
// (case-insensitive). Selection and OnSelect indices continue to refer to the
// item's original index in items.
func Filter[V ui.StringValue](query V) Option {
	return optionFunc(func(cfg *config) { cfg.filter = values.String(query) })
}

// EmptyText sets the fallback message shown when items is empty or filtered to
// zero matches ("No items" by default).
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
}

// Checkmark controls whether the selected item displays a leading checkmark
// indicator and reserves an aligned gutter across items (true by default).
func Checkmark(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.checkmark = show })
}

// Highlight controls whether listbox draws its built-in hover and selection
// surface (background tint, border, and press glow) behind each cell (true by
// default). Disable it when Item.Render draws a self-contained card such as
// photocard.New that renders its own selection state.
func Highlight(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.highlight = show })
}

// StickyHeaders pins section headers (from Item.Section) to the top of the
// scroll viewport as the user scrolls through groups (true by default).
func StickyHeaders(on bool) Option {
	return optionFunc(func(cfg *config) { cfg.stickyHeaders = on })
}

// SectionHeader customizes how each section header (from Item.Section) is
// rendered inside the sticky header bar. count is the number of visible items
// in that section.
func SectionHeader(fn func(title string, count int)) Option {
	return optionFunc(func(cfg *config) { cfg.sectionHeader = fn })
}

// SectionHeaderHeight overrides the height in DIPs of section header bars
// (default 34 DIP).
func SectionHeaderHeight(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.sectionHeaderH = dips
		}
	})
}

// SectionHeaderOffset sets the vertical inset in DIPs from the top of the
// scroll viewport where sticky section headers pin, and adds matching top and
// bottom scroll content padding so items scroll cleanly behind the floating
// header and past the top/bottom margins.
func SectionHeaderOffset(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.sectionHeaderOffset = dips
		}
	})
}

// Pill draws item hover and selection highlights with full-pill end caps
// instead of concentric squircle corners.
func Pill(on bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = on })
}

// Frameless omits the outer glass panel container so the grid can sit directly
// inside an existing card or pane.
func Frameless(on bool) Option {
	return optionFunc(func(cfg *config) { cfg.frameless = on })
}

// Tint sets the highlight accent color for the selected item's border, fill,
// and checkmark. A zero/transparent color falls back to theme.Progress.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Accent is an alias for Tint matching the goglass option vocabulary.
func Accent(color sty.Color) Option {
	return Tint(color)
}

// Animated enables or disables smooth hover/selection transitions and tactile
// press physics (true by default; always respects ReduceMotion).
func Animated(on bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = on })
}

// OnSelect runs fn with the newly selected item's original index in items.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// Name sets the accessible name of the listbox ("List" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Label is an alias for Name matching the goglass option vocabulary.
func Label(name string) Option {
	return Name(name)
}

// Solid draws the outer listbox panel with Solid Glass's smoky glass surface
// (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the outer listbox panel with mygo's native glass plugin.
func Liquid(on bool) Option {
	return optionFunc(func(cfg *config) {
		if on {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the outer listbox panel with goglass's Liquid Glass optics.
func Lens(on bool) Option {
	return optionFunc(func(cfg *config) {
		if on {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the outer listbox panel with a caller-provided material.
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
	size                Size
	columns             int
	minColW             float32
	rowH                float32
	maxHeight           float32
	scroll              *ui.ScrollState
	filter              func() string
	emptyText           string
	checkmark           bool
	highlight           bool
	stickyHeaders       bool
	sectionHeader       func(string, int)
	sectionHeaderH      float32
	sectionHeaderOffset float32
	pill                bool
	frameless           bool
	tint                sty.Color
	animated            bool
	onSelect            func(int)
	name                string
	skin                skin
	face                ui.Material
}

type metrics struct {
	rowH      float32
	padX      float32
	gap       float32
	colGap    float32
	rowGap    float32
	framePad  float32
	radius    float32
	fontSize  float32
	metaSize  float32
	badgeSize float32
	iconSize  float32
	checkSize float32
	minColW   float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{
			rowH:      28,
			padX:      8,
			gap:       6,
			colGap:    6,
			rowGap:    2,
			framePad:  8,
			radius:    7,
			fontSize:  12,
			metaSize:  11.5,
			badgeSize: 11.5,
			iconSize:  14,
			checkSize: 12,
			minColW:   160,
		}
	case LG:
		return metrics{
			rowH:      40,
			padX:      12,
			gap:       8,
			colGap:    10,
			rowGap:    4,
			framePad:  12,
			radius:    10,
			fontSize:  14,
			metaSize:  13,
			badgeSize: 13,
			iconSize:  18,
			checkSize: 14,
			minColW:   220,
		}
	default: // MD
		return metrics{
			rowH:      34,
			padX:      10,
			gap:       7,
			colGap:    8,
			rowGap:    3,
			framePad:  10,
			radius:    8,
			fontSize:  13,
			metaSize:  12,
			badgeSize: 12.5,
			iconSize:  16,
			checkSize: 13,
			minColW:   190,
		}
	}
}

// Listbox is a built high-density multi-column selectable grid. It embeds
// ui.Element so mygo layout modifiers apply directly.
type Listbox struct {
	ui.Element
	state *listboxState
}

// SetItems updates the list, preserving the active query and scroll position.
func (l Listbox) SetItems(items []Item) { l.state.items.Set(items) }

type listboxState struct {
	items   *ui.Signal[[]Item]
	cols    int
	scroll  *ui.ScrollState
	seenIDs map[string]struct{}
}

const overscanRows = 3

// New builds a compact multi-column selectable grid bound to selected.
// selected may be nil (treated as no selection; OnSelect still fires on click).
func New(selected *ui.Signal[int], items []Item, opts ...Option) Listbox {
	c := ui.Current()
	cfg := config{
		size: MD, filter: func() string { return "" },
		emptyText:     "No items",
		checkmark:     true,
		highlight:     true,
		stickyHeaders: true,
		animated:      true,
		name:          "List",
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := theme.Track(c)
	m := metricsFor(cfg.size)
	if cfg.minColW > 0 {
		m.minColW = cfg.minColW
	}
	if cfg.rowH > 0 {
		m.rowH = cfg.rowH
	}

	accentFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A > 0 {
			return cfg.tint
		}
		return t.Progress
	}

	outerRadiusFor := func(t theme.Theme) float32 { return t.Radius * 1.2 }
	itemRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return m.rowH / 2
		}
		if !cfg.frameless {
			return max(4, min(m.radius, outerRadiusFor(t)-m.framePad/2))
		}
		return m.radius
	}

	root := ui.Column().Style(sty.Width(sty.Fill), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Role(ui.RoleListBox).Label(cfg.name)
	if !root.Valid() {
		return Listbox{Element: root}
	}

	bleedVertical := !cfg.frameless && cfg.maxHeight > 0 && cfg.sectionHeaderOffset > 0
	if !cfg.frameless {
		root.Style(sty.Radius(func() float32 { return outerRadiusFor(readTheme()) }), sty.Overflow(sty.Clip))
		if bleedVertical {
			root.Style(sty.Padding(0, m.framePad))
		} else {
			root.Style(sty.Padding(m.framePad))
		}
		applyFrame(c, root, cfg, readTheme, outerRadiusFor)
	}

	st := &listboxState{scroll: cfg.scroll, items: ui.NewSignalFunc(items, func(a, b []Item) bool { return false })}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	size := root.Size()
	columns := ui.NewMemo(func() int {
		w := size.Get().Width
		if w <= 0 {
			w = c.Size().Get().Width
		}
		if !cfg.frameless {
			w = max(0, w-2*m.framePad)
		}
		return resolveColumns(cfg.columns, w, m.minColW, m.colGap)
	})
	root.Children(func() {
		ui.Dynamic(func() {
			items := st.items.Get()
			pruneSeenIDs(st, items)
			if len(items) == 0 {
				st.scroll.ScrollTo(0, 0)
			}
			cols := columns.Get()
			st.cols = cols
			query := strings.ToLower(strings.TrimSpace(cfg.filter()))
			visibleCount := len(items)
			var filtered []int
			if query != "" {
				filtered = make([]int, 0, len(items))
				for i := range items {
					if itemMatches(items[i], query) {
						filtered = append(filtered, i)
					}
				}
				visibleCount = len(filtered)
			}
			originalIndex := func(visibleIndex int) int {
				if filtered != nil {
					return filtered[visibleIndex]
				}
				return visibleIndex
			}

			selectIndex := func(orig int) {
				if orig < 0 || orig >= len(items) || items[orig].Disabled {
					return
				}
				if selected == nil || selected.Peek() != orig {
					if selected != nil {
						selected.Set(orig)
					}
					root.SetChanged()
				}
				if cfg.onSelect != nil {
					cfg.onSelect(orig)
				}
			}

			reduceMotion := c.Preferences().ReduceMotion || !cfg.animated

			buildCell := func(vi, orig int) {
				item := items[orig]
				isSelected := func() bool { return selected != nil && selected.Get() == orig }
				cellPadX := m.padX
				if !cfg.highlight && item.Render != nil {
					cellPadX = 0
				}

				cell := ui.ButtonBase().
					FocusRing(false).
					DimDisabled(false).Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Height(m.rowH), sty.Padding(0, cellPadX), sty.Radius(func() float32 { return itemRadiusFor(readTheme()) }), sty.Align(sty.Center), sty.Gap(m.gap)).
					Role(ui.RoleOption).
					Label(item.Label).
					Checked(isSelected).
					AccessSelected(isSelected)

				if item.Meta != "" {
					cell.Description(item.Meta)
				}

				if item.Tooltip != "" {
					cell.Tooltip(item.Tooltip)
				}

				if item.Disabled {
					cell.Disabled(true).Style(sty.Opacity(0.5), sty.ZIndex(1))
				} else {
					cell.Style(sty.Cursor(sty.CursorPointer))
					face.FocusInsetFrom(cell, readTheme, itemRadiusFor)
				}

				if item.ID != "" {
					cell.Key(item.ID)
				} else {
					cell.Key(orig)
				}
				pressed, hover := ui.NewSignal(false), ui.NewSignal(false)
				cell.OnPress(pressed.Set).OnHover(hover.Set).Style(sty.ZIndex(func() int {
					if pressed.Get() {
						return 2
					}
					return 1
				}))
				anim := motion.Color
				if !cfg.animated {
					anim = ui.Animation{}
				}
				sel := ui.AnimateTo(func() float32 { return motion.Bool(isSelected()) }, anim)
				if cfg.highlight {
					hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get() && !item.Disabled) }, anim)
					var track func() (float32, float32, float32)
					if cfg.animated && !item.Disabled {
						track = glow.Track(cell)
					}
					ui.Effect(func() { readTheme(); hov.Get(); sel.Get(); cell.Repaint() })
					cell.Draw(func(p *ui.Painter, r ui.Rect) {
						t := ui.Untrack(readTheme)
						rad := itemRadiusFor(t)
						h, s := hov.Peek(), sel.Peek()
						if h > .004 || s > .004 {
							drawCellSurface(p, r, rad, t, accentFor(t), s, h, p.Preferences().ReduceTransparency)
						}
						if track != nil {
							if gs, gx, gy := track(); gs > .004 {
								glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
							}
						}
					})
				}
				cell.Children(func() {
					if item.Render != nil {
						ui.DynamicOn(isSelected, item.Render)
						return
					}

					if cfg.checkmark {
						drawCheckSlot(m.checkSize, sel, readTheme, accentFor)
					}

					if item.Leading != nil {
						ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
							item.Leading()
						})
					} else if item.Icon != nil {
						if item.RawIcon {
							ui.Image(item.Icon).Style(sty.Width(m.iconSize), sty.Height(m.iconSize), sty.Shrink(0)).Role(ui.RoleNone)
						} else {
							ic := func() sty.Color {
								if item.IconColor.A != 0 {
									return item.IconColor
								}
								t := readTheme()
								if isSelected() {
									return accentFor(t)
								}
								return t.Foreground.Alpha(.85)
							}
							ui.Icon(item.Icon).Style(sty.Width(m.iconSize), sty.Height(m.iconSize), sty.TextColor(ic), sty.Shrink(0))
						}
					} else if item.Badge != "" {
						ui.Text(item.Badge).Style(sty.FontSize(m.badgeSize), sty.Shrink(0)).Role(ui.RoleNone)
					}

					labelWeight := func() sty.Weight {
						if isSelected() {
							return 600
						}
						return 400
					}
					labelColor := func() sty.Color {
						t := readTheme()
						if isSelected() || item.Disabled {
							return t.Foreground
						}
						return t.Foreground.Alpha(.92)
					}
					ui.Text(item.Label).Style(sty.FontSize(m.fontSize), sty.FontWeight(labelWeight), sty.TextColor(labelColor), sty.SingleLine(true), sty.Ellipsis("…"), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0))

					if item.Meta != "" {
						mc := func() sty.Color {
							if item.MetaColor.A != 0 {
								return item.MetaColor
							}
							t := readTheme()
							if isSelected() {
								return accentFor(t).MixOklab(t.Foreground, .35)
							}
							return t.MutedText
						}
						ui.Text(item.Meta).Style(sty.FontSize(m.metaSize), sty.FontWeight(500), sty.TextColor(mc), sty.SingleLine(true), sty.Shrink(0))
					}

					if item.Trailing != nil {
						ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
							item.Trailing()
						})
					}
				})

				if !item.Disabled && !reduceMotion {
					follow.Apply(c, cell, cell, follow.Options{})
				}

				// Click and 2D keyboard arrow navigation.
				if !item.Disabled {
					cell.OnClick(func() { selectIndex(orig) })
					move := func(step int) func() {
						return func() {
							if next, ok := navTarget(step, vi, visibleCount, originalIndex, items); ok {
								selectIndex(next)
							}
						}
					}
					cell.OnShortcut(0, ui.KeyRight, move(1)).OnShortcut(0, ui.KeyLeft, move(-1)).OnShortcut(0, ui.KeyUp, move(-cols)).OnShortcut(0, ui.KeyDown, move(cols))
				}
			}
			if visibleCount == 0 {
				ui.Row().Style(sty.Width(sty.Fill), sty.Padding(24, m.padX), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() { ui.Text(cfg.emptyText).Style(sty.FontSize(m.fontSize), sty.TextColor(func() sty.Color { return readTheme().MutedText })) })
				return
			}

			rowStride := m.rowH + m.rowGap

			// Detect whether any visible item defines a Section header.
			hasSections := false
			for vi := 0; vi < visibleCount; vi++ {
				if items[originalIndex(vi)].Section != "" {
					hasSections = true
					break
				}
			}

			viewH := cfg.maxHeight
			if !cfg.frameless && !bleedVertical {
				viewH = max(m.rowH, cfg.maxHeight-2*m.framePad)
			}
			buildSections := func() {
				secHeaderH := float32(34)
				if cfg.sectionHeaderH > 0 {
					secHeaderH = cfg.sectionHeaderH
				}
				const secHeaderGap float32 = 8
				const secGap float32 = 14

				type itemSection struct {
					title        string
					visStart     int
					origIdxs     []int
					rows         int
					headerBlockH float32
					bodyH        float32
					y0           float32
					height       float32
				}

				var sections []itemSection
				for vi := 0; vi < visibleCount; vi++ {
					orig := originalIndex(vi)
					title := items[orig].Section
					if len(sections) == 0 || sections[len(sections)-1].title != title {
						sections = append(sections, itemSection{
							title:    title,
							visStart: vi,
						})
					}
					sec := &sections[len(sections)-1]
					sec.origIdxs = append(sec.origIdxs, orig)
				}

				var curY float32
				for i := range sections {
					sec := &sections[i]
					sec.rows = (len(sec.origIdxs) + cols - 1) / cols
					if sec.title != "" {
						sec.headerBlockH = secHeaderH + secHeaderGap
					}
					if sec.rows > 0 {
						sec.bodyH = float32(sec.rows)*rowStride - m.rowGap
					}
					sec.height = sec.headerBlockH + sec.bodyH
					sec.y0 = curY
					curY += sec.height
					if i < len(sections)-1 {
						curY += secGap
					}
				}

				hdrRadiusFor := func(t theme.Theme) float32 {
					if cfg.pill {
						return secHeaderH / 2
					}
					return min(itemRadiusFor(t), 8)
				}
				hdrPadX := float32(10)
				if cfg.pill {
					hdrPadX = 14
				}
				for secIdx, sec := range sections {
					secCol := ui.Column().Style(sty.Width(sty.Fill))
					if secIdx < len(sections)-1 {
						secCol.Style(sty.Margin(0, 0, secGap, 0))
					}

					secCol.Children(func() {
						if sec.title != "" {
							hdr := ui.Row().Style(sty.Width(sty.Fill), sty.Height(secHeaderH), sty.Padding(0, hdrPadX), sty.Radius(func() float32 { return hdrRadiusFor(readTheme()) }), sty.Overflow(sty.Clip), sty.Align(sty.Center), sty.Gap(8), sty.Margin(0, 0, secHeaderGap, 0)).
								Role(ui.RoleHeading).
								Label(sec.title)
							if cfg.stickyHeaders {
								hdr.Style(sty.Position(sty.Sticky), sty.Top(cfg.sectionHeaderOffset), sty.ZIndex(4))
							} else {
								hdr.Style(sty.ZIndex(2))
							}
							if cfg.sectionHeader != nil {
								hdr.Children(func() {
									cfg.sectionHeader(sec.title, len(sec.origIdxs))
								})
							} else {
								applyHeaderSurface(c, hdr, cfg, readTheme, hdrRadiusFor)
								hdr.Children(func() {
									ui.Text(sec.title).Style(sty.FontSize(m.fontSize), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true), sty.Ellipsis("…"), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0))
									ui.Text(strconv.Itoa(len(sec.origIdxs))).Style(sty.FontSize(m.metaSize), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true), sty.Shrink(0))
								})
							}
						}

						if sec.rows == 0 {
							return
						}

						// Retain rows in the overlap of adjacent virtual windows. Only the
						// spacers and the newly visible rows change during scrolling.
						type window struct{ start, end int }
						visible := ui.NewMemo(func() window {
							if cfg.maxHeight <= 0 {
								return window{0, sec.rows}
							}
							top := st.scroll.Y() - sec.y0 - sec.headerBlockH
							if hasSections {
								top -= cfg.sectionHeaderOffset
							}
							extra := float32(overscanForRow(rowStride)) * rowStride
							if top+viewH+extra < 0 {
								return window{}
							}
							if top > sec.bodyH+extra {
								return window{sec.rows, sec.rows}
							}
							start, end := visibleRowWindow(top, viewH, rowStride, sec.rows)
							return window{start, end}
						})
						ui.Box().Style(sty.Width(sty.Fill), sty.Height(func() float32 {
							n := visible.Get().start
							if n == sec.rows {
								return sec.bodyH
							}
							return float32(n) * rowStride
						})).Role(ui.RoleNone)
						rows := func() []int {
							w := visible.Get()
							indexes := make([]int, w.end-w.start)
							for i := range indexes {
								indexes[i] = i + w.start
							}
							return indexes
						}
						ui.For(rows, func(index int) int { return index }, func(rowIdx int) {
							rowStart := rowIdx * cols
							rowEnd := min(rowStart+cols, len(sec.origIdxs))
							rowEl := ui.Row().Style(sty.Width(sty.Fill), sty.Gap(m.colGap), sty.Align(sty.Center))
							if rowIdx < sec.rows-1 {
								rowEl.Style(sty.MarginBottom(m.rowGap))
							}
							rowEl.Children(func() {
								for colIdx := range cols {
									li := rowStart + colIdx
									if li >= rowEnd {
										ui.Box().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Height(m.rowH)).Role(ui.RoleNone)
										continue
									}
									buildCell(sec.visStart+li, sec.origIdxs[li])
								}
							})
						})
						ui.Box().Style(sty.Width(sty.Fill), sty.Height(func() float32 {
							return max(0, float32(sec.rows-visible.Get().end)*rowStride-m.rowGap)
						})).Role(ui.RoleNone)
					})
				}
			}
			if cfg.maxHeight > 0 {
				ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(viewH)).ScrollbarAxes(false, true).TrackScroll(st.scroll).Children(func() {
					content := ui.Column().Style(sty.Width(sty.Fill))
					if hasSections && cfg.sectionHeaderOffset > 0 {
						content.Style(sty.Padding(cfg.sectionHeaderOffset, 0))
					}
					content.Children(buildSections)
				})
			} else {
				buildSections()
			}
		})
	})
	return Listbox{Element: root, state: st}
}

func applyHeaderSurface(c *ui.Context, hdr ui.Element, cfg config, readTheme func() theme.Theme, radius func(theme.Theme) float32) {
	var solid bool
	ui.Effect(func() {
		readTheme()
		reduceTrans := c.Preferences().ReduceTransparency
		var mat ui.Material
		if !reduceTrans {
			switch cfg.skin {
			case skinLiquid:
				mat = glass.Glass{Style: glass.Clear}
			case skinLens:
				mat = liquid.Material{
					Style:       liquid.Clear,
					Refraction:  16,
					Bezel:       8,
					Specular:    true,
					AdaptiveRim: true,
				}
			case skinCustom:
				mat = cfg.face
			}
		}
		if mat != nil {
			solid = false
			hdr.Material(mat)
		} else {
			solid = true
			face.ApplyThemedPaneFrom(hdr, readTheme, func(t theme.Theme) (float32, sty.Color) {
				if reduceTrans {
					return 0, t.Panel
				}
				return t.Blur, t.Panel
			})
		}
		hdr.Repaint()
	})
	hdr.Draw(func(p *ui.Painter, r ui.Rect) {
		if !solid {
			return
		}
		t := ui.Untrack(readTheme)
		face.Draw(p, r, radius(t), t.Hairline, sty.Transparent, t.Border, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, 1)
	})
}

func applyFrame(c *ui.Context, root ui.Element, cfg config, readTheme func() theme.Theme, radius func(theme.Theme) float32) {
	var solid bool
	ui.Effect(func() {
		readTheme()
		reduceTrans := c.Preferences().ReduceTransparency
		var mat ui.Material
		if !reduceTrans {
			switch cfg.skin {
			case skinLiquid:
				mat = glass.Glass{Style: glass.Clear}
			case skinLens:
				mat = liquid.Material{
					Style:      liquid.Clear,
					Refraction: 20,
					Bezel:      9,
					Specular:   true,
				}
			case skinCustom:
				mat = cfg.face
			}
		}
		if mat != nil {
			solid = false
			root.Material(mat)
		} else {
			solid = true
			face.ApplyThemedPaneFrom(root, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Panel })
		}
		root.Repaint()
	})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !solid {
			return
		}
		t := ui.Untrack(readTheme)
		face.Draw(p, r, radius(t), t.Hairline, sty.Transparent, t.Border, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, 1)
	})
}

func drawCellSurface(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, accent sty.Color, selAmt, hovAmt float32, reduceTrans bool) {
	if selAmt > 0.004 {
		fillAlpha := float32(0.16)
		borderAlpha := float32(0.72)
		if !t.Dark {
			fillAlpha = 0.13
			borderAlpha = 0.65
		}
		if reduceTrans {
			fillAlpha = 0.22
			borderAlpha = 0.90
		}
		fill := accent.Alpha(fillAlpha * selAmt)
		if hovAmt > 0.004 {
			fill = fill.MixOklab(accent.Alpha(min(1, fillAlpha+0.06)), hovAmt*0.5)
		}
		borderC := accent.Alpha(borderAlpha * selAmt)
		var rim []face.Line
		if !reduceTrans {
			rim = []face.Line{{Y: t.Hairline, C: t.ControlRim.Alpha(selAmt)}}
		}
		face.Draw(p, r, radius, max(t.Hairline, 1), fill, borderC, rim, 1)
		return
	}

	if hovAmt > 0.004 {
		hovFill := t.Accent
		if hovFill.A == 0 {
			hovFill = t.Foreground.Alpha(0.08)
		}
		if reduceTrans {
			hovFill = t.Foreground.Alpha(0.12)
		}
		corner.Fill(p, r, corner.Uniform(radius), hovFill.Alpha(float32(hovFill.A)/255*hovAmt))
	}
}

func drawCheckSlot(size float32, sel *ui.Animated, readTheme func() theme.Theme, accentFor func(theme.Theme) sty.Color) {
	slot := ui.Box().Style(sty.Width(size), sty.Height(size), sty.Shrink(0)).Role(ui.RoleNone)
	ui.Effect(func() { readTheme(); sel.Get(); slot.Repaint() })
	slot.Draw(func(p *ui.Painter, r ui.Rect) {
		selAmt := sel.Peek()
		if selAmt <= .004 {
			return
		}
		var path ui.Path
		x0, y0 := r.X+r.W*0.16, r.Y+r.H*0.54
		x1, y1 := r.X+r.W*0.42, r.Y+r.H*0.78
		x2, y2 := r.X+r.W*0.84, r.Y+r.H*0.24
		path.MoveTo(x0, y0)
		path.LineTo(x1, y1)
		path.LineTo(x2, y2)
		p.StrokePath(&path, 1.8, accentFor(ui.Untrack(readTheme)).Alpha(selAmt))
	})
}

func resolveColumns(fixed int, innerW, minColW, colGap float32) int {
	if fixed > 0 {
		return fixed
	}
	if innerW <= 0 || minColW <= 0 {
		return 1
	}
	cols := int((innerW + colGap) / (minColW + colGap))
	if cols < 1 {
		return 1
	}
	return cols
}

const maxOverscanPx float32 = 160

// overscanForRow scales the virtual scroll overscan buffer by row height so
// compact text rows keep a 3-row cushion while tall custom cards (such as
// PhotoCard grids) buffer only 1 off-screen row per side.
func overscanForRow(rowStride float32) int {
	if rowStride <= 0 {
		return overscanRows
	}
	n := int(maxOverscanPx / rowStride)
	if n < 1 {
		return 1
	}
	if n > overscanRows {
		return overscanRows
	}
	return n
}

func visibleRowWindow(scrollY, viewH, rowStride float32, totalRows int) (start, end int) {
	if totalRows <= 0 || rowStride <= 0 {
		return 0, 0
	}
	if scrollY < 0 {
		scrollY = 0
	}
	os := overscanForRow(rowStride)
	first := int(scrollY/rowStride) - os
	if first < 0 {
		first = 0
	}
	last := int((scrollY+viewH)/rowStride) + 1 + os
	if last > totalRows {
		last = totalRows
	}
	if first >= last {
		first = max(0, totalRows-1)
		last = totalRows
	}
	return first, last
}

func itemMatches(it Item, query string) bool {
	if strings.Contains(strings.ToLower(it.Label), query) {
		return true
	}
	if it.Section != "" && strings.Contains(strings.ToLower(it.Section), query) {
		return true
	}
	if it.Meta != "" && strings.Contains(strings.ToLower(it.Meta), query) {
		return true
	}
	if it.Badge != "" && strings.Contains(strings.ToLower(it.Badge), query) {
		return true
	}
	return false
}

func navTarget(step, vi, visibleCount int, originalIndex func(int) int, items []Item) (int, bool) {
	next := vi + step
	for next >= 0 && next < visibleCount {
		if index := originalIndex(next); !items[index].Disabled {
			return index, true
		}
		next += step
	}
	return -1, false
}

func pruneSeenIDs(st *listboxState, items []Item) {
	previousCount := len(st.seenIDs)
	clear(st.seenIDs)
	for i := range items {
		id := items[i].ID
		if id == "" {
			continue
		}
		if st.seenIDs == nil {
			st.seenIDs = make(map[string]struct{}, len(items))
		}
		st.seenIDs[id] = struct{}{}
	}
	if count := len(st.seenIDs); count == 0 {
		st.seenIDs = nil
	} else if count < previousCount/2 {
		compact := make(map[string]struct{}, count)
		for id := range st.seenIDs {
			compact[id] = struct{}{}
		}
		st.seenIDs = compact
	}
}
