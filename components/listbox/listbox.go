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
// low at high density. Liquid and Lens use a flat selection with a leading
// checkmark. SelectionHighlight(Glass) opts into a glass cell.
//
// Columns adapt automatically to the available width (controlled by
// MinColumnWidth) or can be pinned with Columns. When MaxHeight is positive,
// the list scrolls vertically and virtualizes off-screen rows so collections
// with hundreds of entries remain fast.
package listbox

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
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
	IconSpec  icon.Spec           // optional unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon); overrides Icon
	RawIcon   bool                // draw Icon in its own SVG colors (e.g. country flags) via ui.Image
	IconColor sty.Color           // optional tint for Icon when RawIcon is false
	Badge     string              // optional short leading text/emoji when Icon is nil (e.g. "SG")
	Meta      string              // optional right-aligned metric/value (e.g. "366 ms")
	MetaColor sty.Color           // optional color for Meta; zero uses theme MutedText
	Leading   func()              // optional custom leading content (overrides Icon and Badge)
	Trailing  func()              // optional custom trailing content rendered after Meta (e.g. badge, dot, action button)
	Render    func(selected bool) // optional custom cell body renderer (keeps grid, highlight, press physics, and keyboard nav)
	// RenderReactive binds selection without rebuilding the cell. With a stable
	// nonempty ID, an unchanged visible cell can also survive Items updates.
	// Bind changing data inside the renderer, or change ID to replace the renderer.
	RenderReactive func(selected func() bool)
	Tooltip        string // optional hover tooltip
	Disabled       bool
}

// Option configures a listbox before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Columns pins the number of columns in the grid. A non-positive value (default)
// computes columns automatically from the container width and MinColumnWidth.
// Supports static int or reactive values.IntValue.
func Columns[V values.IntValue](n V) Option {
	read := values.Int(n)
	return optionFunc(func(cfg *config) { cfg.columns = read })
}

// MinColumnWidth sets the minimum width in DIPs of each column in auto-column
// mode (defaults: SM 160, MD 190, LG 220). Supports static or reactive
// values.Float32Value.
func MinColumnWidth[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.minColW = read })
}

// RowHeight overrides the preset row height in DIPs (useful when Item.Render
// draws multi-line or taller custom content while preserving exact virtual
// scroll geometry). Supports static or reactive values.Float32Value.
func RowHeight[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.rowH = read })
}

// MaxHeight caps the scrollable viewport height in DIPs and enables virtualized
// vertical scrolling for large collections. Non-positive values render all rows
// without a scroll container. Supports static or reactive values.Float32Value;
// updating MaxHeight resizes the viewport in place without rebuilding the
// ScrollView or losing scroll position.
func MaxHeight[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.maxHeight = read })
}

// Items binds a reactive data source (slice, getter, Signal, Memo, or Async)
// so filtering, sorting, or updating items keeps the listbox shell and scroll
// state mounted in place. When provided, it overrides the initial items slice
// passed to New.
func Items[V ui.ListValue[Item]](items V) Option {
	read := values.List[Item](items)
	return optionFunc(func(cfg *config) { cfg.items = read })
}

// Scroll binds a caller-managed ScrollState to the vertical scroll viewport
// used when MaxHeight > 0.
func Scroll(s *ui.ScrollState) Option {
	return optionFunc(func(cfg *config) { cfg.scroll = s })
}

// Scrollbars shows or hides the vertical scroll bar and its pointer target
// when MaxHeight > 0 (true by default). When hidden, the scroll wheel,
// ScrollState.ScrollTo, keyboard navigation, and assistive technology still
// scroll the list. Supports static bool or reactive ui.BoolValue; updating it
// applies in place without rebuilding the ScrollView or losing scroll position.
func Scrollbars[V ui.BoolValue](visible V) Option {
	read := values.Bool(visible)
	return optionFunc(func(cfg *config) { cfg.scrollbars = read })
}

// ScrollbarOffset insets the vertical scroll bar in DIPs from both the top and
// bottom edges of the scroll viewport (matching SectionHeaderOffset). For
// independent per-edge offsets (Top, Right, Bottom, Left), use ScrollbarInsets.
// Supports static or reactive values.Float32Value; updating it applies in place
// without rebuilding the ScrollView or losing scroll position.
func ScrollbarOffset[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) {
		cfg.scrollbarInsets = func() sty.Edges {
			d := read()
			if d < 0 {
				d = 0
			}
			return sty.Edges{Top: d, Bottom: d}
		}
	})
}

// ScrollbarInsets moves the scroll bar in from the edges of the scroll viewport
// (Top below top, Bottom above bottom, Right in from right, Left in from left),
// keeping it clear of floating headers, toolbars, or rounded corners. Supports
// static sty.Edges (such as sty.Pad(64, 4, 16, 0)) or reactive
// values.EdgesValue; updating it applies in place without rebuilding the
// ScrollView or losing scroll position.
func ScrollbarInsets[V values.EdgesValue](in V) Option {
	read := values.Edges(in)
	return optionFunc(func(cfg *config) { cfg.scrollbarInsets = read })
}

