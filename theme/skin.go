package theme

import "github.com/egoist/mygo/ui"

// Skin selects the surface material family of a GoGlass component.
//
// SkinDefault leaves each component on its own default skin (for example Solid
// for buttons, cards and sidebar, frosted glass for tabs/segmented, or Lens for
// photocard and popup).
type Skin uint8

const (
	SkinDefault Skin = iota
	SkinSolid
	SkinLiquid
	SkinLens
)

func (s Skin) String() string {
	switch s {
	case SkinDefault:
		return "default"
	case SkinSolid:
		return "solid"
	case SkinLiquid:
		return "liquid"
	case SkinLens:
		return "lens"
	default:
		return "skin"
	}
}

// SkinValue is what a Skin option takes: a Skin constant, a getter function,
// or a reactive Signal, Memo, or Async of Skin.
type SkinValue interface {
	Skin | func() Skin | *ui.Signal[Skin] | *ui.Memo[Skin] | *ui.Async[Skin]
}
