package listbox

import (
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

// iOS-inspired spring curves for collection grid reflow, insertion, and removal.
var (
	gridReflowSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.08}}
	gridEnterSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.12}}
	gridExitAnim     = ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.EaseOut}
)

type cellRect struct {
	x, y, w float32
	row     int
	col     int
	cols    int
}

type gridCellEntry struct {
	key        string
	data       *ui.Signal[cellData]
	target     *ui.Signal[cellRect]
	exitingSig *ui.Signal[bool]
	isNew      bool
	exitAt     time.Time
	lastRect   cellRect
	renderKind uint8 // 0=default, 1=Render, 2=RenderReactive
}

type cellData struct {
	vi   int
	orig int
	item Item
}

func itemRenderKind(it Item) uint8 {
	if it.RenderReactive != nil {
		return 2
	}
	if it.Render != nil {
		return 1
	}
	return 0
}

// stableItemKey computes a deterministic per-section key so items retain node
// identity across column-count changes, insertions, removals, and reorders.
func stableItemKey(it Item, seen map[string]int) string {
	base := "lbl:" + it.Label
	if it.ID != "" {
		base = "id:" + it.ID
	}
	occ := seen[base]
	seen[base] = occ + 1
	if occ == 0 {
		return base
	}
	return base + "#" + strconv.Itoa(occ)
}

func computeCellRect(localIdx, cols int, contentW, colGap, stride float32) cellRect {
	if cols < 1 {
		cols = 1
	}
	cellW := max(0, (contentW-float32(cols-1)*colGap)/float32(cols))
	row := localIdx / cols
	col := localIdx % cols
	return cellRect{
		x:    float32(col) * (cellW + colGap),
		y:    float32(row) * stride,
		w:    cellW,
		row:  row,
		col:  col,
		cols: cols,
	}
}

// sectionGridAnimator tracks visible item identities, target rectangles, and
// short-lived exiting ghosts for one section so insertions, removals, and
// column-count reflows animate smoothly like iOS UICollectionView.
type sectionGridAnimator struct {
	c        *ui.Context
	animated bool

	initialized bool
	knownKeys   map[string]struct{}
	entries     map[string]*gridCellEntry
	exiting     map[string]*gridCellEntry
	ordered     []*gridCellEntry
	rev         *ui.Signal[int]
	lastCols    int
	lastDataVer int
}

func newSectionGridAnimator(c *ui.Context, animated bool) *sectionGridAnimator {
	return &sectionGridAnimator{
		c:         c,
		animated:  animated,
		knownKeys: make(map[string]struct{}),
		entries:   make(map[string]*gridCellEntry),
		exiting:   make(map[string]*gridCellEntry),
		rev:       ui.NewSignal(0),
	}
}

func (a *sectionGridAnimator) canAnimate() bool {
	return a.animated && (a.c == nil || !ui.Untrack(func() bool { return a.c.Preferences().ReduceMotion }))
}

func (a *sectionGridAnimator) clearAll() {
	if len(a.entries) > 0 {
		clear(a.entries)
	}
	if len(a.exiting) > 0 {
		clear(a.exiting)
	}
	if len(a.knownKeys) > 0 {
		clear(a.knownKeys)
	}
	a.ordered = nil
	a.initialized = false
}

// sync reconciles the visible window of items for this section against the
// active animated entries, scheduling enter/exit/reflow transitions without
// disturbing pure scrolling or same-column width drags.
func (a *sectionGridAnimator) sync(
	items []Item,
	indexes []int,
	secStart, secEnd int,
	winStartRow, winEndRow int,
	cols int,
	contentW, colGap, stride float32,
	dataVer int,
) []*gridCellEntry {
	total := secEnd - secStart
	if total <= 0 {
		a.clearAll()
		return nil
	}

	// Compute stable keys for all items in the section to distinguish true
	// insertions/deletions from ordinary virtual-scroll windowing.
	secKeyCounts := make(map[string]int, total)
	allSectionKeys := make(map[string]struct{}, total)
	visStart := min(total, max(0, winStartRow*cols))
	visEnd := min(total, max(visStart, winEndRow*cols))

	type visItem struct {
		key      string
		localIdx int
		vi       int
		orig     int
		item     Item
	}
	visible := make([]visItem, 0, visEnd-visStart)
	for localIdx := 0; localIdx < total; localIdx++ {
		vi := secStart + localIdx
		orig := indexes[vi]
		it := items[orig]
		k := stableItemKey(it, secKeyCounts)
		allSectionKeys[k] = struct{}{}
		if localIdx >= visStart && localIdx < visEnd {
			visible = append(visible, visItem{
				key:      k,
				localIdx: localIdx,
				vi:       vi,
				orig:     orig,
				item:     it,
			})
		}
	}

	dataChanged := a.initialized && dataVer != a.lastDataVer
	animate := a.canAnimate()
	nextEntries := make(map[string]*gridCellEntry, len(visible))
	nextOrdered := make([]*gridCellEntry, 0, len(visible)+len(a.exiting))

	// Reconcile currently visible entries.
	for _, vi := range visible {
		rect := computeCellRect(vi.localIdx, cols, contentW, colGap, stride)
		// If a deleted item reappears before its exit finishes, revive it cleanly.
		delete(a.exiting, vi.key)

		if existing, ok := a.entries[vi.key]; ok && existing.renderKind == itemRenderKind(vi.item) {
			if existing.exitingSig.Peek() {
				existing.exitingSig.Set(false)
			}
			existing.isNew = false
			existing.lastRect = rect
			existing.data.Set(cellData{vi: vi.vi, orig: vi.orig, item: vi.item})
			existing.target.Set(rect)
			nextEntries[vi.key] = existing
			nextOrdered = append(nextOrdered, existing)
			continue
		}

		// Mark as newly inserted only when the key did not exist in this section
		// before a data change (never on initial mount or ordinary scrolling).
		_, existed := a.knownKeys[vi.key]
		isNew := a.initialized && dataChanged && !existed && animate
		entry := &gridCellEntry{
			key:        vi.key,
			data:       ui.NewSignalFunc(cellData{vi: vi.vi, orig: vi.orig, item: vi.item}, func(_, _ cellData) bool { return false }),
			target:     ui.NewSignal(rect),
			exitingSig: ui.NewSignal(false),
			isNew:      isNew,
			lastRect:   rect,
			renderKind: itemRenderKind(vi.item),
		}
		nextEntries[vi.key] = entry
		nextOrdered = append(nextOrdered, entry)
	}

	// Promote truly deleted visible items into short-lived exiting ghosts.
	if dataChanged && animate {
		for k, old := range a.entries {
			if _, stillInSection := allSectionKeys[k]; stillInSection {
				continue
			}
			// Cap simultaneous ghosts to keep bulk deletions lightweight.
			if len(a.exiting) >= 24 {
				break
			}
			old.exitingSig.Set(true)
			old.exitAt = a.c.Now()
			a.exiting[k] = old
			exitKey := k
			exitEntry := old
			a.c.After(gridExitAnim.Duration+30*time.Millisecond, func() {
				if cur, ok := a.exiting[exitKey]; ok && cur == exitEntry {
					delete(a.exiting, exitKey)
					a.ordered = removeEntry(a.ordered, exitEntry)
					a.rev.Set(a.rev.Peek() + 1)
				}
			})
		}
	} else if !animate {
		clear(a.exiting)
	}

	for _, ghost := range a.exiting {
		nextOrdered = append(nextOrdered, ghost)
	}

	a.entries = nextEntries
	a.knownKeys = allSectionKeys
	a.ordered = nextOrdered
	a.lastCols = cols
	a.lastDataVer = dataVer
	wasInit := a.initialized
	a.initialized = true
	if wasInit {
		a.rev.Set(a.rev.Peek() + 1)
	}
	return nextOrdered
}

