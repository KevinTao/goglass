// Package choicecard draws a liquid-glass single-select option card with a
// full-row sliding glass lens for mygo's native UI.
//
//	mode := ui.NewSignal(0)
//	choicecard.New(mode, []choicecard.Item{
//		{Label: "Reference only", Description: "Keep originals in place and build index & previews."},
//		{Label: "Copy & keep", Description: "Copy and verify originals while keeping source files."},
//		{Label: "Copy & delete", Description: "Move source originals to Trash after verification."},
//	},
//		choicecard.Title("Import Mode"),
//		choicecard.Status("Online · Source cleanup available"),
//	)
//
// Clicking, dragging, or pressing arrow keys automatically writes the chosen
// index back to selected and invokes OnChange. Option content and item count
// can be updated dynamically via reactive Item fields (LabelFunc,
// DescriptionFunc, DisabledFunc), the reactive Items option, or SetItems.
//
// At rest the selected row is wrapped in a thin full-row glass lens with a
// subtle specular rim (Highlight(Flat) opts into a flat resting fill). While
// pressed or dragged the lens lifts slightly with enhanced refraction and a
// soft floating shadow; when switching options the same lens slides vertically,
// stretches subtly along its travel, and settles elastically while row text
// stays completely stationary for comfortable reading.
package choicecard

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	fb "github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the card's spacing, typography, and indicator dimensions.
type Size int

const (
	// SM is a compact choice card.
	SM Size = iota
	// MD is the default choice card size.
	MD
	// LG is a spacious choice card.
	LG
)

// Sizes lists the preset sizes of a choice card.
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

// apply makes Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

// Item describes one selectable option in a choice card.
type Item struct {
	// ID optionally gives the item a stable identity across list updates.
	ID string
	// Label is the option's primary heading.
	Label string
	// LabelFunc optionally supplies a reactive label that updates in place
	// without rebuilding the card or interrupting the sliding lens. When
	// non-nil, it takes precedence over Label.
	LabelFunc func() string
	// Description is optional muted helper text shown beneath Label.
	Description string
	// DescriptionFunc optionally supplies a reactive description that updates
	// in place. When non-nil, it takes precedence over Description.
	DescriptionFunc func() string
	// Disabled leaves the option out of pointer and keyboard selection at half
	// opacity.
	Disabled bool
	// DisabledFunc optionally supplies a reactive disabled state that updates
	// in place. When non-nil, it takes precedence over Disabled.
	DisabledFunc func() bool
	// SelectedIcon optionally replaces the selected indicator icon for this
	// item, overriding any card-level SelectedIcon.
	SelectedIcon *ui.SVG
	// SelectedIconSpec optionally replaces the selected indicator with a unified
	// icon.Spec (SVG, SF Symbol, or animated PulsoIcon).
	SelectedIconSpec icon.Spec
	// UnselectedIcon optionally replaces the unselected indicator icon for this
	// item, overriding any card-level UnselectedIcon.
	UnselectedIcon *ui.SVG
	// UnselectedIconSpec optionally replaces the unselected indicator with a
	// unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon).
	UnselectedIconSpec icon.Spec
}

// Labels creates items from label strings alone.
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	return items
}

// Option configures a choice card before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the optional header heading shown at the top-left of the card.
// Supports reactive ui.StringValue.
func Title[V ui.StringValue](title V) Option {
	return optionFunc(func(cfg *config) { cfg.title = values.String(title) })
}

// Status sets the optional status text shown at the top-right of the card
// header. Supports reactive ui.StringValue.
func Status[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.status = values.String(text) })
}

// StatusDot controls whether a colored dot appears before the status text
// (true by default when Status is set). Supports reactive ui.BoolValue.
func StatusDot[V ui.BoolValue](show V) Option {
	return optionFunc(func(cfg *config) { cfg.statusDot = values.Bool(show) })
}

// StatusColor overrides the color of the header status dot. A zero color uses
// the theme's success green.
func StatusColor(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.statusColor = color })
}

// Items binds a reactive option slice (slice, getter, Signal, Memo, or Async)
// so changing option content or count updates the card in place. When provided,
// it overrides the initial items slice passed to New.
func Items[V ui.ListValue[Item]](items V) Option {
	read := values.List[Item](items)
	return optionFunc(func(cfg *config) { cfg.items = read })
}

// Solid draws the card shell as the stylesheet does (default). Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
	})
}

// Liquid draws the card shell with mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLiquid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
	})
}

// Lens draws the card shell with goglass's Liquid Glass optics. Supports
// reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
	})
}

// Skin selects the card's surface material family (Solid, Liquid, or Lens) and
// updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = read
	})
}

// HighlightMode is shared with the other selection controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat fills the resting selected row without a glass lens surface.
	Flat = theme.HighlightFlat
	// Glass wraps the resting selected row in a thin glass lens with subtle
	// edge highlights (the default for choicecard).
	Glass = theme.HighlightGlass
)

// Highlight sets the resting selected row style. ChoiceCard defaults to Glass;
// pass Highlight(Flat) for a flat resting fill. Supports reactive
// theme.HighlightValue.
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
}

// Face builds custom materials for the outer card shell and the full-row lens.
type Face func(t theme.Theme) (panel, lens ui.Material)

// LiquidWith draws the card shell and selection lens with caller-supplied
// materials.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Surface selects automatic inheritance, a flat fill, or the configured glass
// skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Pill rounds the full-row selection lens into a full capsule (radius = row
// height / 2) and computes the card's outer radius concentrically. True by
// default; pass Pill(false) for rounded rectangles.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Tint overrides the selected radio badge's accent color (theme.Progress by
// default).
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// SelectedIcon replaces the default selected checkmark badge with a custom SVG
// icon across all items (unless overridden by Item.SelectedIcon).
func SelectedIcon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.selectedIcon = ic; cfg.selectedIconSpec = icon.Spec{} })
}

