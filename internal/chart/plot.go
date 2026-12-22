package chart

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/itemstate"
)

// Dataset keeps legend choices with their data IDs as data is replaced.
type Dataset[T any] struct {
	Items []T
	Flags []itemstate.Flag
}

func Data[T any](items []T, ids []string, hidden func(T) bool, previous *Dataset[T]) *Dataset[T] {
	flags := itemstate.Flags(items, ids, hidden)
	if previous != nil {
		old := make(map[any]*ui.Signal[bool], len(previous.Flags))
		for _, f := range previous.Flags {
			old[f.Key] = f.Value
		}
		for i, f := range flags {
			if v := old[f.Key]; v != nil {
				flags[i].Value = v
			}
		}
	}
	return &Dataset[T]{slices.Clone(items), flags}
}

// Interact shares the plot's local coordinates across mouse, touch and
// keyboard activation. A keyboard click can arrive without a prior move.
func Interact(plot ui.Element, move func(x, y float32, inside bool), click func()) {
	plot.OnPointerMove(func(x, y float32) { move(x, y, true) }).
		OnPointer(func(e ui.PointerEvent) {
			if e.Kind == ui.PointerPress {
				move(e.X, e.Y, true)
			}
			if e.Kind == ui.PointerCancel {
				move(0, 0, false)
			}
		}).OnHover(func(in bool) {
		if !in {
			move(0, 0, false)
		}
	}).OnClick(click)
}