func removeEntry(list []*gridCellEntry, target *gridCellEntry) []*gridCellEntry {
	out := make([]*gridCellEntry, 0, len(list))
	for _, e := range list {
		if e != target {
			out = append(out, e)
		}
	}
	return out
}

// attachGridCellMotion binds smooth 2D spring positioning (x, y, width) plus
// iOS-style enter/exit scale & opacity to a keyed grid cell wrapper.
func attachGridCellMotion(c *ui.Context, wrapper ui.Element, entry *gridCellEntry, animated bool) {
	initRect := entry.target.Peek()
	ax := ui.NewAnimated(initRect.x, gridReflowSpring)
	ay := ui.NewAnimated(initRect.y, gridReflowSpring)
	aw := ui.NewAnimated(initRect.w, gridReflowSpring)

	prev := initRect
	firstTarget := true
	ui.Watch(entry.target.Get, func(next, _ cellRect) {
		if firstTarget {
			firstTarget = false
			prev = next
			return
		}
		reduce := c != nil && c.Preferences().ReduceMotion
		// Animate when the item moves to a new grid slot, when column count
		// changes, or while an existing reflow spring is still in flight (so
		// continuous window-edge resizing never snaps a column-change spring).
		inFlight := !ax.Settled() || !ay.Settled() || !aw.Settled()
		shouldAnimate := animated && !reduce && prev.w > 0 && next.w > 0 &&
			(next.cols != prev.cols || next.row != prev.row || next.col != prev.col || inFlight)
		if shouldAnimate {
			ax.Animate(next.x, gridReflowSpring)
			ay.Animate(next.y, gridReflowSpring)
			aw.Animate(next.w, gridReflowSpring)
		} else {
			ax.Jump(next.x)
			ay.Jump(next.y)
			aw.Jump(next.w)
		}
		prev = next
	})

	enter := ui.NewAnimated(1, gridEnterSpring)
	if entry.isNew && animated && (c == nil || !ui.Untrack(func() bool { return c.Preferences().ReduceMotion })) {
		enter.Jump(0)
		enter.Stop()
		enter.Animate(1, gridEnterSpring)
	}

	exit := ui.NewAnimated(1, gridExitAnim)
	driveExit := func(exiting bool) {
		target := float32(1)
		if exiting {
			target = 0
		}
		if animated && (c == nil || !c.Preferences().ReduceMotion) {
			exit.Animate(target, gridExitAnim)
		} else {
			exit.Jump(target)
		}
	}
	ui.Watch(entry.exitingSig.Get, func(exiting, _ bool) { driveExit(exiting) })
	if entry.exitingSig.Peek() {
		driveExit(true)
	}

	wrapper.Style(
		sty.Position(sty.Absolute),
		sty.Left(0),
		sty.Top(0),
		sty.Dynamic(func() sty.Attr {
			x, y, w := ax.Get(), ay.Get(), aw.Get()
			e := motion.Clamp01(enter.Get())
			ex := motion.Clamp01(exit.Get())
			alpha := e * ex
			attrs := sty.Of(
				sty.X(x),
				sty.Y(y),
				sty.Width(max(0, w)),
				sty.Opacity(alpha),
			)
			if c != nil && c.Preferences().ReduceMotion {
				return attrs
			}
			scale := (0.92 + 0.08*e) * (0.88 + 0.12*ex)
			if scale < 0.999 || scale > 1.001 {
				return sty.Of(attrs, sty.Scale(max(0.05, scale)))
			}
			return attrs
		}),
	)
	wrapper.IgnoreInput(entry.exitingSig.Get).AccessHidden(entry.exitingSig.Get)
}
