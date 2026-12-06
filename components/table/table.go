// Package table draws Solid Glass's data table — a glass card with column
// headers, optional sorting, row hover & selection, striped/compact modes, and
// an empty fallback — for mygo's native UI.
//
//	table.New(c, cols, rows,
//		table.Selected(&app.row),
//		table.SortBy(&app.sortCol, &app.sortAsc),
//		table.Striped(true),
//	)
package table

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Column describes one column of a data table.
type Column struct {
	Title    string
	Width    float32  // fixed width in DIPs; 0 grows to share remaining space
	Align    ui.Align // ui.Start (default), ui.Center, ui.End
	Sortable bool
}

// Row is one data row in the table.
type Row struct {
	Cells    []string
	Disabled bool
}

// Option configures a table before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Selected binds the selected row index (-1 for no selection).
func Selected(index *int) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// SortBy binds the active sort column index (-1 for unsorted) and ascending
// direction flag. Clicking a sortable column header toggles the direction or
// activates that column.
func SortBy(col *int, asc *bool) Option {
	return optionFunc(func(cfg *config) { cfg.sortCol, cfg.sortAsc = col, asc })
}

// Striped tints alternating body rows with a subtle fill.
func Striped(striped bool) Option {
	return optionFunc(func(cfg *config) { cfg.striped = striped })
}

// Small uses compact row height and tighter cell padding.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// EmptyText sets the fallback message shown when rows is empty ("No data" by
// default).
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
	selected  *int
	sortCol   *int
	sortAsc   *bool
	striped   bool
	small     bool
	emptyText string
	onSelect  func(int)
	onSort    func(int, bool)
	skin      skin
	face      ui.Material
}

// Table is a built data table element.
type Table struct {
	ui.Element
	selectedChanged bool
	sortChanged     bool
}

// SelectedChanged reports whether the selected row changed in this frame.
func (t Table) SelectedChanged() bool { return t.selectedChanged }

// SortChanged reports whether the sort column or direction changed in this
// frame.
func (t Table) SortChanged() bool { return t.sortChanged }

var sortAscIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m18 15-6-6-6 6"/></svg>`))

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

	selectedChanged := false
	sortChanged := false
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

	el.Children(func() {
		// Header row
		ui.Row(c).FillWidth().Height(headH).AlignItems(ui.Center).Role(ui.RoleRow).
			Background(t.Muted.Alpha(0.55)).
			BorderWidth(0, 0, t.Hairline, 0).BorderColor(t.Border).Children(func() {
			for ci, col := range columns {
				activeSort := col.Sortable && ci == curSortCol
				var cell ui.Element
				if col.Sortable {
					cell = ui.ButtonBase(c).FocusRing(false).Cursor(ui.CursorPointer).Label("Sort by " + col.Title)
				} else {
					cell = ui.Row(c).Label(col.Title)
				}
				cell.Role(ui.RoleColumnHeader).FillHeight().Padding(0, padX).Gap(4).AlignItems(ui.Center)
				applyColumnLayout(cell, col)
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
			}
		})

		// Empty state
		if len(rows) == 0 {
			ui.Row(c).FillWidth().Padding(28, padX).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, cfg.emptyText).FontSize(fontSize).TextColor(t.MutedText)
			})
			return
		}

		// Data rows
		selectable := cfg.selected != nil || cfg.onSelect != nil
		for ri, row := range rows {
			isSelected := ri == curSel
			var rowEl ui.Element
			if selectable {
				rowEl = ui.ButtonBase(c).FocusRing(false).DimDisabled(false).AccessSelected(isSelected)
			} else {
				rowEl = ui.Row(c)
			}
			rowEl.Role(ui.RoleRow).FillWidth().MinHeight(rowH).AlignItems(ui.Center)
			if ri > 0 {
				rowEl.BorderWidth(t.Hairline, 0, 0, 0).BorderColor(t.Border.Alpha(0.65))
			}
			if row.Disabled {
				rowEl.Disabled(true).Opacity(0.5)
			} else if selectable {
				rowEl.Cursor(ui.CursorPointer)
				face.FocusInset(rowEl, t.FocusLine, t.ControlRadius)
			}

			selMix := rowEl.AnimateTo("gg:tbl-row-sel", motion.Bool(isSelected), motion.Color)
			hovMix := rowEl.AnimateTo("gg:tbl-row-hov", motion.Bool(!row.Disabled && selectable && rowEl.Hovered() && !isSelected), motion.Color)
			if selMix > 0.01 {
				rowEl.Background(t.Accent.Alpha(0.14 * selMix))
			} else if hovMix > 0.01 {
				rowEl.Background(t.Hover.Alpha(hovMix))
			} else if cfg.striped && ri%2 == 1 {
				rowEl.Background(t.Muted.Alpha(0.32))
			}

			rowEl.Children(func() {
				for ci, col := range columns {
					val := ""
					if ci < len(row.Cells) {
						val = row.Cells[ci]
					}
					cell := ui.Row(c).Padding(6, padX).AlignItems(ui.Center).Role(ui.RoleCell).Label(val)
					applyColumnLayout(cell, col)
					cell.Children(func() {
						tc := t.Foreground
						if ci > 0 && !isSelected {
							tc = t.Foreground.Alpha(0.88)
						}
						fw := 400
						if ci == 0 {
							fw = 500
						}
						ui.Text(c, val).FontSize(fontSize).FontWeight(fw).TextColor(tc)
					})
				}
			})

			if !row.Disabled && selectable && rowEl.Clicked() {
				if cfg.selected != nil {
					if *cfg.selected != ri {
						*cfg.selected = ri
						curSel = ri
						selectedChanged = true
					}
				} else {
					selectedChanged = true
				}
				if cfg.onSelect != nil {
					cfg.onSelect(ri)
				}
			}
		}
	})

	return Table{
		Element:         el,
		selectedChanged: selectedChanged,
		sortChanged:     sortChanged,
	}
}

func applyColumnLayout(el ui.Element, col Column) {
	if col.Width > 0 {
		el.Width(col.Width).Shrink(0)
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