// SelectedIconSpec replaces the default selected checkmark badge with a unified
// icon.Spec (SVG, SF Symbol, or animated PulsoIcon) across all items.
func SelectedIconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.selectedIconSpec = spec })
}

// UnselectedIcon replaces the default unselected circular ring with a custom
// SVG icon across all items (unless overridden by Item.UnselectedIcon).
func UnselectedIcon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.unselectedIcon = ic; cfg.unselectedIconSpec = icon.Spec{} })
}

// UnselectedIconSpec replaces the default unselected circular ring with a
// unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon) across all items.
func UnselectedIconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.unselectedIconSpec = spec })
}

// Indicator replaces the entire leading selection indicator with a custom
// reactive builder. The passed selected getter tracks whether the row is
// currently selected without rebuilding the row.
func Indicator(build func(selected func() bool)) Option {
	return optionFunc(func(cfg *config) { cfg.indicator = build })
}

// Disabled disables the entire choice card at half opacity. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Name sets the accessible name of the radio group. When empty, Title is used
// if provided, falling back to "Options".
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OnChange runs fn with the newly chosen index whenever the user changes
// selection.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Feedback configures hover and decorative motion intensity.
func Feedback(read fb.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	policy         face.SurfacePolicy
	highlight      func() theme.HighlightMode
	size           Size
	title          func() string
	status         func() string
	statusDot      func() bool
	statusColor    sty.Color
	items          func() []Item
	name           string
	pill           bool
	tint           sty.Color
	selectedIcon       *ui.SVG
	unselectedIcon     *ui.SVG
	selectedIconSpec   icon.Spec
	unselectedIconSpec icon.Spec
	indicator      func(selected func() bool)
	disabled       func() bool
	skin           skin
	skinFunc       func() theme.Skin
	face           Face
	feedbackSource fb.Source
	onChange       func(int)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skin == skinCustom {
		return skinCustom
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

func (cfg config) resolveHighlight() theme.HighlightMode {
	if cfg.highlight != nil {
		if m := cfg.highlight(); m != theme.HighlightDefault {
			return m
		}
	}
	return Glass
}

func (cfg config) isDisabled() bool {
	return cfg.disabled != nil && cfg.disabled()
}

func (cfg config) showStatusDot() bool {
	if cfg.statusDot != nil {
		return cfg.statusDot()
	}
	return true
}

func itemLabel(it Item) func() string {
	if it.LabelFunc != nil {
		return it.LabelFunc
	}
	s := it.Label
	return func() string { return s }
}

func itemDescription(it Item) func() string {
	if it.DescriptionFunc != nil {
		return it.DescriptionFunc
	}
	s := it.Description
	return func() string { return s }
}

func itemDisabled(it Item) func() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc
	}
	d := it.Disabled
	return func() bool { return d }
}

type itemsBox struct {
	items []Item
}

// ChoiceCard is a built choice card. It embeds ui.Element so Style, Width,
// Margin, OnChange and the rest of mygo's API apply directly to it.
type ChoiceCard struct {
	ui.Element
	cfg       config
	selected  *ui.Signal[int]
	itemsSig  *ui.Signal[*itemsBox]
	lensState *state
}

// Selected returns the currently chosen option index, or -1 if none.
func (c ChoiceCard) Selected() int {
	if c.selected == nil {
		return -1
	}
	return c.selected.Get()
}

// SetItems replaces the card's options in place when the card was constructed
// with a static slice (without the reactive Items option). Calling SetItems
// updates both option content and option count without rebuilding the outer
// card shell.
func (c ChoiceCard) SetItems(items []Item) {
	if c.itemsSig == nil {
		return
	}
	cp := make([]Item, len(items))
	copy(cp, items)
	c.itemsSig.Set(&itemsBox{items: cp})
}

type metrics struct {
	pad        float32
	headerGap  float32
	rowGap     float32
	rowPadX    float32
	rowPadY    float32
	colGap     float32
	textGap    float32
	circle     float32
	dot        float32
	titleFont  float32
	statusFont float32
	itemFont   float32
	descFont   float32
	radius     float32
	itemRadius float32
}

func metricsFor(s Size, t theme.Theme) metrics {
	m := metrics{
		pad: 18, headerGap: 14, rowGap: 6, rowPadX: 18, rowPadY: 14,
		colGap: 14, textGap: 3, circle: 24, dot: 6,
		titleFont: 16, statusFont: 12.5, itemFont: 15, descFont: 12.8,
		radius: 26, itemRadius: max(t.ControlRadius+4, 14),
	}
	switch s {
	case SM:
		m = metrics{
			pad: 14, headerGap: 10, rowGap: 4, rowPadX: 14, rowPadY: 10,
			colGap: 12, textGap: 2, circle: 20, dot: 5,
			titleFont: 14.5, statusFont: 11.5, itemFont: 13.5, descFont: 12,
			radius: 22, itemRadius: max(t.ControlRadius+2, 12),
		}
	case LG:
		m = metrics{
			pad: 22, headerGap: 16, rowGap: 8, rowPadX: 20, rowPadY: 16,
			colGap: 16, textGap: 4, circle: 26, dot: 7,
			titleFont: 17.5, statusFont: 13, itemFont: 16, descFont: 13.5,
			radius: 30, itemRadius: max(t.ControlRadius+6, 16),
		}
	}
	return m
}

const (
	transition    = 150 * time.Millisecond
	dragThreshold = 4
	lensLiftPadX  = 4.5 // subtle horizontal bloom when pressed
	lensLiftPadY  = 3.5 // subtle vertical bloom when pressed
	followMax     = 8   // rubber-band vertical follow limit
	jellyMax      = 0.14
	jellyPull     = 0.005
	jellySpeed    = 0.00022
	flightHold    = 180 * time.Millisecond
)

