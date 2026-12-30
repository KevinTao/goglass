package gallery

import (
	"math"
	"sort"
)

// Invalid or repeated IDs use a positional key. They never steal the first
// occurrence's identity during reconciliation.
type key struct {
	id       string
	position int
}

type entry struct {
	key         key
	item        Item
	left, right float32
	valid       bool
}

func (e entry) center() float32 { return e.left + (e.right-e.left)/2 }

type layout struct {
	rows   []entry
	index  map[key]int
	height float32
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

func measure(items []Item, height, gap float32) *layout {
	if !finite(height) || height <= 0 {
		height = 180
	}
	if !finite(gap) || gap < 0 {
		gap = 0
	}
	height = min(4096, max(1, height))
	gap = min(4096, gap)
	l := &layout{make([]entry, len(items)), make(map[key]int, len(items)), height}
	var x float32
	for i, item := range items {
		k := key{id: item.ID}
		if _, exists := l.index[k]; exists || item.ID == "" {
			k = key{position: i + 1}
		}
		l.index[k] = i
		w := height * item.AspectRatio
		ok := finite(w) && w >= 1 && w <= 32768
		if !ok {
			w = height
		}
		l.rows[i] = entry{k, item, x, x + w, ok}
		x += w + gap
	}
	return l
}

func (l *layout) limit(x float32) float32 {
	if len(l.rows) == 0 {
		return 0
	}
	return min(l.rows[len(l.rows)-1].center(), max(l.rows[0].center(), x))
}

// Use distance to the actual edges, not to equally spaced centers. This
// keeps a panorama current until its trailing edge passes the midpoint.
func (l *layout) nearest(x float32) int {
	n := len(l.rows)
	if n == 0 {
		return -1
	}
	i := sort.Search(n, func(i int) bool { return l.rows[i].right >= x })
	if i == n || i > 0 && x-l.rows[i-1].right <= l.rows[i].left-x {
		return i - 1
	}
	return i
}

type interval struct{ first, end int }

func (l *layout) visible(x, width float32) interval {
	if width <= 0 {
		return interval{}
	}
	n := len(l.rows)
	return interval{
		sort.Search(n, func(i int) bool { return l.rows[i].right > x-width/2 }),
		sort.Search(n, func(i int) bool { return l.rows[i].left >= x+width/2 }),
	}
}
