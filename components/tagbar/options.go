package tagbar

import (
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a preset density for the tag bar and its chips.
type Size int

const (
	SM Size = iota // Compact: 42 DIP bar, 26 DIP chips
	MD             // Default: 52 DIP bar, 30 DIP chips
	LG             // Spacious: 58 DIP bar, 34 DIP chips
)

// Sizes lists all preset tag bar sizes.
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

func (s Size) apply(c *config) { c.size = s }

type barMetrics struct {
	barH      float32
	chipH     float32
	chipGap   float32
	chipRad   float32
	chipPadX  float32
	chipMaxW  float32
	padY      float32
	padX      float32
	fontSize  float32
	metaSize  float32
	iconSize  float32
	titleSize float32
}

func metricsFor(s Size) barMetrics {
	switch s {
	case SM:
		return barMetrics{
			barH: 42, chipH: 26, chipGap: 6, chipRad: 13, chipPadX: 8, chipMaxW: 168,
			padY: 0, padX: 8, fontSize: 12, metaSize: 10, iconSize: 13, titleSize: 13,
		}
	case LG:
		return barMetrics{
			barH: 58, chipH: 34, chipGap: 8, chipRad: 17, chipPadX: 11, chipMaxW: 210,
			padY: 0, padX: 12, fontSize: 14, metaSize: 12, iconSize: 15, titleSize: 15,
		}
	default:
		return barMetrics{
			barH: 52, chipH: 30, chipGap: 7, chipRad: 15, chipPadX: 9, chipMaxW: 188,
			padY: 0, padX: 10, fontSize: 13, metaSize: 11, iconSize: 14, titleSize: 14,
		}
	}
}

// Labels overrides built-in UI strings for localization or domain terminology.
// Any empty field falls back to the English default.
type Labels struct {
	Title             string // Toolbar heading & accessible name ("Tags")
	All               string // Group filter & overflow button ("All")
	AllTags           string // Popup browse title & accessible name ("All tags")
	ShowAllTags       string // Tooltip on overflow button ("Show all tags")
	SearchPlaceholder string // Search input placeholder & label ("Search tags")
	NewTag            string // Create button & editor title ("New tag")
	Close             string // Close button label ("Close tags")
	Empty             string // No search results text ("No matching tags")
	Combine           string // Combine action ("Combine")
	CombineTitle      string // Combine mode title ("Combine tags")
	Merge             string // Merge action ("Merge")
	MergeTitle        string // Merge mode title ("Merge tags")
	Edit              string // Edit action ("Edit")
	EditTitle         string // Edit mode title ("Edit tag")
	Clear             string // Clear selection action ("Clear")
	Cancel            string // Cancel action ("Cancel")
	Apply             string // Apply combine action ("Apply")
	Preview           string // Preview merge action ("Preview")
	Save              string // Save editor action ("Save")
	Back              string // Back action ("Back")
	Delete            string // Delete action ("Delete")
	DeleteTag         string // Confirm delete button ("Delete tag")
	DeleteHint        string // Confirm delete explanation ("Only the tag and its associations will be removed.")
	ConfirmMerge      string // Confirm merge button ("Confirm merge")
	MatchAll          string // Match all toggle ("Match all")
	MatchAny          string // Match any toggle ("Match any")
	SelectedFormat    string // Draft count format with %d ("Selected %d")
	NamePlaceholder   string // Editor name placeholder ("Tag name")
	GroupPlaceholder  string // Editor group placeholder ("Group (optional)")
	KeepTitle         string // Merge target heading ("Choose the tag to keep")
	MissingSelection  string // Stale selection heading ("Selection no longer available")
	CloseAction       string // Fallback close button ("Close")
}

func defaultLabels() Labels {
	return Labels{
		Title:             "Tags",
		All:               "All",
		AllTags:           "All tags",
		ShowAllTags:       "Show all tags",
		SearchPlaceholder: "Search tags",
		NewTag:            "New tag",
		Close:             "Close tags",
		Empty:             "No matching tags",
		Combine:           "Combine",
		CombineTitle:      "Combine tags",
		Merge:             "Merge",
		MergeTitle:        "Merge tags",
		Edit:              "Edit",
		EditTitle:         "Edit tag",
		Clear:             "Clear",
		Cancel:            "Cancel",
		Apply:             "Apply",
		Preview:           "Preview",
		Save:              "Save",
		Back:              "Back",
		Delete:            "Delete",
		DeleteTag:         "Delete tag",
		DeleteHint:        "Only the tag and its associations will be removed.",
		ConfirmMerge:      "Confirm merge",
		MatchAll:          "Match all",
		MatchAny:          "Match any",
		SelectedFormat:    "Selected %d",
		NamePlaceholder:   "Tag name",
		GroupPlaceholder:  "Group (optional)",
		KeepTitle:         "Choose the tag to keep",
		MissingSelection:  "Selection no longer available",
		CloseAction:       "Close",
	}
}

func mergeLabels(base, over Labels) Labels {
	pick := func(a, b string) string {
		if b != "" {
			return b
		}
		return a
	}
	return Labels{
		Title:             pick(base.Title, over.Title),
		All:               pick(base.All, over.All),
		AllTags:           pick(base.AllTags, over.AllTags),
		ShowAllTags:       pick(base.ShowAllTags, over.ShowAllTags),
		SearchPlaceholder: pick(base.SearchPlaceholder, over.SearchPlaceholder),
		NewTag:            pick(base.NewTag, over.NewTag),
		Close:             pick(base.Close, over.Close),
		Empty:             pick(base.Empty, over.Empty),
		Combine:           pick(base.Combine, over.Combine),
		CombineTitle:      pick(base.CombineTitle, over.CombineTitle),
		Merge:             pick(base.Merge, over.Merge),
		MergeTitle:        pick(base.MergeTitle, over.MergeTitle),
		Edit:              pick(base.Edit, over.Edit),
		EditTitle:         pick(base.EditTitle, over.EditTitle),
		Clear:             pick(base.Clear, over.Clear),
		Cancel:            pick(base.Cancel, over.Cancel),
		Apply:             pick(base.Apply, over.Apply),
		Preview:           pick(base.Preview, over.Preview),
		Save:              pick(base.Save, over.Save),
		Back:              pick(base.Back, over.Back),
		Delete:            pick(base.Delete, over.Delete),
		DeleteTag:         pick(base.DeleteTag, over.DeleteTag),
		DeleteHint:        pick(base.DeleteHint, over.DeleteHint),
		ConfirmMerge:      pick(base.ConfirmMerge, over.ConfirmMerge),
		MatchAll:          pick(base.MatchAll, over.MatchAll),
		MatchAny:          pick(base.MatchAny, over.MatchAny),
		SelectedFormat:    pick(base.SelectedFormat, over.SelectedFormat),
		NamePlaceholder:   pick(base.NamePlaceholder, over.NamePlaceholder),
		GroupPlaceholder:  pick(base.GroupPlaceholder, over.GroupPlaceholder),
		KeepTitle:         pick(base.KeepTitle, over.KeepTitle),
		MissingSelection:  pick(base.MissingSelection, over.MissingSelection),
		CloseAction:       pick(base.CloseAction, over.CloseAction),
	}
}

// Icons overrides the glyphs used inside the bar and popup. Unset fields
// retain the built-in SVGs. *Spec fields accept unified icon.Spec values
// (SVG, SF Symbol, or animated PulsoIcon) and take precedence over *ui.SVG.
type Icons struct {
	Tag        *ui.SVG
	Check      *ui.SVG
	Down       *ui.SVG
	Search     *ui.SVG
	Plus       *ui.SVG
	Close      *ui.SVG
	TagSpec    icon.Spec
	CheckSpec  icon.Spec
	DownSpec   icon.Spec
	SearchSpec icon.Spec
	PlusSpec   icon.Spec
	CloseSpec  icon.Spec
}

func resolveIcons(over Icons) Icons {
	pick := func(a, b *ui.SVG) *ui.SVG {
		if b != nil {
			return b
		}
		return a
	}
	return Icons{
		Tag:        pick(tagIcon, over.Tag),
		Check:      pick(checkIcon, over.Check),
		Down:       pick(downIcon, over.Down),
		Search:     pick(searchIcon, over.Search),
		Plus:       pick(plusIcon, over.Plus),
		Close:      pick(closeIcon, over.Close),
		TagSpec:    over.TagSpec,
		CheckSpec:  over.CheckSpec,
		DownSpec:   over.DownSpec,
		SearchSpec: over.SearchSpec,
		PlusSpec:   over.PlusSpec,
		CloseSpec:  over.CloseSpec,
	}
}

func (ic Icons) tag() icon.Spec    { return icon.Resolve(ic.TagSpec, ic.Tag) }
func (ic Icons) check() icon.Spec  { return icon.Resolve(ic.CheckSpec, ic.Check) }
func (ic Icons) down() icon.Spec   { return icon.Resolve(ic.DownSpec, ic.Down) }
func (ic Icons) search() icon.Spec { return icon.Resolve(ic.SearchSpec, ic.Search) }
func (ic Icons) plus() icon.Spec   { return icon.Resolve(ic.PlusSpec, ic.Plus) }
func (ic Icons) close() icon.Spec  { return icon.Resolve(ic.CloseSpec, ic.Close) }

// WithLabels overrides one or more built-in UI strings (empty fields keep defaults).
func WithLabels(l Labels) Option {
	return optionFunc(func(c *config) { c.labels = mergeLabels(c.labels, l) })
}

// Title sets the toolbar heading and accessible name (shorthand for WithLabels).
func Title(text string) Option {
	return optionFunc(func(c *config) {
		if text != "" {
			c.labels.Title = text
		}
	})
}

// Placeholder sets the search input placeholder and accessible name.
func Placeholder(text string) Option {
	return optionFunc(func(c *config) {
		if text != "" {
			c.labels.SearchPlaceholder = text
		}
	})
}

// EmptyText sets the message shown when no tags match the current filter.
func EmptyText(text string) Option {
	return optionFunc(func(c *config) {
		if text != "" {
			c.labels.Empty = text
		}
	})
}

// WithIcons overrides one or more built-in SVG glyphs (nil fields keep defaults).
func WithIcons(icons Icons) Option {
	return optionFunc(func(c *config) { c.icons = resolveIcons(icons) })
}

// Height overrides the toolbar height in DIPs. Supports static or reactive Float32Value.
func Height[V values.Float32Value](dips V) Option {
	read := values.Float32(dips)
	return optionFunc(func(c *config) { c.height = read })
}

// ChipHeight overrides the tag chip height in DIPs.
func ChipHeight(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips > 0 {
			c.chipH = dips
		}
	})
}

