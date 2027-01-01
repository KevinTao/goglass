// Package route draws Solid Glass's hop-by-hop route & chain visualizer —
// glass node capsules linked by animated luminous connectors — for mygo's
// native UI.
//
// It is designed to be general-purpose: proxy/network chains, distributed
// request traces, deployment pipelines, or logistics hops.
//
//	route.New([]route.Node{
//		{ID: "local", Title: "Local", Subtitle: "Shanghai", Kind: route.KindOrigin, Status: route.StatusActive},
//		{ID: "relay", Title: "HK IPLC 01", Subtitle: "VLESS", Badge: "24 ms", Kind: route.KindHop, Status: route.StatusActive},
//		{ID: "exit", Title: "Tokyo Exit", Subtitle: "Direct", Badge: "48 ms", Kind: route.KindTerminal, Status: route.StatusActive},
//	}, route.Direction(route.Auto), route.Animated(true))
//
// Every surface honours Solid Glass's material faces (Solid, Liquid, Lens,
// LiquidWith) as well as ReduceMotion and ReduceTransparency.
package route

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Orientation controls how route nodes are laid out.
type Orientation int

const (
	// Horizontal lays nodes out left-to-right (supporting horizontal scroll or
	// middle-node collapse via MaxVisible).
	Horizontal Orientation = iota
	// Vertical stacks nodes top-to-bottom (recommended for narrow containers or
	// long node names).
	Vertical
	// Auto switches between Horizontal and Vertical based on container width
	// and node count.
	Auto
)

func (o Orientation) String() string {
	switch o {
	case Horizontal:
		return "horizontal"
	case Vertical:
		return "vertical"
	case Auto:
		return "auto"
	}
	return "orientation(" + strconv.Itoa(int(o)) + ")"
}

func (o Orientation) apply(cfg *config) { cfg.direction = o }

// Size selects the node capsule density, typography, and connector spacing.
type Size int

const (
	// SM draws compact route capsules (default min width 96 DIPs).
	SM Size = iota
	// MD draws standard route capsules (default min width 120 DIPs): the default.
	MD
	// LG draws spacious route capsules (default min width 144 DIPs).
	LG
)

// Sizes lists all route sizes.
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

func (s Size) apply(cfg *config) { cfg.size = s }

// Kind describes a node's role in the chain, determining its default visual
// weight and decoration.
type Kind int

const (
	// KindOrigin marks the starting point of the route (e.g. local device).
	KindOrigin Kind = iota
	// KindHop marks an intermediate hop (e.g. ingress, relay, stage).
	KindHop
	// KindTerminal marks the destination/exit node with an accented border.
	KindTerminal
)

// Status describes the health or connection state of a node or edge.
type Status int

const (
	// StatusIdle is an inactive or neutral state.
	StatusIdle Status = iota
	// StatusActive indicates a healthy, active connection (enables pulse flow).
	StatusActive
	// StatusPending indicates an in-progress probe or connection (breathing).
	StatusPending
	// StatusWarning indicates elevated latency or a degraded hop.
	StatusWarning
	// StatusError indicates a timeout, unreachable hop, or routing loop.
	StatusError
)

// Node describes one hop in a route chain.
type Node struct {
	// ID uniquely identifies this node (used for animation keys and callbacks).
	ID string
	// Title is the primary label (e.g. "HK IPLC 01", "Local").
	Title string
	// TitleFunc, when non-nil, dynamically supplies the node title in place
	// without rebuilding the node capsule.
	TitleFunc func() string
	// Subtitle is an optional muted secondary line (e.g. "VLESS", "Shanghai").
	Subtitle string
	// SubtitleFunc, when non-nil, dynamically supplies the node subtitle in place.
	SubtitleFunc func() string
	// Badge is an optional compact trailing pill (e.g. "Entry", "Exit", "42 ms").
	Badge string
	// BadgeFunc, when non-nil, dynamically supplies the node badge text in place.
	BadgeFunc func() string
	// BadgeTint optionally colors the badge; zero value uses the theme default.
	BadgeTint sty.Color
	// Icon is optional raw SVG bytes rendered as the node's leading glyph.
	Icon []byte
	// Kind selects Origin, Hop, or Terminal visual styling.
	Kind Kind
	// Status selects Idle, Active, Pending, Warning, or Error visual styling.
	Status Status
	// Tooltip is optional hover/focus detail text.
	Tooltip string
	// Disabled dims the node and prevents click interaction.
	Disabled bool
	// DisabledFunc, when non-nil, dynamically controls whether this node is
	// disabled in place.
	DisabledFunc func() bool
}

func (nd Node) resolveTitle() string {
	if nd.TitleFunc != nil {
		return nd.TitleFunc()
	}
	return nd.Title
}

func (nd Node) resolveSubtitle() string {
	if nd.SubtitleFunc != nil {
		return nd.SubtitleFunc()
	}
	return nd.Subtitle
}

func (nd Node) resolveBadge() string {
	if nd.BadgeFunc != nil {
		return nd.BadgeFunc()
	}
	return nd.Badge
}

func (nd Node) isDisabled() bool {
	if nd.DisabledFunc != nil {
		return nd.DisabledFunc()
	}
	return nd.Disabled
}

// Edge optionally customizes the connector between adjacent nodes (i -> i+1).
type Edge struct {
	// Label is an optional compact annotation on the connector (e.g. protocol or RTT).
	Label string
	// Status overrides the connector state; zero value (StatusIdle) inherits
	// the downstream node's status.
	Status Status
	// Dashed draws the connector as a dashed line (e.g. direct, fallback, or error).
	Dashed bool
}

// Route is a built route element.
type Route struct {
	ui.Element
	state *routeState
}

// SetNodes updates the route while retaining expansion state and parsed icons.
func (r Route) SetNodes(nodes []Node) { r.state.nodes.Set(nodes) }

// Option configures a Route before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Skin selects the surface skin (Solid, Liquid, or Lens) and updates in place
// without rebuilding the route subtree when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws node capsules in Solid Glass (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws node capsules on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws node capsules with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws node capsules with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
		cfg.skin = skinCustom
		cfg.face = m
	})
}

// Direction sets the layout orientation (Horizontal, Vertical, or Auto).
func Direction(o Orientation) Option {
	return optionFunc(func(cfg *config) { cfg.direction = o })
}

// AutoVerticalBelow sets the container width threshold in DIPs below which
// Auto orientation switches to Vertical when there are 3 or more nodes
// (460 DIPs by default).
func AutoVerticalBelow(width float32) Option {
	return optionFunc(func(cfg *config) {
		if width > 0 {
			cfg.autoVerticalBelow = width
		}
	})
}