type state struct {
	highlight theme.HighlightMode
	motion    *lifted.Pane

	requestedLayout bool

	ready     bool
	started   bool
	x, y      float32
	w, h      float32
	rects     []ui.Rect
	disabled  []func() bool
	chosenRow int

	focus    float32
	focusIdx int

	dragging      bool
	press         int
	pressedChosen bool
	pressAt       time.Time
	startY        float32
	pointerY      float32
	grab          float32

	flightUntil time.Time

	glass                float32
	grow, followY, jelly float32
	slideY, slideH       float32
	slide                ui.Animation
	slideSet             bool
}

// New builds a choice card whose selected option index is bound to selected.
// Clicking, dragging, or pressing arrow keys automatically writes the chosen
// index back to selected and invokes OnChange.
func New(selected *ui.Signal[int], items []Item, opts ...Option) ChoiceCard {
	c := ui.Current()
	cfg := config{size: MD, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return ChoiceCard{}
	}

	var itemsSig *ui.Signal[*itemsBox]
	readItems := cfg.items
	if readItems == nil {
		cp := make([]Item, len(items))
		copy(cp, items)
		itemsSig = ui.NewSignal(&itemsBox{items: cp})
		readItems = func() []Item { return itemsSig.Get().items }
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	resolvedMetrics := func(t theme.Theme) metrics {
		return metricsFor(cfg.size, t)
	}
	m0 := resolvedMetrics(ui.Untrack(readTheme))

	root := ui.Column().Style(
		sty.Shrink(0),
		sty.Padding(m0.pad),
		sty.Gap(m0.headerGap),
		sty.Radius(func() float32 { return resolvedMetrics(readTheme()).radius }),
		sty.Align(sty.Stretch),
		sty.Overflow(sty.Clip),
	).FocusGroup(ui.Vertical).FocusRing(false).DimDisabled(false)

	root.Role(ui.RoleRadioGroup)
	switch {
	case cfg.name != "":
		root.Label(cfg.name)
	case cfg.title != nil:
		root.Label(func() string {
			if s := cfg.title(); s != "" {
				return s
			}
			return "Options"
		})
	default:
		root.Label("Options")
	}

	if !root.Valid() {
		return ChoiceCard{Element: root, cfg: cfg, selected: selected, itemsSig: itemsSig}
	}

	root.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return 0.5
		}
		return 1
	}))

	curSkin := ui.Untrack(cfg.resolveSkin)
	t0 := ui.Untrack(readTheme)
	panelMat, lensMat := materialsFor(t0, curSkin, cfg.face)
	panelMat = liquid.PreserveInteraction(panelMat, nil)
	solidPane := func(t theme.Theme, sk skin) ui.Material {
		if sk == skinSolid {
			fill := t.Panel
			if t.Dark {
				fill = t.Card
			}
			return face.Pane(t.Blur, fill)
		}
		return nil
	}
	if panelMat != nil {
		root.Material(panelMat)
	} else if sp := solidPane(t0, curSkin); sp != nil {
		root.Material(sp)
	}
	hasPanelMat := ui.NewSignal(panelMat != nil)
	root.Style(sty.Dynamic(func() sty.Attr {
		if hasPanelMat.Get() {
			return sty.Of(sty.Background(sty.Color{}), sty.Shadow(sty.BoxShadow{}))
		}
		t := readTheme()
		return sty.Of(
			sty.Background(sty.Color{}),
			sty.Shadow(
				sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact},
				sty.BoxShadow{X: 0, Y: 14, Blur: 36, Spread: -14, Color: t.Shade},
			),
		)
	}))

	s := &state{
		highlight: ui.Untrack(cfg.resolveHighlight),
		press:     -1,
		chosenRow: -1,
		focusIdx:  -1,
		motion:    lifted.NewPane(),
	}

	type skinTheme struct {
		highlight theme.HighlightMode
		t         theme.Theme
		s         skin
	}
	ui.Watch(func() skinTheme {
		return skinTheme{
			highlight: cfg.resolveHighlight(),
			t:         readTheme(),
			s:         cfg.resolveSkin(),
		}
	}, func(next, prev skinTheme) {
		s.highlight = next.highlight
		if next.s == prev.s && next.t == prev.t {
			root.Repaint()
			return
		}
		curSkin = next.s
		pm, lm := materialsFor(next.t, next.s, cfg.face)
		lensMat = lm
		if next.s != prev.s || next.s == skinCustom || (next.s == skinSolid && (next.t.Dark != prev.t.Dark || next.t.Blur != prev.t.Blur || next.t.Card != prev.t.Card)) {
			pm = liquid.PreserveInteraction(pm, panelMat)
			panelMat = pm
			if pm != nil {
				root.Material(pm)
			} else {
				root.Material(solidPane(next.t, next.s))
			}
			hasPanelMat.Set(pm != nil)
		}
		root.Repaint()
	})

	cc := &ChoiceCard{
		Element:   root,
		cfg:       cfg,
		selected:  selected,
		itemsSig:  itemsSig,
		lensState: s,
	}

	if cfg.onChange != nil {
		root.OnChange(func() { cfg.onChange(selected.Peek()) })
	}

	// Clamp selection when item count changes.
	type selClamp struct {
		count int
		index int
	}
	ui.Watch(func() selClamp {
		return selClamp{count: len(readItems()), index: selected.Get()}
	}, func(v, _ selClamp) {
		if v.count == 0 {
			if v.index != -1 {
				selected.Set(-1)
			}
			return
		}
		if v.index < 0 {
			return
		}
		if v.index >= v.count {
			selected.Set(v.count - 1)
		}
	})

	feedback := lifted.NewFeedback()
	follow := ui.NewAnimated(0, motion.Follow)
	jelly := ui.NewAnimated(0, motion.Jelly)

	weight := func(p *ui.Painter) float32 {
		if !s.ready || s.w <= 0 || s.h <= 0 {
			return 0
		}
		if (curSkin != skinCustom || s.highlight != theme.HighlightDefault) && p.Preferences().HighContrast {
			return 0
		}
		return lifted.Weight(p, lifted.LensSeed(lensMat), s.glass)
	}

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		mt := resolvedMetrics(t)
		w := weight(p)
		cc.draw(p, r, t, mt, s, lensMat, w)
	})

	tintFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A != 0 {
			return cfg.tint
		}
		return t.Progress
	}

	root.Children(func() {
		// Optional header row (title on left, status dot + text on right).
		hasHeader := func() bool {
			if cfg.title != nil && cfg.title() != "" {
				return true
			}
			if cfg.status != nil && cfg.status() != "" {
				return true
			}
			return false
		}
		ui.Show(hasHeader, func() {
			ui.Row().Style(
				sty.Align(sty.Center),
				sty.Gap(10),
				sty.Padding(0, 4),
				sty.Shrink(0),
			).Children(func() {
				if cfg.title != nil {
					ui.Show(func() bool { return cfg.title() != "" }, func() {
						ui.Text(cfg.title).Style(
							sty.FontSize(m0.titleFont),
							sty.FontWeight(600),
							sty.TextColor(func() sty.Color { return readTheme().Foreground }),
							sty.SingleLine(true),
							sty.Ellipsis("…"),
							sty.Shrink(1),
							sty.MinWidth(0),
						).Role(ui.RoleHeading).Level(3)
					})
				}
				ui.Spacer()
				if cfg.status != nil {
					ui.Show(func() bool { return cfg.status() != "" }, func() {
						ui.Row().Style(sty.Align(sty.Center), sty.Gap(6), sty.Shrink(0)).Children(func() {
							ui.Show(cfg.showStatusDot, func() {
								dot := ui.Box().Style(
									sty.Width(m0.dot),
									sty.Height(m0.dot),
									sty.Shrink(0),
									sty.Radius(m0.dot/2),
								).AccessHidden(true)
								dot.Draw(func(p *ui.Painter, r ui.Rect) {
									t := ui.Untrack(readTheme)
									col := cfg.statusColor
									if col.A == 0 {
										col = successColor(t)
									}
									rad := min(r.W, r.H) / 2
									p.Shadow(r, rad, 0, 0, 4, 0, col.Alpha(0.45))
									p.Fill(r, col, rad)
								})
							})
							ui.Text(cfg.status).Style(
								sty.FontSize(m0.statusFont),
								sty.FontWeight(500),
								sty.TextColor(func() sty.Color { return readTheme().MutedText }),
								sty.SingleLine(true),
							)
						})
					})
				}
			})
		})

		// Options list: rebuilds only when the items slice itself changes.
		ui.Dynamic(func() {
			curItems := readItems()
			s.press = -1
			s.dragging = false
			s.pressedChosen = false
			s.motion.Held = -1

			if len(curItems) == 0 {
				s.rects = nil
				s.disabled = nil
				s.ready = false
				s.started = false
				s.chosenRow = -1
				s.focusIdx = -1
				return
			}

			m := resolvedMetrics(ui.Untrack(readTheme))
			elems := make([]ui.Element, 0, len(curItems))
			s.disabled = make([]func() bool, len(curItems))

			listCol := ui.Column().Style(sty.Gap(m.rowGap), sty.Align(sty.Stretch))
			listCol.Children(func() {
				seen := make(map[string]bool, len(curItems))
				for i, item := range curItems {
					idx := i
					it := item
					disFn := itemDisabled(it)
					rowDisabled := func() bool { return cfg.isDisabled() || disFn() }
					s.disabled[idx] = rowDisabled

					key := "gg:choicecard-row:" + strconv.Itoa(idx)
					if it.ID != "" && !seen[it.ID] {
						seen[it.ID] = true
						key = "gg:choicecard-id:" + it.ID
					}

					el := optionRow(c, readTheme, tintFor, m, cfg, key, it, idx, selected, rowDisabled)
					elems = append(elems, el)
				}
			})

			rowDisabledAt := func(row int) bool {
				if row < 0 || row >= len(s.disabled) {
					return true
				}
				return ui.Untrack(s.disabled[row])
			}

			chooseRow := func(row int, focusEl bool) {
				if row < 0 || row >= len(elems) || rowDisabledAt(row) {
					return
				}
				if row != selected.Peek() {
					selected.Set(row)
					root.SetChanged()
				}
				if focusEl {
					elems[row].Focus()
				}
			}

			for i, el := range elems {
				idx := i
				el.OnClick(func() {
					if !s.dragging {
						chooseRow(idx, false)
					}
				})
				el.OnShortcut(0, ui.KeyDown, func() { chooseRow(nextRow(len(elems), rowDisabledAt, idx, 1), true) })
				el.OnShortcut(0, ui.KeyUp, func() { chooseRow(nextRow(len(elems), rowDisabledAt, idx, -1), true) })
				el.OnShortcut(0, ui.KeyHome, func() { chooseRow(edgeRow(len(elems), rowDisabledAt, false), true) })
				el.OnShortcut(0, ui.KeyEnd, func() { chooseRow(edgeRow(len(elems), rowDisabledAt, true), true) })
			}

			s.motion.Mount(root, elems, func() { selected.Get() }, func(now time.Time) bool {
				rects := s.rects
				if len(rects) != len(elems) {
					rects = make([]ui.Rect, len(elems))
				}
				ready := len(elems) > 0
				for i := range elems {
					r, ok := localBounds(elems[i], root)
					if !ok {
						ready = false
					}
					rects[i] = r
				}

				sel := selected.Get()
				if sel >= 0 && sel < len(rects) {
					s.chosenRow = sel
				} else {
					s.chosenRow = -1
				}

				if ready {
					s.rects = rects
					cc.track(s, elems, rects, now)
					s.ready = true
				} else if len(elems) > 0 && !s.requestedLayout {
					s.requestedLayout = true
					return true
				}

				inFlight := !s.flightUntil.IsZero() && now.Before(s.flightUntil)
				heldBloom := s.press >= 0 && (s.dragging || !s.pressedChosen || now.Sub(s.pressAt) >= motion.BloomDelay)
				active := heldBloom || inFlight
				res := fb.Resolve(fb.Read(cfg.feedbackSource), fb.Medium, fb.Medium, !cfg.isDisabled(), c.Preferences())

				if c.Preferences().ReduceMotion || res.Gain == 0 || s.chosenRow < 0 {
					s.grow, s.glass, s.followY, s.jelly = 0, 0, 0, 0
				} else {
					feedback.Update(s.motion, root, elems, false, active, 1)
					s.grow = feedback.Bloom.Peek() * res.Gain
					s.glass = feedback.Glass.Peek() * res.Gain

					pull := float32(0)
					followAnim := motion.FollowBack
					if s.press >= 0 && (s.pressedChosen || s.dragging) {
						pull = s.pointerY - s.grab - (s.y + s.h/2)
						followAnim = motion.Follow
					}
					follow.Animate(motion.Soft(pull, followMax), followAnim)
					s.followY = follow.Peek() * res.Gain

					// Elastic vertical stretch driven by travel velocity and drag pull;
					// springs back smoothly upon arrival via motion.Jelly.
					velocity := s.motion.CY.Velocity()
					stretch := abs(velocity) * jellySpeed
					if s.press >= 0 {
						stretch += abs(pull) * jellyPull
					}
					jelly.Set(min(stretch, jellyMax))
					s.jelly = jelly.Peek() * res.Gain
				}

				s.focusIdx = -1
				for i := range elems {
					if elems[i].FocusVisible() {
						s.focusIdx = i
					}
				}
				s.motion.Focus.Animate(boolFloat(s.focusIdx >= 0),
					ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
				s.focus = s.motion.Focus.Peek()

				return s.press >= 0 || inFlight || feedback.Moving() || !follow.Settled() || !jelly.Settled()
			}, func(p *ui.Painter) {
				t := ui.Untrack(readTheme)
				mt := resolvedMetrics(t)
				if w := weight(p); w > 0 {
					cc.paintLiftedLens(p, root, t, mt, s, lensMat, w)
				}
			})
		})
	})

	return *cc
}