// ChipGap overrides the spacing between tag chips in DIPs.
func ChipGap(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips >= 0 {
			c.chipGap = dips
			c.hasChipGap = true
		}
	})
}

// ChipMaxWidth overrides the maximum width of a single tag chip in DIPs (default 188 for MD).
func ChipMaxWidth(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips > 0 {
			c.chipMaxW = dips
		}
	})
}

// ChipRadius overrides the corner radius of tag chips in DIPs.
func ChipRadius(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips >= 0 {
			c.chipRad = dips
			c.hasChipRad = true
		}
	})
}

// Padding overrides the toolbar's vertical and horizontal padding in DIPs.
func Padding(vertical, horizontal float32) Option {
	return optionFunc(func(c *config) {
		c.padY = max(0, vertical)
		c.padX = max(0, horizontal)
		c.hasPad = true
	})
}

// PopupRadius overrides the expanded popup corner radius in DIPs (default 21).
func PopupRadius(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips >= 0 {
			c.popupRadius = dips
			c.hasPopupRadius = true
		}
	})
}

// PopupPadding overrides the expanded popup inner padding in DIPs (default 14).
func PopupPadding(dips float32) Option {
	return optionFunc(func(c *config) {
		if dips >= 0 {
			c.popupPadding = dips
			c.hasPopupPadding = true
		}
	})
}

