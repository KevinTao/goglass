// Package table draws Solid Glass's data table — a glass card with column
// headers, sorting, row hover & single/multi selection, drag-to-reorder rows,
// resizable columns, expandable row details, custom cell renderers, filtering,
// sticky-header scrolling, and an empty fallback — for mygo's native UI.
//
//	table.New(cols, rows,
//		table.Selected(app.row),
//		table.SortBy(app.sortCol, app.sortAsc),
//		table.Reorderable(true),
//		table.OnReorder(func(from, to int) { table.Reorder(app.rows, from, to) }),
//		table.Striped(true),
//	)
//
// Liquid and Lens use a flat row tint by default. Highlight(Glass) opts
// into a nested glass selection. Only drag-to-reorder raises a row lens.
package table

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Column describes one column of a data table.
type Column struct {
	Title    string
	Width    float32       // fixed width in DIPs; 0 grows to share remaining space
	MinWidth float32       // minimum width in DIPs when Resizable(true) (default 48)
	Align    sty.Alignment // sty.Start (default), sty.Center, sty.End
	Sortable bool          // whether clicking the header toggles sort
	Render   func(row int) // optional custom cell renderer (receives original row index)
}

// Row is one data row in the table.
type Row struct {
	ID       string    // optional stable identity across sorts and reorders
	Cells    []string  // plain-text cell values (also used for Filter and accessibility)
	Expand   func()    // optional expandable detail panel rendered beneath the row
	Tint     sty.Color // optional semantic tint color for the row and its selected highlight
	Disabled bool
}

// Reorder moves the element at index from to index to in-place, shifting
// intervening elements. It is a convenience helper for OnReorder callbacks.
func Reorder[T any](items []T, from, to int) {
	if from == to || from < 0 || to < 0 || from >= len(items) || to >= len(items) {
		return
	}
	v := items[from]
	if from < to {
		copy(items[from:to], items[from+1:to+1])
	} else {
		copy(items[to+1:from+1], items[to:from])
	}
	items[to] = v
}

// Option configures a table before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Selected binds the selected row index (-1 for no selection).
func Selected(index *ui.Signal[int]) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// Checked enables a multi-select checkbox column (with a tri-state header
// checkbox) bound to checked. The slice is resized automatically if shorter
// than len(rows).
func Checked(checked *ui.Signal[[]bool]) Option {
	return optionFunc(func(cfg *config) { cfg.checked = checked })
}

// OnCheck runs fn whenever a single row's checkbox is toggled.
func OnCheck(fn func(row int, checked bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onCheck = fn })
}

// OnCheckAll runs fn whenever the header select-all checkbox is toggled.
func OnCheckAll(fn func(checked bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onCheckAll = fn })
}

// SortBy binds the active sort column index (-1 for unsorted) and ascending
// direction flag. Clicking a sortable column header toggles the direction or
// activates that column.
func SortBy(col *ui.Signal[int], asc *ui.Signal[bool]) Option {
	return optionFunc(func(cfg *config) { cfg.sortCol, cfg.sortAsc = col, asc })
}

// Reorderable enables drag-to-reorder rows via a leading grip handle (as well
// as Alt+Up / Alt+Down keyboard reordering on focused rows).
func Reorderable(reorderable bool) Option {
	return optionFunc(func(cfg *config) { cfg.reorderable = reorderable })
}

// OnReorder runs fn with the source and destination row indices when a row is
// dragged to a new position or reordered via keyboard.
func OnReorder(fn func(from, to int)) Option {
	return optionFunc(func(cfg *config) { cfg.onReorder = fn })
}

// Resizable enables dragging column header right-edge dividers to adjust
// column widths interactively.
func Resizable(resizable bool) Option {
	return optionFunc(func(cfg *config) { cfg.resizable = resizable })
}

// OnResize runs fn whenever a column is resized via its header divider.
func OnResize(fn func(col int, width float32)) Option {
	return optionFunc(func(cfg *config) { cfg.onResize = fn })
}

// OnExpand runs fn whenever an expandable row is opened or closed.
func OnExpand(fn func(row int, open bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onExpand = fn })
}

// Filter hides rows whose Cells do not contain query (case-insensitive).
// Callbacks and selection indices continue to use each row's original index.
func Filter[V ui.StringValue](query V) Option {
	return optionFunc(func(cfg *config) { cfg.filter = values.String(query) })
}

// MaxHeight caps the scrollable body height in DIPs while keeping the column
// header fixed at the top. A non-positive value renders all rows without a
// dedicated scroll container. Supports static or reactive values.Float32Value;
// resizing MaxHeight updates the viewport in place without losing scroll state.
func MaxHeight[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.maxHeight = read })
}

// FixedRowHeight builds only the rows around the scroll viewport. Use it
// with MaxHeight for rows with the same exact height. Custom cell content
// must fit within that height. Tables with expand or reorder behavior use
// their full row layout. Supports static or reactive values.Float32Value.
func FixedRowHeight[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.fixedRowHeight = read })
}

// Rows binds a reactive data source (slice, getter, Signal, Memo, or Async) so
// filtering, sorting, or updating rows reuses the table shell, column widths,
// and scroll state in place. When provided, it overrides the initial rows slice
// passed to New.
func Rows[V ui.ListValue[Row]](rows V) Option {
	read := values.List[Row](rows)
	return optionFunc(func(cfg *config) { cfg.rows = read })
}

// Striped tints alternating body rows with a subtle fill.
func Striped(striped bool) Option {
	return optionFunc(func(cfg *config) { cfg.striped = striped })
}

// Small uses compact row height and tighter cell padding.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// EmptyText sets the fallback message shown when rows is empty or filtered to
// zero matches ("No data" by default). Supports reactive ui.StringValue.
func EmptyText[V ui.StringValue](text V) Option {
	read := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = read })
}

// OnSelect runs fn whenever a row is clicked.
func OnSelect(fn func(row int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// OnSort runs fn whenever a sortable column header is clicked.
func OnSort(fn func(col int, asc bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onSort = fn })
}

// Solid draws the table frame as the stylesheet's glass card (default).
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the table frame on mygo's glass plugin.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the table frame with goglass's Liquid Glass.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with the other selection controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat fills the selected row without a separate glass surface.
	Flat = theme.HighlightFlat
	// Glass paints a glass surface beneath the selected row.
	Glass = theme.HighlightGlass
)