// optionRow builds one selectable row. Title and description text remain
// completely stationary during hover, press, and selection transitions.
func optionRow(
	c *ui.Context,
	readTheme func() theme.Theme,
	tintFor func(theme.Theme) sty.Color,
	m metrics,
	cfg config,
	key string,
	it Item,
	idx int,
	selected *ui.Signal[int],
	disabled func() bool,
) ui.Element {
	chosen := func() bool { return selected.Get() == idx }
	labelFn := itemLabel(it)
	descFn := itemDescription(it)

	el := ui.ButtonBase().
		Key(key).
		Role(ui.RoleRadio).
		Checked(chosen).
		FocusRing(false).
		DimDisabled(false).
		Disabled(disabled).
		Style(
			sty.Padding(m.rowPadY, m.rowPadX),
			sty.Gap(m.colGap),
			sty.Align(sty.Center),
			sty.Cursor(sty.CursorPointer),
			sty.Radius(func() float32 {
				if cfg.pill {
					return 999
				}
				return m.itemRadius
			}),
			sty.Opacity(func() float32 {
				if disabled() {
					return 0.5
				}
				return 1
			}),
		)

	if it.LabelFunc != nil {
		el.Label(labelFn)
	} else if it.Label != "" {
		el.Label(it.Label)
	}

	hover := ui.NewSignal(false)
	el.OnHover(hover.Set)
	hoverMix := ui.NewAnimated(0, motion.Color)
	ui.Effect(func() {
		over := hover.Get()
		res := fb.Resolve(fb.Read(cfg.feedbackSource), fb.Medium, fb.Medium, !disabled(), c.Preferences())
		target := float32(0)
		if over && !chosen() && res.Hover != fb.None {
			target = 1
		}
		if res.Static || res.Hover == fb.None {
			hoverMix.Jump(target)
		} else {
			hoverMix.Animate(target, res.Fade(over, false))
		}
	})

	el.Style(sty.Background(func() sty.Color {
		hm := clamp(hoverMix.Get(), 0, 1)
		if hm <= 0.004 {
			return sty.Color{}
		}
		return readTheme().HoverFaint.Alpha(hm)
	}))

	// Indicator animation: circle fill and checkmark scale.
	target := func() float32 { return boolFloat(chosen()) }
	checkMix := ui.AnimateTo(target, motion.Color)
	checkPop := ui.AnimateTo(target, motion.Toggle)

	el.Children(func() {
		// Left circular radio/check indicator (default or custom icon/builder).
		selSpec := icon.Resolve(it.SelectedIconSpec, it.SelectedIcon)
		if !selSpec.IsSet() {
			selSpec = icon.Resolve(cfg.selectedIconSpec, cfg.selectedIcon)
		}
		unselSpec := icon.Resolve(it.UnselectedIconSpec, it.UnselectedIcon)
		if !unselSpec.IsSet() {
			unselSpec = icon.Resolve(cfg.unselectedIconSpec, cfg.unselectedIcon)
		}

		circle := ui.Box().Style(
			sty.Width(m.circle),
			sty.Height(m.circle),
			sty.Shrink(0),
			sty.Radius(m.circle/2),
			sty.Align(sty.Center),
			sty.Justify(sty.Center),
		).AccessHidden(true)

		switch {
		case cfg.indicator != nil:
			circle.Children(func() {
				cfg.indicator(chosen)
			})
		default:
			if !selSpec.IsSet() || !unselSpec.IsSet() {
				ui.Effect(func() {
					readTheme()
					checkMix.Get()
					checkPop.Get()
					hoverMix.Get()
					circle.Repaint()
				})
				circle.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					tint := tintFor(t)
					mix := clamp(checkMix.Peek(), 0, 1)
					pop := clamp(checkPop.Peek(), 0, 1.15)
					hm := clamp(hoverMix.Peek(), 0, 1)
					rad := min(r.W, r.H) / 2

					// Unselected translucent ring outline (when no custom unselected icon).
					if !unselSpec.IsSet() && mix < 0.99 {
						ringColor := t.Foreground.Alpha(0.32 + 0.14*hm)
						p.Border(r, ringColor.Alpha(1-mix), 1.5, rad)
					}

					// Selected accent badge with checkmark (when no custom selected icon).
					if !selSpec.IsSet() && pop > 0.02 {
						d := min(r.W, r.H) * min(pop, 1)
						badgeRect := ui.Rect{
							X: r.X + (r.W-d)/2,
							Y: r.Y + (r.H-d)/2,
							W: d,
							H: d,
						}
						badgeRad := d / 2
						topCol := tint.MixOklab(sty.RGB(255, 255, 255), 0.14).Alpha(mix)
						botCol := tint.MixOklab(sty.RGB(0, 0, 0), 0.12).Alpha(mix)
						p.FillGradient(badgeRect, ui.LinearGradient{
							Angle: 180,
							Stops: []ui.GradientStop{
								{Color: topCol, At: 0},
								{Color: botCol, At: 1},
							},
						}, badgeRad)
						p.Border(badgeRect, sty.RGB(255, 255, 255).Alpha(0.28*mix), 1, badgeRad)

						// Crisp checkmark drawn with ui.Path (never p.Line for diagonals).
						var path ui.Path
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						s := d * 0.24
						path.MoveTo(cx-s*0.95, cy+s*0.05)
						path.LineTo(cx-s*0.20, cy+s*0.80)
						path.LineTo(cx+s*1.05, cy-s*0.70)
						p.StrokePath(&path, max(1.8, d*0.09), t.PrimaryText.Alpha(mix))
					}
				})
			}

			if selSpec.IsSet() || unselSpec.IsSet() {
				iconSize := m.circle * 0.88
				circle.Children(func() {
					if unselSpec.IsSet() {
						unselSpec.Mount(icon.MountOptions{
							Size: iconSize,
							Color: func() sty.Color {
								t := readTheme()
								mix := clamp(checkMix.Get(), 0, 1)
								hm := clamp(hoverMix.Get(), 0, 1)
								return t.Foreground.Alpha((0.45 + 0.20*hm) * (1 - mix))
							},
						}).Style(sty.Position(sty.Absolute))
					}
					if selSpec.IsSet() {
						selSpec.Mount(icon.MountOptions{
							Size: iconSize,
							Color: func() sty.Color {
								t := readTheme()
								mix := clamp(checkMix.Get(), 0, 1)
								return tintFor(t).Alpha(mix)
							},
							Hovered: chosen,
						}).Style(
							sty.Position(sty.Absolute),
							sty.Scale(func() float32 {
								pop := clamp(checkPop.Get(), 0, 1.10)
								return 0.72 + 0.28*pop
							}),
						)
					}
				})
			}
		}

		// Right text column: stationary title + optional description.
		ui.Column().Style(sty.Gap(m.textGap), sty.Grow(1), sty.Shrink(1), sty.MinWidth(0)).Children(func() {
			if it.LabelFunc != nil {
				ui.Show(func() bool { return labelFn() != "" }, func() {
					ui.Text(labelFn).Style(
						sty.FontSize(m.itemFont),
						sty.FontWeight(600),
						sty.TextColor(func() sty.Color { return readTheme().Foreground }),
						sty.SingleLine(true),
						sty.Ellipsis("…"),
						sty.Shrink(1),
						sty.MinWidth(0),
					)
				})
			} else if it.Label != "" {
				ui.Text(it.Label).Style(
					sty.FontSize(m.itemFont),
					sty.FontWeight(600),
					sty.TextColor(func() sty.Color { return readTheme().Foreground }),
					sty.SingleLine(true),
					sty.Ellipsis("…"),
					sty.Shrink(1),
					sty.MinWidth(0),
				)
			}

			if it.DescriptionFunc != nil {
				ui.Show(func() bool { return descFn() != "" }, func() {
					ui.Text(descFn).Style(
						sty.FontSize(m.descFont),
						sty.FontWeight(400),
						sty.TextColor(func() sty.Color { return readTheme().MutedText }),
						sty.Shrink(1),
						sty.MinWidth(0),
					)
				})
			} else if it.Description != "" {
				ui.Text(it.Description).Style(
					sty.FontSize(m.descFont),
					sty.FontWeight(400),
					sty.TextColor(func() sty.Color { return readTheme().MutedText }),
					sty.Shrink(1),
					sty.MinWidth(0),
				)
			}
		})
	})

	return el
}