// PopupDuration overrides the popup open and close transition durations.
func PopupDuration(open, close time.Duration) Option {
	return optionFunc(func(c *config) {
		if open > 0 {
			c.openDur = open
		}
		if close > 0 {
			c.closeDur = close
		}
	})
}

// PopupSkin overrides the material family of the expanded popup independently
// of the collapsed bar.
func PopupSkin[V theme.SkinValue](v V) Option {
	return optionFunc(func(c *config) {
		c.popupSkin = values.Skin(v)
		c.popupCustom = nil
	})
}

// PopupLiquidWith supplies a custom material for the expanded popup only.
func PopupLiquidWith(m liquid.Material) Option {
	return optionFunc(func(c *config) {
		c.popupCustom = &m
		c.popupSkin = nil
	})
}

// Feedback configures decorative hover and press feedback intensity for tag
// chips and controls.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = src })
}

// PopupMotion selects the opening/closing popup animation (popup.LiquidPreset,
// popup.DropPreset, popup.IOSPreset, or a caller-provided popup.CustomMotion).
// When omitted, TagBar uses IOSMorph with MorphPull to draw the panel out of the bar.
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(c *config) { c.popupMotion = m })
}

// Framed controls whether the collapsed tag bar draws its own outer glass card
// (true by default). Pass false to embed the bar directly inside an existing
// glass toolbar or pane while keeping the expanded popup framed.
func Framed(on bool) Option {
	return optionFunc(func(c *config) { c.framed = on })
}

