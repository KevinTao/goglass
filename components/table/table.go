// Package table draws Solid Glass's data table — a glass card with column
// headers, sorting, row hover & single/multi selection, drag-to-reorder rows,
// resizable columns, expandable row details, custom cell renderers, filtering,
// sticky-header scrolling, and an empty fallback — for mygo's native UI.
//
//	table.New(c, cols, rows,
//		table.Selected(&app.row),
//		table.SortBy(&app.sortCol, &app.sortAsc),
//		table.Reorderable(true),
//		table.OnReorder(func(from, to int) { table.Reorder(app.rows, from, to) }),
//		table.Striped(true),
//	)
package table

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Column describes one column of a data table.
type Column struct {
	Title    string
	Width    float32                      // fixed width in DIPs; 0 grows to share remaining space
	MinWidth float32                      // minimum width in DIPs when Resizable(true) (default 48)
	Align    ui.Align                     // ui.Start (default), ui.Center, ui.End
	Sortable bool                         // whether clicking the header toggles sort
	Render   func(c *ui.Context, row int) // optional custom cell renderer (receives original row index)
}

// Row is one data row in the table.
type Row struct {
	ID       string              // optional stable identity across sorts and reorders
	Cells    []string            // plain-text cell values (also used for Filter and accessibility)
	Expand   func(c *ui.Context) // optional expandable detail panel rendered beneath the row
	Tint     ui.Color            // optional semantic tint color for the row and its selected highlight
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
func Selected(index *int) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// Checked enables a multi-select checkbox column (with a tri-state header
// checkbox) bound to *checked. The slice is resized automatically if shorter
// than len(rows).
func Checked(checked *[]bool) Option {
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
func SortBy(col *int, asc *bool) Option {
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
func Filter(query string) Option {
	return optionFunc(func(cfg *config) { cfg.filter = query })
}

// MaxHeight caps the scrollable body height in DIPs while keeping the column
// header fixed at the top. A non-positive value renders all rows without a
// dedicated scroll container.
func MaxHeight(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.maxHeight = dips })
}

// FixedRowHeight builds only the rows around the scroll viewport. Use it
// with MaxHeight for rows with the same exact height. Custom cell content
// must fit within that height. Tables with expand or reorder behavior use
// their full row layout.
func FixedRowHeight(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.fixedRowHeight = dips })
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
// zero matches ("No data" by default).
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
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
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the table frame on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the table frame with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the table frame with a caller-provided material.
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
	selected       *int
	checked        *[]bool
	sortCol        *int
	sortAsc        *bool
	reorderable    bool
	resizable      bool
	filter         string
	maxHeight      float32
	fixedRowHeight float32
	striped        bool
	small          bool
	emptyText      string
	onSelect       func(int)
	onCheck        func(int, bool)
	onCheckAll     func(bool)
	onSort         func(int, bool)
	onReorder      func(int, int)
	onResize       func(int, float32)
	onExpand       func(int, bool)
	skin           skin
	face           ui.Material
}

// Table is a built data table element.
type Table struct {
	ui.Element
	selectedChanged bool
	sortChanged     bool
	checkedChanged  bool
	reordered       bool
	reorderFrom     int
	reorderTo       int
}

// SelectedChanged reports whether the selected row changed in this frame.
func (t Table) SelectedChanged() bool { return t.selectedChanged }

// SortChanged reports whether the sort column or direction changed in this
// frame.
func (t Table) SortChanged() bool { return t.sortChanged }

// CheckedChanged reports whether any row's checked state changed in this frame.
func (t Table) CheckedChanged() bool { return t.checkedChanged }

// Reordered reports whether a row was reordered in this frame, along with the
// source and destination original row indices.
func (t Table) Reordered() (from, to int, ok bool) {
	return t.reorderFrom, t.reorderTo, t.reordered
}

