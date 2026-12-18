// Package listbox draws a high-density, multi-column selectable grid for
// large item collections — such as proxy nodes, regions, presets, or devices —
// in mygo's native UI.
//
//	listbox.New(c, &app.selected, items,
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
	ID        string                             // optional stable identity across filters and reorders
	Section   string                             // optional section header title; consecutive items with the same Section are grouped together
	Label     string                             // primary single-line label (ellipsized when narrow)
	Icon      *ui.SVG                            // optional leading vector icon
	RawIcon   bool                               // draw Icon in its own SVG colors (e.g. country flags) via ui.Image
	IconColor ui.Color                           // optional tint for Icon when RawIcon is false
	Badge     string                             // optional short leading text/emoji when Icon is nil (e.g. "SG")
	Meta      string                             // optional right-aligned metric/value (e.g. "366 ms")
	MetaColor ui.Color                           // optional color for Meta; zero uses theme MutedText
	Leading   func(c *ui.Context)                // optional custom leading content (overrides Icon and Badge)
	Trailing  func(c *ui.Context)                // optional custom trailing content rendered after Meta (e.g. badge, dot, action button)
	Render    func(c *ui.Context, selected bool) // optional custom cell body renderer (keeps grid, highlight, press physics, and keyboard nav)
	Tooltip   string                             // optional hover tooltip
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
func Filter(query string) Option {
	return optionFunc(func(cfg *config) { cfg.filter = query })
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
func SectionHeader(fn func(c *ui.Context, title string, count int)) Option {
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
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Accent is an alias for Tint matching the goglass option vocabulary.
func Accent(color ui.Color) Option {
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
	size      Size
	columns   int
	minColW   float32
	rowH      float32
	maxHeight float32
	scroll    *ui.ScrollState
	filter    string
	emptyText      string
	checkmark      bool
	highlight      bool
	stickyHeaders  bool
	sectionHeader       func(*ui.Context, string, int)
	sectionHeaderH      float32
	sectionHeaderOffset float32
	pill                bool
	frameless bool
	tint      ui.Color
	animated  bool
	onSelect  func(int)
	name      string
	skin      skin
	face      ui.Material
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
	changed bool
}

// Changed reports whether the selected index changed during this frame.
func (l Listbox) Changed() bool { return l.changed }

type listboxState struct {
	lastWidth float32
	cols      int
	scroll    ui.ScrollState
	seenIDs   map[string]struct{}
}

const overscanRows = 3

// New builds a compact multi-column selectable grid bound to selected.
// selected may be nil (treated as no selection; OnSelect still fires on click).
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Listbox {
	cfg := config{
		size:          MD,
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

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	if cfg.minColW > 0 {
		m.minColW = cfg.minColW
	}
	if cfg.rowH > 0 {
		m.rowH = cfg.rowH
	}

	accent := cfg.tint
	if accent.A == 0 {
		accent = t.Progress
	}

	outerRadius := t.Radius * 1.2
	itemRadius := m.radius
	if cfg.pill {
		itemRadius = m.rowH / 2
	} else if !cfg.frameless {
		itemRadius = max(4, min(m.radius, outerRadius-m.framePad/2))
	}

	root := ui.Column(c).FillWidth().TextColor(t.Foreground).Role(ui.RoleListBox).Label(cfg.name)
	if !root.Valid() {
		return Listbox{Element: root}
	}

	bleedVertical := !cfg.frameless && cfg.maxHeight > 0 && cfg.sectionHeaderOffset > 0
	if !cfg.frameless {
		root.Radius(outerRadius).Clip()
		if bleedVertical {
			root.Padding(0, m.framePad)
		} else {
			root.Padding(m.framePad)
		}
		applyFrame(c, root, cfg, t, outerRadius)
	}

	st := ui.Local(root, "gg:listbox-state", func() listboxState {
		return listboxState{cols: 1}
	})
	if st == nil {
		st = &listboxState{cols: 1}
	}

	// Clean up per-instance state when items are cleared.
	if len(items) == 0 {
		st.seenIDs = nil
		st.scroll.Y = 0
	} else {
		pruneSeenIDs(st, items)
	}

	// Resolve responsive column count (LayoutBounds -> lastWidth -> viewport).
	availW := root.LayoutBounds().W
	if availW <= 0 {
		availW = st.lastWidth
	}
	if availW <= 0 {
		availW, _ = c.Size()
	}
	innerW := availW
	if !cfg.frameless {
		innerW = max(0, availW-2*m.framePad)
	}
	cols := resolveColumns(cfg.columns, innerW, m.minColW, m.colGap)
	st.cols = cols

	if cfg.columns <= 0 {
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.W == st.lastWidth {
				return
			}
			nextInner := r.W
			if !cfg.frameless {
				nextInner = max(0, r.W-2*m.framePad)
			}
			nextCols := resolveColumns(cfg.columns, nextInner, m.minColW, m.colGap)
			st.lastWidth = r.W
			if nextCols != st.cols {
				st.cols = nextCols
				c.Invalidate()
			}
		})
	}

	// Filter items while preserving original indices.
	query := strings.ToLower(strings.TrimSpace(cfg.filter))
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

	curSel := -1
	if selected != nil {
		curSel = *selected
	}

	changed := false
	selectIndex := func(orig int) {
		if orig < 0 || orig >= len(items) || items[orig].Disabled {
			return
		}
		if selected != nil {
			if *selected != orig {
				*selected = orig
				curSel = orig
				changed = true
			}
		} else {
			changed = true
		}
		if cfg.onSelect != nil {
			cfg.onSelect(orig)
		}
	}

	reduceMotion := c.Preferences().ReduceMotion || !cfg.animated
	reduceTrans := c.Preferences().ReduceTransparency

	buildCell := func(vi, orig int) {
		item := items[orig]
		isSelected := orig == curSel

		if item.ID != "" {
			c.Key("gg:lb:" + item.ID)
		} else {
			c.Key("gg:lb-idx:" + strconv.Itoa(orig))
		}

		cellPadX := m.padX
		if !cfg.highlight && item.Render != nil {
			cellPadX = 0
		}

		cell := ui.ButtonBase(c).
			FocusRing(false).
			DimDisabled(false).
			Grow(1).
			Shrink(1).
			MinWidth(0).
			Height(m.rowH).
			Padding(0, cellPadX).
			Radius(itemRadius).
			AlignItems(ui.Center).
			Gap(m.gap).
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
			cell.Disabled(true).Opacity(0.5).ZIndex(1)
		} else {
			cell.Cursor(ui.CursorPointer)
			face.FocusInset(cell, t.FocusLine, itemRadius)
		}

		btn, held := cell.PressedButton()
		pressed := !item.Disabled && held && btn == 0
		if pressed {
			cell.ZIndex(2)
		} else {
			cell.ZIndex(1)
		}

		var hovAmt, selAmt float32
		if cfg.highlight {
			hovTarget := motion.Bool(!item.Disabled && cell.Hovered())
			if cfg.animated {
				hovAmt = motion.Clamp01(cell.AnimateTo("gg:lb-hov", hovTarget, motion.Color))
			} else {
				hovAmt = cell.Jump("gg:lb-hov", hovTarget)
			}
		}
		if cfg.highlight || (item.Render == nil && cfg.checkmark) {
			selTarget := motion.Bool(isSelected)
			if cfg.animated {
				selAmt = motion.Clamp01(cell.AnimateTo("gg:lb-sel", selTarget, motion.Color))
			} else {
				selAmt = cell.Jump("gg:lb-sel", selTarget)
			}
		}

		gs, gx, gy := float32(0), float32(0), float32(0)
		if cfg.highlight && cfg.animated && !item.Disabled {
			gs, gx, gy = glow.Apply(cell, pressed)
		}

		// Noise-free at rest: unselected cells draw nothing unless hovered or selected.
		if cfg.highlight && (selAmt > 0.004 || hovAmt > 0.004 || gs > 0.004) {
			cell.Draw(func(p *ui.Painter, r ui.Rect) {
				drawCellSurface(p, r, itemRadius, t, accent, selAmt, hovAmt, reduceTrans)
				if gs > 0.004 {
					glow.Draw(p, r, itemRadius, r.X+gx, r.Y+gy, gs, t.Dark)
				}
			})
		}

		cell.Children(func() {
			if item.Render != nil {
				item.Render(c, isSelected)
				return
			}

			if cfg.checkmark {
				drawCheckSlot(c, m.checkSize, selAmt, accent)
			}

			if item.Leading != nil {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					item.Leading(c)
				})
			} else if item.Icon != nil {
				if item.RawIcon {
					ui.Image(c, item.Icon).Size(m.iconSize, m.iconSize).Shrink(0).Role(ui.RoleNone)
				} else {
					ic := item.IconColor
					if ic.A == 0 {
						if isSelected {
							ic = accent
						} else {
							ic = t.Foreground.Alpha(0.85)
						}
					}
					ui.Icon(c, item.Icon).Size(m.iconSize, m.iconSize).TextColor(ic).Shrink(0)
				}
			} else if item.Badge != "" {
				ui.Text(c, item.Badge).FontSize(m.badgeSize).Shrink(0).Role(ui.RoleNone)
			}

			labelWeight := 400
			labelColor := t.Foreground
			if isSelected {
				labelWeight = 600
			} else if !item.Disabled {
				labelColor = t.Foreground.Alpha(0.92)
			}
			ui.Text(c, item.Label).
				FontSize(m.fontSize).
				FontWeight(labelWeight).
				TextColor(labelColor).
				SingleLine().
				Ellipsis("…").
				Grow(1).
				Shrink(1).
				MinWidth(0)

			if item.Meta != "" {
				mc := item.MetaColor
				if mc.A == 0 {
					if isSelected {
						mc = accent.MixOklab(t.Foreground, 0.35)
					} else {
						mc = t.MutedText
					}
				}
				ui.Text(c, item.Meta).
					FontSize(m.metaSize).
					FontWeight(500).
					TextColor(mc).
					SingleLine().
					Shrink(0)
			}

			if item.Trailing != nil {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					item.Trailing(c)
				})
			}
		})

		if !item.Disabled && !reduceMotion {
			follow.Apply(c, cell, cell, follow.Options{})
		}

		// Click and 2D keyboard arrow navigation.
		if !item.Disabled {
			if cell.Clicked() {
				selectIndex(orig)
			} else if next, ok := navTarget(cell, vi, cols, visibleCount, originalIndex, items); ok {
				selectIndex(next)
			}
		}
	}

	buildGrid := func(startRow, endRow, totalRows int, rowStride float32) {
		if visibleCount == 0 {
			ui.Row(c).FillWidth().Padding(24, m.padX).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, cfg.emptyText).FontSize(m.fontSize).TextColor(t.MutedText)
			})
			return
		}

		if startRow > 0 {
			ui.Box(c).FillWidth().Height(float32(startRow) * rowStride).Role(ui.RoleNone)
		}

		for rowIdx := startRow; rowIdx < endRow; rowIdx++ {
			rowStart := rowIdx * cols
			rowEnd := min(rowStart+cols, visibleCount)

			rowEl := ui.Row(c).FillWidth().Gap(m.colGap).AlignItems(ui.Center)
			if rowIdx < endRow-1 {
				rowEl.Margin(0, 0, m.rowGap, 0)
			}

			rowEl.Children(func() {
				for colIdx := 0; colIdx < cols; colIdx++ {
					vi := rowStart + colIdx
					if vi >= rowEnd {
						// Invisible filler keeps partial final rows aligned to the grid.
						ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Height(m.rowH).Role(ui.RoleNone)
						continue
					}
					buildCell(vi, originalIndex(vi))
				}
			})
		}

		if tail := totalRows - endRow; tail > 0 {
			tailH := float32(tail)*rowStride - m.rowGap
			if tailH > 0 {
				ui.Box(c).FillWidth().Height(tailH).Role(ui.RoleNone)
			}
		}
	}

	totalRows := (visibleCount + cols - 1) / cols
	rowStride := m.rowH + m.rowGap

	// Detect whether any visible item defines a Section header.
	hasSections := false
	for vi := 0; vi < visibleCount; vi++ {
		if items[originalIndex(vi)].Section != "" {
			hasSections = true
			break
		}
	}

	buildSections := func(scrollY, viewH float32, virtualize bool) {
		if visibleCount == 0 {
			ui.Row(c).FillWidth().Padding(24, m.padX).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, cfg.emptyText).FontSize(m.fontSize).TextColor(t.MutedText)
			})
			return
		}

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

		winTop := float32(0)
		winBot := curY
		if virtualize {
			contentScrollY := max(0, scrollY-cfg.sectionHeaderOffset)
			overscanPx := float32(overscanForRow(rowStride)) * rowStride
			winTop = max(0, contentScrollY-overscanPx)
			winBot = contentScrollY + viewH + overscanPx
		}

		var leadH float32
		firstVisible := 0
		for firstVisible < len(sections) && sections[firstVisible].y0+sections[firstVisible].height <= winTop {
			leadH += sections[firstVisible].height
			if firstVisible < len(sections)-1 {
				leadH += secGap
			}
			firstVisible++
		}
		if leadH > 0 {
			ui.Box(c).FillWidth().Height(leadH).Role(ui.RoleNone)
		}

		hdrRadius := min(itemRadius, 8)
		hdrPadX := float32(10)
		if cfg.pill {
			hdrRadius = secHeaderH / 2
			hdrPadX = 14
		}
		secIdx := firstVisible
		for ; secIdx < len(sections) && sections[secIdx].y0 < winBot; secIdx++ {
			sec := sections[secIdx]
			c.Key("gg:lb-sec:" + strconv.Itoa(secIdx) + ":" + sec.title)

			secCol := ui.Column(c).FillWidth()
			if secIdx < len(sections)-1 {
				secCol.Margin(0, 0, secGap, 0)
			}

			secCol.Children(func() {
				if sec.title != "" {
					hdr := ui.Row(c).
						FillWidth().
						Height(secHeaderH).
						Padding(0, hdrPadX).
						Radius(hdrRadius).
						Clip().
						AlignItems(ui.Center).
						Gap(8).
						Margin(0, 0, secHeaderGap, 0).
						Role(ui.RoleHeading).
						Label(sec.title)
					if cfg.stickyHeaders {
						hdr.Sticky().Top(cfg.sectionHeaderOffset).ZIndex(4)
					} else {
						hdr.ZIndex(2)
					}
					if cfg.sectionHeader != nil {
						hdr.Children(func() {
							cfg.sectionHeader(c, sec.title, len(sec.origIdxs))
						})
					} else {
						applyHeaderSurface(c, hdr, cfg, t, hdrRadius)
						hdr.Children(func() {
							ui.Text(c, sec.title).
								FontSize(m.fontSize).
								FontWeight(600).
								TextColor(t.Foreground).
								SingleLine().
								Ellipsis("…").
								Grow(1).
								Shrink(1).
								MinWidth(0)
							ui.Text(c, strconv.Itoa(len(sec.origIdxs))).
								FontSize(m.metaSize).
								FontWeight(500).
								TextColor(t.MutedText).
								SingleLine().
								Shrink(0)
						})
					}
				}

				if sec.rows == 0 {
					return
				}

				rStart, rEnd := 0, sec.rows
				if virtualize {
					bodyY0 := sec.y0 + sec.headerBlockH
					relTop := max(0, winTop-bodyY0)
					relBot := winBot - bodyY0
					if relBot <= 0 {
						ui.Box(c).FillWidth().Height(sec.bodyH).Role(ui.RoleNone)
						return
					}
					rStart = max(0, int(relTop/rowStride))
					rEnd = min(sec.rows, int(relBot/rowStride)+1)
					if rStart >= rEnd {
						ui.Box(c).FillWidth().Height(sec.bodyH).Role(ui.RoleNone)
						return
					}
				}

				if rStart > 0 {
					ui.Box(c).FillWidth().Height(float32(rStart) * rowStride).Role(ui.RoleNone)
				}

				for rowIdx := rStart; rowIdx < rEnd; rowIdx++ {
					rowStart := rowIdx * cols
					rowEnd := min(rowStart+cols, len(sec.origIdxs))

					rowEl := ui.Row(c).FillWidth().Gap(m.colGap).AlignItems(ui.Center)
					if rowIdx < sec.rows-1 {
						rowEl.Margin(0, 0, m.rowGap, 0)
					}

					rowEl.Children(func() {
						for colIdx := 0; colIdx < cols; colIdx++ {
							li := rowStart + colIdx
							if li >= rowEnd {
								ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Height(m.rowH).Role(ui.RoleNone)
								continue
							}
							buildCell(sec.visStart+li, sec.origIdxs[li])
						}
					})
				}

				if tailRows := sec.rows - rEnd; tailRows > 0 {
					tailH := float32(tailRows)*rowStride - m.rowGap
					if tailH > 0 {
						ui.Box(c).FillWidth().Height(tailH).Role(ui.RoleNone)
					}
				}
			})
		}

		if secIdx < len(sections) {
			var tailH float32
			for i := secIdx; i < len(sections); i++ {
				tailH += sections[i].height
				if i < len(sections)-1 {
					tailH += secGap
				}
			}
			if tailH > 0 {
				ui.Box(c).FillWidth().Height(tailH).Role(ui.RoleNone)
			}
		}
	}

	root.Children(func() {
		if cfg.maxHeight > 0 && visibleCount > 0 {
			scrollState := cfg.scroll
			if scrollState == nil {
				scrollState = &st.scroll
			}
			viewH := cfg.maxHeight
			if !cfg.frameless && !bleedVertical {
				viewH = max(m.rowH, cfg.maxHeight-2*m.framePad)
			}

			ui.Scroll(c).
				FillWidth().
				MaxHeight(viewH).
				ScrollbarAxes(false, true).
				TrackScroll(scrollState).
				Children(func() {
					content := ui.Column(c).FillWidth()
					if hasSections && cfg.sectionHeaderOffset > 0 {
						content.Padding(cfg.sectionHeaderOffset, 0)
					}
					content.Children(func() {
						if hasSections {
							buildSections(scrollState.Y, viewH, true)
						} else {
							startRow, endRow := visibleRowWindow(scrollState.Y, viewH, rowStride, totalRows)
							buildGrid(startRow, endRow, totalRows, rowStride)
						}
					})
				})
		} else if hasSections {
			buildSections(0, 0, false)
		} else {
			buildGrid(0, totalRows, totalRows, rowStride)
		}
	})

	return Listbox{Element: root, changed: changed}
}

