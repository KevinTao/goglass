package fx

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

// ListOption configures AnimatedList.
type ListOption interface{ applyList(*listConfig) }

type listOptionFunc func(*listConfig)

func (f listOptionFunc) applyList(c *listConfig) { f(c) }

type listConfig struct {
	rowHeight float32
	gap       float32
	anim      ui.Animation
}

// ListRowHeight sets the uniform row height in DIPs used to compute smooth
// spring vertical displacement (default 54).
func ListRowHeight(dips float32) ListOption {
	return listOptionFunc(func(c *listConfig) {
		if dips > 0 {
			c.rowHeight = dips
		}
	})
}

// ListGap sets the vertical spacing between rows in DIPs (default 8).
func ListGap(dips float32) ListOption {
	return listOptionFunc(func(c *listConfig) { c.gap = max(0, dips) })
}

// ListAnimation sets the spring driving row entrance and reflow (default
// motion.Snappy).
func ListAnimation(anim ui.Animation) ListOption {
	return listOptionFunc(func(c *listConfig) { c.anim = anim })
}

type listRowState[T any] struct {
	key     string
	item    T
	targetY *ui.Signal[float32]
	isNew   bool
}

// AnimatedList renders a live feed or notification stack where newly inserted
// items spring into place while existing items smoothly glide down to make
// room instead of jumping. Under ReduceMotion rows settle immediately without
// spatial travel.
func AnimatedList[T any](items func() []T, key func(T) string, build func(T), opts ...ListOption) ui.Element {
	cfg := listConfig{
		rowHeight: 54,
		gap:       8,
		anim:      motion.Snappy,
	}
	for _, o := range opts {
		if o != nil {
			o.applyList(&cfg)
		}
	}

	root := ui.Box().Style(sty.Width(sty.Fill), sty.MinWidth(0))
	if items == nil || key == nil || build == nil {
		return root
	}

	ctx := ui.Current()
	stride := cfg.rowHeight + cfg.gap
	heightFor := func(n int) float32 {
		if n <= 0 {
			return 0
		}
		return float32(n)*cfg.rowHeight + float32(n-1)*cfg.gap
	}

	initialItems := ui.Untrack(items)
	rowsByKey := make(map[string]*listRowState[T], len(initialItems))
	initialRows := make([]*listRowState[T], 0, len(initialItems))
	for i, it := range initialItems {
		k := key(it)
		r := &listRowState[T]{
			key:     k,
			item:    it,
			targetY: ui.NewSignal(float32(i) * stride),
			isNew:   false,
		}
		rowsByKey[k] = r
		initialRows = append(initialRows, r)
	}

	orderedRows := initialRows
	rev := ui.NewSignal(0)
	targetH := ui.NewSignal(heightFor(len(initialRows)))
	containerH := ui.AnimateTo(targetH.Get, cfg.anim)

	first := true
	ui.WatchFunc(items, func(next, _ []T) {
		if first {
			first = false
			return
		}
		seen := make(map[string]struct{}, len(next))
		nextRows := make([]*listRowState[T], 0, len(next))
		for i, it := range next {
			k := key(it)
			seen[k] = struct{}{}
			ty := float32(i) * stride
			if existing, ok := rowsByKey[k]; ok {
				existing.item = it
				existing.targetY.Set(ty)
				nextRows = append(nextRows, existing)
			} else {
				r := &listRowState[T]{
					key:     k,
					item:    it,
					targetY: ui.NewSignal(ty),
					isNew:   true,
				}
				rowsByKey[k] = r
				nextRows = append(nextRows, r)
			}
		}
		for k := range rowsByKey {
			if _, ok := seen[k]; !ok {
				delete(rowsByKey, k)
			}
		}
		orderedRows = nextRows
		rev.Set(rev.Peek() + 1)
		targetH.Set(heightFor(len(nextRows)))
	}, func(_, _ []T) bool { return false })

	root.Style(sty.Dynamic(func() sty.Attr {
		return sty.Height(max(0, containerH.Get()))
	}))

	root.Children(func() {
		ui.For(func() []*listRowState[T] {
			rev.Get()
			return orderedRows
		}, func(r *listRowState[T]) string { return r.key }, func(r *listRowState[T]) {
			// Own each row's animations inside the For row scope so subsequent
			// list updates never dispose an active row's spring drivers.
			y := ui.NewAnimated(r.targetY.Peek(), cfg.anim)
			firstY := true
			ui.Watch(r.targetY.Get, func(next, _ float32) {
				if firstY {
					firstY = false
					return
				}
				if ctx != nil && ctx.Preferences().ReduceMotion {
					y.Jump(next)
				} else {
					y.Animate(next, cfg.anim)
				}
			})
			enter := ui.NewAnimated(1, cfg.anim)
			if r.isNew && (ctx == nil || !ui.Untrack(func() bool { return ctx.Preferences().ReduceMotion })) {
				enter.Jump(0)
				enter.Stop()
				enter.Animate(1, cfg.anim)
			}
			row := ui.Box().Style(
				sty.Position(sty.Absolute),
				sty.Left(0),
				sty.Right(0),
				sty.Top(0),
				sty.Height(cfg.rowHeight),
				sty.Dynamic(func() sty.Attr {
					yv := y.Get()
					e := enter.Get()
					if ctx != nil && ctx.Preferences().ReduceMotion {
						return sty.Of(sty.Y(yv), sty.Opacity(motion.Clamp01(e)))
					}
					scale := 0.94 + 0.06*e
					return sty.Of(
						sty.Y(yv-(1-e)*10),
						sty.Scale(max(0.05, scale)),
						sty.Opacity(motion.Clamp01(e)),
					)
				}),
			)
			row.Children(func() {
				build(r.item)
			})
		})
	})

	return root
}