// Filter hides items whose Label, Meta, or Badge does not contain query
// (case-insensitive). Selection and OnSelect indices continue to refer to the
// item's original index in items.
func Filter[V ui.StringValue](query V) Option {
	return optionFunc(func(cfg *config) { cfg.filter = values.String(query) })
}

// EmptyText sets the fallback message shown when items is empty or filtered to
// zero matches ("No items" by default). Supports reactive ui.StringValue.
func EmptyText[V ui.StringValue](text V) Option {
	read := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = read })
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
// in that section. By default the bar keeps its glass surface and horizontal
// padding so callers can customize typography or add trailing controls; pass
// SectionHeaderFramed(false) to hide the built-in surface and padding and draw
// a custom header skin edge-to-edge.
func SectionHeader(fn func(title string, count int)) Option {
	return optionFunc(func(cfg *config) { cfg.sectionHeader = fn })
}

// SectionHeaderFramed controls whether section header bars draw the built-in
// surface (Solid, Liquid, or Lens) and standard horizontal padding (true by
// default). Pass false to hide the built-in skin and padding so SectionHeader
// can render an edge-to-edge custom skin or an invisible spacer. Supports
// static or reactive ui.BoolValue.
func SectionHeaderFramed[V ui.BoolValue](framed V) Option {
	read := values.Bool(framed)
	return optionFunc(func(cfg *config) { cfg.sectionHeaderFramed = read })
}

// SectionHeaderSkin overrides the surface skin (SkinSolid, SkinLiquid, or
// SkinLens) used by section header bars independently of the listbox itself.
// SkinDefault inherits the listbox's skin. Supports static or reactive
// theme.SkinValue.
func SectionHeaderSkin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.sectionHeaderSkinFunc = read
		cfg.sectionHeaderFace = nil
		cfg.sectionHeaderCustom = false
	})
}

// SectionHeaderSolid draws section header bars with Solid Glass's smoky glass
// surface. Supports reactive ui.BoolValue.
func SectionHeaderSolid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.sectionHeaderSkinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.sectionHeaderFace = nil
		cfg.sectionHeaderCustom = false
	})
}

// SectionHeaderLiquid draws section header bars with mygo's native glass
// plugin. Supports reactive ui.BoolValue.
func SectionHeaderLiquid[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.sectionHeaderSkinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.sectionHeaderFace = nil
		cfg.sectionHeaderCustom = false
	})
}

// SectionHeaderLens draws section header bars with goglass's Liquid Glass.
// Supports reactive ui.BoolValue.
func SectionHeaderLens[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.sectionHeaderSkinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.sectionHeaderFace = nil
		cfg.sectionHeaderCustom = false
	})
}

// SectionHeaderLiquidWith draws section header bars with a caller-provided
// ui.Material.
func SectionHeaderLiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.sectionHeaderSkinFunc = nil
		cfg.sectionHeaderFace = m
		cfg.sectionHeaderCustom = true
	})
}

// SectionHeaderHeight overrides the height in DIPs of section header bars
// (default 34 DIP). Supports static or reactive values.Float32Value.
func SectionHeaderHeight[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.sectionHeaderH = read })
}

// SectionHeaderOffset sets the vertical inset in DIPs from the top of the
// scroll viewport where sticky section headers pin, and adds matching top and
// bottom scroll content padding so items scroll cleanly behind the floating
// header and past the top/bottom margins. Supports static or reactive
// values.Float32Value.
func SectionHeaderOffset[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.sectionHeaderOffset = read })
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
// (default). Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the outer listbox panel with mygo's native glass plugin.
// Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the outer listbox panel with goglass's Liquid Glass optics.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with other GoGlass controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the selected cell without reading the backdrop.
	Flat = theme.HighlightFlat
	// Glass gives the selected cell its own glass material.
	Glass = theme.HighlightGlass
)

// SelectionHighlight changes the selected cell in place. Liquid and Lens default
// to Flat. Omitting this option preserves Solid and custom styling.
// Highlight(false) still hides all built-in cell highlights.
func SelectionHighlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlightMode = read })
}

// Skin selects the listbox frame and section header surface material family
// (Solid, Liquid, or Lens) and updates it in place when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the outer listbox panel with a caller-provided material.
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

