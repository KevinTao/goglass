// Package toolbar arranges GoGlass actions in a keyboard-navigable bar.
// Actions that do not fit move to the toolbar's More menu.
//
//	toolbar.New([]toolbar.Action{
//		{ID: "open", Label: "Open", OnClick: openSelection},
//		{ID: "remove", Label: "Remove", OnClick: requestRemoval},
//	}, toolbar.Name("Record actions"))
package toolbar

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

// Action is a command with a stable ID and a label for assistive technology
// and the overflow menu. Consecutive actions with the same nonempty Group
// move into overflow together. An action without a callback is disabled.
type Action struct {
	ID       string
	Label    string
	Group    string
	Icon     *ui.SVG
	IconSpec icon.Spec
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
func New[V ui.ListValue[Action]](items V, opts ...Option) Toolbar {
	c := ui.Current()

	cfg := config{name: "Actions"}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	addAction := func(action Action) {
		spec := icon.Resolve(action.IconSpec, action.Icon)
		label, size := action.Label, button.SM
		if spec.IsSet() && action.IconOnly {
			label, size = "", button.IconSM
		}
		buttonOpts := []button.Option{button.Secondary, size}
		buttonOpts = append(buttonOpts, cfg.buttons...)
		buttonOpts = append(buttonOpts, button.Name(action.Label), button.LeadingIcon(spec),
			button.Disabled(action.Disabled || action.OnClick == nil), button.OnClick(action.OnClick))

		button.New(label, buttonOpts...)
	}

	type group struct {
		key     string
		actions []Action
	}
	groups := func() []group {
		var actions []Action
		switch v := any(items).(type) {
		case []Action:
			actions = v
		case func() []Action:
			actions = v()
		case ui.Reader[[]Action]:
			actions = v.Get()
		}
		var result []group
		for first := 0; first < len(actions); {
			end := first + 1
			name := actions[first].Group
			for name != "" && end < len(actions) && actions[end].Group == name {
				end++
			}
			key := actions[first].ID
			if key == "" {
				key = actions[first].Label
			}
			result = append(result, group{key, actions[first:end]})
			first = end
		}
		return result
	}
	readUI := theme.TrackUI(c)
	bar := ui.Toolbar(func() {
		ui.For(groups, func(g group) string { return g.key }, func(g group) {
			if len(g.actions) == 1 {
				addAction(g.actions[0])
				return
			}
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(func() float32 { return readUI().Space(1) })).Children(func() {
				for _, action := range g.actions {
					addAction(action)
				}
			})
		})
	}).Label(cfg.name)

	return Toolbar{Element: bar}
}