// MaxVisible limits how many nodes are directly shown in Horizontal mode.
// When len(nodes) > n and n > 0, middle nodes collapse into a "+K" capsule.
// Passing 0 (the default) disables collapsing and allows horizontal scrolling.
// Accepts a static int, *ui.Signal[int], *ui.Memo[int], or func() int.
func MaxVisible[V values.IntValue](n V) Option {
	fn := values.Int(n)
	return optionFunc(func(cfg *config) { cfg.maxVisible = fn })
}

// MinNodeWidth sets the minimum width in DIPs of each node capsule in
// Horizontal mode (defaults: SM 96, MD 120, LG 144).
func MinNodeWidth(w float32) Option {
	return optionFunc(func(cfg *config) {
		if w >= 0 {
			cfg.minNodeWidth = w
			cfg.minNodeWidthSet = true
		}
	})
}

// MaxNodeWidth sets the maximum width in DIPs of each node capsule so a single
// node cannot stretch excessively wide.
func MaxNodeWidth(w float32) Option {
	return optionFunc(func(cfg *config) {
		if w >= 0 {
			cfg.maxNodeWidth = w
		}
	})
}

// Animated enables or disables flowing pulse and breathing animations on active
// and pending connectors/nodes (true by default; always paused under
// ReduceMotion).
func Animated(on bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = on })
}

// Accent sets the primary highlight color for flowing pulses, terminal borders,
// and selection rings (defaults to theme.Progress).
func Accent(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.accent = color })
}

// Edges provides optional per-segment connector overrides between nodes[i] and
// nodes[i+1].
func Edges(edges []Edge) Option {
	return optionFunc(func(cfg *config) { cfg.edges = edges })
}

// ShowIndex displays 1-based hop numbers on intermediate (KindHop) nodes.
func ShowIndex(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showIndex = show })
}

// Selected highlights the node at index (-1 for no selection).
// Route is a controlled component: clicking a node invokes OnSelect without
// automatically writing to index.
func Selected(index *ui.Signal[int]) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// OnSelect runs fn with the clicked node's index in nodes.
// To update the highlighted node, write back to the Selected signal inside fn.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// OnExpand runs fn when the user clicks the "+K" collapsed-hops capsule.
// When omitted, clicking "+K" expands the collapsed hops in place.
func OnExpand(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onExpand = fn })
}

// Name sets the accessible name of the route container ("Route" by default).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Feedback configures the route nodes' hover and decorative press/follow intensity.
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
	policy            face.SurfacePolicy
	size              Size
	direction         Orientation
	autoVerticalBelow float32
	maxVisible        func() int
	minNodeWidth      float32
	minNodeWidthSet   bool
	maxNodeWidth      float32
	animated          bool
	accent            sty.Color
	edges             []Edge
	showIndex         bool
	selected          *ui.Signal[int]
	onSelect          func(int)
	onExpand          func()
	name              func() string
	skin              skin
	skinFn            func() theme.Skin
	face              ui.Material
	feedbackSource    feedback.Source
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.face != nil {
		return skinCustom
	}
	if cfg.skinFn != nil {
		switch cfg.skinFn() {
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

type metrics struct {
	minNodeW   float32
	padX       float32
	padY       float32
	gap        float32
	radius     float32
	titleFont  float32
	subFont    float32
	badgeFont  float32
	badgePadX  float32
	badgePadY  float32
	iconSize   float32
	dotSize    float32
	indexSize  float32
	edgeH      float32
	edgeHLabel float32
	edgeV      float32
	edgeVLabel float32
	lineW      float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{
			minNodeW:   96,
			padX:       9,
			padY:       6,
			gap:        6,
			radius:     10,
			titleFont:  12,
			subFont:    10.5,
			badgeFont:  10,
			badgePadX:  5,
			badgePadY:  1.5,
			iconSize:   14,
			dotSize:    7,
			indexSize:  16,
			edgeH:      26,
			edgeHLabel: 46,
			edgeV:      20,
			edgeVLabel: 26,
			lineW:      3.0,
		}
	case LG:
		return metrics{
			minNodeW:   144,
			padX:       14,
			padY:       10,
			gap:        9,
			radius:     14,
			titleFont:  14,
			subFont:    12,
			badgeFont:  11,
			badgePadX:  7,
			badgePadY:  2.5,
			iconSize:   18,
			dotSize:    9,
			indexSize:  20,
			edgeH:      34,
			edgeHLabel: 58,
			edgeV:      24,
			edgeVLabel: 32,
			lineW:      4.0,
		}
	default: // MD
		return metrics{
			minNodeW:   120,
			padX:       12,
			padY:       8,
			gap:        8,
			radius:     12,
			titleFont:  13,
			subFont:    11,
			badgeFont:  10.5,
			badgePadX:  6,
			badgePadY:  2,
			iconSize:   16,
			dotSize:    8,
			indexSize:  18,
			edgeH:      30,
			edgeHLabel: 52,
			edgeV:      22,
			edgeVLabel: 28,
			lineW:      3.5,
		}
	}
}

type routeState struct {
	nodes         *ui.Signal[[]Node]
	expanded      *ui.Signal[bool]
	expandInit    bool
	lastHead      int
	lastTail      int
	lastNodeCount int
	collapseW     float32
	midExpandedW  float32
	icons         map[string]*cachedIcon
}

type cachedIcon struct {
	svg  *ui.SVG
	used bool
}

var expandAnim = ui.Animation{
	Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.06},
}

const (
	defaultAutoVerticalBelow float32 = 460
	flowPeriodMs             int64   = 1600
	breathPeriodMs           int64   = 1800
	hopPhaseOffset           float64 = 0.18
)

func (st *routeState) icon(raw []byte) *ui.SVG {
	if len(raw) == 0 {
		return nil
	}
	if st != nil {
		if icon := st.icons[string(raw)]; icon != nil {
			icon.used = true
			return icon.svg
		}
	}
	parsed, _ := ui.ParseSVG(raw)
	if st != nil {
		if st.icons == nil {
			st.icons = make(map[string]*cachedIcon)
		}
		st.icons[string(raw)] = &cachedIcon{svg: parsed, used: true}
	}
	return parsed
}

// Keep parsed icons shared by the nodes built this frame.
func (st *routeState) pruneIcons() {
	for key, icon := range st.icons {
		if !icon.used {
			delete(st.icons, key)
			continue
		}
		icon.used = false
	}
	if len(st.icons) == 0 {
		st.icons = nil
	}
}