// Feedback configures the listbox items' hover and decorative press/follow intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy                face.SurfacePolicy
	highlightMode         func() theme.HighlightMode
	size                  Size
	columns               func() int
	minColW               func() float32
	rowH                  func() float32
	maxHeight             func() float32
	items                 func() []Item
	scroll                *ui.ScrollState
	scrollbars            func() bool
	scrollbarInsets       func() sty.Edges
	filter                func() string
	emptyText             func() string
	checkmark             bool
	highlight             bool
	stickyHeaders         bool
	sectionHeader         func(string, int)
	sectionHeaderFramed   func() bool
	sectionHeaderSkinFunc func() theme.Skin
	sectionHeaderFace     ui.Material
	sectionHeaderCustom   bool
	sectionHeaderH        func() float32
	sectionHeaderOffset   func() float32
	pill                  bool
	frameless             bool
	tint                  sty.Color
	animated              bool
	onSelect              func(int)
	name                  string
	skin                  skin
	skinFunc              func() theme.Skin
	face                  ui.Material
	feedbackSource        feedback.Source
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

func (cfg config) getColumns() int {
	if cfg.columns != nil {
		return cfg.columns()
	}
	return 0
}

func (cfg config) getMinColW(fallback float32) float32 {
	if cfg.minColW != nil {
		if w := cfg.minColW(); w > 0 {
			return w
		}
	}
	return fallback
}

func (cfg config) getRowH(fallback float32) float32 {
	if cfg.rowH != nil {
		if h := cfg.rowH(); h > 0 {
			return h
		}
	}
	return fallback
}

func (cfg config) getMaxHeight() float32 {
	if cfg.maxHeight != nil {
		return cfg.maxHeight()
	}
	return 0
}

func (cfg config) getSectionHeaderH() float32 {
	if cfg.sectionHeaderH != nil {
		if h := cfg.sectionHeaderH(); h > 0 {
			return h
		}
	}
	return 34
}

func (cfg config) getSectionHeaderOffset() float32 {
	if cfg.sectionHeaderOffset != nil {
		if v := cfg.sectionHeaderOffset(); v >= 0 {
			return v
		}
	}
	return 0
}

func (cfg config) isSectionHeaderFramed() bool {
	if cfg.sectionHeaderFramed != nil {
		return cfg.sectionHeaderFramed()
	}
	return true
}

