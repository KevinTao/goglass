// Package itemstate binds per-item state to stable identities in compound controls.
package itemstate

import "github.com/egoist/mygo/ui"

// Flag is a boolean stored on a hidden element that can also hold animations.
type Flag struct {
	Key     any
	Element ui.Element
	Value   *bool
}

type flagKey struct{ item any }

// Flags builds one flag per item. A missing, empty, or repeated ID after the
// first occurrence falls back to the item's index. Removal releases the flag
// with its element.
func Flags[T any](c *ui.Context, parent ui.Element, items []T, ids []string, initial func(T) bool) []Flag {
	flags := make([]Flag, len(items))
	parent.Children(func() {
		seen := make(map[string]bool)
		for i, item := range items {
			var key any = i
			if i < len(ids) && ids[i] != "" && !seen[ids[i]] {
				key = ids[i]
				seen[ids[i]] = true
			}
			el := ui.Box(c.Key(flagKey{key})).Hidden(true)
			value := ui.Local(el, "gg:item-flag", func() bool { return initial(item) })
			if value == nil {
				fallback := initial(item)
				value = &fallback
			}
			flags[i] = Flag{Key: key, Element: el, Value: value}
		}
	})
	// An absent parent skips its Children callback.
	if !parent.Valid() {
		for i, item := range items {
			fallback := initial(item)
			flags[i] = Flag{Key: i, Value: &fallback}
		}
	}
	return flags
}