// Highlight sets the resting selected row style. Liquid and Lens default
// to Flat. Omit it to preserve Solid and LiquidWith styling. A signal
// changes the highlight in place without affecting selection or gestures.
//
//	table.Highlight(table.Glass)
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
}

// Skin selects the table frame's surface material family (Solid, Liquid, or
// Lens) and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the table frame with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Feedback configures decorative hover and drag-reorder feedback intensity.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource feedback.Source
	policy         face.SurfacePolicy
	highlight      func() theme.HighlightMode
	selected       *ui.Signal[int]
	checked        *ui.Signal[[]bool]
	sortCol        *ui.Signal[int]
	sortAsc        *ui.Signal[bool]
	reorderable    bool
	resizable      bool
	filter         func() string
	rows           func() []Row
	maxHeight      func() float32
	fixedRowHeight func() float32
	striped        bool
	small          bool
	emptyText      func() string
	onSelect       func(int)
	onCheck        func(int, bool)
	onCheckAll     func(bool)
	onSort         func(int, bool)
	onReorder      func(int, int)
	onResize       func(int, float32)
	onExpand       func(int, bool)
	skin           skin
	skinFunc       func() theme.Skin
	face           ui.Material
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

func (cfg config) getMaxHeight() float32 {
	if cfg.maxHeight != nil {
		return cfg.maxHeight()
	}
	return 0
}

func (cfg config) getFixedRowHeight() float32 {
	if cfg.fixedRowHeight != nil {
		return cfg.fixedRowHeight()
	}
	return 0
}

// Table is a built data table element.
type Table struct {
	ui.Element
	rows *ui.Signal[[]Row]
}

// SetRows replaces the table data. Detail panels follow Row.ID and the
// column widths and scroll position belong to the table.
func (t Table) SetRows(rows []Row) { t.rows.Set(rows) }

type dragState struct {
	from, to      int
	delta, height float32
	active        bool
}

type tableState struct {
	scroll        *ui.ScrollState
	widths        []*ui.Signal[float32]
	expanded      map[string]bool
	expandHeights map[string]float32
}

var (
	sortAscIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m18 15-6-6-6 6"/></svg>`))
	gripIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor"><circle cx="9" cy="6" r="1.5"/><circle cx="15" cy="6" r="1.5"/><circle cx="9" cy="12" r="1.5"/><circle cx="15" cy="12" r="1.5"/><circle cx="9" cy="18" r="1.5"/><circle cx="15" cy="18" r="1.5"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

const (
	gripColW   float32 = 30
	checkColW  float32 = 34
	expandColW float32 = 30
	resizeColW float32 = 8
	defaultMin float32 = 48
)

var (
	reorderSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.08}}
	bloomSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: 150 * time.Millisecond, Bounce: 0.10}}
)