// resolveHeaderSkin returns the effective skin for section headers and whether
// the caller explicitly overrode the header skin (so explicit Liquid/Lens
// header skins are honoured even inside a framed listbox).
func (cfg config) resolveHeaderSkin() (skin, ui.Material, bool) {
	if cfg.policy.Flat() {
		return skinSolid, nil, false
	}
	if cfg.sectionHeaderCustom {
		return skinCustom, cfg.sectionHeaderFace, true
	}
	if cfg.sectionHeaderSkinFunc != nil {
		switch cfg.sectionHeaderSkinFunc() {
		case theme.SkinSolid:
			return skinSolid, nil, true
		case theme.SkinLiquid:
			return skinLiquid, nil, true
		case theme.SkinLens:
			return skinLens, nil, true
		}
	}
	return cfg.resolveSkin(), cfg.face, false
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
// Clicking or navigating with arrow keys automatically writes the chosen item's
// original index back to selected and invokes OnSelect. selected may be nil
// (treated as no selection; OnSelect still fires on click).
func New(selected *ui.Signal[int], items []Item, opts ...Option) Listbox {
	c := ui.Current()
	cfg := config{
		size: MD, filter: func() string { return "" },
		emptyText:     func() string { return "No items" },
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

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	selection := ui.NewMemo(func() HighlightMode {
		sk := cfg.resolveSkin()
		return values.RestingHighlight(cfg.highlightMode, sk == skinLiquid || sk == skinLens)
	})
	baseMetrics := metricsFor(cfg.size)
	rowHFunc := func() float32 { return cfg.getRowH(baseMetrics.rowH) }
	minColWFunc := func() float32 { return cfg.getMinColW(baseMetrics.minColW) }

	accentFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A > 0 {
			return cfg.tint
		}
		return t.Progress
	}

	outerRadiusFor := func(t theme.Theme) float32 { return t.Radius * 1.2 }
	itemRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return rowHFunc() / 2
		}
		if !cfg.frameless {
			return max(4, min(baseMetrics.radius, outerRadiusFor(t)-baseMetrics.framePad/2))
		}
		return baseMetrics.radius
	}

	root := cfg.policy.Column(func() bool { return !cfg.frameless && (cfg.resolveSkin() != skinSolid || readTheme().Blur > 0) }).Style(sty.Width(sty.Fill), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Role(ui.RoleListBox).Label(cfg.name)
	if !root.Valid() {
		return Listbox{Element: root}
	}

	bleedVertical := func() bool {
		return !cfg.frameless && cfg.getMaxHeight() > 0 && cfg.getSectionHeaderOffset() > 0
	}
	if !cfg.frameless {
		root.Style(sty.Radius(func() float32 { return outerRadiusFor(readTheme()) }), sty.Overflow(sty.Clip))
		root.Style(sty.Dynamic(func() sty.Attr {
			if bleedVertical() {
				return sty.Padding(0, baseMetrics.framePad)
			}
			return sty.Padding(baseMetrics.framePad)
		}))
		applyFrame(c, root, cfg, readTheme, outerRadiusFor)
	}

	st := &listboxState{scroll: cfg.scroll, items: ui.NewSignalFunc(items, func(a, b []Item) bool { return false })}
	if cfg.items != nil {
		ui.WatchFunc(cfg.items, func(next, _ []Item) { st.items.Set(next) }, nil)
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	size := root.Size()
	contentWidth := ui.NewMemo(func() float32 {
		w := size.Get().Width
		if w <= 0 {
			w = c.Size().Get().Width
		}
		if !cfg.frameless {
			w = max(0, w-2*baseMetrics.framePad)
		}
		return w
	})
	columns := ui.NewMemo(func() int {
		return resolveColumns(cfg.getColumns(), contentWidth.Get(), minColWFunc(), baseMetrics.colGap)
	})
	viewHFunc := func() float32 {
		mh := cfg.getMaxHeight()
		if !cfg.frameless && !bleedVertical() {
			return max(rowHFunc(), mh-2*baseMetrics.framePad)
		}
		return mh
	}

	// Data and geometry have separate lifetimes. A height change only moves
	// spacers and resizes cells, and a data update only reconciles visible slots.
	type section struct {
		title      string
		start, end int
	}
	type listView struct {
		items      []Item
		indexes    []int
		sections   []section
		hasHeaders bool
		ver        int
	}
	viewVer := 0
	view := ui.NewMemo(func() *listView {
		items := st.items.Get()
		query := strings.ToLower(strings.TrimSpace(cfg.filter()))
		viewVer++
		v := &listView{items: items, indexes: make([]int, 0, len(items)), ver: viewVer}
		for i, item := range items {
			if query != "" && !itemMatches(item, query) {
				continue
			}
			n := len(v.sections)
			if n == 0 || v.sections[n-1].title != item.Section {
				v.sections = append(v.sections, section{title: item.Section, start: len(v.indexes)})
			}
			v.hasHeaders = v.hasHeaders || item.Section != ""
			v.indexes = append(v.indexes, i)
			v.sections[len(v.sections)-1].end = len(v.indexes)
		}
		return v
	})
	ui.Effect(func() {
		items := st.items.Get()
		pruneSeenIDs(st, items)
		if len(items) == 0 {
			st.scroll.ScrollTo(0, 0)
		}
	})
	ui.Effect(func() { st.cols = columns.Get() })
	buildListBody := func() {
		m := baseMetrics
		selectIndex := func(orig int) {
			items := st.items.Peek()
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

		// A jump over disabled rows can land outside the virtual window.
		cells := make(map[int]ui.Element)
		pendingFocus := -1
		var reveal func(vi int)
		buildCell := func(entry *gridCellEntry) {
			initData := entry.data.Peek()
			initItem := initData.item
			isSelected := func() bool { return selected != nil && selected.Get() == entry.data.Get().orig }
			isDisabled := func() bool { return entry.data.Get().item.Disabled }
			cellPadX := m.padX
			if !cfg.highlight && (initItem.Render != nil || initItem.RenderReactive != nil) {
				cellPadX = 0
			}

			cell := ui.ButtonBase().
				FocusRing(false).
				DimDisabled(false).Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Height(rowHFunc), sty.Padding(0, cellPadX), sty.Radius(func() float32 { return itemRadiusFor(readTheme()) }), sty.Align(sty.Center), sty.Gap(m.gap)).
				Role(ui.RoleOption).
				Label(func() string { return entry.data.Get().item.Label }).
				Checked(isSelected).
				AccessSelected(isSelected)

			if initItem.Meta != "" {
				cell.Description(func() string { return entry.data.Get().item.Meta })
			}

			if initItem.Tooltip != "" {
				cell.Tooltip(initItem.Tooltip)
			}

			cell.Disabled(isDisabled).Style(sty.Dynamic(func() sty.Attr {
				if isDisabled() {
					return sty.Of(sty.Opacity(0.5), sty.Cursor(sty.CursorDefault))
				}
				return sty.Of(sty.Opacity(1), sty.Cursor(sty.CursorPointer))
			}))
			if !initItem.Disabled {
				face.FocusInsetFrom(cell, readTheme, itemRadiusFor)
			}

			cell.Key(entry.key)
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
			var sel *ui.Animated
			if selected != nil {
				sel = ui.AnimateTo(func() float32 { return motion.Bool(isSelected()) }, anim)
			} else {
				sel = ui.NewAnimated(0, ui.Animation{})
			}
			if cfg.highlight {
				hov := ui.AnimateTo(func() float32 {
					return motion.Bool(hover.Get() && !isDisabled() && feedback.Read(cfg.feedbackSource).Hover != feedback.None)
				}, anim)
				var track func() (float32, float32, float32)
				if cfg.animated && !initItem.Disabled {
					track = glow.TrackFeedback(cell, cfg.feedbackSource)
				}
				ui.Effect(func() {
					readTheme()
					hov.Get()
					if sel.Get() > .004 {
						selection.Get()
					}
					cell.Repaint()
				})
				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					rad := itemRadiusFor(t)
					h, s := hov.Peek(), sel.Peek()
					if s > .004 && selection.Peek() != theme.HighlightDefault {
						lifted.PaintHighlight(p, r, corner.Uniform(rad), selection.Peek(), nil, accentFor(t), 1-s)
					} else if h > .004 || s > .004 {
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
				if initItem.RenderReactive != nil {
					initItem.RenderReactive(isSelected)
					return
				}
				if initItem.Render != nil {
					ui.DynamicOn(func() struct {
						sel  bool
						orig int
					} {
						return struct {
							sel  bool
							orig int
						}{isSelected(), entry.data.Get().orig}
					}, func(st struct {
						sel  bool
						orig int
					}) {
						if fn := entry.data.Peek().item.Render; fn != nil {
							fn(st.sel)
						}
					})
					return
				}

				if cfg.checkmark {
					drawCheckSlot(m.checkSize, sel, readTheme, accentFor)
				}

				switch {
				case initItem.Leading != nil:
					ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
						initItem.Leading()
					})
				case initItem.IconSpec.IsSet():
					ic := func() sty.Color {
						if c := entry.data.Get().item.IconColor; c.A != 0 {
							return c
						}
						t := readTheme()
						if isSelected() {
							return accentFor(t)
						}
						return t.Foreground.Alpha(.85)
					}
					initItem.IconSpec.Mount(icon.MountOptions{
						Size:     m.iconSize,
						Color:    ic,
						Hovered:  hover.Get,
						Feedback: cfg.feedbackSource,
					})
				case initItem.Icon != nil:
					if initItem.RawIcon {
						ui.Image(initItem.Icon).Style(sty.Width(m.iconSize), sty.Height(m.iconSize), sty.Shrink(0)).Role(ui.RoleNone)
					} else {
						ic := func() sty.Color {
							if c := entry.data.Get().item.IconColor; c.A != 0 {
								return c
							}
							t := readTheme()
							if isSelected() {
								return accentFor(t)
							}
							return t.Foreground.Alpha(.85)
						}
						ui.Icon(initItem.Icon).Style(sty.Width(m.iconSize), sty.Height(m.iconSize), sty.TextColor(ic), sty.Shrink(0))
					}
				case initItem.Badge != "":
					ui.Text(func() string { return entry.data.Get().item.Badge }).Style(sty.FontSize(m.badgeSize), sty.Shrink(0)).Role(ui.RoleNone)
				}

				labelWeight := func() sty.Weight {
					if isSelected() {
						return 600
					}
					return 400
				}
				labelColor := func() sty.Color {
					t := readTheme()
					if isSelected() || isDisabled() {
						return t.Foreground
					}
					return t.Foreground.Alpha(.92)
				}
				ui.Text(func() string { return entry.data.Get().item.Label }).Style(sty.FontSize(m.fontSize), sty.FontWeight(labelWeight), sty.TextColor(labelColor), sty.SingleLine(true), sty.Ellipsis("…"), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0))

				ui.Show(func() bool { return entry.data.Get().item.Meta != "" }, func() {
					mc := func() sty.Color {
						if c := entry.data.Get().item.MetaColor; c.A != 0 {
							return c
						}
						t := readTheme()
						if isSelected() {
							return accentFor(t).MixOklab(t.Foreground, .35)
						}
						return t.MutedText
					}
					ui.Text(func() string { return entry.data.Get().item.Meta }).Style(sty.FontSize(m.metaSize), sty.FontWeight(500), sty.TextColor(mc), sty.SingleLine(true), sty.Shrink(0))
				})

				if initItem.Trailing != nil {
					ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
						initItem.Trailing()
					})
				}
			})

			if !initItem.Disabled && cfg.animated {
				follow.Apply(c, cell, cell, follow.Options{
					Gain: func() float32 {
						return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !isDisabled(), c.Preferences()).Gain
					},
				})
			}

			// Click and 2D keyboard arrow navigation (tracks live orig/vi/columns across reflows).
			trackedOrig := -1
			ui.Effect(func() {
				d := entry.data.Get()
				if trackedOrig >= 0 && trackedOrig != d.orig && cells[trackedOrig] == cell {
					delete(cells, trackedOrig)
				}
				if d.item.Disabled || entry.exitingSig.Get() {
					if trackedOrig >= 0 && cells[trackedOrig] == cell {
						delete(cells, trackedOrig)
					}
					trackedOrig = -1
					return
				}
				trackedOrig = d.orig
				cells[trackedOrig] = cell
				if pendingFocus == trackedOrig {
					pendingFocus = -1
					cell.Focus()
				}
			})
			ui.OnCleanup(func() {
				if trackedOrig >= 0 && cells[trackedOrig] == cell {
					delete(cells, trackedOrig)
				}
			})
			cell.OnClick(func() {
				if entry.exitingSig.Peek() {
					return
				}
				selectIndex(entry.data.Peek().orig)
			})
			move := func(stepFn func() int) func() {
				return func() {
					if entry.exitingSig.Peek() {
						return
					}
					step := stepFn()
					v := view.Peek()
					vi := entry.data.Peek().vi
					for next := vi + step; next >= 0 && next < len(v.indexes); next += step {
						target := v.indexes[next]
						if v.items[target].Disabled {
							continue
						}
						pendingFocus = target
						reveal(next)
						if el := cells[target]; el.Valid() {
							pendingFocus = -1
							el.Focus()
						}
						selectIndex(target)
						return
					}
				}
			}
			cell.OnShortcut(0, ui.KeyRight, move(func() int { return 1 })).
				OnShortcut(0, ui.KeyLeft, move(func() int { return -1 })).
				OnShortcut(0, ui.KeyUp, move(func() int { return -columns.Peek() })).
				OnShortcut(0, ui.KeyDown, move(func() int { return columns.Peek() }))
		}
		ui.Show(func() bool { return len(view.Get().indexes) == 0 }, func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Padding(24, m.padX), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Text(cfg.emptyText).Style(sty.FontSize(m.fontSize), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			})
		})
		const secHeaderGap float32 = 8
		const secGap float32 = 14
		type geometry struct {
			rows                          int
			bodyH, headerTop, top, stride float32
		}
		layout := ui.NewMemoFunc(func() []geometry {
			v, cols := view.Get(), columns.Get()
			stride := rowHFunc() + m.rowGap
			result := make([]geometry, len(v.sections))
			var y float32
			for i, sec := range v.sections {
				n := (sec.end - sec.start + cols - 1) / cols
				headerTop := y
				if sec.title != "" {
					y += cfg.getSectionHeaderH() + secHeaderGap
				}
				h := float32(n)*stride - m.rowGap
				result[i] = geometry{n, h, headerTop, y, stride}
				y += h + secGap
			}
			return result
		}, slices.Equal[[]geometry])
		reveal = func(vi int) {
			if ui.Untrack(cfg.getMaxHeight) <= 0 {
				return
			}
			v := view.Peek()
			for i, sec := range v.sections {
				if vi >= sec.end {
					continue
				}
				g := layout.Peek()[i]
				top := g.top + float32((vi-sec.start)/columns.Peek())*g.stride
				var inset float32
				if v.hasHeaders {
					offset := ui.Untrack(cfg.getSectionHeaderOffset)
					top += offset
					if cfg.stickyHeaders && sec.title != "" {
						inset = offset + ui.Untrack(cfg.getSectionHeaderH)
					}
				}
				y := max(st.scroll.Y(), top+ui.Untrack(rowHFunc)-ui.Untrack(viewHFunc))
				st.scroll.ScrollTo(0, max(0, min(top-inset, y)))
				return
			}
		}
		buildSections := func() {
			hdrRadiusFor := func(t theme.Theme) float32 {
				if cfg.pill {
					return cfg.getSectionHeaderH() / 2
				}
				return min(itemRadiusFor(t), 8)
			}
			hdrPadX := float32(10)
			if cfg.pill {
				hdrPadX = 14
			}
			type sectionKey struct {
				index int
				title string
			}
			keys := func() []sectionKey {
				sections := view.Get().sections
				keys := make([]sectionKey, len(sections))
				for i, sec := range sections {
					keys[i] = sectionKey{i, sec.title}
				}
				return keys
			}
			ui.For(keys, func(k sectionKey) int { return k.index }, func(key sectionKey) {
				current := func() section {
					sections := view.Get().sections
					if key.index >= len(sections) {
						return section{}
					}
					return sections[key.index]
				}
				size := func() geometry {
					sizes := layout.Get()
					if key.index >= len(sizes) {
						return geometry{}
					}
					return sizes[key.index]
				}
				count := func() int { sec := current(); return sec.end - sec.start }
				secCol := ui.Column().Style(sty.Width(sty.Fill), sty.MarginBottom(func() float32 {
					if key.index+1 < len(view.Get().sections) {
						return secGap
					}
					return 0
				}))
				secCol.Children(func() {
					if key.title != "" {
						hdr := ui.Row().Style(sty.Width(sty.Fill), sty.Height(cfg.getSectionHeaderH), sty.Align(sty.Center), sty.Gap(8), sty.Margin(0, 0, secHeaderGap, 0), sty.Cursor(func() sty.CursorShape {
							if cfg.getMaxHeight() > 0 {
								return sty.CursorPointer
							}
							return sty.CursorDefault
						})).
							Role(ui.RoleHeading).
							Label(key.title)
						if cfg.sectionHeaderFramed == nil {
							hdr.Style(sty.Padding(0, hdrPadX), sty.Radius(func() float32 { return hdrRadiusFor(readTheme()) }), sty.Overflow(sty.Clip))
						} else {
							hdr.Style(sty.Dynamic(func() sty.Attr {
								t := readTheme()
								if cfg.isSectionHeaderFramed() {
									return sty.Of(sty.Padding(0, hdrPadX), sty.Radius(hdrRadiusFor(t)), sty.Overflow(sty.Clip))
								}
								return sty.Of(sty.Padding(0), sty.Radius(0), sty.Overflow(sty.Visible))
							}))
						}
						hdr.OnClick(func() {
							if ui.Untrack(cfg.getMaxHeight) <= 0 {
								return
							}
							sizes := layout.Peek()
							if key.index >= len(sizes) {
								return
							}
							target := sizes[key.index].headerTop
							if cfg.animated && !c.Preferences().ReduceMotion {
								st.scroll.ScrollTo(0, target, ui.Smooth)
								return
							}
							st.scroll.ScrollTo(0, target)
						})
						if cfg.stickyHeaders {
							hdr.Style(sty.Position(sty.Sticky), sty.Top(cfg.getSectionHeaderOffset), sty.ZIndex(4))
						} else {
							hdr.Style(sty.ZIndex(2))
						}
						applyHeaderSurface(c, hdr, cfg, readTheme, hdrRadiusFor)
						if cfg.sectionHeader != nil {
							hdr.Children(func() {
								ui.DynamicOn(count, func(n int) { cfg.sectionHeader(key.title, n) })
							})
						} else {
							hdr.Children(func() {
								ui.Text(key.title).Style(sty.FontSize(m.fontSize), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true), sty.Ellipsis("…"), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0))
								ui.Text(func() string { return strconv.Itoa(count()) }).Style(sty.FontSize(m.metaSize), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true), sty.Shrink(0))
							})
						}
					}

					// Retain rows in the overlap of adjacent virtual windows. Only the
					// spacers and the newly visible rows change during scrolling.
					type window struct{ start, end int }
					visible := ui.NewMemo(func() window {
						sec := size()
						rowStride := sec.stride
						if sec.rows == 0 {
							return window{}
						}
						if cfg.getMaxHeight() <= 0 {
							return window{0, sec.rows}
						}
						viewH := viewHFunc()
						top := st.scroll.Y() - sec.top
						if view.Get().hasHeaders {
							top -= cfg.getSectionHeaderOffset()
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
					gridAnim := newSectionGridAnimator(c, cfg.animated)
					ui.OnCleanup(gridAnim.clearAll)

					bodyH := ui.NewAnimated(max(0, ui.Untrack(func() float32 { return size().bodyH })), gridReflowSpring)
					firstBodyH := true
					ui.Watch(func() float32 { return max(0, size().bodyH) }, func(next, _ float32) {
						if firstBodyH {
							firstBodyH = false
							bodyH.Jump(next)
							return
						}
						if next <= 0 || !cfg.animated || c.Preferences().ReduceMotion {
							bodyH.Jump(next)
						} else {
							bodyH.Animate(next, gridReflowSpring)
						}
					})

					type gridSnap struct {
						ver, winStart, winEnd, cols int
						cw, stride                  float32
					}
					runSync := func() {
						v := view.Peek()
						if key.index >= len(v.sections) {
							gridAnim.clearAll()
							gridAnim.rev.Set(gridAnim.rev.Peek() + 1)
							return
						}
						sec := v.sections[key.index]
						w := visible.Peek()
						cols := columns.Peek()
						cw := contentWidth.Peek()
						stride := ui.Untrack(rowHFunc) + m.rowGap
						gridAnim.sync(v.items, v.indexes, sec.start, sec.end, w.start, w.end, cols, cw, m.colGap, stride, v.ver)
					}
					// Populate initial visible cells synchronously without writing
					// signals during build, then watch subsequent layout/data changes.
					runSync()
					ui.Watch(func() gridSnap {
						v := view.Get()
						w := visible.Get()
						return gridSnap{
							ver:      v.ver,
							winStart: w.start,
							winEnd:   w.end,
							cols:     columns.Get(),
							cw:       contentWidth.Get(),
							stride:   rowHFunc() + m.rowGap,
						}
					}, func(_, _ gridSnap) {
						runSync()
					})

					gridBox := ui.Box().Style(sty.Width(sty.Fill), sty.Height(func() float32 {
						return max(0, bodyH.Get())
					}))
					gridBox.Children(func() {
						ui.For(func() []*gridCellEntry {
							gridAnim.rev.Get()
							return gridAnim.ordered
						}, func(e *gridCellEntry) string { return e.key }, func(entry *gridCellEntry) {
							wrapper := ui.Box()
							attachGridCellMotion(c, wrapper, entry, cfg.animated)
							wrapper.Children(func() {
								buildCell(entry)
							})
						})
					})
				})
			})
		}
		content := ui.Column().Style(sty.Width(sty.Fill), sty.Dynamic(func() sty.Attr {
			if view.Get().hasHeaders && cfg.getMaxHeight() > 0 {
				if off := cfg.getSectionHeaderOffset(); off > 0 {
					return sty.Padding(off, 0)
				}
			}
			return sty.Padding(0)
		}))
		content.Children(buildSections)
	}
	root.Children(func() {
		ui.Show(func() bool { return cfg.getMaxHeight() > 0 }, func() {
			sv := ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(viewHFunc)).ScrollbarAxes(false, true).TrackScroll(st.scroll)
			if cfg.scrollbars != nil {
				ui.Effect(func() {
					sv.Scrollbars(cfg.scrollbars())
				})
			}
			if cfg.scrollbarInsets != nil {
				ui.Effect(func() {
					sv.ScrollbarInsets(cfg.scrollbarInsets())
				})
			}
			sv.Children(func() {
				buildListBody()
			})
		}, func() {
			buildListBody()
		})
	})
	return Listbox{Element: root, state: st}
}