// New builds a route chain visualizer for nodes.
func New(nodes []Node, opts ...Option) Route {
	c := ui.Current()
	cfg := config{
		size:              MD,
		direction:         Horizontal,
		autoVerticalBelow: defaultAutoVerticalBelow,
		animated:          true,
		maxVisible:        func() int { return 0 },
		name:              func() string { return "Route" },
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	if cfg.minNodeWidthSet {
		m.minNodeW = cfg.minNodeWidth
	}

	root := ui.Column().Style(sty.Width(sty.Fill)).
		Role(ui.RoleNavigation).Label(func() string {
		if cfg.name != nil {
			if s := cfg.name(); s != "" {
				return s
			}
		}
		return "Route"
	}).Style(sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !root.Valid() {
		return Route{Element: root}
	}

	st := &routeState{nodes: ui.NewSignalFunc(nodes, func(a, b []Node) bool { return false }), expanded: ui.NewSignal(false)}
	size := root.Size()
	verticalMode := ui.NewMemo(func() bool {
		if cfg.direction == Vertical {
			return true
		}
		if cfg.direction == Horizontal || len(st.nodes.Get()) <= 2 {
			return false
		}
		w := size.Get().Width
		if w <= 0 {
			w = c.Size().Get().Width
		}
		return w > 0 && w < cfg.autoVerticalBelow
	})
	expand := ui.NewAnimated(1, expandAnim)
	root.Children(func() {
		ui.Dynamic(func() {
			nodes := st.nodes.Get()
			if len(nodes) == 0 {
				st.icons = nil
				return
			}
			vertical := verticalMode.Get()
			limit := max(0, cfg.maxVisible())
			hopNums := make([]int, len(nodes))
			hopCount := 0
			for i, nd := range nodes {
				if nd.Kind == KindHop {
					hopCount++
					hopNums[i] = hopCount
				}
			}

			// Determine collapse split and animate collapse <-> expand transitions.
			canCollapse := !vertical && limit > 0 && len(nodes) > limit
			head, tail := 0, 0
			if canCollapse {
				head = (limit + 1) / 2
				if head < 1 {
					head = 1
				}
				tail = max(limit-head, 0)
				if st != nil {
					st.lastHead = head
					st.lastTail = tail
					st.lastNodeCount = len(nodes)
				}
			} else if !vertical && st != nil && st.lastNodeCount == len(nodes) && st.lastHead > 0 && st.lastHead+st.lastTail < len(nodes) {
				head = st.lastHead
				tail = st.lastTail
			}
			hasSplit := !vertical && head > 0 && head+tail < len(nodes)
			midStart := head
			midEnd := len(nodes) - tail
			wantCollapsed := canCollapse && !st.expanded.Get()

			targetExpand := float32(1)
			if wantCollapsed {
				targetExpand = 0
			}
			if !hasSplit || !st.expandInit || !cfg.animated || c.Preferences().ReduceMotion {
				st.expandInit = true
				expand.Jump(targetExpand)
			} else {
				expand.Set(targetExpand)
			}
			useHScroll := !vertical && len(nodes) >= 3 && (limit == 0 || hasSplit)
			var container ui.Element
			switch {
			case vertical:
				container = ui.Column().Style(sty.Width(sty.Fill), sty.Align(sty.Center))
			case useHScroll:
				container = ui.Row().Style(sty.Overflow(sty.ScrollX), sty.Width(sty.Fill), sty.Align(sty.Center))
			default:
				container = ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center))
			}

			container.Children(func() {
				type phase struct{ collapsed, expanded bool }
				ui.DynamicOn(func() phase {
					return phase{hasSplit && expand.Get() <= .005 && wantCollapsed, !hasSplit || expand.Get() >= .995 && !wantCollapsed}
				}, func(state phase) {
					fullyCollapsed, fullyExpanded := state.collapsed, state.expanded
					defer st.pruneIcons()

					if !hasSplit {
						for i, nd := range nodes {
							if i > 0 {
								edgeCfg := resolveEdge(cfg.edges, nodes, false, i-1, false, i, StatusIdle)
								drawEdge(readTheme, m, cfg, edgeCfg, i-1, vertical)
							}
							stretch := !vertical && (len(nodes) <= 2 || !useHScroll)
							drawNodeCapsule(c, readTheme, m, cfg, nd, st.icon(nd.Icon), i, hopNums[i], vertical, stretch)
						}
						return
					}

					midCount := midEnd - midStart
					midStatus := aggregateStatus(nodes[midStart:midEnd])

					// Head nodes [0 .. midStart).
					for i := 0; i < midStart; i++ {
						if i > 0 {
							edgeCfg := resolveEdge(cfg.edges, nodes, false, i-1, false, i, StatusIdle)
							drawEdge(readTheme, m, cfg, edgeCfg, i-1, false)
						}
						nd := nodes[i]
						drawNodeCapsule(c, readTheme, m, cfg, nd, st.icon(nd.Icon), i, hopNums[i], false, false)
					}

					// Middle slot: collapsed "+K", expanded hops, or symmetric outward transition.
					// The incoming edge (before the middle slot) and outgoing edge (after the
					// middle slot) stay outside the slot at ZIndex(0) so edges never overlap
					// nodes and "+K" stays dead-center inside the slot without jitter.
					inEdgeCfg := resolveEdge(cfg.edges, nodes, false, midStart-1, fullyCollapsed, midStart, midStatus)
					if fullyCollapsed {
						inEdgeCfg = resolveEdge(cfg.edges, nodes, false, midStart-1, true, -1, midStatus)
					}
					drawEdge(readTheme, m, cfg, inEdgeCfg, midStart-1, false)

					switch {
					case fullyCollapsed:
						colBtn := drawCollapseCapsule(c, readTheme, m, cfg, midCount, midStatus, st)
						measureWidth(colBtn, &st.collapseW)
					case fullyExpanded:
						midGroup := ui.Row().Style(sty.Align(sty.Center), sty.Shrink(0), sty.ZIndex(1))
						midGroup.Children(func() {
							for i := midStart; i < midEnd; i++ {
								if i > midStart {
									edgeCfg := resolveEdge(cfg.edges, nodes, false, i-1, false, i, StatusIdle)
									drawEdge(readTheme, m, cfg, edgeCfg, i-1, false)
								}
								nd := nodes[i]
								drawNodeCapsule(c, readTheme, m, cfg, nd, st.icon(nd.Icon), i, hopNums[i], false, false)
							}
						})
						measureWidth(midGroup, &st.midExpandedW)

					default:
						progress := func() float32 { return motion.Clamp01(expand.Get()) }
						colW := float32(46)
						expW := float32(midCount)*m.minNodeW + float32(max(midCount-1, 0))*m.edgeH
						if st != nil {
							if st.collapseW > 0 {
								colW = st.collapseW
							}
							if st.midExpandedW > 0 {
								expW = st.midExpandedW
							}
						}
						slotW := func() float32 { return max(colW+(expW-colW)*progress(), 0) }

						// Center-justified ClipX row reveals middle hops symmetrically outward
						// from the "+K" capsule to both left and right, with zero vertical scale
						// change so the capsule never jitters vertically.
						slot := ui.Row().Style(sty.Width(slotW), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Overflow(sty.ClipX), sty.Shrink(0), sty.ZIndex(1))
						slot.Children(func() {
							midAlpha := func() float32 { return motion.Clamp01((progress() - .06) / .74) }
							midScaleX := func() float32 { return .94 + .06*progress() }
							midGroup := ui.Row().Style(sty.Align(sty.Center), sty.Shrink(0), sty.Opacity(midAlpha), sty.ScaleX(midScaleX), sty.ScaleY(1))
							midGroup.Children(func() {
								for i := midStart; i < midEnd; i++ {
									if i > midStart {
										edgeCfg := resolveEdge(cfg.edges, nodes, false, i-1, false, i, StatusIdle)
										drawEdge(readTheme, m, cfg, edgeCfg, i-1, false)
									}
									nd := nodes[i]
									drawNodeCapsule(c, readTheme, m, cfg, nd, st.icon(nd.Icon), i, hopNums[i], false, false)
								}
							})
							measureWidth(midGroup, &st.midExpandedW)

							ui.Show(func() bool { return progress() < .55 }, func() {
								colAlpha := func() float32 { return motion.Clamp01(1 - progress()/.45) }
								colScale := func() float32 { return 1 - .14*motion.Clamp01(progress()/.45) }
								overlay := ui.Row().Style(sty.Position(sty.Absolute), sty.Top(0), sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Opacity(colAlpha), sty.ScaleX(colScale), sty.ScaleY(1), sty.ZIndex(2))
								overlay.Children(func() {
									drawCollapseCapsule(c, readTheme, m, cfg, midCount, midStatus, st)
								})
							})
						})
					}

					// Tail nodes [midEnd .. len(nodes)).
					for i := midEnd; i < len(nodes); i++ {
						var edgeCfg Edge
						if i == midEnd && fullyCollapsed {
							edgeCfg = resolveEdge(cfg.edges, nodes, true, -1, false, i, midStatus)
						} else {
							edgeCfg = resolveEdge(cfg.edges, nodes, false, i-1, false, i, StatusIdle)
						}
						drawEdge(readTheme, m, cfg, edgeCfg, i-1, false)
						nd := nodes[i]
						drawNodeCapsule(c, readTheme, m, cfg, nd, st.icon(nd.Icon), i, hopNums[i], false, false)
					}
				})
			})
		})
	})
	return Route{Element: root, state: st}
}