// New builds a glass data table with columns and rows. When Selected is bound,
// clicking a row automatically writes its original index back to the signal
// and invokes OnSelect.
func New(columns []Column, rows []Row, opts ...Option) Table {
	c := ui.Current()
	cfg := config{emptyText: func() string { return "No data" }, filter: func() string { return "" }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	radiusFor := func(t theme.Theme) float32 { return t.Radius * 1.2 }
	headH, rowH, padX, fontSize, headSize := float32(36), float32(40), float32(14), float32(13.5), float32(12)
	if cfg.small {
		headH, rowH, padX, fontSize, headSize = 30, 32, 10, 12.5, 11.5
	}

	el := cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Width(sty.Fill), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Role(ui.RoleTable)
	if !el.Valid() {
		return Table{Element: el}
	}
	var isSolid bool
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		mat := materialFor(cfg)
		if mat != nil {
			isSolid = false
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			el.Material(mat)
		} else {
			isSolid = true
			prevMat = nil
			face.ApplySurfacePane(el, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Card })
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isSolid {
			return
		}
		t := ui.Untrack(readTheme)
		face.FrameEdge(p, r, radiusFor(t), t)
	})

	data := ui.NewSignalFunc(rows, func(a, b []Row) bool { return false })
	if cfg.rows != nil {
		ui.WatchFunc(cfg.rows, func(next, _ []Row) { data.Set(next) }, nil)
	}
	hasMaxHeight := ui.NewMemo(func() bool { return cfg.getMaxHeight() > 0 })
	st := &tableState{scroll: ui.NewScrollState(), widths: make([]*ui.Signal[float32], len(columns))}
	for i, col := range columns {
		st.widths[i] = ui.NewSignal(col.Width)
	}
	if cfg.sortCol == nil {
		cfg.sortCol = ui.NewSignal(-1)
	}
	if cfg.sortAsc == nil {
		cfg.sortAsc = ui.NewSignal(true)
	}
	if cfg.checked != nil {
		ui.Watch(func() [2]int { return [2]int{len(data.Get()), len(cfg.checked.Get())} }, func(lengths, _ [2]int) {
			count := lengths[0]
			if current := cfg.checked.Peek(); len(current) < count {
				cfg.checked.Set(append(slices.Clone(current), make([]bool, count-len(current))...))
			}
		})
	}
	// Keep the viewport and its selection springs alive across filtering, row
	// replacement and height changes. Only switching scroll mode changes the shell.
	type rowView struct {
		rows      []Row
		visible   []int
		hasExpand bool
	}
	view := ui.NewMemo(func() *rowView {
		rows := data.Get()
		query := strings.ToLower(strings.TrimSpace(cfg.filter()))
		visible := make([]int, 0, len(rows))
		hasExpand := false
		for ri, row := range rows {
			if row.Expand != nil {
				hasExpand = true
			}
			if query == "" || rowMatches(row, query) {
				visible = append(visible, ri)
			}
		}

		return &rowView{rows, visible, hasExpand}
	})
	ui.Effect(func() { pruneExpanded(st, data.Get()) })
	el.Children(func() {
		ui.DynamicOn(hasMaxHeight.Get, func(scrollable bool) {
			hasCheck := cfg.checked != nil
			selected := func() int {
				if cfg.selected == nil {
					return -1
				}
				return cfg.selected.Get()
			}
			reorderEnabled := cfg.reorderable || cfg.onReorder != nil
			selectable := cfg.selected != nil || cfg.onSelect != nil
			virtual := ui.NewMemo(func() bool {
				fixedH := cfg.getFixedRowHeight()
				return scrollable && fixedH > 0 && !math.IsInf(float64(fixedH), 0) && !view.Get().hasExpand && !reorderEnabled
			})
			height := func() float32 {
				if virtual.Get() {
					return cfg.getFixedRowHeight()
				}
				return rowH
			}
			ui.Effect(func() { el.RowCount(len(view.Get().visible) + 1) })
			selectRow := func(ri int) {
				if cfg.selected == nil || cfg.selected.Peek() != ri {
					if cfg.selected != nil {
						cfg.selected.Set(ri)
					}
					el.SetChanged()
				}
				if cfg.onSelect != nil {
					cfg.onSelect(ri)
				}
			}
			var bodyEl, bodyContent ui.Element
			var rowRects []ui.Rect
			built := map[int]ui.Element{}
			drag := ui.NewSignal(dragState{})
			if reorderEnabled {
				ui.Watch(view.Get, func(_, _ *rowView) {
					if drag.Peek().active {
						drag.Set(dragState{})
					}
				})
			}
			bloom := ui.AnimateTo(func() float32 {
				gain := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences()).Gain
				return motion.Bool(drag.Get().active && !c.Preferences().ReduceMotion) * gain
			}, bloomSpring)
			hoverRow := ui.NewSignal(-1)
			pendingFocus := -1
			reorder := func(from, to int) {
				v := view.Peek()
				visible, rows := v.visible, v.rows
				if from < 0 || to < 0 || from >= len(visible) || to >= len(visible) || from == to {
					return
				}
				if cfg.onReorder != nil {
					cfg.onReorder(visible[from], visible[to])
					// OnReorder can reorder the slice in place or supply a new one via SetRows.
					current := data.Peek()
					if len(rows) > 0 && len(current) > 0 && &current[0] == &rows[0] {
						data.Set(current)
					}
				}
				el.SetChanged()
			}
			header := ui.Row().Style(sty.Width(sty.Fill), sty.Height(headH), sty.Align(sty.Center)).Role(ui.RoleRow)
			header.RowIndex(1)
			header.Style(sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.Background(t.Muted.Alpha(0.55)), sty.BorderWidth(0, 0, t.Hairline, 0), sty.BorderColor(t.Border))
			})).Children(func() {
				if reorderEnabled {
					ui.Box().Style(sty.Width(gripColW), sty.Height(sty.Fill), sty.Shrink(0))
				}
				if hasCheck {
					ui.Row().Style(sty.Width(checkColW), sty.Height(sty.Fill), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						type totals struct{ enabled, checked int }
						count := ui.NewMemo(func() totals {
							v, values := view.Get(), cfg.checked.Get()
							var n totals
							for _, ri := range v.visible {
								if v.rows[ri].Disabled {
									continue
								}
								n.enabled++
								if ri < len(values) && values[ri] {
									n.checked++
								}
							}
							return n
						})
						all := func() bool { n := count.Get(); return n.enabled > 0 && n.checked == n.enabled }
						partial := func() bool { n := count.Get(); return n.checked > 0 && n.checked < n.enabled }
						disabled := func() bool { return count.Get().enabled == 0 }
						cb := drawCheckbox(readTheme, all, partial, disabled, "Select all rows")
						cb.OnClick(func() {
							next := !all()
							v := view.Peek()
							values := slices.Clone(cfg.checked.Peek())
							for _, ri := range v.visible {
								if !v.rows[ri].Disabled {
									values[ri] = next
								}
							}
							cfg.checked.Set(values)
							el.SetChanged()
							if cfg.onCheckAll != nil {
								cfg.onCheckAll(next)
							}
						})
					})
				}
				ui.Show(func() bool { return view.Get().hasExpand }, func() {
					ui.Box().Style(sty.Width(expandColW), sty.Height(sty.Fill), sty.Shrink(0))
				})
				for ci, col := range columns {
					activeSort := func() bool { return col.Sortable && ci == cfg.sortCol.Get() }
					var cell ui.Element
					if col.Sortable {
						cell = ui.ButtonBase().FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).Label("Sort by " + col.Title)
					} else {
						cell = ui.Row().Label(col.Title)
					}
					cell.Role(ui.RoleColumnHeader).Style(sty.Height(sty.Fill), sty.Padding(0, padX), sty.Gap(4), sty.Align(sty.Center))
					applyColumnLayout(cell, col, st.widths[ci])
					if col.Sortable {
						face.FocusInsetFrom(cell, readTheme, func(t theme.Theme) float32 { return t.ControlRadius })
						hover := ui.NewSignal(false)
						cell.OnHover(hover.Set)
						hov := ui.AnimateTo(func() float32 {
							res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences())
							if res.Hover == feedback.None {
								return 0
							}
							return motion.Bool(hover.Get())
						}, motion.Color)
						cell.Style(sty.Background(func() sty.Color { return readTheme().Hover.Alpha(hov.Get()) }))
						ui.Effect(func() {
							dir := ui.SortNone
							if activeSort() {
								if cfg.sortAsc.Get() {
									dir = ui.SortAscending
								} else {
									dir = ui.SortDescending
								}
							}
							cell.Sort(dir)
						})
						cell.OnClick(func() {
							asc := ci != cfg.sortCol.Peek() || !cfg.sortAsc.Peek()
							cfg.sortCol.Set(ci)
							cfg.sortAsc.Set(asc)
							el.SetChanged()
							if cfg.onSort != nil {
								cfg.onSort(ci, asc)
							}
						})
					}
					cell.Children(func() {
						tc := func() sty.Color {
							t := readTheme()
							if activeSort() {
								return t.Foreground
							}
							return t.MutedText
						}
						ui.Text(col.Title).Style(sty.FontSize(headSize), sty.FontWeight(600), sty.TextColor(tc), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
						ui.Show(activeSort, func() {
							angle := ui.AnimateTo(func() float32 { return 180 * motion.Bool(!cfg.sortAsc.Get()) }, motion.Toggle)
							ui.Icon(sortAscIcon).Style(sty.Width(12), sty.Height(12), sty.Shrink(0), sty.Rotate(angle.Get), sty.TextColor(func() sty.Color { return readTheme().Progress }))
						})
					})
					if cfg.resizable && ci < len(columns)-1 {
						resizer := ui.ButtonBase().Style(sty.Width(resizeColW), sty.Height(sty.Fill), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).
							FocusRing(false).Style(sty.Cursor(sty.CursorResizeColumn)).
							Label("Resize " + col.Title)
						hover, active := ui.NewSignal(false), ui.NewSignal(false)
						resizer.OnHover(hover.Set)
						var startX, startW float32
						resizer.OnPointer(func(ev ui.PointerEvent) {
							switch ev.Kind {
							case ui.PointerPress:
								if ev.Button != 0 {
									return
								}
								active.Set(true)
								startX, startW = ev.Window.X, cell.LayoutBounds().W
							case ui.PointerCancel:
								active.Set(false)
							case ui.PointerMove, ui.PointerRelease:
								if !active.Peek() {
									return
								}
								minW := col.MinWidth
								if minW <= 0 {
									minW = defaultMin
								}
								next := max(minW, startW+ev.Window.X-startX)
								if st.widths[ci].Peek() != next {
									st.widths[ci].Set(next)
									if cfg.onResize != nil {
										cfg.onResize(ci, next)
									}
								}
								if ev.Kind == ui.PointerRelease {
									active.Set(false)
								}
							}
						})
						amount := ui.AnimateTo(func() float32 { return motion.Bool(active.Get() || hover.Get()) }, motion.Color)
						ui.Effect(func() { readTheme(); amount.Get(); resizer.Repaint() })
						resizer.Draw(func(p *ui.Painter, r ui.Rect) {
							t := ui.Untrack(readTheme)
							resHov := amount.Peek()
							lineC := t.Border.Alpha(0.55)
							lineW := max(t.Hairline, 1)
							if resHov > 0.01 {
								lineC = lineC.MixOklab(t.Progress, resHov)
								lineW = 1 + resHov
							}
							p.Fill(ui.Rect{X: r.X + (r.W-lineW)/2, Y: r.Y + 6, W: lineW, H: max(r.H-12, 0)}, lineC, lineW/2)
						})
					}
				}
			})
			buildBody := func() {
				ui.Show(func() bool { return len(view.Get().visible) == 0 }, func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Padding(28, padX), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text(cfg.emptyText).Style(sty.FontSize(fontSize), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					})
				})

				type window struct{ start, end int }
				shown := ui.NewMemo(func() window {
					n := len(view.Get().visible)
					if !virtual.Get() {
						return window{0, n}
					}
					mh, h := cfg.getMaxHeight(), height()
					y := min(st.scroll.Y(), max(0, float32(n)*h-mh))
					start, end := fixedRowWindow(y, mh, h, n)
					return window{start, end}
				})
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(func() float32 { return float32(shown.Get().start) * height() }), sty.Shrink(0)).AccessHidden(true)
				// Snapshot only the visible rows. Copy Cells so SetRows after an
				// in-place edit is compared against the previously rendered text.
				type slot struct {
					vi, ri             int
					row                Row
					virtual, hasExpand bool
				}
				slots := func() []slot {
					v, w := view.Get(), shown.Get()
					out := make([]slot, 0, w.end-w.start)
					for vi := w.start; vi < w.end; vi++ {
						ri := v.visible[vi]
						row := v.rows[ri]
						row.Cells = slices.Clone(row.Cells)
						out = append(out, slot{vi, ri, row, virtual.Get(), v.hasExpand})
					}
					return out
				}
				ui.For(slots, func(s slot) int { return s.ri }, func(s slot) {
					vi, ri, row := s.vi, s.ri, s.row
					virtual, hasExpand := s.virtual, s.hasExpand
					rowKey := rowStateKey(row, ri)
					isSelected := func() bool { return selected() == ri }
					isDragging := func() bool { d := drag.Get(); return d.active && d.from == vi }
					open := ui.NewSignal(row.Expand != nil && st.expanded[rowKey])
					rowWrap := ui.Column().Style(sty.Width(sty.Fill)).Key(rowKey)
					if virtual {
						rowWrap.Style(sty.Height(height), sty.Shrink(0))
					}
					if reorderEnabled {
						shift := ui.NewAnimated(0, reorderSpring)
						ui.Effect(func() {
							d := drag.Get()
							if !d.active || d.from == vi || c.Preferences().ReduceMotion {
								shift.Jump(0)
								return
							}
							target := float32(0)
							if vi > d.from && vi <= d.to {
								target = -d.height
							} else if vi >= d.to && vi < d.from {
								target = d.height
							}
							shift.Set(target)
						})
						rowWrap.Style(sty.ZIndex(func() int {
							if isDragging() {
								return 2
							}
							return 1
						}), sty.Dynamic(func() sty.Attr {
							if isDragging() && !c.Preferences().ReduceMotion {
								return sty.Translate(0, drag.Get().delta)
							}
							return sty.Translate(0, shift.Get())
						}), sty.Scale(func() float32 {
							if isDragging() {
								return 1 + .015*bloom.Get()
							}
							return 1
						}))
					}
					rowWrap.Children(func() {
						var rowEl ui.Element
						if selectable {
							rowEl = ui.ButtonBase().FocusRing(false).DimDisabled(false).AccessSelected(isSelected)
						} else {
							rowEl = ui.Row()
						}
						rowEl.Role(ui.RoleRow).RowIndex(vi+2).Style(sty.Width(sty.Fill), sty.MinHeight(height), sty.Align(sty.Center), sty.Justify(sty.Start))
						if virtual {
							rowEl.Style(sty.Height(height), sty.Overflow(sty.Clip))
							if pendingFocus == ri {
								rowEl.Focus(ui.FocusOptions{PreventScroll: true})
								pendingFocus = -1
							}
						}
						built[ri] = rowEl
						ui.OnCleanup(func() {
							if built[ri] == rowEl {
								delete(built, ri)
							}
						})
						if vi > 0 {
							rowEl.Style(sty.Dynamic(func() sty.Attr {
								t := readTheme()
								c := t.Border.Alpha(.65)
								// Keep dividers and stripes off the selection band.
								if isDragging() || isSelected() {
									c = sty.Transparent
								}
								return sty.Of(sty.BorderWidth(t.Hairline, 0, 0, 0), sty.BorderColor(c))
							}))
						}
						if row.Disabled {
							rowEl.Disabled(true).Style(sty.Opacity(0.5))
						} else if selectable {
							rowEl.Style(sty.Cursor(sty.CursorPointer))
							face.FocusInsetFrom(rowEl, readTheme, func(t theme.Theme) float32 { return t.ControlRadius })
						}

						rowEl.OnHover(func(over bool) {
							if over {
								hoverRow.Set(ri)
							} else if hoverRow.Peek() == ri {
								hoverRow.Set(-1)
							}
						})
						hoverVal := func() float32 { return 0 }
						if !row.Disabled && selectable {
							hover := ui.AnimateTo(func() float32 {
								return motion.Bool(hoverRow.Get() == ri && !isSelected() && !drag.Get().active)
							}, motion.Color)
							hoverVal = hover.Get
						}
						rowEl.Style(sty.Background(func() sty.Color {
							t := readTheme()
							if isDragging() {
								if c.Preferences().ReduceMotion {
									return t.Popover.Alpha(.92)
								}
								return sty.Transparent
							}
							if row.Tint.A > 0 && !isSelected() {
								a := float32(.10)
								if t.Dark {
									a = .14
								}
								return row.Tint.Alpha(a + .06*hoverVal())
							}
							if h := hoverVal(); h > .01 {
								return t.Hover.Alpha(h)
							}
							if cfg.striped && vi%2 == 1 && !isSelected() {
								return t.Muted.Alpha(.32)
							}
							return sty.Transparent
						}))
						rowEl.Children(func() {
							if reorderEnabled {
								rowLabel := ""
								if len(row.Cells) > 0 {
									rowLabel = row.Cells[0]
								}
								grip := ui.ButtonBase().Style(sty.Width(gripColW), sty.Height(sty.Fill), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).
									FocusRing(false).Label("Reorder " + rowLabel)
								if row.Disabled {
									grip.Disabled(true)
								} else {
									grip.Style(sty.Cursor(func() sty.CursorShape {
										if isDragging() {
											return sty.CursorGrabbing
										}
										return sty.CursorGrab
									}))
								}
								over := ui.NewSignal(false)
								grip.OnHover(over.Set)
								gHovVal := func() float32 { return 0 }
								if !row.Disabled {
									gHov := ui.AnimateTo(func() float32 { return motion.Bool(over.Get() || isDragging()) }, motion.Color)
									gHovVal = gHov.Get
								}
								grip.Children(func() {
									gc := func() sty.Color {
										t := readTheme()
										if isDragging() {
											return t.Progress
										}
										return t.MutedText.Alpha(.55 + .45*gHovVal())
									}
									ui.Icon(gripIcon).Style(sty.Width(14), sty.Height(14), sty.TextColor(gc))
								})
								var startY float32
								var held bool
								var source *rowView
								grip.OnPointer(func(ev ui.PointerEvent) {
									switch ev.Kind {
									case ui.PointerPress:
										if ev.Button != 0 || row.Disabled {
											return
										}
										startY = ev.Window.Y
										held = true
										source = view.Peek()
										visible := source.visible
										bounds := bodyContent.LayoutBounds()
										rowRects = make([]ui.Rect, len(visible))
										for j, index := range visible {
											r := built[index].LayoutBounds()
											r.X -= bounds.X
											r.Y -= bounds.Y
											rowRects[j] = r
										}
									case ui.PointerCancel:
										held = false
										drag.Set(dragState{})
									case ui.PointerMove, ui.PointerRelease:
										if !held {
											return
										}
										if source != view.Peek() {
											held = false
											drag.Set(dragState{})
											return
										}
										visible, rows := source.visible, source.rows
										dy := ev.Window.Y - startY
										if abs32(dy) > 4 || drag.Peek().active {
											_, y, _ := bodyContent.WindowToLocal(ev.Window.X, ev.Window.Y)
											target, dist := vi, float32(1e9)
											for j, r := range rowRects {
												if rows[visible[j]].Disabled {
													continue
												}
												if d := abs32(y - r.Y - r.H/2); d < dist {
													target, dist = j, d
												}
											}
											drag.Set(dragState{vi, target, dy, rowRects[vi].H, true})
										}
										if ev.Kind == ui.PointerRelease {
											held = false
											d := drag.Peek()
											drag.Set(dragState{})
											if d.active {
												reorder(vi, d.to)
											}
										}
									}
								})
							}
							if hasCheck {
								rowChecked := func() bool { v := cfg.checked.Get(); return ri < len(v) && v[ri] }
								rowLabel := "row " + strconv.Itoa(ri+1)
								if len(row.Cells) > 0 && row.Cells[0] != "" {
									rowLabel = row.Cells[0]
								}
								ui.Row().Style(sty.Width(checkColW), sty.Height(sty.Fill), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
									cb := drawCheckbox(readTheme, rowChecked, nil, func() bool { return row.Disabled }, "Select "+rowLabel)
									cb.OnClick(func() {
										values := slices.Clone(cfg.checked.Peek())
										next := !values[ri]
										values[ri] = next
										cfg.checked.Set(values)
										el.SetChanged()
										if cfg.onCheck != nil {
											cfg.onCheck(ri, next)
										}
									})
								})
							}
							if hasExpand {
								if row.Expand != nil {
									rowLabel := "row " + strconv.Itoa(ri+1)
									if len(row.Cells) > 0 && row.Cells[0] != "" {
										rowLabel = row.Cells[0]
									}
									expBtn := ui.ButtonBase().Style(sty.Width(expandColW), sty.Height(sty.Fill), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).
										FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).
										Label("Toggle details for " + rowLabel).Expanded(open)
									angle := ui.AnimateTo(func() float32 { return 90 * motion.Bool(open.Get()) }, motion.Toggle)
									expBtn.Children(func() {
										ui.Icon(chevronIcon).Style(sty.Width(13), sty.Height(13), sty.Rotate(angle.Get), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
									})
									expBtn.OnClick(func() {
										next := !open.Peek()
										if st.expanded == nil {
											st.expanded = map[string]bool{}
										}
										if next {
											st.expanded[rowKey] = true
										} else {
											delete(st.expanded, rowKey)
										}
										open.Set(next)
										el.SetChanged()
										if cfg.onExpand != nil {
											cfg.onExpand(ri, next)
										}
									})
								} else {
									ui.Box().Style(sty.Width(expandColW), sty.Height(sty.Fill), sty.Shrink(0))
								}
							}

							for ci, col := range columns {
								val := ""
								if ci < len(row.Cells) {
									val = row.Cells[ci]
								}
								cell := ui.Row().Style(sty.Padding(6, padX), sty.Align(sty.Center)).Role(ui.RoleCell).Label(val)
								applyColumnLayout(cell, col, st.widths[ci])
								cell.Children(func() {
									if col.Render != nil {
										col.Render(ri)
										return
									}
									tc := func() sty.Color {
										t := readTheme()
										if ci > 0 && !isSelected() {
											return t.Foreground.Alpha(.88)
										}
										return t.Foreground
									}
									fw := 400
									if ci == 0 {
										fw = 500
									}
									ui.Text(val).Style(sty.FontSize(fontSize), sty.FontWeight(fw), sty.TextColor(tc), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
								})
								if cfg.resizable && ci < len(columns)-1 {
									ui.Box().Style(sty.Width(resizeColW), sty.Height(sty.Fill), sty.Shrink(0)).AccessHidden(true)
								}
							}
						})

						// Keyboard reorder (Alt+Up / Alt+Down) on focused row.
						if reorderEnabled && !row.Disabled {
							moveRow := func(step int) func() {
								return func() {
									v := view.Peek()
									for i := vi + step; i >= 0 && i < len(v.visible); i += step {
										if !v.rows[v.visible[i]].Disabled {
											reorder(vi, i)
											return
										}
									}
								}
							}
							rowEl.OnShortcut(ui.Alt, ui.KeyUp, moveRow(-1)).OnShortcut(ui.Alt, ui.KeyDown, moveRow(1))
						}
						if !row.Disabled && selectable {
							rowEl.OnClick(func() {
								if !drag.Peek().active {
									selectRow(ri)
								}
							})
							if virtual {
								move := func(step int) func() {
									return func() {
										v := view.Peek()
										visible, rows := v.visible, v.rows
										rowH := ui.Untrack(height)
										for i := vi + step; i >= 0 && i < len(visible); i += step {
											next := visible[i]
											if rows[next].Disabled {
												continue
											}
											top := float32(i) * rowH
											st.scroll.ScrollTo(0, min(top, max(st.scroll.Y(), top+rowH-ui.Untrack(cfg.getMaxHeight))))
											if target := built[next]; target.Valid() {
												target.Focus(ui.FocusOptions{PreventScroll: true})
											} else {
												pendingFocus = next
											}
											selectRow(next)
											break
										}
									}
								}
								rowEl.OnShortcut(0, ui.KeyUp, move(-1)).OnShortcut(0, ui.KeyDown, move(1))
							}
						}
						if row.Expand != nil {
							openAnim := ui.AnimateTo(func() float32 { return motion.Bool(open.Get()) }, ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut})
							ui.Show(func() bool { return open.Get() || openAnim.Get() > .005 }, func() {
								indent := padX
								if reorderEnabled {
									indent += gripColW
								}
								if hasCheck {
									indent += checkColW
								}
								if hasExpand {
									indent += expandColW
								}
								drawer := ui.Column().Style(sty.Width(sty.Fill), sty.Overflow(sty.Clip), sty.Opacity(openAnim.Get))
								height := ui.NewSignal(st.expandHeights[rowKey])
								drawer.Style(sty.Dynamic(func() sty.Attr {
									if height.Get() > 0 && openAnim.Get() < .999 {
										return sty.Height(height.Get() * openAnim.Get())
									}
									return sty.Height(sty.Auto)
								}))
								drawer.Children(func() {
									inner := ui.Column().Style(sty.Width(sty.Fill), sty.Shrink(0), sty.Padding(10, padX, 12, indent), sty.Dynamic(func() sty.Attr {
										t := readTheme()
										return sty.Of(sty.Background(t.Muted.Alpha(.28)), sty.BorderWidth(t.Hairline, 0, 0, 0), sty.BorderColor(t.Border.Alpha(.45)), sty.Translate(0, -6*(1-openAnim.Get())))
									}))
									inner.Children(row.Expand)
									size := inner.Size()
									ui.Watch(func() float32 { return size.Get().Height }, func(h, _ float32) {
										if h > 0 {
											if st.expandHeights == nil {
												st.expandHeights = map[string]float32{}
											}
											st.expandHeights[rowKey] = h
											height.Set(h)
										}
									})
								})
							})
						}
					})
				})
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(func() float32 { return float32(len(view.Get().visible)-shown.Get().end) * height() }), sty.Shrink(0)).AccessHidden(true)
			}
			if scrollable {
				bodyEl = ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(cfg.getMaxHeight))
				bodyEl.TrackScroll(st.scroll)
				bodyEl.Children(func() {
					bodyContent = ui.Column().Style(sty.Width(sty.Fill))
					bodyContent.Children(buildBody)
				})
			} else {
				bodyEl = ui.Column().Style(sty.Width(sty.Fill))
				bodyContent = bodyEl
				bodyEl.Children(buildBody)
			}
			if selectable {
				y, h, alpha := ui.NewAnimated(0, motion.Toggle), ui.NewAnimated(0, motion.Toggle), ui.NewAnimated(0, motion.Color)
				size := bodyContent.Size()
				started := false
				ui.Effect(func() {
					size.Get()
					view.Get()
					ri := selected()
					var targetY, targetH float32
					if !drag.Get().active && ri >= 0 {
						if virtual.Get() {
							rowH := height()
							if vi := slices.Index(view.Get().visible, ri); vi >= 0 {
								targetY, targetH = float32(vi)*rowH, rowH
							}
						} else if row := built[ri]; row.Valid() {
							// Replacing the selected row may leave the body's size
							// unchanged. Keep the current spring until layout reports
							// the new row's bounds.
							if row.Size().Get().Height == 0 {
								return
							}
							r := row.LayoutBounds()
							targetY, targetH = r.Y-bodyContent.LayoutBounds().Y, r.H
						}
					}
					if targetH > 0 {
						if !started || c.Preferences().ReduceMotion {
							y.Jump(targetY)
							h.Jump(targetH)
							started = true
						} else if y.Target() != targetY || h.Target() != targetH {
							dist := max(abs32(targetY-y.Peek()), abs32(targetH-h.Peek()))
							ms := 200 + .45*min(dist, 320)
							spring := ui.Animation{Spring: ui.SpringOptions{Duration: time.Duration(ms * float32(time.Millisecond)), Bounce: .06}}
							y.Animate(targetY, spring)
							h.Animate(targetH, spring)
						}
					}
					alpha.Set(motion.Bool(targetH > 0))
				})
				var highlight theme.HighlightMode
				var activeSkin skin
				ui.Effect(func() {
					readTheme()
					if cfg.highlight != nil {
						highlight = cfg.highlight()
					}
					y.Get()
					h.Get()
					alpha.Get()
					data.Get()
					selected()
					hoverRow.Get()
					drag.Get()
					bloom.Get()
					activeSkin = cfg.resolveSkin()
					bodyContent.Repaint()
				})
				bodyContent.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					selY, selH, selAmt := y.Peek(), h.Peek(), motion.Clamp01(alpha.Peek())
					if selAmt <= .004 || selH <= 0 {
						return
					}
					rows := data.Peek()
					curSel := selected()
					selHovered := curSel >= 0 && hoverRow.Peek() == curSel && !drag.Peek().active
					specTint := t.Progress
					if curSel >= 0 && curSel < len(rows) && rows[curSel].Tint.A > 0 {
						specTint = rows[curSel].Tint
					}
					tintAlpha := float32(0.14)
					if t.Dark {
						tintAlpha = 0.18
					}
					if selHovered {
						tintAlpha += 0.03
					}
					paneTint := specTint.Alpha(tintAlpha * selAmt)
					if r.W <= 0 || selH <= 0 {
						return
					}
					band := ui.Rect{
						X: r.X,
						Y: r.Y + selY,
						W: r.W,
						H: selH,
					}
					var radii [4]float32

					if prefs := p.Preferences(); prefs.ReduceTransparency || prefs.HighContrast {
						face.FlatSelection(p, band, radii, specTint, 0)
						return
					}
					if highlight == Flat || (highlight == theme.HighlightDefault && (activeSkin == skinLiquid || activeSkin == skinLens)) {
						p.Fill(band, paneTint, 0)
						return
					}
					p.Shadow(band, 0, 0, 1, 3, 0, t.Shade.Alpha(0.22*selAmt))
					if activeSkin == skinSolid && highlight == theme.HighlightDefault {
						face.Control(p, band, 0, t.Hairline, paneTint, specTint.Alpha(0.55*selAmt),
							[]face.Line{{Y: t.Hairline, C: t.StateRim.Alpha(selAmt)}}, t)
						return
					}
					selPane := liquid.Material{
						Style:        liquid.Regular,
						Tint:         paneTint,
						Refraction:   44,
						Bezel:        20,
						BezelProfile: liquid.BezelCircle,
						Specular:     true,
						Dispersion:   0.55 * selAmt,
						Fresnel:      0.72 * selAmt,
						LightAngle:   -135,
						SpecularTint: specTint.Alpha(selAmt),
						AdaptiveRim:  true,
					}.AsNested()
					selPane.PaintMaterial(p, band, radii)
					if p.Accelerated() {
						return
					}

					// Software renderer fallback approximating Liquid Optics'
					// Fresnel + tinted specular rim when the GPU shader is unavailable.
					fillAlpha := float32(0.10)
					if t.Dark {
						fillAlpha = 0.14
					}
					if selHovered {
						fillAlpha += 0.03
					}
					p.Fill(band, specTint.Alpha(fillAlpha*selAmt), 0)
					p.Border(band, specTint.Alpha(0.55*selAmt), max(t.Hairline, 1/p.Scale()), 0)
				})
			}
			if reorderEnabled {
				bodyContent.DrawOver(func(p *ui.Painter, r ui.Rect) {
					d := drag.Peek()
					if !d.active {
						return
					}
					t := ui.Untrack(readTheme)
					slotRect := rowRects[d.to]
					if d.to > d.from {
						slotRect.Y += slotRect.H - d.height
					}
					slotRect.H = d.height
					well := ui.Rect{X: r.X + 6, Y: r.Y + slotRect.Y + 2, W: max(r.W-12, 0), H: max(slotRect.H-4, 0)}
					rad := corner.Uniform(t.ControlRadius)
					corner.Fill(p, well, rad, t.Progress.Alpha(.08*max(bloom.Peek(), .4)))
					corner.Stroke(p, well, rad, max(t.Hairline, 1), t.Progress.Alpha(.32*max(bloom.Peek(), .4)))
				})
				ui.Overlay(func() {
					canvas := ui.Box().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0), sty.Width(sty.Fill), sty.Height(sty.Fill)).PassThrough(true)
					ui.Effect(func() { readTheme(); drag.Get(); bloom.Get(); bodyContent.Repaint(); canvas.Repaint() })
					canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
						d := drag.Peek()
						if d.active && !p.Preferences().ReduceMotion && bloom.Peek() > .004 {
							paintDraggedLens(p, bodyContent, ui.Untrack(readTheme), cfg, rowRects[d.from], bloom.Peek(), d.delta)
						}
					})
				})
			}
		})
	})
	return Table{Element: el, rows: data}
}