func (c *ChoiceCard) track(s *state, elems []ui.Element, rects []ui.Rect, now time.Time) {
	pressed := s.motion.Held

	switch {
	case s.press < 0:
		if pressed >= 0 && pressed < len(rects) {
			s.press = pressed
			s.pressedChosen = pressed == s.chosenRow
			s.pressAt = now
			py := s.motion.Point.Y
			s.startY = rects[pressed].Y + py
			s.pointerY = s.startY
			s.grab = 0
			if s.pressedChosen {
				y, h := s.y, s.h
				if !s.started {
					y, h = rects[pressed].Y, rects[pressed].H
				}
				s.grab = s.startY - (y + h/2)
			}
			s.dragging = false
		}
	case s.press >= len(elems):
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	case s.motion.Canceled:
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	case s.motion.Held < 0:
		if s.dragging {
			s.pointerY = rects[s.press].Y + s.motion.Point.Y
			if i, ok := nearest(rects, s.disabled, s.pointerY-s.grab); ok {
				if i != c.selected.Peek() {
					c.selected.Set(i)
					c.SetChanged()
				}
				s.chosenRow = i
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	default:
		py := s.motion.Point.Y
		s.pointerY = rects[s.press].Y + py
		if !s.dragging && abs(s.pointerY-s.startY) > dragThreshold {
			s.dragging = true
		}
	}

	if s.chosenRow < 0 || s.chosenRow >= len(rects) {
		return
	}

	i := s.chosenRow
	if s.press >= 0 && !s.dragging && s.press < len(rects) && (s.press >= len(s.disabled) || !ui.Untrack(s.disabled[s.press])) {
		if !s.started {
			s.motion.JumpRect(rects[i])
			s.x, s.y, s.w, s.h = s.motion.RectBounds()
		}
		i = s.press
	}

	target := rects[i]
	var spring ui.Animation
	if s.dragging {
		s.slideSet = false
		spring = motion.Track
		if n, ok := nearest(rects, s.disabled, s.pointerY-s.grab); ok {
			target = rects[n]
		}
		if len(rects) > 0 {
			center := clamp(s.pointerY-s.grab,
				rects[0].Y+target.H/2,
				rects[len(rects)-1].Y+rects[len(rects)-1].H-target.H/2)
			target.Y = center - target.H/2
		}
	} else {
		if !s.slideSet || target.Y != s.slideY || target.H != s.slideH {
			distance := max(abs((target.Y+target.H/2)-(s.y+s.h/2)), abs(target.H-s.h))
			s.slide = motion.SlideSpring(distance)
			s.slideY, s.slideH = target.Y, target.H
			s.slideSet = true
			if s.started && distance > 2 {
				s.flightUntil = now.Add(flightHold)
			}
		}
		spring = s.slide
	}

	if !s.started {
		s.motion.JumpRect(target)
		s.x, s.y, s.w, s.h = s.motion.RectBounds()
		s.started = true
		return
	}

	s.motion.MoveRect(target, spring, motion.SlideSize)
	s.x, s.y, s.w, s.h = s.motion.RectBounds()
}

func lensBox(r ui.Rect, s *state) ui.Rect {
	// Subtle lift bloom on press and elastic vertical stretch along motion.
	w := (s.w + 2*lensLiftPadX*s.grow) * (1 - 0.18*s.jelly)
	h := (s.h + 2*lensLiftPadY*s.grow) * (1 + s.jelly)
	cx := r.X + s.x + s.w/2
	cy := r.Y + s.y + s.h/2 + s.followY
	if w <= r.W {
		cx = clamp(cx, r.X+w/2, r.X+r.W-w/2)
	} else {
		cx = r.X + r.W/2
	}
	if h <= r.H {
		cy = clamp(cy, r.Y+h/2, r.Y+r.H-h/2)
	} else {
		cy = r.Y + r.H/2
	}
	return ui.Rect{
		X: cx - w/2,
		Y: cy - h/2,
		W: w,
		H: h,
	}
}

func lensRadii(box, cardRect ui.Rect, m metrics, pill bool) [4]float32 {
	if pill {
		return corner.Capsule(box.W, box.H)
	}
	inner := ui.Rect{X: box.X - cardRect.X, Y: box.Y - cardRect.Y, W: box.W, H: box.H}
	own := corner.Uniform(min(m.itemRadius, min(box.W, box.H)/2))
	return corner.ConcentricRadii(inner, cardRect.W, cardRect.H, corner.Uniform(m.radius), own)
}

func (c *ChoiceCard) paintLiftedLens(p *ui.Painter, root ui.Element, t theme.Theme, m metrics, s *state, lens ui.Material, weight float32) {
	if s.chosenRow < 0 {
		return
	}
	lb := root.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return
	}
	lifted.Paint(p, lifted.OverlaySpec{
		Resolve: func() (lifted.Geometry, bool) {
			lb := root.LayoutBounds()
			if lb.W <= 0 || lb.H <= 0 {
				return lifted.Geometry{}, false
			}
			cardRect := ui.Rect{W: lb.W, H: lb.H}
			box := lensBox(cardRect, s)
			return lifted.Geometry{
				Host:  root,
				Box:   box,
				Radii: lensRadii(box, cardRect, m, c.cfg.pill),
			}, true
		},
		Bloom:  weight,
		Pane:   lens,
		Shadow: true,
		Shade:  t.Shade,
	})
}

func (c *ChoiceCard) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, lens ui.Material, weight float32) {
	if ui.Untrack(c.cfg.resolveSkin) == skinSolid {
		face.TrayEdge(p, r, corner.Uniform(m.radius), t)
	}
	if !s.ready || s.chosenRow < 0 || s.w <= 0 || s.h <= 0 {
		return
	}

	box := lensBox(r, s)
	radii := lensRadii(box, r, m, c.cfg.pill)
	c.paintRestingLens(p, box, radii, t, s, lens, weight)

	// Keyboard focus ring on the focused option row.
	if s.focus <= 0.01 || s.focusIdx < 0 || s.focusIdx >= len(s.rects) {
		return
	}
	fr := s.rects[s.focusIdx]
	fbox := ui.Rect{X: r.X + fr.X, Y: r.Y + fr.Y, W: fr.W, H: fr.H}
	fradii := lensRadii(fbox, r, m, c.cfg.pill)
	if ui.Untrack(c.cfg.resolveSkin) == skinSolid {
		off, width := float32(1), float32(2)
		outer := ui.Rect{X: fbox.X - off - width, Y: fbox.Y - off - width, W: fbox.W + 2*(off+width), H: fbox.H + 2*(off+width)}
		inner := ui.Rect{X: fbox.X - off, Y: fbox.Y - off, W: fbox.W + 2*off, H: fbox.H + 2*off}
		corner.Stroke(p, outer, addRadii(fradii, off+width), width, t.FocusLine.Alpha(s.focus))
		corner.Stroke(p, inner, addRadii(fradii, off), off, t.Background.Alpha(s.focus))
		return
	}
	corner.Fill(p, fbox, fradii, t.Foreground.Alpha(0.08*s.focus))
}