func measureWidth(el ui.Element, dst *float32) {
	size := el.Size()
	ui.Effect(func() {
		if w := size.Get().Width; w > 0 {
			*dst = w
		}
	})
}

func resolveEdge(edges []Edge, nodes []Node, prevCollapse bool, prevIdx int, curCollapse bool, curIdx int, collapseSt Status) Edge {
	if prevCollapse || curCollapse {
		st := collapseSt
		if !curCollapse && curIdx >= 0 && curIdx < len(nodes) {
			st = nodes[curIdx].Status
		}
		return Edge{Status: st, Dashed: true}
	}
	var e Edge
	if prevIdx >= 0 && prevIdx < len(edges) {
		e = edges[prevIdx]
	}
	if e.Status == StatusIdle && curIdx >= 0 && curIdx < len(nodes) {
		e.Status = nodes[curIdx].Status
	}
	return e
}

func aggregateStatus(nodes []Node) Status {
	best := StatusIdle
	rank := func(s Status) int {
		switch s {
		case StatusError:
			return 4
		case StatusWarning:
			return 3
		case StatusPending:
			return 2
		case StatusActive:
			return 1
		default:
			return 0
		}
	}
	for _, nd := range nodes {
		if rank(nd.Status) > rank(best) {
			best = nd.Status
		}
	}
	return best
}

func statusColor(t theme.Theme, accent sty.Color, st Status) sty.Color {
	switch st {
	case StatusActive:
		return accent
	case StatusPending:
		return accent
	case StatusWarning:
		if t.Dark {
			return sty.Oklch(0.78, 0.15, 78)
		}
		return sty.Oklch(0.62, 0.16, 75)
	case StatusError:
		return t.Destructive
	default:
		return t.MutedText
	}
}

func nodeKey(nd Node, idx int) string {
	if nd.ID != "" {
		return nd.ID
	}
	return strconv.Itoa(idx)
}

func nodeAccessLabel(nd Node) string {
	label := nd.resolveTitle()
	if label == "" {
		label = nd.ID
	}
	if badge := nd.resolveBadge(); badge != "" {
		if label != "" {
			label += " (" + badge + ")"
		} else {
			label = badge
		}
	}
	return label
}

func accentFor(cfg config, t theme.Theme) sty.Color {
	if cfg.accent.A != 0 {
		return cfg.accent
	}
	return t.Progress
}

type capsulePane struct {
	readTheme  func() theme.Theme
	cfg        config
	m          metrics
	isTerminal bool
	isSelected func() bool
}

func (cp capsulePane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		return
	}
	t := ui.Untrack(cp.readTheme)
	accent := accentFor(cp.cfg, t)
	sel := cp.isSelected != nil && ui.Untrack(cp.isSelected)
	if mat := capsuleMaterial(cp.cfg, cp.m, t, accent, cp.isTerminal, sel, false); mat != nil {
		mat.PaintMaterial(p, r, radii)
		return
	}
	if t.ControlBlur > 0 {
		glass.Blur{Radius: t.ControlBlur}.PaintMaterial(p, r, radii)
	}
}

func hasGlassSkin(cfg config) bool {
	sk := ui.Untrack(cfg.resolveSkin)
	return sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil)
}