func rowMatches(row Row, query string) bool {
	for _, cell := range row.Cells {
		if strings.Contains(strings.ToLower(cell), query) {
			return true
		}
	}
	return false
}

func rowStateKey(row Row, index int) string {
	if row.ID != "" {
		return "id:" + row.ID
	}
	return "idx:" + strconv.Itoa(index)
}

func pruneExpanded(st *tableState, rows []Row) {
	if len(st.expanded) == 0 && len(st.expandHeights) == 0 {
		return
	}
	if len(rows) == 0 {
		st.expanded = nil
		st.expandHeights = nil
		return
	}
	alive := make(map[string]struct{}, len(rows))
	for ri, row := range rows {
		if row.Expand != nil {
			alive[rowStateKey(row, ri)] = struct{}{}
		}
	}
	for k := range st.expanded {
		if _, ok := alive[k]; !ok {
			delete(st.expanded, k)
		}
	}
	for k := range st.expandHeights {
		if _, ok := alive[k]; !ok {
			delete(st.expandHeights, k)
		}
	}
	if len(st.expanded) == 0 {
		st.expanded = nil
	} else if len(alive) < len(st.expanded)/2 {
		rebuilt := make(map[string]bool, len(st.expanded))
		for k, v := range st.expanded {
			rebuilt[k] = v
		}
		st.expanded = rebuilt
	}
	if len(st.expandHeights) == 0 {
		st.expandHeights = nil
	} else if len(alive) < len(st.expandHeights)/2 {
		rebuilt := make(map[string]float32, len(st.expandHeights))
		for k, v := range st.expandHeights {
			rebuilt[k] = v
		}
		st.expandHeights = rebuilt
	}
}