type tableState struct {
	scroll   ui.ScrollState
	focusRow string

	// Drag-to-reorder state (indexes into visible rows).
	dragFrom    int
	dragTo      int
	dragStartY  float32
	dragCurY    float32
	dragBloom   float32
	dragging    bool
	justDropped bool
	rowRects    []ui.Rect

	// Column resize state.
	colWidths    []float32
	resizeCol    int
	resizeStartX float32
	resizeStartW float32

	// Expanded row state keyed by Row.ID or row index string.
	expanded      map[string]bool
	expandHeights map[string]float32

	// Sliding selection highlight state (in bodyContent coordinates).
	selY       float32
	selH       float32
	selAlpha   float32
	selStarted bool
	selSlideY  float32
	selSlideH  float32
	selSlide   ui.Animation
	selSlideOK bool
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

// New builds a glass data table with columns and rows.
func New(c *ui.Context, columns []Column, rows []Row, opts ...Option) Table {
	cfg := config{emptyText: "No data"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	radius := t.Radius * 1.2
	headH, rowH, padX, fontSize, headSize := float32(36), float32(40), float32(14), float32(13.5), float32(12)
	if cfg.small {
		headH, rowH, padX, fontSize, headSize = 30, 32, 10, 12.5, 11.5
	}

	el := ui.Column(c).FillWidth().Radius(radius).Clip().TextColor(t.Foreground).Role(ui.RoleTable)
	if !el.Valid() {
		return Table{Element: el}
	}
	mat := materialFor(cfg)
	if mat != nil {
		el.Material(mat)
	} else {
		face.ApplyPane(c, el, t.Blur, t.Card)
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, t.Hairline, ui.Color{}, t.Border, []face.Line{
				{Y: t.Hairline, C: t.Rim},
			}, 1)
		})
	}

	st := ui.Local(el, "gg:tbl-state", func() tableState {
		return tableState{dragFrom: -1, dragTo: -1, resizeCol: -1}
	})
	if st == nil {
		st = &tableState{dragFrom: -1, dragTo: -1, resizeCol: -1}
	}

	// Prune/resize column width overrides safely when column count changes.
	if len(columns) == 0 {
		st.colWidths = nil
		st.resizeCol = -1
	} else if len(st.colWidths) != len(columns) {
		next := make([]float32, len(columns))
		copy(next, st.colWidths)
		st.colWidths = next
		if st.resizeCol >= len(columns) {
			st.resizeCol = -1
		}
	}

	// Build filtered visible row index list while preserving original indices.
	query := strings.ToLower(strings.TrimSpace(cfg.filter))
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

	// Mark-and-sweep prune expanded map so removed rows never leak memory.
	pruneExpanded(st, rows)

	// Normalize checked slice if bound.
	hasCheck := cfg.checked != nil
	if hasCheck && len(*cfg.checked) < len(rows) {
		grown := make([]bool, len(rows))
		copy(grown, *cfg.checked)
		*cfg.checked = grown
	}

	selectedChanged := false
	sortChanged := false
	checkedChanged := false
	reordered := false
	reorderFrom, reorderTo := -1, -1

	curSel := -1
	if cfg.selected != nil {
		curSel = *cfg.selected
	}
	curSortCol := -1
	curSortAsc := true
	if cfg.sortCol != nil {
		curSortCol = *cfg.sortCol
	}
	if cfg.sortAsc != nil {
		curSortAsc = *cfg.sortAsc
	}

	reorderEnabled := cfg.reorderable || cfg.onReorder != nil
	selectable := cfg.selected != nil || cfg.onSelect != nil
	virtual := cfg.maxHeight > 0 && cfg.fixedRowHeight > 0 &&
		!math.IsInf(float64(cfg.fixedRowHeight), 0) && !hasExpand && !reorderEnabled
	start, end := 0, len(visible)
	if virtual {
		rowH = cfg.fixedRowHeight
		st.scroll.Y = min(st.scroll.Y, max(0, float32(len(visible))*rowH-cfg.maxHeight))
		if st.focusRow != "" {
			st.scrollToRow(rows, visible, rowH, cfg.maxHeight)
		}
		start, end = fixedRowWindow(st.scroll.Y, cfg.maxHeight, rowH, len(visible))
		el.RowCount(len(visible) + 1)
	} else {
		st.focusRow = ""
	}
	selectRow := func(ri int) {
		if cfg.selected == nil {
			selectedChanged = true
		} else if *cfg.selected != ri {
			*cfg.selected = ri
			curSel = ri
			selectedChanged = true
		}
		if cfg.onSelect != nil {
			cfg.onSelect(ri)
		}
	}

	// Compute tri-state select-all status across enabled visible rows.
	checkedCount, enabledCount := 0, 0
	if hasCheck {
		for _, ri := range visible {
			if rows[ri].Disabled {
				continue
			}
			enabledCount++
			if (*cfg.checked)[ri] {
				checkedCount++
			}
		}
	}
	allChecked := enabledCount > 0 && checkedCount == enabledCount
	someChecked := checkedCount > 0 && checkedCount < enabledCount

	if st.dragging && !c.Preferences().ReduceMotion {
		st.dragBloom = motion.Clamp01(el.AnimateTo("gg:tbl-bloom", 1, bloomSpring))
	} else if c.Preferences().ReduceMotion {
		st.dragBloom = 0
	} else {
		st.dragBloom = motion.Clamp01(el.AnimateTo("gg:tbl-bloom", 0, bloomSpring))
	}
	justDropped := st.justDropped
	st.justDropped = false

	var bodyEl ui.Element
	var bodyContent ui.Element
	var selRowEl ui.Element
	selHovered := false
	selVisIdx := -1
	if curSel >= 0 {
		for vi, ri := range visible {
			if ri == curSel {
				selVisIdx = vi
				break
			}
		}
	}
	var rowElems []ui.Element
	var handleElems []ui.Element
	var expandInners map[string]ui.Element
	var headerCells []ui.Element
	var resizeHandles []ui.Element

	el.Children(func() {
		// Header row (sticky when MaxHeight > 0).
		header := ui.Row(c).FillWidth().Height(headH).AlignItems(ui.Center).Role(ui.RoleRow)
		if virtual {
			header.RowIndex(1)
		}
		header.
			Background(t.Muted.Alpha(0.55)).
			BorderWidth(0, 0, t.Hairline, 0).BorderColor(t.Border).Children(func() {
			if reorderEnabled {
				ui.Box(c).Width(gripColW).FillHeight().Shrink(0)
			}
			if hasCheck {
				ui.Row(c).Width(checkColW).FillHeight().Shrink(0).
					AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					cb := drawCheckbox(c, t, allChecked, someChecked, enabledCount == 0, "Select all rows")
					if enabledCount > 0 && cb.Clicked() {
						next := !allChecked
						for _, ri := range visible {
							if !rows[ri].Disabled {
								(*cfg.checked)[ri] = next
							}
						}
						checkedChanged = true
						if cfg.onCheckAll != nil {
							cfg.onCheckAll(next)
						}
					}
				})
			}
			if hasExpand {
				ui.Box(c).Width(expandColW).FillHeight().Shrink(0)
			}
			for ci, col := range columns {
				colW := col.Width
				if ci < len(st.colWidths) && st.colWidths[ci] > 0 {
					colW = st.colWidths[ci]
				}
				activeSort := col.Sortable && ci == curSortCol
				var cell ui.Element
				if col.Sortable {
					cell = ui.ButtonBase(c).FocusRing(false).Cursor(ui.CursorPointer).Label("Sort by " + col.Title)
				} else {
					cell = ui.Row(c).Label(col.Title)
				}
				cell.Role(ui.RoleColumnHeader).FillHeight().Padding(0, padX).Gap(4).AlignItems(ui.Center)
				applyColumnLayout(cell, col, colW)
				if col.Sortable {
					face.FocusInset(cell, t.FocusLine, t.ControlRadius)
					hov := cell.AnimateTo("gg:tbl-hdr-hov", motion.Bool(cell.Hovered()), motion.Color)
					if hov > 0.01 {
						cell.Background(t.Hover.Alpha(hov))
					}
					if activeSort {
						if curSortAsc {
							cell.Sort(ui.SortAscending)
						} else {
							cell.Sort(ui.SortDescending)
						}
					}
				}
				cell.Children(func() {
					tc := t.MutedText
					if activeSort {
						tc = t.Foreground
					}
					ui.Text(c, col.Title).FontSize(headSize).FontWeight(600).TextColor(tc).
						SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
					if activeSort {
						turn := float32(0)
						if !curSortAsc {
							turn = 180
						}
						angle := cell.AnimateTo("gg:tbl-sort-rot", turn, motion.Toggle)
						ui.Icon(c, sortAscIcon).Size(12, 12).Shrink(0).Rotate(angle).TextColor(t.Progress)
					}
				})
				if col.Sortable && cell.Clicked() {
					nextAsc := true
					if ci == curSortCol {
						nextAsc = !curSortAsc
					}
					curSortCol = ci
					curSortAsc = nextAsc
					if cfg.sortCol != nil {
						*cfg.sortCol = ci
					}
					if cfg.sortAsc != nil {
						*cfg.sortAsc = nextAsc
					}
					sortChanged = true
					if cfg.onSort != nil {
						cfg.onSort(ci, nextAsc)
					}
				}
				headerCells = append(headerCells, cell)

				if cfg.resizable && ci < len(columns)-1 {
					resizer := ui.ButtonBase(c).Width(resizeColW).FillHeight().Shrink(0).
						AlignItems(ui.Center).Justify(ui.Center).
						FocusRing(false).Cursor(ui.CursorResizeColumn).
						Label("Resize " + col.Title)
					resActive := st.resizeCol == ci
					resHov := resizer.AnimateTo("gg:tbl-res-hov", motion.Bool(resActive || resizer.Hovered()), motion.Color)
					resizer.Draw(func(p *ui.Painter, r ui.Rect) {
						lineC := t.Border.Alpha(0.55)
						lineW := max(t.Hairline, 1)
						if resHov > 0.01 {
							lineC = lineC.MixOklab(t.Progress, resHov)
							lineW = 1 + resHov
						}
						p.Fill(ui.Rect{X: r.X + (r.W-lineW)/2, Y: r.Y + 6, W: lineW, H: max(r.H-12, 0)}, lineC, lineW/2)
					})
					resizeHandles = append(resizeHandles, resizer)
				} else {
					resizeHandles = append(resizeHandles, ui.Element{})
				}
			}
		})

		// Body container (scrollable when MaxHeight > 0).
		buildBody := func() {
			if len(visible) == 0 {
				ui.Row(c).FillWidth().Padding(28, padX).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, cfg.emptyText).FontSize(fontSize).TextColor(t.MutedText)
				})
				return
			}

			if reorderEnabled {
				rowElems = make([]ui.Element, len(visible))
				handleElems = make([]ui.Element, len(visible))
			}
			if start > 0 {
				ui.Box(c).FillWidth().Height(float32(start) * rowH).Shrink(0).AccessHidden(true)
			}

			for vi := start; vi < end; vi++ {
				ri := visible[vi]
				row := rows[ri]
				rowKey := rowStateKey(row, ri)
				if row.ID != "" {
					c.Key("gg:tbl-row:" + row.ID)
				}

				isSelected := ri == curSel
				isDragging := st.dragging && st.dragFrom == vi
				isExpanded := row.Expand != nil && st.expanded[rowKey]

				rowWrap := ui.Column(c).FillWidth()
				if virtual {
					rowWrap.Height(rowH).Shrink(0)
				}
				if isDragging {
					rowWrap.ZIndex(2)
					if !c.Preferences().ReduceMotion {
						dy := st.dragCurY - st.dragStartY
						sc := 1 + 0.015*st.dragBloom
						rowWrap.Translate(0, dy).Scale(sc, sc)
					}
					rowWrap.Jump("gg:tbl-shift", 0)
				} else {
					rowWrap.ZIndex(1)
					shiftTarget := float32(0)
					if st.dragging && st.dragFrom >= 0 && st.dragFrom < len(st.rowRects) && st.dragTo >= 0 {
						dragH := st.rowRects[st.dragFrom].H
						if st.dragTo > st.dragFrom && vi > st.dragFrom && vi <= st.dragTo {
							shiftTarget = -dragH
						} else if st.dragTo < st.dragFrom && vi >= st.dragTo && vi < st.dragFrom {
							shiftTarget = dragH
						}
					}
					var shiftY float32
					if justDropped || c.Preferences().ReduceMotion {
						shiftY = rowWrap.Jump("gg:tbl-shift", shiftTarget)
					} else {
						shiftY = rowWrap.AnimateTo("gg:tbl-shift", shiftTarget, reorderSpring)
					}
					if abs32(shiftY) > 0.05 {
						rowWrap.Translate(0, shiftY)
					}
				}

				rowWrap.Children(func() {
					var rowEl ui.Element
					if selectable {
						rowEl = ui.ButtonBase(c).FocusRing(false).DimDisabled(false).AccessSelected(isSelected)
					} else {
						rowEl = ui.Row(c)
					}
					rowEl.Role(ui.RoleRow).FillWidth().MinHeight(rowH).AlignItems(ui.Center).Justify(ui.Start)
					if virtual {
						rowEl.Height(rowH).Clip().RowIndex(vi + 2)
						if st.focusRow == rowKey {
							rowEl.Focus(ui.FocusOptions{PreventScroll: true})
							st.focusRow = ""
						}
					}
					if vi > 0 && !isDragging {
						rowEl.BorderWidth(t.Hairline, 0, 0, 0).BorderColor(t.Border.Alpha(0.65))
					}
					if row.Disabled {
						rowEl.Disabled(true).Opacity(0.5)
					} else if selectable {
						rowEl.Cursor(ui.CursorPointer)
						face.FocusInset(rowEl, t.FocusLine, t.ControlRadius)
					}

					hovMix := rowEl.AnimateTo("gg:tbl-row-hov", motion.Bool(!row.Disabled && selectable && rowEl.Hovered() && !isSelected && !st.dragging), motion.Color)
					switch {
					case isDragging:
						// Keep the dragged row's own face transparent so the
						// tabs-style lifted glass lens overlay frames it cleanly.
						if c.Preferences().ReduceMotion {
							rowEl.Background(t.Popover.Alpha(0.92)).
								Radius(t.ControlRadius).
								BorderWidth(t.Hairline, t.Hairline, t.Hairline, t.Hairline).
								BorderColor(t.Progress.Alpha(0.65))
						}
					case row.Tint.A > 0 && !isSelected:
						tintAlpha := float32(0.10)
						if t.Dark {
							tintAlpha = 0.14
						}
						if hovMix > 0.01 {
							tintAlpha += 0.06 * hovMix
						}
						rowEl.Background(row.Tint.Alpha(tintAlpha))
					case hovMix > 0.01:
						rowEl.Background(t.Hover.Alpha(hovMix))
					case cfg.striped && vi%2 == 1:
						rowEl.Background(t.Muted.Alpha(0.32))
					}

					clickedAuxiliary := false
					rowEl.Children(func() {
						if reorderEnabled {
							rowLabel := ""
							if len(row.Cells) > 0 {
								rowLabel = row.Cells[0]
							}
							cur := ui.CursorGrab
							if isDragging {
								cur = ui.CursorGrabbing
							}
							grip := ui.ButtonBase(c).Width(gripColW).FillHeight().Shrink(0).
								AlignItems(ui.Center).Justify(ui.Center).
								FocusRing(false).Label("Reorder " + rowLabel)
							if row.Disabled {
								grip.Disabled(true)
							} else {
								grip.Cursor(cur)
							}
							gHov := grip.AnimateTo("gg:tbl-grip-hov", motion.Bool(!row.Disabled && (grip.Hovered() || isDragging)), motion.Color)
							grip.Children(func() {
								gc := t.MutedText.Alpha(0.55 + 0.45*gHov)
								if isDragging {
									gc = t.Progress
								}
								ui.Icon(c, gripIcon).Size(14, 14).TextColor(gc)
							})
							if grip.Clicked() {
								clickedAuxiliary = true
							}
							handleElems[vi] = grip
						}

						if hasCheck {
							rowChecked := (*cfg.checked)[ri]
							rowLabel := "row " + strconv.Itoa(ri+1)
							if len(row.Cells) > 0 && row.Cells[0] != "" {
								rowLabel = row.Cells[0]
							}
							ui.Row(c).Width(checkColW).FillHeight().Shrink(0).
								AlignItems(ui.Center).Justify(ui.Center).Children(func() {
								cb := drawCheckbox(c, t, rowChecked, false, row.Disabled, "Select "+rowLabel)
								if !row.Disabled && cb.Clicked() {
									next := !rowChecked
									(*cfg.checked)[ri] = next
									checkedChanged = true
									clickedAuxiliary = true
									if cfg.onCheck != nil {
										cfg.onCheck(ri, next)
									}
								}
							})
						}

						if hasExpand {
							if row.Expand != nil {
								rowLabel := "row " + strconv.Itoa(ri+1)
								if len(row.Cells) > 0 && row.Cells[0] != "" {
									rowLabel = row.Cells[0]
								}
								expBtn := ui.ButtonBase(c).Width(expandColW).FillHeight().Shrink(0).
									AlignItems(ui.Center).Justify(ui.Center).
									FocusRing(false).Cursor(ui.CursorPointer).
									Label("Toggle details for " + rowLabel).Expanded(isExpanded)
								turn := float32(0)
								if isExpanded {
									turn = 90
								}
								angle := expBtn.AnimateTo("gg:tbl-exp-rot", turn, motion.Toggle)
								expBtn.Children(func() {
									ui.Icon(c, chevronIcon).Size(13, 13).Rotate(angle).TextColor(t.MutedText)
								})
								if expBtn.Clicked() {
									next := !isExpanded
									if st.expanded == nil {
										st.expanded = make(map[string]bool)
									}
									if next {
										st.expanded[rowKey] = true
									} else {
										delete(st.expanded, rowKey)
									}
									clickedAuxiliary = true
									if cfg.onExpand != nil {
										cfg.onExpand(ri, next)
									}
								}
							} else {
								ui.Box(c).Width(expandColW).FillHeight().Shrink(0)
							}
						}

						for ci, col := range columns {
							val := ""
							if ci < len(row.Cells) {
								val = row.Cells[ci]
							}
							colW := col.Width
							if ci < len(st.colWidths) && st.colWidths[ci] > 0 {
								colW = st.colWidths[ci]
							}
							cell := ui.Row(c).Padding(6, padX).AlignItems(ui.Center).Role(ui.RoleCell).Label(val)
							applyColumnLayout(cell, col, colW)
							cell.Children(func() {
								if col.Render != nil {
									col.Render(c, ri)
									return
								}
								tc := t.Foreground
								if ci > 0 && !isSelected {
									tc = t.Foreground.Alpha(0.88)
								}
								fw := 400
								if ci == 0 {
									fw = 500
								}
								ui.Text(c, val).FontSize(fontSize).FontWeight(fw).TextColor(tc).
									SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
							})
							if cfg.resizable && ci < len(columns)-1 {
								ui.Box(c).Width(resizeColW).FillHeight().Shrink(0).AccessHidden(true)
							}
						}
					})

					// Keyboard reorder (Alt+Up / Alt+Down) on focused row.
					if reorderEnabled && !row.Disabled {
						if rowEl.Shortcut(ui.Alt, ui.KeyUp) && vi > 0 {
							fromOrig, toOrig := visible[vi], visible[vi-1]
							reordered = true
							reorderFrom, reorderTo = fromOrig, toOrig
							if cfg.onReorder != nil {
								cfg.onReorder(fromOrig, toOrig)
							}
						} else if rowEl.Shortcut(ui.Alt, ui.KeyDown) && vi < len(visible)-1 {
							fromOrig, toOrig := visible[vi], visible[vi+1]
							reordered = true
							reorderFrom, reorderTo = fromOrig, toOrig
							if cfg.onReorder != nil {
								cfg.onReorder(fromOrig, toOrig)
							}
						}
					}

					if !row.Disabled && selectable && !clickedAuxiliary && !st.dragging && rowEl.Clicked() {
						selectRow(ri)
						selVisIdx = vi
					} else if virtual && selectable && !row.Disabled && rowEl.Focused() {
						if next := fixedRowNavigation(rowEl, vi, visible, rows); next >= 0 {
							st.focusRow = rowStateKey(rows[next], next)
							selectRow(next)
							for nvi, nri := range visible {
								if nri == next {
									selVisIdx = nvi
									break
								}
							}
							c.Invalidate()
						}
					}

					if ri == curSel {
						selRowEl = rowEl
						selHovered = !row.Disabled && rowEl.Hovered() && !st.dragging
					}

					if reorderEnabled {
						rowElems[vi] = rowEl
					}

					// Animated expandable detail drawer below the row.
					if row.Expand != nil {
						expAnim := ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}
						if c.Preferences().ReduceMotion {
							expAnim.Duration = 0
						}
						openAnim := rowWrap.AnimateTo("gg:tbl-exp-open", motion.Bool(isExpanded), expAnim)
						if isExpanded || openAnim > 0.005 {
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
							drawer := ui.Column(c).FillWidth().Clip().Opacity(motion.Clamp01(openAnim))
							if fullH := st.expandHeights[rowKey]; fullH > 0 && openAnim < 0.999 {
								drawer.Height(fullH * openAnim)
							}
							drawer.Children(func() {
								inner := ui.Column(c).FillWidth().Padding(10, padX, 12, indent).
									Background(t.Muted.Alpha(0.28)).
									BorderWidth(t.Hairline, 0, 0, 0).BorderColor(t.Border.Alpha(0.45))
								if !c.Preferences().ReduceMotion && openAnim < 0.999 {
									inner.Translate(0, -6*(1-openAnim))
								}
								inner.Children(func() {
									row.Expand(c)
								})
								if expandInners == nil {
									expandInners = make(map[string]ui.Element)
								}
								expandInners[rowKey] = inner
							})
						}
					}
				})
			}
			if end < len(visible) {
				ui.Box(c).FillWidth().Height(float32(len(visible)-end) * rowH).Shrink(0).AccessHidden(true)
			}
		}

		if cfg.maxHeight > 0 {
			bodyEl = ui.Scroll(c).FillWidth().MaxHeight(cfg.maxHeight)
			if cfg.fixedRowHeight > 0 {
				bodyEl.TrackScroll(&st.scroll)
			}
			bodyEl.Children(func() {
				bodyContent = ui.Column(c).FillWidth()
				bodyContent.Children(buildBody)
			})
		} else {
			bodyEl = ui.Column(c).FillWidth()
			bodyContent = bodyEl
			bodyEl.Children(buildBody)
		}
	})

	// Paint the sliding selection highlight behind body rows so switching rows
	// glides smoothly to the newly selected row instead of jumping.
	if selectable && bodyContent.Valid() {
		var targetY, targetH float32
		hasTarget := false
		if !st.dragging && selVisIdx >= 0 {
			if selRowEl.Valid() {
				cb := bodyContent.LayoutBounds()
				rb := selRowEl.LayoutBounds()
				if cb.W > 0 && rb.H > 0 {
					targetY = rb.Y - cb.Y
					targetH = rb.H
					hasTarget = true
				}
			}
			if !hasTarget && virtual {
				targetY = float32(selVisIdx) * rowH
				targetH = rowH
				hasTarget = true
			}
		}

		if hasTarget {
			if !st.selStarted || c.Preferences().ReduceMotion {
				st.selY = bodyContent.Jump("gg:tbl-sel-y", targetY)
				st.selH = bodyContent.Jump("gg:tbl-sel-h", targetH)
				st.selStarted = true
				st.selSlideOK = false
			} else {
				if !st.selSlideOK || targetY != st.selSlideY || targetH != st.selSlideH {
					dist := max(abs32(targetY-st.selY), abs32(targetH-st.selH))
					ms := 200 + 0.45*min(dist, 320)
					st.selSlide = ui.Animation{Spring: ui.SpringOptions{
						Duration: time.Duration(ms * float32(time.Millisecond)),
						Bounce:   0.06,
					}}
					st.selSlideY, st.selSlideH = targetY, targetH
					st.selSlideOK = true
				}
				st.selY = bodyContent.AnimateTo("gg:tbl-sel-y", targetY, st.selSlide)
				st.selH = bodyContent.AnimateTo("gg:tbl-sel-h", targetH, st.selSlide)
			}
		} else if curSel >= 0 && selVisIdx >= 0 && !st.dragging && !st.selStarted {
			c.Invalidate()
		}

		alphaTarget := motion.Bool(hasTarget)
		if c.Preferences().ReduceMotion {
			st.selAlpha = motion.Clamp01(bodyContent.Jump("gg:tbl-sel-a", alphaTarget))
		} else {
			st.selAlpha = motion.Clamp01(bodyContent.AnimateTo("gg:tbl-sel-a", alphaTarget, motion.Color))
		}
		if !hasTarget && st.selAlpha <= 0.004 {
			st.selStarted = false
			st.selSlideOK = false
		}

		if st.selAlpha > 0.004 && st.selH > 0 {
			selY, selH, selAmt := st.selY, st.selH, st.selAlpha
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
			bodyContent.Draw(func(p *ui.Painter, r ui.Rect) {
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

				if p.Preferences().ReduceTransparency {
					face.OpaqueSelection(p, band, radii)
					return
				}

				p.Shadow(band, 0, 0, 1, 3, 0, t.Shade.Alpha(0.22*selAmt))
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
				p.Stroke(band, specTint.Alpha(0.55*selAmt), 0, max(t.Hairline, 1/p.Scale()))
			})
		}
	}

	// Record measured heights of expandable detail panels for smooth height animation.
	for k, inner := range expandInners {
		if h := inner.LayoutBounds().H; h > 0 {
			if st.expandHeights == nil {
				st.expandHeights = make(map[string]float32)
			}
			st.expandHeights[k] = h
		}
	}

	// Track column resize pointer drag.
	if cfg.resizable && len(resizeHandles) == len(columns) {
		trackResize(st, columns, headerCells, resizeHandles, cfg.onResize)
	} else {
		st.resizeCol = -1
	}

	// Track row drag-to-reorder, paint the opened target drop-slot well, and
	// render a tabs-style lifted glass lens overlay over the dragged row.
	if reorderEnabled && len(rowElems) > 0 && bodyEl.Valid() {
		fromV, toV, dropped := trackReorder(st, bodyEl, rowElems, handleElems, rows, visible)
		if dropped && fromV >= 0 && toV >= 0 && fromV < len(visible) && toV < len(visible) && fromV != toV {
			reordered = true
			reorderFrom, reorderTo = visible[fromV], visible[toV]
			st.justDropped = true
			if cfg.onReorder != nil {
				cfg.onReorder(reorderFrom, reorderTo)
			}
		}
		if st.dragging && st.dragTo >= 0 && st.dragTo < len(st.rowRects) && st.dragFrom >= 0 && st.dragFrom < len(st.rowRects) {
			slotRect := st.rowRects[st.dragTo]
			dragH := st.rowRects[st.dragFrom].H
			if st.dragTo > st.dragFrom {
				slotRect.Y = slotRect.Y + slotRect.H - dragH
			}
			slotRect.H = dragH
			bodyEl.Draw(func(p *ui.Painter, r ui.Rect) {
				well := ui.Rect{
					X: r.X + 6,
					Y: r.Y + slotRect.Y + 2,
					W: max(r.W-12, 0),
					H: max(slotRect.H-4, 0),
				}
				rad := corner.Uniform(t.ControlRadius)
				corner.Fill(p, well, rad, t.Progress.Alpha(0.08*max(st.dragBloom, 0.4)))
				corner.Stroke(p, well, rad, max(t.Hairline, 1), t.Progress.Alpha(0.32*max(st.dragBloom, 0.4)))
			})
			if !c.Preferences().ReduceMotion && st.dragBloom > 0.004 {
				paintDraggedLens(c, bodyEl, t, cfg, st)
			}
		}
	} else {
		st.dragFrom, st.dragTo, st.dragging = -1, -1, false
		if len(st.rowRects) > 0 {
			clear(st.rowRects)
			st.rowRects = nil
		}
	}

	return Table{
		Element:         el,
		selectedChanged: selectedChanged,
		sortChanged:     sortChanged,
		checkedChanged:  checkedChanged,
		reordered:       reordered,
		reorderFrom:     reorderFrom,
		reorderTo:       reorderTo,
	}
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