func applyHeaderSurface(c *ui.Context, hdr ui.Element, cfg config, readTheme func() theme.Theme, radius func(theme.Theme) float32) {
	var framed, solid, flat bool
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		reduceTrans := c.Preferences().ReduceTransparency
		framed = cfg.isSectionHeaderFramed()
		if !framed {
			solid = false
			flat = false
			prevMat = nil
			hdr.Material(nil)
			hdr.Repaint()
			return
		}
		sk, customFace, explicitSkin := cfg.resolveHeaderSkin()
		// When inheriting the listbox's skin inside a glass frame, pinned headers
		// flatten to an opaque fill to avoid glass-on-glass stacking. When the
		// caller explicitly picks a header skin, honour their choice directly.
		flat = !explicitSkin && !cfg.frameless && (sk == skinLiquid || sk == skinLens)
		if flat {
			solid = false
			prevMat = nil
			hdr.Material(nil)
			hdr.Repaint()
			return
		}
		var mat ui.Material
		if !reduceTrans {
			switch sk {
			case skinLiquid:
				mat = face.Liquid{Style: glass.Clear}
			case skinLens:
				mat = liquid.Material{
					Style:       liquid.Clear,
					Refraction:  16,
					Bezel:       8,
					Specular:    true,
					AdaptiveRim: true,
				}
			case skinCustom:
				mat = customFace
			}
		}
		if mat != nil {
			solid = false
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			hdr.Material(mat)
		} else {
			solid = true
			prevMat = nil
			face.ApplySurfacePane(hdr, readTheme, func(t theme.Theme) (float32, sty.Color) {
				if reduceTrans {
					return 0, t.Panel
				}
				return t.Blur, t.Panel
			})
		}
		hdr.Repaint()
	})
	hdr.Draw(func(p *ui.Painter, r ui.Rect) {
		if !framed {
			return
		}
		if flat {
			t := ui.Untrack(readTheme)
			fill := t.Muted
			if cfg.stickyHeaders || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
				bg := p.Theme().Background
				bg.A = 255
				fill = t.Panel.Over(bg)
			}
			p.Fill(r, fill, radius(t))
			return
		}
		if !solid {
			return
		}
		t := ui.Untrack(readTheme)
		face.FrameEdge(p, r, radius(t), t)
	})
}

func applyFrame(c *ui.Context, root ui.Element, cfg config, readTheme func() theme.Theme, radius func(theme.Theme) float32) {
	var solid bool
	var prevMat ui.Material
	ui.Effect(func() {
		readTheme()
		reduceTrans := c.Preferences().ReduceTransparency
		var mat ui.Material
		if !reduceTrans {
			switch cfg.resolveSkin() {
			case skinLiquid:
				mat = face.Liquid{Style: glass.Clear}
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
			mat = liquid.PreserveInteraction(mat, prevMat)
			prevMat = mat
			root.Material(mat)
		} else {
			solid = true
			face.ApplySurfacePane(root, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Panel })
		}
		root.Repaint()
	})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !solid {
			return
		}
		t := ui.Untrack(readTheme)
		face.FrameEdge(p, r, radius(t), t)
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
		face.Control(p, r, radius, max(t.Hairline, 1), fill, borderC, rim, t)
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