func drawCheckbox(readTheme func() theme.Theme, checked, indeterminate, disabled func() bool, label string) ui.Element {
	cb := ui.ButtonBase().Style(sty.Width(16), sty.Height(16), sty.Radius(4.5), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).
		FocusRing(false).Role(ui.RoleCheckBox).Label(label).Checked(checked)
	cb.Disabled(disabled).DimDisabled(false).Style(sty.Dynamic(func() sty.Attr {
		if disabled() {
			return sty.Opacity(0.45)
		}
		return sty.Cursor(sty.CursorPointer)
	}))
	face.FocusInsetFrom(cb, readTheme, func(theme.Theme) float32 { return 4.5 })
	partial := func() bool { return indeterminate != nil && indeterminate() }
	fill := ui.AnimateTo(func() float32 { return motion.Bool(checked() || partial()) }, motion.Color)
	ui.Effect(func() { readTheme(); fill.Get(); checked(); partial(); cb.Repaint() })
	cb.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		fillMix := fill.Peek()
		bg := t.Control.MixOklab(t.Progress, fillMix)
		border := t.Border.MixOklab(t.Progress, fillMix)
		face.Control(p, r, 4.5, t.Hairline, bg, border, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, t)
		if partial() && !checked() {
			p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + r.H/2 - 0.9, W: r.W - 8, H: 1.8}, t.PrimaryText, 1)
		} else if checked() {
			var path ui.Path
			path.MoveTo(r.X+4.0, r.Y+8.3).
				LineTo(r.X+6.8, r.Y+11.2).
				LineTo(r.X+12.2, r.Y+5.2)
			path.Cap(ui.RoundCap).Join(ui.RoundJoin)
			p.StrokePath(&path, 1.8, t.PrimaryText)
		}
	})
	return cb
}