func drawCheckbox(c *ui.Context, t theme.Theme, checked, indeterminate, disabled bool, label string) ui.Element {
	cb := ui.ButtonBase(c).Size(16, 16).Radius(4.5).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		FocusRing(false).Role(ui.RoleCheckBox).Label(label).Checked(checked)
	if disabled {
		cb.Disabled(true).Opacity(0.45)
	} else {
		cb.Cursor(ui.CursorPointer)
		face.FocusInset(cb, t.FocusLine, 4.5)
	}
	active := checked || indeterminate
	fillMix := cb.AnimateTo("gg:tbl-cb", motion.Bool(active), motion.Color)
	cb.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := t.Control.MixOklab(t.Progress, fillMix)
		border := t.Border.MixOklab(t.Progress, fillMix)
		face.Draw(p, r, 4.5, t.Hairline, bg, border, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
		if indeterminate && !checked {
			p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + r.H/2 - 0.9, W: r.W - 8, H: 1.8}, t.PrimaryText, 1)
		} else if checked {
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

func trackResize(st *tableState, columns []Column, headerCells, handles []ui.Element, onResize func(int, float32)) {
	if st.resizeCol < 0 {
		for ci, h := range handles {
			if !h.Valid() {
				continue
			}
			if btn, held := h.PressedButton(); held && btn == 0 {
				st.resizeCol = ci
				px, py, _ := h.PointerPosition()
				winX, _ := h.LocalToWindow(px, py)
				st.resizeStartX = winX
				startW := columns[ci].Width
				if ci < len(st.colWidths) && st.colWidths[ci] > 0 {
					startW = st.colWidths[ci]
				}
				if startW <= 0 && ci < len(headerCells) {
					startW = headerCells[ci].LayoutBounds().W
				}
				if startW <= 0 {
					startW = 120
				}
				st.resizeStartW = startW
				break
			}
		}
		return
	}

	ci := st.resizeCol
	if ci >= len(handles) || !handles[ci].Valid() || handles[ci].PressCanceled() {
		st.resizeCol = -1
		return
	}
	h := handles[ci]
	_, held := h.PressedButton()
	px, py, _ := h.PointerPosition()
	curX, _ := h.LocalToWindow(px, py)
	minW := columns[ci].MinWidth
	if minW <= 0 {
		minW = defaultMin
	}
	nextW := max(minW, st.resizeStartW+(curX-st.resizeStartX))
	if ci < len(st.colWidths) && st.colWidths[ci] != nextW {
		st.colWidths[ci] = nextW
		if onResize != nil {
			onResize(ci, nextW)
		}
	}
	if !held {
		st.resizeCol = -1
	}
}

func trackReorder(st *tableState, body ui.Element, rowElems, handleElems []ui.Element, rows []Row, visible []int) (from, to int, dropped bool) {
	bodyB := body.LayoutBounds()
	// Freeze stationary row slot rects while dragging so the translated row's
	// own transform never perturbs drop-target geometry.
	if !st.dragging && bodyB.W > 0 && bodyB.H > 0 {
		if cap(st.rowRects) < len(rowElems) {
			st.rowRects = make([]ui.Rect, len(rowElems))
		} else {
			st.rowRects = st.rowRects[:len(rowElems)]
		}
		for i, re := range rowElems {
			rb := re.LayoutBounds()
			st.rowRects[i] = ui.Rect{X: rb.X - bodyB.X, Y: rb.Y - bodyB.Y, W: rb.W, H: rb.H}
		}
	}

	if st.dragFrom < 0 {
		for vi, h := range handleElems {
			if !h.Valid() || rows[visible[vi]].Disabled {
				continue
			}
			if btn, held := h.PressedButton(); held && btn == 0 {
				px, py, _ := h.PointerPosition()
				_, winY := h.LocalToWindow(px, py)
				st.dragFrom = vi
				st.dragTo = vi
				st.dragStartY = winY
				st.dragCurY = winY
				st.dragging = false
				break
			}
		}
		return -1, -1, false
	}

	if st.dragFrom >= len(handleElems) || !handleElems[st.dragFrom].Valid() || handleElems[st.dragFrom].PressCanceled() {
		st.dragFrom, st.dragTo, st.dragging = -1, -1, false
		return -1, -1, false
	}

	h := handleElems[st.dragFrom]
	_, held := h.PressedButton()
	px, py, _ := h.PointerPosition()
	// Convert pointer position to window coordinates via LocalToWindow so the
	// dragged row's Translate(0, dy) does not create a frame-to-frame feedback
	// loop (flickering/jumping).
	_, winY := h.LocalToWindow(px, py)
	st.dragCurY = winY

	if !st.dragging && abs32(st.dragCurY-st.dragStartY) > 4 {
		st.dragging = true
	}

	if st.dragging && len(st.rowRects) == len(visible) && bodyB.H > 0 {
		_, bodyWinY := body.LocalToWindow(0, 0)
		localY := st.dragCurY - bodyWinY
		best := st.dragFrom
		bestDist := float32(1e9)
		for i, rr := range st.rowRects {
			if rows[visible[i]].Disabled {
				continue
			}
			d := abs32(localY - (rr.Y + rr.H/2))
			if d < bestDist {
				bestDist = d
				best = i
			}
		}
		st.dragTo = best
	}

	if !held {
		fromV, toV, wasDragging := st.dragFrom, st.dragTo, st.dragging
		st.dragFrom, st.dragTo, st.dragging = -1, -1, false
		if wasDragging && fromV != toV {
			return fromV, toV, true
		}
	}
	return -1, -1, false
}

func paintDraggedLens(c *ui.Context, body ui.Element, t theme.Theme, cfg config, st *tableState) {
	if st.dragFrom < 0 || st.dragFrom >= len(st.rowRects) {
		return
	}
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
	base := st.rowRects[st.dragFrom]
	bloom := st.dragBloom
	growX := float32(8) * bloom
	growY := float32(4) * bloom
	dy := st.dragCurY - st.dragStartY

	box := ui.Rect{
		X: wx0 + base.X*sx - growX*sx,
		Y: wy0 + base.Y*sy + dy - growY*sy,
		W: (base.W + 2*growX) * sx,
		H: (base.H + 2*growY) * sy,
	}
	rad := min(t.ControlRadius+4*bloom, box.H/2)
	radii := corner.Uniform(rad)
	lm := liquid.LiftedLens(materialFor(cfg), bloom)

	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Left(0).Top(0).Fill().PassThrough().Draw(func(p *ui.Painter, _ ui.Rect) {
			p.Shadow(box, rad, 0, 8*bloom, 24*bloom, -4, t.Shade.Alpha(0.36*bloom))
			if cfg.skin != skinSolid && p.Accelerated() {
				lm.PaintMaterial(p, box, radii)
				return
			}
			// High-transparency glass overlay for Solid skin or software fallback
			// so the dragged row's text stays crisp and legible.
			if p.Preferences().ReduceTransparency {
				face.DrawRadii(p, box, radii, t.Hairline, t.Control.Alpha(0.24*bloom), t.Progress.Alpha(0.65*bloom),
					[]face.Line{{Y: t.Hairline, C: t.Rim.Alpha(bloom)}}, 1)
				return
			}
			corner.Fill(p, box, radii, t.Control.Alpha(0.16*bloom))
			corner.Stroke(p, box, radii, max(t.Hairline, 1), t.Rim.Alpha(0.75*bloom))
		})
	})
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func applyColumnLayout(el ui.Element, col Column, width float32) {
	if width > 0 {
		el.Width(width).Shrink(0)
	} else {
		el.Grow(1).Shrink(1).MinWidth(0)
	}
	switch col.Align {
	case ui.Center:
		el.Justify(ui.Center)
	case ui.End:
		el.Justify(ui.End)
	default:
		el.Justify(ui.Start)
	}
}

func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