func drawNodeCapsule(
	c *ui.Context,
	readTheme func() theme.Theme,
	m metrics,
	cfg config,
	nd Node,
	icon *ui.SVG,
	idx int,
	hopNum int,
	vertical bool,
	stretch bool,
) {
	canEnable := nd.DisabledFunc != nil || !nd.Disabled
	clickable := cfg.onSelect != nil && canEnable
	isSelected := func() bool { return cfg.selected != nil && cfg.selected.Get() == idx }
	isTerminal := nd.Kind == KindTerminal
	key := nodeKey(nd, idx)

	var box ui.Element
	if clickable {
		box = ui.ButtonBase().Disabled(nd.isDisabled).Style(sty.Align(sty.Center), sty.Cursor(sty.CursorPointer)).
			FocusRing(false).
			Label(func() string { return nodeAccessLabel(nd) })
	} else {
		box = ui.Box().Style(sty.Align(sty.Center)).
			Role(ui.RoleGroup).
			Label(func() string { return nodeAccessLabel(nd) })
	}
	box.Key(key).AccessSelected(isSelected).Style(sty.Padding(m.padY, m.padX), sty.Radius(m.radius))

	if vertical {
		box.Style(sty.Width(sty.Fill))
		if cfg.maxNodeWidth > 0 {
			box.Style(sty.MaxWidth(cfg.maxNodeWidth))
		}
	} else {
		if m.minNodeW > 0 {
			box.Style(sty.MinWidth(m.minNodeW))
		}
		if cfg.maxNodeWidth > 0 {
			box.Style(sty.MaxWidth(cfg.maxNodeWidth))
		}
		if stretch {
			box.Style(sty.Grow(1), sty.Shrink(1))
		} else {
			box.Style(sty.Shrink(0))
		}
	}

	if nd.Tooltip != "" {
		box.Tooltip(nd.Tooltip)
	}
	box.Style(sty.Opacity(func() float32 {
		if nd.isDisabled() {
			return 0.5
		}
		return 1
	}))

	hover := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	box.OnHover(hover.Set).OnPress(pressed.Set)
	hoverAmt := ui.AnimateTo(func() float32 {
		return motion.Bool(hover.Get() && clickable && !nd.isDisabled() && feedback.Read(cfg.feedbackSource).Hover != feedback.None)
	}, motion.Color)
	ui.Effect(func() { readTheme(); cfg.resolveSkin(); isSelected(); hoverAmt.Get(); box.Repaint() })
	track := glow.TrackFeedback(box, cfg.feedbackSource)
	box.Style(sty.ZIndex(func() int {
		if pressed.Get() {
			return 2
		}
		return 1
	}))
	box.Material(capsulePane{
		readTheme:  readTheme,
		cfg:        cfg,
		m:          m,
		isTerminal: isTerminal,
		isSelected: isSelected,
	})

	box.Style(sty.Dynamic(func() sty.Attr {
		return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
	}))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		selected := ui.Untrack(isSelected)
		hasGlass := hasGlassSkin(cfg)
		accent := accentFor(cfg, t)
		stCol := statusColor(t, accent, nd.Status)
		hov := hoverAmt.Peek()
		gs, gx, gy := track()
		if r.W <= 0 || r.H <= 0 {
			return
		}
		rad := min(m.radius, min(r.W, r.H)/2)
		rt := p.Preferences().ReduceTransparency

		fill := t.Card
		if nd.Kind == KindOrigin {
			fill = t.Control
		}
		if rt {
			fill = opaqueCapsuleFill(t, nd.Kind)
		}
		if hov > 0.01 {
			fill = fill.MixOklab(t.Hover, hov*0.55)
		}
		if selected {
			mixAmt := float32(0.10)
			if t.Dark {
				mixAmt = 0.16
			}
			fill = fill.MixOklab(accent, mixAmt)
		}

		border := t.Edge
		borderW := t.Hairline
		switch {
		case selected:
			border = accent.Alpha(0.85)
			borderW = max(t.Hairline*2, 1.25)
		case nd.Status == StatusError:
			border = t.Destructive.Alpha(0.68)
			borderW = max(t.Hairline*1.5, 1)
		case nd.Status == StatusWarning:
			border = stCol.Alpha(0.60)
			borderW = max(t.Hairline*1.5, 1)
		case isTerminal:
			border = accent.Alpha(0.62)
			borderW = max(t.Hairline*1.5, 1)
		}
		if hov > 0.01 {
			border = border.MixOklab(accent, hov*0.35)
		}

		rim := t.ControlRim
		if isTerminal || selected {
			rim = rim.MixOklab(accent, 0.25)
		}

		if !hasGlass || rt {
			face.Control(p, r, rad, borderW, fill, border, []face.Line{{Y: t.Hairline, C: rim}}, t)
		} else if selected || isTerminal || nd.Status == StatusError || nd.Status == StatusWarning || hov > 0.01 {
			// Subtle accent/status outline over Liquid/Lens glass.
			face.Draw(p, r, rad, borderW, sty.Transparent, border, nil, 1)
		}

		if gs > 0.004 {
			glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
		}

		if selected {
			face.Ring(p, r, rad, 1.5, accent.Alpha(0.32))
		}
	})

	box.Children(func() {
		row := ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(m.gap))
		row.Children(func() {
			// Optional hop index badge for intermediate hops.
			if cfg.showIndex && nd.Kind == KindHop && hopNum > 0 {
				ui.Box().Style(sty.Width(m.indexSize), sty.Height(m.indexSize), sty.Shrink(0), sty.Radius(m.indexSize/2), sty.Background(func() sty.Color {
					t := readTheme()
					if nd.Status == StatusActive || isSelected() {
						return accentFor(cfg, t).Alpha(0.14)
					}
					if nd.Status == StatusError {
						return t.Destructive.Alpha(0.14)
					}
					return t.Secondary
				}), sty.Align(sty.Center), sty.Justify(sty.Center)).
					Children(func() {
						ui.Text(strconv.Itoa(hopNum)).Style(sty.FontSize(m.badgeFont), sty.FontWeight(600), sty.TextColor(func() sty.Color {
							t := readTheme()
							if nd.Status == StatusActive || isSelected() {
								return accentFor(cfg, t)
							}
							if nd.Status == StatusError {
								return t.Destructive
							}
							return t.MutedText
						}), sty.SingleLine(true))
					})
			}

			// Leading icon or status indicator dot.
			if icon != nil {
				ui.Icon(icon).Style(sty.Width(m.iconSize), sty.Height(m.iconSize), sty.Shrink(0), sty.TextColor(func() sty.Color {
					t := readTheme()
					if nd.Status == StatusError || nd.Status == StatusWarning || isTerminal {
						return statusColor(t, accentFor(cfg, t), nd.Status)
					}
					if nd.Kind == KindOrigin {
						return t.MutedText
					}
					return t.Foreground
				}))
			} else {
				drawStatusDot(readTheme, m, cfg, nd.Kind, nd.Status)
			}

			// Title + optional Subtitle column (truncates cleanly with ellipsis).
			textCol := ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(1.5))
			textCol.Children(func() {
				titleWeight := 600
				if nd.Kind == KindOrigin {
					titleWeight = 500
				}
				ui.Text(nd.resolveTitle).Style(sty.FontSize(m.titleFont), sty.FontWeight(titleWeight), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
				if nd.Subtitle != "" || nd.SubtitleFunc != nil {
					ui.Show(func() bool { return nd.resolveSubtitle() != "" }, func() {
						ui.Text(nd.resolveSubtitle).Style(sty.FontSize(m.subFont), sty.FontWeight(400), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
					})
				}
			})

			// Optional compact trailing badge.
			if nd.Badge != "" || nd.BadgeFunc != nil {
				ui.Show(func() bool { return nd.resolveBadge() != "" }, func() {
					drawNodeBadge(readTheme, m, nd.resolveBadge, nd.BadgeTint)
				})
			}
		})
	})

	// Signature goglass press-grow & pointer-follow drag deformation (like button).
	if canEnable {
		nodeFollow := follow.RouteNodeLimits()
		nodeFollow.Gain = func() float32 {
			return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !nd.isDisabled(), c.Preferences()).Gain
		}
		follow.Apply(c, box, box, nodeFollow)
	}

	if clickable {
		box.OnClick(func() {
			if !ui.Untrack(nd.isDisabled) {
				cfg.onSelect(idx)
			}
		})
	}
}