// paintRestingLens draws the thin resting full-row glass capsule with a subtle
// specular edge highlight (or Flat selection when Highlight(Flat) is set), and
// hands off cleanly as the lifted refractive overlay takes over on press/slide.
func (c *ChoiceCard) paintRestingLens(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, s *state, lens ui.Material, weight float32) {
	if weight >= 1 {
		return
	}
	rest := 1 - weight
	prefs := p.Preferences()
	activeSkin := ui.Untrack(c.cfg.resolveSkin)
	mode := s.highlight

	if mode == Flat || prefs.ReduceTransparency || prefs.HighContrast {
		face.FlatSelection(p, box, radii, sty.Transparent, weight)
		return
	}

	if activeSkin == skinCustom && lens != nil {
		lifted.PaintBase(p, lens, box, radii, weight)
		paintThinRim(p, box, radii, t, rest)
		return
	}

	if activeSkin == skinSolid && !t.FlatSurface {
		radius := max(radii[0], radii[1], radii[2], radii[3])
		p.Shadow(box, radius, 0, 2, 6, 0, t.Contact.Alpha(0.8*rest))
		pillFill, pillRim := face.SelectionColors(t)
		face.LiftedControl(p, box, radii, t, pillFill.Alpha(0.75*rest), t.Edge.Alpha(rest), pillRim.Alpha(rest), s.glass)
		return
	}

	// Liquid / Lens / FlatSurface Glass mode: thin translucent glass lens with
	// subtle specular rim, matching the full-row glass lens design.
	if lens != nil && !t.FlatSurface {
		lifted.PaintBase(p, lens, box, radii, weight)
	}
	paintThinRim(p, box, radii, t, rest)
}

