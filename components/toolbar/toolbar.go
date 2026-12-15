// Package toolbar arranges GoGlass actions in a keyboard-navigable bar.
// Actions that do not fit move to the toolbar's More menu.
//
//	toolbar.New(c, []toolbar.Action{
//		{ID: "open", Label: "Open", OnClick: openSelection},
//		{ID: "remove", Label: "Remove", OnClick: requestRemoval},
//	}, toolbar.Name("Record actions"))
package toolbar

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
)

// Action is a command with a stable ID and a label for assistive technology
// and the overflow menu. Consecutive actions with the same nonempty Group
// move into overflow together. An action without a callback is disabled.
type Action struct {
	ID       string
	Label    string
	Group    string
	Icon     *ui.SVG
	IconOnly bool
	Disabled bool
	OnClick  func()
}

// Toolbar is a GoGlass action bar.
type Toolbar struct{ ui.Element }

// Option configures a Toolbar.
type Option interface{ apply(*config) }

type config struct {
	name    string
	buttons []button.Option
}

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Name sets the accessible name of the toolbar.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// ButtonOptions styles the toolbar buttons, including their glass skin.
// Each action controls its own accessible label, disabled state and callback.
func ButtonOptions(opts ...button.Option) Option {
	return optionFunc(func(cfg *config) { cfg.buttons = opts })
}

// New builds a toolbar that places any actions beyond its available width
// in a native More menu. An action's callback works in either location.
func New(c *ui.Context, actions []Action, opts ...Option) Toolbar {
	cfg := config{name: "Actions"}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	addAction := func(action Action) {
		label, size := action.Label, button.SM
		if action.Icon != nil && action.IconOnly {
			label, size = "", button.IconSM
		}
		buttonOpts := []button.Option{button.Secondary, size}
		buttonOpts = append(buttonOpts, cfg.buttons...)
		buttonOpts = append(buttonOpts, button.Name(action.Label), button.Leading(action.Icon),
			button.Disabled(action.Disabled || action.OnClick == nil), button.OnClick(action.OnClick))
		if action.ID != "" {
			c.Key("gg:toolbar:" + action.ID)
		}
		button.New(c, label, buttonOpts...)
	}

	bar := ui.Toolbar(c, func() {
		for first := 0; first < len(actions); {
			group := actions[first].Group
			end := first + 1
			if group != "" {
				for end < len(actions) && actions[end].Group == group {
					end++
				}
			}
			if end-first == 1 {
				addAction(actions[first])
			} else {
				if actions[first].ID != "" {
					c.Key("gg:toolbar-group:" + actions[first].ID)
				}
				ui.Row(c).AlignItems(ui.Center).Gap(c.Theme().Space(1)).Children(func() {
					for _, action := range actions[first:end] {
						addAction(action)
					}
				})
			}
			first = end
		}
	}).Label(cfg.name)
	return Toolbar{Element: bar}
}