func drawStatusDot(readTheme func() theme.Theme, m metrics, cfg config, kind Kind, st Status) {
	boxSize := m.dotSize + 4
	dot := ui.Box().Style(sty.Width(boxSize), sty.Height(boxSize), sty.Shrink(0))
	ui.Effect(func() { readTheme(); dot.Repaint() })
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		col := statusColor(t, accentFor(cfg, t), st)
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		d := m.dotSize

		alpha := float32(1)
		haloAlpha := float32(0)
		switch st {
		case StatusPending:
			if cfg.animated && !p.Preferences().ReduceMotion {
				p.RepaintNext()
				phase := float64(p.Now().UnixMilli()%breathPeriodMs) / float64(breathPeriodMs)
				wave := float32(0.5 + 0.5*math.Sin(2*math.Pi*phase))
				alpha = 0.38 + 0.62*wave
				haloAlpha = 0.28 * wave
			} else {
				alpha = 0.65
			}
		case StatusActive:
			haloAlpha = 0.22
			if t.Dark {
				haloAlpha = 0.30
			}
		}

		if haloAlpha > 0.01 && !p.Preferences().ReduceTransparency {
			hd := d + 4
			p.Fill(ui.Rect{X: cx - hd/2, Y: cy - hd/2, W: hd, H: hd}, col.Alpha(haloAlpha), hd/2)
		}

		if kind == KindOrigin && st != StatusError {
			// Origin marker: crisp hollow ring with inner core.
			p.Border(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, col.Alpha(alpha), 1.5, d/2)
			core := max(d*0.38, 2.5)
			p.Fill(ui.Rect{X: cx - core/2, Y: cy - core/2, W: core, H: core}, col.Alpha(alpha), core/2)
			return
		}

		p.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, col.Alpha(alpha), d/2)
	})
}

func drawNodeBadge(readTheme func() theme.Theme, m metrics, label func() string, tint sty.Color) {
	pill := ui.Box().Style(sty.Shrink(0), sty.Padding(m.badgePadY, m.badgePadX), sty.Radius(999), sty.Background(func() sty.Color {
		t := readTheme()
		if tint.A > 0 {
			alpha := float32(0.13)
			if t.Dark {
				alpha = 0.20
			}
			return tint.Alpha(alpha)
		}
		return t.Secondary
	}), sty.Align(sty.Center), sty.Justify(sty.Center))
	pill.Children(func() {
		ui.Text(label).Style(sty.FontSize(m.badgeFont), sty.FontWeight(600), sty.TextColor(func() sty.Color {
			if tint.A > 0 {
				return tint
			}
			return readTheme().MutedText
		}), sty.SingleLine(true))
	})
}

func drawCollapseCapsule(
	c *ui.Context,
	readTheme func() theme.Theme,
	m metrics,
	cfg config,
	count int,
	st Status,
	rs *routeState,
) ui.Element {
	label := "+" + strconv.Itoa(count)

	btn := ui.ButtonBase().Style(sty.Shrink(0), sty.Padding(m.padY, m.padX), sty.Radius(m.radius), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false).
		Label("Expand " + strconv.Itoa(count) + " hidden hops").
		Tooltip("Show " + strconv.Itoa(count) + " more hops")

	hover := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	btn.OnHover(hover.Set).OnPress(pressed.Set)
	hoverAmt := ui.AnimateTo(func() float32 {
		return motion.Bool(hover.Get() && feedback.Read(cfg.feedbackSource).Hover != feedback.None)
	}, motion.Color)
	ui.Effect(func() { readTheme(); cfg.resolveSkin(); hoverAmt.Get(); btn.Repaint() })
	track := glow.TrackFeedback(btn, cfg.feedbackSource)
	btn.Style(sty.ZIndex(func() int {
		if pressed.Get() {
			return 2
		}
		return 1
	}))
	btn.Material(capsulePane{
		readTheme: readTheme,
		cfg:       cfg,
		m:         m,
	})

	btn.Style(sty.Dynamic(func() sty.Attr {
		return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
	}))
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		hasGlass := hasGlassSkin(cfg)
		accent := accentFor(cfg, t)
		stCol := statusColor(t, accent, st)
		hov := hoverAmt.Peek()
		gs, gx, gy := track()
		if r.W <= 0 || r.H <= 0 {
			return
		}
		rad := min(m.radius, min(r.W, r.H)/2)
		rt := p.Preferences().ReduceTransparency
		fill := t.Control
		if rt {
			fill = opaqueCapsuleFill(t, KindOrigin)
		}
		if hov > 0.01 {
			fill = fill.MixOklab(t.Hover, hov*0.65)
		}
		border := t.Edge
		if st == StatusError || st == StatusWarning {
			border = stCol.Alpha(0.6)
		} else if hov > 0.01 {
			border = border.MixOklab(accent, hov*0.4)
		}
		if !hasGlass || rt {
			face.Control(p, r, rad, t.Hairline, fill, border, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, t)
		}
		if gs > 0.004 {
			glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
		}
	})

	btn.Children(func() {
		ui.Text(label).Style(sty.FontSize(m.titleFont), sty.FontWeight(600), sty.TextColor(func() sty.Color {
			t := readTheme()
			return t.Foreground.MixOklab(accentFor(cfg, t), hoverAmt.Get()*.4)
		}), sty.SingleLine(true))
	})

	follow.Apply(c, btn, btn, follow.Options{Gain: func() float32 {
		return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, true, c.Preferences()).Gain
	}})

	btn.OnClick(func() {
		if cfg.onExpand != nil {
			cfg.onExpand()
		} else {
			rs.expanded.Set(true)
		}
	})
	return btn
}

