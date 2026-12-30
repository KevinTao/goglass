// Package tagbar provides a single-row tag picker that expands over its
// surroundings. The caller owns the items. Selection and mutations use stable IDs.
package tagbar

import (
	"math"
	"slices"
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Item is a tag. ID must be unique and nonempty. A negative Count hides the count.
type Item struct {
	ID, Name, Group string
	Count           int
	Tint            sty.Color
}

// Selection matches all IDs by default, or any of them when Any is true.
// No IDs means no filter.
type Selection struct {
	IDs []string
	Any bool
}

// NewSelection creates a selection signal with the supplied initial IDs.
func NewSelection(ids ...string) *ui.Signal[Selection] {
	return ui.NewSignalFunc(Selection{IDs: slices.Clone(ids)}, func(a, b Selection) bool { return a.Any == b.Any && slices.Equal(a.IDs, b.IDs) })
}

// Management enables only the supplied actions. Callbacks update the caller's
// items synchronously. Create returns the new ID. UnionCount, if present,
// reports the distinct number of records in a merge, including the target.
type Management struct {
	Create     func(name, group string) string
	Edit       func(id, name, group string)
	Delete     func(id string)
	Merge      func(keep string, remove []string)
	UnionCount func(ids []string) int
}

func (m Management) apply(c *config) { c.manage = m }

// Option configures a tag bar.
type Option interface{ apply(*config) }
type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

type config struct {
	skin    func() theme.Skin
	surface func() theme.SurfaceMode
	custom  *liquid.Material
	rows    int
	manage  Management
}

// Rows limits the scrolling portion of the popup. Default 4, minimum 1.
func Rows(n int) Option { return optionFunc(func(c *config) { c.rows = max(1, n) }) }

// Surface selects a shared, flat or independent glass surface.
func Surface[V theme.SurfaceValue](v V) Option {
	return optionFunc(func(c *config) { c.surface = values.Surface(v) })
}

// Skin accepts a fixed or reactive material family.
func Skin[V theme.SkinValue](v V) Option {
	return optionFunc(func(c *config) { c.skin = values.Skin(v); c.custom = nil })
}

// Solid selects the smoky glass finish.
func Solid[V ui.BoolValue](on V) Option {
	return Skin(values.BoolSkin(on, theme.SkinSolid, theme.SkinDefault))
}

// Liquid selects the mygo glass finish.
func Liquid[V ui.BoolValue](on V) Option {
	return Skin(values.BoolSkin(on, theme.SkinLiquid, theme.SkinSolid))
}

// Lens selects the GoGlass lens finish.
func Lens[V ui.BoolValue](on V) Option {
	return Skin(values.BoolSkin(on, theme.SkinLens, theme.SkinSolid))
}

// LiquidWith supplies one custom material for the bar and its popup.
func LiquidWith(m liquid.Material) Option { return optionFunc(func(c *config) { c.custom = &m }) }

type panelMode int

const (
	browse panelMode = iota
	combine
	merging
	preview
	create
	edit
	deleting
)
const (
	barHeight  = 52
	chipHeight = 30
	chipGap    = 7
)

// TagBar is the mounted anchor. The floating panel does not take layout space.
type TagBar struct {
	ui.Element
	overlay                      *popup.Popup
	ordered                      *ui.Memo[[]Item]
	cfg                          config
	ctx                          *ui.Context
	tokens                       func() theme.Theme
	items                        func() []Item
	selection                    *ui.Signal[Selection]
	recent, draft                *ui.Signal[[]string]
	open, anyMatch, onlySelected *ui.Signal[bool]
	mode                         *ui.Signal[panelMode]
	query, group, target         *ui.Signal[string]
	more                         ui.Element
}

// New shows selected tags first, then recent picks and finally the input
// order. Pass nil for an internal selection, or NewSelection to share it.
func New[V ui.ListValue[Item]](selection *ui.Signal[Selection], items V, opts ...Option) *TagBar {
	cfg := config{rows: 4, skin: func() theme.Skin { return theme.SkinSolid }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selection == nil {
		selection = NewSelection()
	}
	c := ui.Current()
	b := &TagBar{
		ctx: c, cfg: cfg, tokens: theme.Track(c),
		selection:    selection,
		items:        values.List[Item](items),
		recent:       ui.NewSignalFunc([]string(nil), slices.Equal[[]string]),
		draft:        ui.NewSignalFunc([]string(nil), slices.Equal[[]string]),
		open:         ui.NewSignal(false),
		anyMatch:     ui.NewSignal(false),
		onlySelected: ui.NewSignal(false),
		mode:         ui.NewSignal(browse),
		query:        ui.NewSignal(""),
		group:        ui.NewSignal(""),
		target:       ui.NewSignal(""),
	}
	b.ordered = ui.NewMemoFunc(b.prioritize, slices.Equal[[]Item])
	pane := []card.Option{card.Skin(cfg.skin)}
	if cfg.custom != nil {
		pane = append(pane, card.LiquidWith(*cfg.custom))
	}
	if cfg.surface != nil {
		pane = append(pane, card.Surface(cfg.surface))
	}
	b.Element = card.New(pane...).Element
	b.Style(sty.Width(sty.Fill), sty.Height(barHeight), sty.Padding(0, 10), sty.Direction(sty.Horizontal), sty.Gap(chipGap), sty.Align(sty.Center)).
		Role(ui.RoleGroup).Label("Tags").AccessHidden(b.open).OnShortcut(0, ui.KeySlash, b.Open).Children(b.toolbar)
	b.popup()
	return b
}

func (b *TagBar) popup() {
	opts := []popup.Option{
		popup.IOSMorph(), popup.MatchWidth(), popup.Radius(21), popup.Padding(14),
		popup.OpenDuration(300 * time.Millisecond), popup.CloseDuration(210 * time.Millisecond),
	}
	if b.cfg.surface != nil {
		opts = append(opts, popup.Surface(b.cfg.surface))
	}
	if b.cfg.custom != nil {
		opts = append(opts, popup.LiquidWith(*b.cfg.custom))
	} else {
		opts = append(opts, popup.Skin(func() theme.Skin {
			s := b.cfg.skin()
			if s == theme.SkinDefault {
				return theme.SkinSolid
			}
			return s
		}))
	}
	b.overlay = popup.NewAnchor(popup.Anchor{Element: b.Element, CornerRadius: 20}, b.open, b.panel, opts...)
}

// Open expands the bar and focuses its search field.
func (b *TagBar) Open() { b.start(browse) }

// Edit opens the editor for a single selected tag when editing is enabled.
func (b *TagBar) Edit() {
	if b.cfg.manage.Edit != nil || b.cfg.manage.Delete != nil {
		if len(validIDs(b.selection.Peek().IDs, b.items())) == 1 {
			b.start(edit)
		}
	}
}

// Merge starts a draft with the current selection when merging is enabled.
func (b *TagBar) Merge() {
	if b.cfg.manage.Merge != nil && len(b.items()) > 1 {
		b.start(merging)
	}
}

// Close dismisses the popup without applying pending changes.
func (b *TagBar) Close() { b.open.Set(false); b.more.Focus() }

// Expanded tracks whether the popup is open.
func (b *TagBar) Expanded() bool { return b.open.Get() }

func (b *TagBar) start(mode panelMode) {
	sel := b.selection.Peek()
	b.query.Set("")
	b.group.Set("")
	b.onlySelected.Set(false)
	b.draft.Set(validIDs(sel.IDs, b.items()))
	b.anyMatch.Set(sel.Any)
	b.mode.Set(mode)
	b.open.Set(true)
}

func (b *TagBar) selectIDs(ids []string, anyMatch bool) {
	ids = validIDs(ids, b.items())
	recent := validIDs(slices.Concat(ids, b.recent.Peek()), b.items())
	b.recent.Set(recent[:min(len(recent), 20)])
	b.selection.Set(Selection{IDs: ids, Any: anyMatch && len(ids) > 1})
	if b.open.Peek() {
		b.Close()
	}
}

func validIDs(ids []string, items []Item) []string {
	valid := make(map[string]bool, len(items))
	for _, it := range items {
		valid[it.ID] = true
	}
	var out []string
	for _, id := range ids {
		if id != "" && valid[id] {
			out = append(out, id)
			delete(valid, id)
		}
	}
	return out
}

// Use the same order in both views. Draft changes must not move the
// chips under the pointer while combining or merging.
func (b *TagBar) prioritize() []Item {
	items := b.items()
	ids := slices.Concat(b.selection.Get().IDs, b.recent.Get())
	if len(ids) == 0 {
		return items
	}
	byID := make(map[string]Item, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	out := make([]Item, 0, len(items))
	for _, id := range ids {
		if it, ok := byID[id]; ok {
			out = append(out, it)
			delete(byID, id)
		}
	}
	for _, it := range items {
		if _, ok := byID[it.ID]; ok {
			out = append(out, it)
		}
	}
	return out
}

func (b *TagBar) toolbar() {
	size := b.Element.Size()
	ui.Show(func() bool { return size.Get().Width >= 440 }, func() {
		ui.Row().Style(sty.Align(sty.Center), sty.Gap(6), sty.Padding(0, 4)).Children(func() {
			ui.Icon(tagIcon).Style(sty.Width(17), sty.Height(17))
			ui.Text("Tags").Style(sty.FontSize(14), sty.FontWeight(600))
		})
	})
	rail := ui.Row().Style(sty.Grow(1), sty.Width(0), sty.Gap(chipGap), sty.Align(sty.Center), sty.Overflow(sty.Clip))
	space := rail.Size()
	type entry struct {
		item  Item
		width float32
		count bool
	}
	quick := ui.NewMemoFunc(func() []entry {
		left := space.Get().Width
		count := size.Get().Width >= 480
		var out []entry
		for _, it := range b.ordered.Get() {
			w := b.chipWidth(it, count)
			if len(out) == 0 && left >= 58 {
				w = min(w, left)
			}
			if w > left {
				break
			}
			out = append(out, entry{it, w, count})
			left -= w + chipGap
		}
		return out
	}, slices.Equal[[]entry])
	rail.Children(func() {
		ui.Dynamic(func() {
			for _, e := range quick.Get() {
				b.chip(e.item, e.width, e.count, true)
			}
		})
	})
	b.more = button.New(func() string {
		left := len(b.items()) - len(quick.Get())
		if left > 0 {
			return "+" + strconv.Itoa(left)
		}
		return "All"
	}, button.Secondary, button.SM, button.Pill(true), button.Surface(theme.SurfaceFlat),
		button.Name("All tags"), button.Tooltip("Show all tags"), button.Trailing(downIcon), button.OnClick(b.Open)).Element
	// Reserve enough room for both “All” and “+1” when the last chip just fits.
	b.more.Style(sty.MinWidth(60)).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Expanded(b.open)
	iconButton("Search tags", searchIcon, b.Open)
	if b.cfg.manage.Create != nil {
		button.New("", button.Icon, button.Primary, button.Circle(true), button.Leading(plusIcon), button.Name("New tag"), button.Tooltip("New tag"), button.Surface(theme.SurfaceFlat), button.OnClick(func() { b.start(create) }))
	}
}

func iconButton(name string, icon *ui.SVG, click func()) {
	button.New("", button.Icon, button.Ghost, button.Circle(true), button.Leading(icon), button.Name(name), button.Tooltip(name), button.Surface(theme.SurfaceFlat), button.OnClick(click))
}

func (b *TagBar) chipWidth(it Item, count bool) float32 {
	w := float32(20+14+5) + b.ctx.ShapeText(it.Name, sty.Of(sty.FontSize(13), sty.FontWeight(500)), 0).Width
	if count && it.Count >= 0 {
		w += 6 + b.ctx.ShapeText(strconv.Itoa(it.Count), sty.FontSize(11), 0).Width
	}
	return min(188, float32(math.Ceil(float64(w)))+2)
}

func (b *TagBar) chip(it Item, width float32, count, quick bool) {
	active := func() bool {
		if quick {
			return slices.Contains(b.selection.Get().IDs, it.ID)
		}
		return slices.Contains(b.draft.Get(), it.ID)
	}
	el := ui.ButtonBase().Label(it.Name).Checked(active).Style(
		sty.Width(width), sty.Height(chipHeight), sty.Shrink(0), sty.Radius(15), sty.Gap(5),
		sty.Padding(0, 9), sty.Align(sty.Center), sty.Direction(sty.Horizontal), sty.Cursor(sty.CursorPointer))
	hover := ui.NewSignal(false)
	el.OnHover(hover.Set).OnClick(func() {
		if quick || b.mode.Peek() == browse {
			b.selectIDs([]string{it.ID}, false)
		} else {
			b.toggle(it.ID)
		}
	})
	el.Style(sty.Scale(motion.PressScale(el, .96).Get), sty.Dynamic(func() sty.Attr {
		t := b.tokens()
		fill, edge := t.Control, t.Border
		if hover.Get() {
			fill = t.Hover
		}
		if active() {
			fill = t.Link.Alpha(.19)
			edge = t.Link.Alpha(.68)
		}
		if b.ctx.Preferences().HighContrast {
			edge = t.Foreground
		}
		return sty.Of(sty.Background(fill), sty.BorderColor(edge), sty.BorderWidth(t.Hairline), sty.TextColor(t.Foreground))
	}))
	el.Children(func() {
		ui.DynamicOn(active, func(on bool) {
			icon := tagIcon
			if on {
				icon = checkIcon
			}
			ui.Icon(icon).Style(sty.Width(14), sty.Height(14), sty.Shrink(0), sty.TextColor(func() sty.Color {
				if on {
					return b.tokens().Link
				}
				if it.Tint.A > 0 {
					return it.Tint
				}
				return b.tokens().MutedText
			}))
		})
		ui.Text(it.Name).Style(sty.FontWeight(500), sty.FontSize(13), sty.SingleLine(true), sty.Shrink(1), sty.Ellipsis("…")).TooltipTruncated()
		if count && it.Count >= 0 {
			ui.Text(strconv.Itoa(it.Count)).Style(sty.FontSize(11), sty.Shrink(0), sty.TextColor(func() sty.Color { return b.tokens().MutedText }))
		}
	})
}

func glyph(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"><path d="` + path + `"/></svg>`))
}

var (
	tagIcon    = glyph("M3 4h9l9 9-8 8L3 11zM8 8h.2")
	checkIcon  = glyph("M4 12l5 5L20 6")
	downIcon   = glyph("M6 9l6 6 6-6")
	searchIcon = glyph("M18 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0M16 15l5 6")
	plusIcon   = glyph("M5 12h14M12 5v14")
	closeIcon  = glyph("M6 6l12 12M6 18L18 6")
)
