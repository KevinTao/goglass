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
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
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
	feedbackSource feedback.Source
	size            Size
	skin            func() theme.Skin
	popupSkin       func() theme.Skin
	surface         func() theme.SurfaceMode
	custom          *liquid.Material
	popupCustom     *liquid.Material
	popupMotion     popup.Motion
	framed          bool
	tint            sty.Color
	rows            int
	height          func() float32
	chipH           float32
	chipGap         float32
	hasChipGap      bool
	chipMaxW        float32
	chipRad         float32
	hasChipRad      bool
	padY            float32
	padX            float32
	hasPad          bool
	popupRadius     float32
	hasPopupRadius  bool
	popupPadding    float32
	hasPopupPadding bool
	openDur         time.Duration
	closeDur        time.Duration
	showTitle       bool
	showCounts      bool
	showSearch      bool
	showAllButton   bool
	showGroups      bool
	allowCombine    bool
	allowClear      bool
	prioritize      bool
	searchShortcut  bool
	labels          Labels
	icons           Icons
	leading         func()
	trailing        func()
	panelFooter     func()
	chipContent     func(it Item, active bool)
	onChange        func(Selection)
	onOpenChange    func(bool)
	manage          Management
}

func (c config) resolvedMetrics() barMetrics {
	m := metricsFor(c.size)
	if c.chipH > 0 {
		m.chipH = c.chipH
	}
	if c.hasChipGap {
		m.chipGap = c.chipGap
	}
	if c.chipMaxW > 0 {
		m.chipMaxW = c.chipMaxW
	}
	if c.hasChipRad {
		m.chipRad = c.chipRad
	} else if c.chipH > 0 {
		m.chipRad = c.chipH / 2
	}
	if c.hasPad {
		m.padY = c.padY
		m.padX = c.padX
	}
	return m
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
	m                            barMetrics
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
// order (unless PrioritizeSelected(false) is passed). Pass nil for an internal
// selection, or NewSelection to share it.
func New[V ui.ListValue[Item]](selection *ui.Signal[Selection], items V, opts ...Option) *TagBar {
	cfg := config{
		size:           MD,
		rows:           4,
		framed:         true,
		skin:           func() theme.Skin { return theme.SkinSolid },
		openDur:        300 * time.Millisecond,
		closeDur:       210 * time.Millisecond,
		showTitle:      true,
		showCounts:     true,
		showSearch:     true,
		showAllButton:  true,
		showGroups:     true,
		allowCombine:   true,
		allowClear:     true,
		prioritize:     true,
		searchShortcut: true,
		labels:         defaultLabels(),
		icons:          resolveIcons(Icons{}),
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selection == nil {
		selection = NewSelection()
	}
	c := ui.Current()
	m := cfg.resolvedMetrics()
	b := &TagBar{
		ctx: c, cfg: cfg, m: m, tokens: theme.Track(c),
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
	var face ui.Element
	if cfg.popupMotion.Valid() && cfg.popupMotion.Kind != popup.KindIOS {
		b.Element = b.pane()
		face = b.Element
	} else {
		// Attach to a stable layout box. Scaling the attachment itself would
		// rewrap the panel's rows at every intermediate width and feed back
		// into ui.AttachTo's placement.
		b.Element = ui.Box().Style(sty.Shrink(0)).Children(func() {
			face = b.pane().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
		})
	}

	if cfg.height != nil {
		b.Style(sty.Height(func() float32 {
			if h := cfg.height(); h > 0 {
				return h
			}
			return m.barH
		}))
	} else {
		b.Style(sty.Height(m.barH))
	}
	b.Style(sty.Width(sty.Fill)).
		Role(ui.RoleGroup).Label(cfg.labels.Title).AccessHidden(b.open)
	if cfg.searchShortcut {
		b.OnShortcut(0, ui.KeySlash, b.Open)
	}
	face.Style(sty.Padding(m.padY, m.padX), sty.Direction(sty.Horizontal), sty.Gap(m.chipGap), sty.Align(sty.Center)).Children(b.toolbar)
	b.popup(face)
	if cfg.onOpenChange != nil {
		ui.Watch(b.open.Get, func(open, prev bool) {
			if open != prev {
				cfg.onOpenChange(open)
			}
		})
	}
	return b
}

func (b *TagBar) pane() ui.Element {
	cfg := b.cfg
	if cfg.framed {
		pane := []card.Option{card.Skin(cfg.skin)}
		if cfg.custom != nil {
			pane = append(pane, card.LiquidWith(*cfg.custom))
		}
		if cfg.surface != nil {
			pane = append(pane, card.Surface(cfg.surface))
		}
		return card.New(pane...).Element
	}
	return ui.Box()
}

func (b *TagBar) popup(face ui.Element) {
	popRad := float32(21)
	if b.cfg.hasPopupRadius {
		popRad = b.cfg.popupRadius
	}
	popPad := float32(14)
	if b.cfg.hasPopupPadding {
		popPad = b.cfg.popupPadding
	}
	opts := []popup.Option{
		popup.MatchWidth(), popup.Radius(popRad), popup.Padding(popPad),
		popup.OpenDuration(b.cfg.openDur), popup.CloseDuration(b.cfg.closeDur),
	}
	anchor := popup.Anchor{Element: b.Element, CornerRadius: max(0, popRad-1)}
	if b.cfg.popupMotion.Valid() {
		opts = append(opts, b.cfg.popupMotion.PopupOption())
		if b.cfg.popupMotion.Kind == popup.KindIOS && face.Valid() {
			opts = append(opts, popup.MorphPull(face))
		}
	} else {
		opts = append(opts, popup.IOSMorph(), popup.MorphPull(face))
	}
	if b.cfg.surface != nil {
		opts = append(opts, popup.Surface(b.cfg.surface))
	}
	switch {
	case b.cfg.popupCustom != nil:
		opts = append(opts, popup.LiquidWith(*b.cfg.popupCustom))
	case b.cfg.popupSkin != nil:
		opts = append(opts, popup.Skin(func() theme.Skin {
			s := b.cfg.popupSkin()
			if s == theme.SkinDefault {
				return theme.SkinSolid
			}
			return s
		}))
	case b.cfg.custom != nil:
		opts = append(opts, popup.LiquidWith(*b.cfg.custom))
	default:
		opts = append(opts, popup.Skin(func() theme.Skin {
			s := b.cfg.skin()
			if s == theme.SkinDefault {
				return theme.SkinSolid
			}
			return s
		}))
	}
	b.overlay = popup.NewAnchor(anchor, b.open, b.panel, opts...)
}

// Open expands the bar and focuses its search field.
func (b *TagBar) Open() { b.start(browse) }

// Toggle opens the popup when closed or closes it when expanded.
func (b *TagBar) Toggle() {
	if b.open.Peek() {
		b.Close()
		return
	}
	b.Open()
}

// Select replaces the current selection with valid IDs and triggers OnChange.
func (b *TagBar) Select(ids ...string) {
	b.selectIDs(ids, false)
}

// Clear empties the current selection and triggers OnChange.
func (b *TagBar) Clear() {
	b.selectIDs(nil, false)
}

// SetQuery programmatically updates the popup's search filter text.
func (b *TagBar) SetQuery(q string) {
	b.query.Set(q)
}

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
func (b *TagBar) Close() {
	b.open.Set(false)
	if b.cfg.showAllButton {
		b.more.Focus()
	}
}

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
	next := Selection{IDs: ids, Any: anyMatch && len(ids) > 1}
	b.selection.Set(next)
	if b.cfg.onChange != nil {
		b.cfg.onChange(next)
	}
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
	if !b.cfg.prioritize {
		return items
	}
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

func (b *TagBar) accentColor(t theme.Theme) sty.Color {
	if b.cfg.tint.IsSet() {
		return b.cfg.tint
	}
	return t.Link
}

func (b *TagBar) toolbar() {
	size := b.Element.Size()
	m := b.m
	lbl := b.cfg.labels
	icons := b.cfg.icons
	if b.cfg.showTitle {
		ui.Show(func() bool { return size.Get().Width >= 440 }, func() {
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(6), sty.Padding(0, 4)).Children(func() {
				icons.tag().Mount(icon.MountOptions{Size: 17})
				ui.Text(lbl.Title).Style(sty.FontSize(m.titleSize), sty.FontWeight(600))
			})
		})
	}
	if b.cfg.leading != nil {
		b.cfg.leading()
	}
	rail := ui.Row().Style(sty.Grow(1), sty.Width(0), sty.Gap(m.chipGap), sty.Align(sty.Center), sty.Overflow(sty.Clip))
	space := rail.Size()
	type entry struct {
		item  Item
		width float32
		count bool
	}
	quick := ui.NewMemoFunc(func() []entry {
		left := space.Get().Width
		count := b.cfg.showCounts && size.Get().Width >= 480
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
			left -= w + m.chipGap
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
	if b.cfg.showAllButton {
		b.more = button.New(func() string {
			left := len(b.items()) - len(quick.Get())
			if left > 0 {
				return "+" + strconv.Itoa(left)
			}
			return lbl.All
		}, button.Secondary, button.SM, button.Pill(true), button.Surface(theme.SurfaceFlat),
			button.Name(lbl.AllTags), button.Tooltip(lbl.ShowAllTags), button.TrailingIcon(icons.down()), button.OnClick(b.Open)).Element
		// Reserve enough room for both “All” and “+1” when the last chip just fits.
		b.more.Style(sty.MinWidth(60)).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Expanded(b.open)
	}
	if b.cfg.showSearch {
		iconButton(lbl.SearchPlaceholder, icons.search(), b.Open)
	}
	if b.cfg.manage.Create != nil {
		button.New("", button.Icon, button.Primary, button.Circle(true), button.LeadingIcon(icons.plus()), button.Name(lbl.NewTag), button.Tooltip(lbl.NewTag), button.Surface(theme.SurfaceFlat), button.OnClick(func() { b.start(create) }))
	}
	if b.cfg.trailing != nil {
		b.cfg.trailing()
	}
}

func iconButton(name string, spec icon.Spec, click func()) {
	button.New("", button.Icon, button.Ghost, button.Circle(true), button.LeadingIcon(spec), button.Name(name), button.Tooltip(name), button.Surface(theme.SurfaceFlat), button.OnClick(click))
}

func (b *TagBar) chipWidth(it Item, count bool) float32 {
	m := b.m
	w := float32(m.chipPadX*2+m.iconSize+5) + b.ctx.ShapeText(it.Name, sty.Of(sty.FontSize(m.fontSize), sty.FontWeight(500)), 0).Width
	if count && b.cfg.showCounts && it.Count >= 0 {
		w += 6 + b.ctx.ShapeText(strconv.Itoa(it.Count), sty.FontSize(m.metaSize), 0).Width
	}
	return min(m.chipMaxW, float32(math.Ceil(float64(w)))+2)
}

func (b *TagBar) chip(it Item, width float32, count, quick bool) {
	m := b.m
	icons := b.cfg.icons
	active := func() bool {
		if quick {
			return slices.Contains(b.selection.Get().IDs, it.ID)
		}
		return slices.Contains(b.draft.Get(), it.ID)
	}
	el := ui.ButtonBase().Label(it.Name).Checked(active).Style(
		sty.Width(width), sty.Height(m.chipH), sty.Shrink(0), sty.Radius(m.chipRad), sty.Gap(5),
		sty.Padding(0, m.chipPadX), sty.Align(sty.Center), sty.Direction(sty.Horizontal), sty.Cursor(sty.CursorPointer))
	hover := ui.NewSignal(false)
	el.OnHover(hover.Set).OnClick(func() {
		if quick || b.mode.Peek() == browse {
			b.selectIDs([]string{it.ID}, false)
		} else {
			b.toggle(it.ID)
		}
	})
	pressScale := motion.PressScale(el, .96)
	el.Style(sty.Scale(func() float32 {
		gain := feedback.Resolve(feedback.Read(b.cfg.feedbackSource), feedback.Medium, feedback.Strong, true, b.ctx.Preferences()).Gain
		return 1 - (1-pressScale.Get())*gain
	}), sty.Dynamic(func() sty.Attr {
		t := b.tokens()
		accent := b.accentColor(t)
		fill, edge := t.Control, t.Border
		if hover.Get() && feedback.Resolve(feedback.Read(b.cfg.feedbackSource), feedback.Medium, feedback.Strong, true, b.ctx.Preferences()).Hover >= feedback.Medium {
			fill = t.Hover
		}
		if active() {
			fill = accent.Alpha(.19)
			edge = accent.Alpha(.68)
		}
		if b.ctx.Preferences().HighContrast {
			edge = t.Foreground
		}
		return sty.Of(sty.Background(fill), sty.BorderColor(edge), sty.BorderWidth(t.Hairline), sty.TextColor(t.Foreground))
	}))
	el.Children(func() {
		if b.cfg.chipContent != nil {
			ui.DynamicOn(active, func(on bool) { b.cfg.chipContent(it, on) })
			return
		}
		ui.DynamicOn(active, func(on bool) {
			spec := icons.tag()
			if on {
				spec = icons.check()
			}
			spec.Mount(icon.MountOptions{
				Size: m.iconSize,
				Color: func() sty.Color {
					if on {
						return b.accentColor(b.tokens())
					}
					if it.Tint.A > 0 {
						return it.Tint
					}
					return b.tokens().MutedText
				},
			})
		})
		ui.Text(it.Name).Style(sty.FontWeight(500), sty.FontSize(m.fontSize), sty.SingleLine(true), sty.Shrink(1), sty.Ellipsis("…")).TooltipTruncated()
		if count && b.cfg.showCounts && it.Count >= 0 {
			ui.Text(strconv.Itoa(it.Count)).Style(sty.FontSize(m.metaSize), sty.Shrink(0), sty.TextColor(func() sty.Color { return b.tokens().MutedText }))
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