func drawEdge(
	readTheme func() theme.Theme,
	m metrics,
	cfg config,
	edge Edge,
	hopIdx int,
	vertical bool,
) {
	st := edge.Status
	hasLabel := edge.Label != ""

	var box ui.Element
	if vertical {
		h := m.edgeV
		if hasLabel {
			h = m.edgeVLabel
		}
		box = ui.Box().Style(sty.Width(sty.Fill), sty.Height(h), sty.Shrink(0), sty.ZIndex(0))
	} else {
		w := m.edgeH
		if hasLabel {
			w = m.edgeHLabel
		}
		h := float32(20)
		if hasLabel {
			h = 28
		}
		box = ui.Box().Style(sty.Width(w), sty.Height(h), sty.Shrink(0), sty.ZIndex(0))
	}

	ui.Effect(func() { readTheme(); cfg.resolveSkin(); box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		t := ui.Untrack(readTheme)
		accent := accentFor(cfg, t)
		col := statusColor(t, accent, st)
		reduceMotion := p.Preferences().ReduceMotion
		reduceTrans := p.Preferences().ReduceTransparency
		trackW := m.lineW
		trackRad := trackW / 2

		// Compute status-aware fill alpha and breathing wave.
		fillAlpha := float32(0.52)
		switch st {
		case StatusActive:
			fillAlpha = 0.72
		case StatusError:
			fillAlpha = 0.80
		case StatusWarning:
			fillAlpha = 0.74
		case StatusPending:
			if cfg.animated && !reduceMotion {
				p.RepaintNext()
				phase := float64(p.Now().UnixMilli()%breathPeriodMs) / float64(breathPeriodMs)
				wave := float32(0.5 + 0.5*math.Sin(2*math.Pi*phase))
				fillAlpha = 0.30 + 0.55*wave
			} else {
				fillAlpha = 0.55
			}
		}

		// Recessed glass groove base color.
		grooveColor := sty.Oklch(0.35, 0.02, 265).Alpha(0.18)
		if t.Dark {
			grooveColor = sty.Oklch(1, 0, 0).Alpha(0.14)
		}
		if reduceTrans {
			grooveColor = t.Border
		}

		dashed := edge.Dashed || st == StatusError
		const arrowLen float32 = 5.5
		const arrowHalfW float32 = 3.6

		if vertical {
			cx := r.X + r.W/2
			y0 := r.Y + 2
			y1 := r.Y + r.H - 2
			if y1 <= y0+2 {
				return
			}
			endY := y1
			if st != StatusError {
				endY = max(y0+2, y1-arrowLen)
			}
			segLen := endY - y0
			trackRect := ui.Rect{X: cx - trackW/2, Y: y0, W: trackW, H: segLen}

			if dashed {
				drawGlassDashedV(p, cx, y0, endY, trackW, col.Alpha(fillAlpha), t, reduceTrans)
			} else {
				// Glass groove base + subtle side rim highlight.
				p.Fill(trackRect, grooveColor, trackRad)
				if !reduceTrans {
					rimRect := ui.Rect{X: trackRect.X + trackRect.W, Y: y0 + 1, W: t.Hairline, H: max(segLen-2, 0)}
					face.Glint(p, rimRect, 0, t.WellRim.Alpha(0.55), 1)
				}
				if st != StatusIdle {
					// Soft ambient luminous glow behind the glass tube.
					if !reduceTrans {
						glowA := float32(0.22)
						if t.Dark {
							glowA = 0.32
						}
						glowRect := ui.Rect{X: cx - trackW*1.9, Y: y0, W: trackW * 3.8, H: segLen}
						p.FillGradient(glowRect, ui.LinearGradient{
							Angle: 90,
							Stops: []ui.GradientStop{
								{Color: sty.Transparent, At: 0},
								{Color: col.Alpha(glowA * fillAlpha), At: 0.5},
								{Color: sty.Transparent, At: 1},
							},
						}, trackW*1.9)
					}
					// Translucent luminous glass fill.
					lit := col.MixOklab(sty.RGB(255, 255, 255), 0.24)
					p.FillGradient(trackRect, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: col.Alpha(fillAlpha), At: 0},
							{Color: lit.Alpha(min(fillAlpha+0.12, 1)), At: 0.55},
							{Color: col.Alpha(fillAlpha), At: 1},
						},
					}, trackRad)
				}
				// Crisp specular glass edge highlight along the tube.
				if !reduceTrans {
					specRect := ui.Rect{X: trackRect.X + 0.5, Y: y0 + 1, W: t.Hairline, H: max(segLen-2, 0)}
					face.Glint(p, specRect, 0, sty.RGB(255, 255, 255).Alpha(0.42), 1)
				}
			}

			// Flowing light pulse inside the active vertical glass tube.
			if cfg.animated && st == StatusActive && !reduceMotion && segLen > 2 {
				p.RepaintNext()
				phase := flowPhase(p.Now().UnixMilli(), hopIdx)
				pulseH := max(segLen*0.48, 8)
				py := y0 - pulseH + (segLen+pulseH)*phase
				p.Clip(trackRect, trackRad, func() {
					bright := accent.MixOklab(sty.RGB(255, 255, 255), 0.65)
					p.FillGradient(ui.Rect{X: trackRect.X, Y: py, W: trackW, H: pulseH}, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: sty.Transparent, At: 0},
							{Color: bright.Alpha(0.95), At: 0.62},
							{Color: sty.Transparent, At: 1},
						},
					}, trackRad)
				})
			}

			// Endpoint mark: crisp path cross for Error, glass arrowhead otherwise.
			if st == StatusError {
				midY := (y0 + y1) / 2
				drawCross(p, cx, midY, 3.6, 1.7, t.Destructive)
			} else {
				arrowCol := col.Alpha(max(fillAlpha, 0.80))
				if st == StatusIdle {
					arrowCol = t.MutedText.Alpha(0.70)
				}
				drawArrowDown(p, cx, y1, arrowLen, arrowHalfW, arrowCol)
			}

			if hasLabel {
				lblCol := t.MutedText
				if st == StatusError || st == StatusWarning {
					lblCol = col
				}
				p.Text(p.ShapeText(edge.Label, sty.FontSize(9.5), 0), cx+9, r.Y+(r.H-10)/2, lblCol)
			}
			return
		}

		// Horizontal edge.
		cy := r.Y + r.H/2
		if hasLabel {
			cy = r.Y + r.H*0.68
		}
		x0 := r.X + 2
		x1 := r.X + r.W - 2
		if x1 <= x0+2 {
			return
		}
		endX := x1
		if st != StatusError {
			endX = max(x0+2, x1-arrowLen)
		}
		segLen := endX - x0
		trackRect := ui.Rect{X: x0, Y: cy - trackW/2, W: segLen, H: trackW}

		if dashed {
			drawGlassDashedH(p, x0, endX, cy, trackW, col.Alpha(fillAlpha), t, reduceTrans)
		} else {
			// Glass groove base + subtle lower rim highlight.
			p.Fill(trackRect, grooveColor, trackRad)
			if !reduceTrans {
				rimRect := ui.Rect{X: x0 + 1, Y: trackRect.Y + trackRect.H, W: max(segLen-2, 0), H: t.Hairline}
				face.Glint(p, rimRect, 0, t.WellRim.Alpha(0.55), 1)
			}
			if st != StatusIdle {
				// Soft ambient luminous glow behind the glass tube.
				if !reduceTrans {
					glowA := float32(0.22)
					if t.Dark {
						glowA = 0.32
					}
					glowRect := ui.Rect{X: x0, Y: cy - trackW*1.9, W: segLen, H: trackW * 3.8}
					p.FillGradient(glowRect, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: sty.Transparent, At: 0},
							{Color: col.Alpha(glowA * fillAlpha), At: 0.5},
							{Color: sty.Transparent, At: 1},
						},
					}, trackW*1.9)
				}
				// Translucent luminous glass fill.
				lit := col.MixOklab(sty.RGB(255, 255, 255), 0.24)
				p.FillGradient(trackRect, ui.LinearGradient{
					Angle: 90,
					Stops: []ui.GradientStop{
						{Color: col.Alpha(fillAlpha), At: 0},
						{Color: lit.Alpha(min(fillAlpha+0.12, 1)), At: 0.55},
						{Color: col.Alpha(fillAlpha), At: 1},
					},
				}, trackRad)
			}
			// Crisp specular top glass highlight along the tube.
			if !reduceTrans {
				specRect := ui.Rect{X: x0 + 1, Y: trackRect.Y + 0.5, W: max(segLen-2, 0), H: t.Hairline}
				face.Glint(p, specRect, 0, sty.RGB(255, 255, 255).Alpha(0.42), 1)
			}
		}

		// Flowing light pulse inside the active horizontal glass tube.
		if cfg.animated && st == StatusActive && !reduceMotion && segLen > 2 {
			p.RepaintNext()
			phase := flowPhase(p.Now().UnixMilli(), hopIdx)
			pulseW := max(segLen*0.48, 8)
			px := x0 - pulseW + (segLen+pulseW)*phase
			p.Clip(trackRect, trackRad, func() {
				bright := accent.MixOklab(sty.RGB(255, 255, 255), 0.65)
				p.FillGradient(ui.Rect{X: px, Y: trackRect.Y, W: pulseW, H: trackW}, ui.LinearGradient{
					Angle: 90,
					Stops: []ui.GradientStop{
						{Color: sty.Transparent, At: 0},
						{Color: bright.Alpha(0.95), At: 0.62},
						{Color: sty.Transparent, At: 1},
					},
				}, trackRad)
			})
		}

		// Endpoint mark: crisp path cross for Error, glass arrowhead otherwise.
		if st == StatusError {
			midX := (x0 + x1) / 2
			drawCross(p, midX, cy, 3.6, 1.7, t.Destructive)
		} else {
			arrowCol := col.Alpha(max(fillAlpha, 0.80))
			if st == StatusIdle {
				arrowCol = t.MutedText.Alpha(0.70)
			}
			drawArrowRight(p, x1, cy, arrowLen, arrowHalfW, arrowCol)
		}

		if hasLabel {
			lblCol := t.MutedText
			if st == StatusError || st == StatusWarning {
				lblCol = col
			}
			tw, _ := chart.Measure(p, r.W, ui.Span{Text: edge.Label, Style: sty.Of(sty.FontSize(9.5))})
			tx := r.X + max((r.W-tw)/2, 1)
			p.Text(p.ShapeText(edge.Label, sty.FontSize(9.5), 0), tx, r.Y+2, lblCol)
		}
	})
}