func paintDraggedLens(p *ui.Painter, body ui.Element, t theme.Theme, cfg config, base ui.Rect, bloom, dy float32) {
	lb := body.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return
	}
	wx0, wy0 := body.LocalToWindow(0, 0)
	wx1, wy1 := body.LocalToWindow(lb.W, lb.H)
	winW, winH := wx1-wx0, wy1-wy0
	if winW <= 0 || winH <= 0 {
		return
	}
	sx, sy := winW/lb.W, winH/lb.H

	growX := float32(8) * bloom
	growY := float32(4) * bloom

	box := ui.Rect{
		X: wx0 + base.X*sx - growX*sx,
		Y: wy0 + base.Y*sy + dy - growY*sy,
		W: (base.W + 2*growX) * sx,
		H: (base.H + 2*growY) * sy,
	}
	rad := min(t.ControlRadius+4*bloom, box.H/2)
	radii := corner.Uniform(rad)

	if prefs := p.Preferences(); prefs.ReduceTransparency || prefs.HighContrast {
		corner.Stroke(p, box, radii, max(t.Hairline, 2), t.Foreground.Alpha(bloom))
		return
	}
	shade := lifted.ShadowFor(p, t.Shade)
	sk := ui.Untrack(cfg.resolveSkin)
	if sk != skinSolid {
		lifted.PaintLens(p, box, radii, materialForSkin(sk, cfg.face), bloom, shade)
		return
	}
	lifted.FloatingShadow(p, box, radii, shade, bloom, lifted.OpticalGap*bloom)
	face.ControlRadii(p, box, radii, t.Hairline, t.Control.Alpha(0.16*bloom), t.Edge.Alpha(bloom),
		[]face.Line{{Y: t.Hairline, C: t.Rim.Alpha(0.75 * bloom)}}, t)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func applyColumnLayout(el ui.Element, col Column, width *ui.Signal[float32]) {
	el.Style(sty.Dynamic(func() sty.Attr {
		if width.Get() > 0 {
			return sty.Width(width.Get())
		}
		return sty.Width(sty.Auto)
	}),
		sty.Grow(func() float32 { return motion.Bool(width.Get() <= 0) }), sty.Shrink(func() float32 { return motion.Bool(width.Get() <= 0) }), sty.MinWidth(0))
	switch col.Align {
	case sty.Center:
		el.Style(sty.Justify(sty.Center))
	case sty.End:
		el.Style(sty.Justify(sty.End))
	default:
		el.Style(sty.Justify(sty.Start))
	}
}

func materialFor(cfg config) ui.Material {
	return materialForSkin(cfg.resolveSkin(), cfg.face)
}

func materialForSkin(sk skin, custom ui.Material) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return custom
	}
	return nil
}