// Tint overrides the accent color used for active chips and selection icons
// (defaults to theme.Link).
func Tint(color sty.Color) Option {
	return optionFunc(func(c *config) { c.tint = color })
}

// Accent is an alias for Tint matching the goglass option vocabulary.
func Accent(color sty.Color) Option { return Tint(color) }

// ShowTitle controls whether the leading icon and title are displayed when the
// bar is wide enough (true by default).
func ShowTitle(on bool) Option {
	return optionFunc(func(c *config) { c.showTitle = on })
}

// ShowCounts controls whether item counts are shown inside chips (true by default).
func ShowCounts(on bool) Option {
	return optionFunc(func(c *config) { c.showCounts = on })
}

// ShowSearch controls whether the toolbar's quick search icon button is shown (true by default).
func ShowSearch(on bool) Option {
	return optionFunc(func(c *config) { c.showSearch = on })
}

// ShowAllButton controls whether the "All / +N" overflow trigger button is shown (true by default).
func ShowAllButton(on bool) Option {
	return optionFunc(func(c *config) { c.showAllButton = on })
}

// ShowGroups controls whether the group filter strip is shown in the popup (true by default).
func ShowGroups(on bool) Option {
	return optionFunc(func(c *config) { c.showGroups = on })
}

// AllowCombine controls whether multi-tag Combine mode is offered in the popup (true by default).
func AllowCombine(on bool) Option {
	return optionFunc(func(c *config) { c.allowCombine = on })
}

// AllowClear controls whether the Clear selection button is shown in the popup (true by default).
func AllowClear(on bool) Option {
	return optionFunc(func(c *config) { c.allowClear = on })
}

// PrioritizeSelected controls whether selected and recently picked tags are
// floated to the front of the list (true by default). Set false to preserve
// the caller's exact item order.
func PrioritizeSelected(on bool) Option {
	return optionFunc(func(c *config) { c.prioritize = on })
}

// SearchShortcut controls whether pressing '/' on the bar opens the popup (true by default).
func SearchShortcut(on bool) Option {
	return optionFunc(func(c *config) { c.searchShortcut = on })
}

// Leading injects custom UI before the quick-tag rail inside the bar.
func Leading(fn func()) Option {
	return optionFunc(func(c *config) { c.leading = fn })
}

// Trailing injects custom UI at the end of the bar (after built-in action buttons).
func Trailing(fn func()) Option {
	return optionFunc(func(c *config) { c.trailing = fn })
}

// PanelFooter injects custom UI into the popup's bottom action bar in browse mode.
func PanelFooter(fn func()) Option {
	return optionFunc(func(c *config) { c.panelFooter = fn })
}

// ChipContent customizes the interior rendered inside each tag chip while
// preserving click handling, hover/active styling, press spring, and accessibility.
func ChipContent(fn func(it Item, active bool)) Option {
	return optionFunc(func(c *config) { c.chipContent = fn })
}

// OnChange fires whenever the selection is updated by user interaction or
// programmatic TagBar methods (Select, Clear).
func OnChange(fn func(Selection)) Option {
	return optionFunc(func(c *config) { c.onChange = fn })
}

// OnOpenChange fires whenever the floating popup opens or closes.
func OnOpenChange(fn func(open bool)) Option {
	return optionFunc(func(c *config) { c.onOpenChange = fn })
}