func flowPhase(nowMs int64, hopIdx int) float32 {
	base := float64(nowMs%flowPeriodMs) / float64(flowPeriodMs)
	p := math.Mod(base-float64(hopIdx)*hopPhaseOffset, 1.0)
	if p < 0 {
		p += 1.0
	}
	return float32(p)
}

func drawGlassDashedH(p *ui.Painter, x0, x1, cy, w float32, c sty.Color, t theme.Theme, reduceTrans bool) {
	const dash, gap float32 = 4.5, 3.5
	rad := w / 2
	for x := x0; x < x1; x += dash + gap {
		end := min(x+dash, x1)
		if end-x < 1 {
			continue
		}
		dr := ui.Rect{X: x, Y: cy - w/2, W: end - x, H: w}
		p.Fill(dr, c, rad)
		if !reduceTrans {
			p.Fill(ui.Rect{X: x + 0.5, Y: dr.Y + 0.4, W: max(dr.W-1, 0), H: t.Hairline}, sty.RGB(255, 255, 255).Alpha(0.35), 0)
		}
	}
}

func drawGlassDashedV(p *ui.Painter, cx, y0, y1, w float32, c sty.Color, t theme.Theme, reduceTrans bool) {
	const dash, gap float32 = 4.5, 3.5
	rad := w / 2
	for y := y0; y < y1; y += dash + gap {
		end := min(y+dash, y1)
		if end-y < 1 {
			continue
		}
		dr := ui.Rect{X: cx - w/2, Y: y, W: w, H: end - y}
		p.Fill(dr, c, rad)
		if !reduceTrans {
			p.Fill(ui.Rect{X: dr.X + 0.4, Y: y + 0.5, W: t.Hairline, H: max(dr.H-1, 0)}, sty.RGB(255, 255, 255).Alpha(0.35), 0)
		}
	}
}

func drawArrowRight(p *ui.Painter, tipX, cy, length, halfW float32, c sty.Color) {
	var path ui.Path
	path.MoveTo(tipX, cy)
	path.LineTo(tipX-length, cy-halfW)
	path.LineTo(tipX-length*0.72, cy)
	path.LineTo(tipX-length, cy+halfW)
	path.Close()
	p.FillPath(&path, c)
}

func drawArrowDown(p *ui.Painter, cx, tipY, length, halfW float32, c sty.Color) {
	var path ui.Path
	path.MoveTo(cx, tipY)
	path.LineTo(cx-halfW, tipY-length)
	path.LineTo(cx, tipY-length*0.72)
	path.LineTo(cx+halfW, tipY-length)
	path.Close()
	p.FillPath(&path, c)
}

func drawCross(p *ui.Painter, cx, cy, half, w float32, c sty.Color) {
	var p1, p2 ui.Path
	p1.MoveTo(cx-half, cy-half)
	p1.LineTo(cx+half, cy+half)
	p2.MoveTo(cx+half, cy-half)
	p2.LineTo(cx-half, cy+half)
	p.StrokePath(&p1, w, c)
	p.StrokePath(&p2, w, c)
}

func capsuleMaterial(cfg config, m metrics, t theme.Theme, accent sty.Color, isTerminal, selected, reduceTrans bool) ui.Material {
	if reduceTrans {
		return nil
	}
	var tint sty.Color
	if selected {
		tint = accent.Alpha(0.14)
	} else if isTerminal {
		tint = accent.Alpha(0.08)
	}
	switch ui.Untrack(cfg.resolveSkin) {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: tint}
	case skinLens:
		return liquid.Material{
			Style:      liquid.Clear,
			Tint:       tint,
			Refraction: m.radius * 0.9,
			Bezel:      m.radius * 0.55,
			Specular:   true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}

func opaqueCapsuleFill(t theme.Theme, kind Kind) sty.Color {
	if t.Dark {
		if kind == KindOrigin {
			return sty.Oklch(0.24, 0, 0)
		}
		return sty.Oklch(0.27, 0, 0)
	}
	if kind == KindOrigin {
		return sty.Oklch(0.95, 0.004, 265)
	}
	return sty.Oklch(0.97, 0.004, 265)
}