func applyHeaderSurface(c *ui.Context, hdr ui.Element, cfg config, t theme.Theme, radius float32) {
	var mat ui.Material
	if !c.Preferences().ReduceTransparency {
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
		hdr.Material(mat)
		return
	}
	if !c.Preferences().ReduceTransparency {
		face.ApplyPane(c, hdr, t.Blur, t.Panel)
	} else {
		hdr.Background(face.FlatFill(c, t.Panel))
	}
	hdr.Draw(func(p *ui.Painter, r ui.Rect) {
		face.Draw(p, r, radius, t.Hairline, ui.Transparent, t.Border, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, 1)
	})
}

func applyFrame(c *ui.Context, root ui.Element, cfg config, t theme.Theme, radius float32) {
	var mat ui.Material
	if !c.Preferences().ReduceTransparency {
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
		root.Material(mat)
		return
	}
	face.ApplyPane(c, root, t.Blur, t.Panel)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		face.Draw(p, r, radius, t.Hairline, ui.Transparent, t.Border, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, 1)
	})
}

func drawCellSurface(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, accent ui.Color, selAmt, hovAmt float32, reduceTrans bool) {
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

func drawCheckSlot(c *ui.Context, size, selAmt float32, accent ui.Color) {
	slot := ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleNone)
	if selAmt <= 0.004 {
		return
	}
	slot.Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		x0, y0 := r.X+r.W*0.16, r.Y+r.H*0.54
		x1, y1 := r.X+r.W*0.42, r.Y+r.H*0.78
		x2, y2 := r.X+r.W*0.84, r.Y+r.H*0.24
		path.MoveTo(x0, y0)
		path.LineTo(x1, y1)
		path.LineTo(x2, y2)
		p.StrokePath(&path, 1.8, accent.Alpha(selAmt))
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

func navTarget(cell ui.Element, vi, cols, visibleCount int, originalIndex func(int) int, items []Item) (int, bool) {
	step := 0
	switch {
	case cell.Shortcut(0, ui.KeyRight):
		step = 1
	case cell.Shortcut(0, ui.KeyLeft):
		step = -1
	case cell.Shortcut(0, ui.KeyDown):
		step = cols
	case cell.Shortcut(0, ui.KeyUp):
		step = -cols
	default:
		return -1, false
	}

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