func paintThinRim(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, alpha float32) {
	if alpha <= 0.01 {
		return
	}
	washAlpha := float32(0.14)
	sheenTop := float32(0.18)
	rimAlpha := float32(0.32)
	if t.Dark {
		washAlpha = 0.08
		sheenTop = 0.12
		rimAlpha = 0.28
	}
	white := sty.RGB(255, 255, 255)
	corner.Fill(p, box, radii, white.Alpha(washAlpha*alpha))
	corner.Clip(p, box, radii, func() {
		p.FillGradient(box, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: white.Alpha(sheenTop * alpha), At: 0},
				{Color: white.Alpha(sheenTop * 0.28 * alpha), At: 0.35},
				{Color: sty.Transparent, At: 0.78},
			},
		}, 0)
	})
	corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), white.Alpha(rimAlpha*alpha))
}

func materialsFor(t theme.Theme, s skin, custom Face) (ui.Material, ui.Material) {
	switch s {
	case skinLiquid:
		return face.Liquid{Style: glass.Regular, Interactive: true},
			face.Liquid{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
				Style: liquid.Regular, Refraction: 32, Bezel: 18, Specular: true, Interactive: true,
			}, liquid.Material{
				Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true, Nested: true,
			}
	case skinCustom:
		if custom != nil {
			return custom(t)
		}
	}
	return nil, nil
}

