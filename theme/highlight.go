package theme

import "github.com/egoist/mygo/ui"

// HighlightMode selects the resting indicator or knob independently of its track or tray.
type HighlightMode string

const (
	// HighlightDefault follows the component's skin and custom materials.
	HighlightDefault HighlightMode = ""
	// HighlightFlat uses a flat fill without a backdrop read. Knobs retain an outline.
	HighlightFlat HighlightMode = "flat"
	// HighlightGlass uses a glass material for the resting indicator or knob.
	HighlightGlass HighlightMode = "glass"
)

// HighlightValue accepts a mode or its string spelling, directly or via
// a getter, signal, memo or async value.
type HighlightValue interface {
	ui.StringValue | func() HighlightMode | *ui.Signal[HighlightMode] | *ui.Memo[HighlightMode] | *ui.Async[HighlightMode]
}
