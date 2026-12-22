// Package itemstate manages the visibility of keyed series and items.
package itemstate

import "github.com/egoist/mygo/ui"

type Flag struct {
	Key   any
	Value *ui.Signal[bool]
}

// Flags assigns stable IDs to retained items. Missing and duplicate IDs
// fall back to the index, which cannot collide with a string ID.
func Flags[T any](items []T, ids []string, initial func(T) bool) []Flag {
	flags := make([]Flag, len(items))
	seen := make(map[string]bool)
	for i, item := range items {
		var key any = i
		if i < len(ids) && ids[i] != "" && !seen[ids[i]] {
			key = ids[i]
			seen[ids[i]] = true
		}
		flags[i] = Flag{Key: key, Value: ui.NewSignal(initial(item))}
	}
	return flags
}