func successColor(t theme.Theme) sty.Color {
	if t.Dark {
		return sty.Oklch(0.72, 0.16, 150)
	}
	return sty.Oklch(0.55, 0.16, 150)
}

func localBounds(e, of ui.Element) (ui.Rect, bool) {
	b, o := e.LayoutBounds(), of.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || o.W <= 0 || o.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - o.X, Y: b.Y - o.Y, W: b.W, H: b.H}, true
}

func nearest(rects []ui.Rect, disabled []func() bool, y float32) (int, bool) {
	best, found := -1, false
	dist := float32(0)
	for i, r := range rects {
		if r.H <= 0 || i < len(disabled) && ui.Untrack(disabled[i]) {
			continue
		}
		d := abs(r.Y + r.H/2 - y)
		if !found || d < dist {
			best, dist, found = i, d, true
		}
	}
	return best, found
}

func nextRow(n int, disabled func(int) bool, i, d int) int {
	if n == 0 {
		return -1
	}
	for k := 1; k <= n; k++ {
		j := ((i+d*k)%n + n) % n
		if !disabled(j) {
			return j
		}
	}
	return i
}

func edgeRow(n int, disabled func(int) bool, last bool) int {
	if last {
		for i := n - 1; i >= 0; i-- {
			if !disabled(i) {
				return i
			}
		}
		return n - 1
	}
	for i := range n {
		if !disabled(i) {
			return i
		}
	}
	return 0
}

func addRadii(r [4]float32, delta float32) [4]float32 {
	return [4]float32{r[0] + delta, r[1] + delta, r[2] + delta, r[3] + delta}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
