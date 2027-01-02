package tagbar

import (
	"fmt"
	"slices"
	"strings"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/theme"
)

func action[V ui.StringValue](label V, click func(), opts ...button.Option) ui.Element {
	base := []button.Option{button.SM, button.Secondary, button.Pill(true), button.Surface(theme.SurfaceFlat), button.OnClick(click)}
	return button.New(label, append(base, opts...)...).Element
}

func (b *TagBar) panel() {
	ui.DynamicOn(b.mode.Get, func(mode panelMode) {
		switch mode {
		case create, edit:
			b.editor(mode)
		case deleting:
			b.confirmDelete()
		case preview:
			b.confirmMerge()
		default:
			b.picker(mode)
		}
	})
}

func (b *TagBar) toggle(id string) {
	ids := slices.Clone(b.draft.Peek())
	if i := slices.Index(ids, id); i >= 0 {
		ids = slices.Delete(ids, i, i+1)
	} else {
		ids = append(ids, id)
	}
	b.draft.Set(ids)
}

func (b *TagBar) filtered() []Item {
	q := strings.ToLower(strings.TrimSpace(b.query.Get()))
	group, only := b.group.Get(), b.onlySelected.Get()
	var out []Item
	for _, it := range b.ordered.Get() {
		if only && !slices.Contains(b.draft.Get(), it.ID) {
			continue
		}
		if group != "" && it.Group != group {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(it.Name), q) {
			out = append(out, it)
		}
	}
	return out
}

func (b *TagBar) picker(mode panelMode) {
	manage := b.cfg.manage
	lbl := b.cfg.labels
	icons := b.cfg.icons
	m := b.m
	results := ui.NewMemoFunc(b.filtered, slices.Equal[[]Item])
	ui.Row().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
		ui.Show(func() bool { return b.Size().Get().Width > 430 }, func() {
			title := lbl.AllTags
			if mode == combine {
				title = lbl.CombineTitle
			} else if mode == merging {
				title = lbl.MergeTitle
			}
			ui.Text(title).Style(sty.FontSize(15), sty.FontWeight(600))
			ui.Text(func() string { return fmt.Sprint(len(results.Get())) }).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
		})
		field := input.New(b.query, input.Name(lbl.SearchPlaceholder), input.Placeholder(lbl.SearchPlaceholder), input.LeadingIcon(icons.search()), input.Clearable(true), input.Surface(theme.SurfaceFlat), input.Pill(true),
			input.OnSubmit(func(string) {
				if list := ui.Untrack(results.Get); len(list) > 0 {
					if mode == browse {
						b.selectIDs([]string{list[0].ID}, false)
					} else {
						b.toggle(list[0].ID)
					}
				}
			}))
		field.Style(sty.Width(0), sty.Grow(1))
		b.focusOnOpen(field.Control())
		if mode == browse && manage.Create != nil {
			iconButton(lbl.NewTag, icons.plus(), func() { b.mode.Set(create) })
		}
		iconButton(lbl.Close, icons.close(), b.Close)
	})
	if b.cfg.showGroups {
		ui.Dynamic(func() {
			// A group strip should never add more rows to the popup.
			groups := []string{""}
			for _, it := range b.items() {
				if !slices.Contains(groups, it.Group) {
					groups = append(groups, it.Group)
				}
			}
			if len(groups) == 1 {
				return
			}
			ui.ScrollView().Style(sty.Width(sty.Fill), sty.Height(32)).ScrollbarAxes(true, false).Children(func() {
				ui.Row().Style(sty.Gap(4)).Children(func() {
					for _, g := range groups {
						name := g
						if g == "" {
							name = lbl.All
						}
						active := func() bool { return !b.onlySelected.Get() && b.group.Get() == g }
						action(name, func() { b.group.Set(g); b.onlySelected.Set(false) }, button.Ghost).Selected(active).Style(sty.Background(func() sty.Color {
							if active() {
								return b.tokens().State
							}
							return sty.Transparent
						}))
					}
				})
			})
		})
	}
	ui.Dynamic(func() {
		list := results.Get()
		if len(list) == 0 {
			ui.Text(lbl.Empty).Style(sty.Padding(14), sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
			return
		}
		scroll := ui.NewScrollState()
		view := ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(func() float32 {
			h := float32(b.cfg.rows)*float32(m.chipH+m.chipGap) + 6
			return max(m.chipH+6, min(h, b.ctx.Size().Get().Height-198))
		})).TrackScroll(scroll).ScrollbarAxes(false, true)
		ui.Watch(func() bool { return scroll.MaxY()-scroll.Y() > 1 && !b.ctx.Preferences().HighContrast }, func(fade, _ bool) {
			if !fade {
				view.Mask()
				return
			}
			solid := sty.RGB(0, 0, 0)
			view.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: solid}, {Color: solid, At: .91}, {Color: sty.Transparent, At: 1}}}})
		})
		view.Children(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(m.chipGap), sty.Padding(3, 9, 3, 2)).Children(func() {
				for _, it := range list {
					b.chip(it, b.chipWidth(it, true), true, false)
				}
			})
		})
	})
	ui.Row().Style(sty.Gap(6), sty.Align(sty.Center), sty.Wrap(true), sty.Padding(6, 0, 0, 0), sty.BorderWidth(1, 0, 0, 0), sty.BorderColor(func() sty.Color { return b.tokens().Border })).Children(func() {
		if mode == browse {
			if b.cfg.allowCombine {
				action(lbl.Combine, func() { b.mode.Set(combine) })
			}
			if manage.Merge != nil {
				action(lbl.Merge, func() { b.mode.Set(merging) }, button.Disabled(func() bool { return len(b.items()) < 2 }))
			}
			if manage.Edit != nil || manage.Delete != nil {
				ui.Show(func() bool { return len(b.draft.Get()) == 1 }, func() { action(lbl.Edit, func() { b.mode.Set(edit) }) })
			}
			if b.cfg.panelFooter != nil {
				b.cfg.panelFooter()
			}
			ui.Spacer()
			if b.cfg.allowClear {
				action(lbl.Clear, func() { b.selectIDs(nil, false) }, button.Ghost)
			}
			return
		}
		action(func() string { return fmt.Sprintf(lbl.SelectedFormat, len(b.draft.Get())) }, func() {
			b.onlySelected.Set(!b.onlySelected.Peek())
			b.group.Set("")
			b.query.Set("")
		}).Selected(b.onlySelected)
		if mode == combine {
			action(func() string {
				if b.anyMatch.Get() {
					return lbl.MatchAny
				}
				return lbl.MatchAll
			}, func() { b.anyMatch.Set(!b.anyMatch.Peek()) }, button.Ghost)
		}
		ui.Spacer()
		action(lbl.Cancel, b.Close, button.Ghost)
		if mode == combine {
			action(lbl.Apply, func() { b.selectIDs(b.draft.Peek(), b.anyMatch.Peek()) }, button.Primary)
		} else {
			action(lbl.Preview, func() {
				ids := validIDs(b.draft.Peek(), b.items())
				if len(ids) >= 2 {
					b.draft.Set(ids)
					b.target.Set(ids[0])
					b.mode.Set(preview)
				}
			}, button.Primary, button.Disabled(func() bool { return len(b.draft.Get()) < 2 }))
		}
	})
}

func lookup(items []Item, id string) (Item, bool) {
	for _, t := range items {
		if t.ID == id {
			return t, true
		}
	}
	return Item{}, false
}

func (b *TagBar) current() (Item, bool) {
	if ids := b.draft.Peek(); len(ids) == 1 {
		return lookup(ui.Untrack(b.items), ids[0])
	}
	return Item{}, false
}

func heading(text string) {
	ui.Text(text).Style(sty.FontSize(15), sty.FontWeight(600), sty.SingleLine(true), sty.Ellipsis("…")).TooltipTruncated()
}

func (b *TagBar) editor(mode panelMode) {
	m := b.cfg.manage
	lbl := b.cfg.labels
	initial := Item{Name: strings.TrimSpace(b.query.Peek()), Group: b.group.Peek()}
	if mode == edit {
		var ok bool
		initial, ok = b.current()
		if !ok {
			b.missing()
			return
		}
		heading(lbl.EditTitle)
	} else {
		heading(lbl.NewTag)
	}
	name, group, fault := ui.NewSignal(initial.Name), ui.NewSignal(initial.Group), ui.NewSignal("")
	submit := func() {
		n, g := strings.TrimSpace(name.Peek()), strings.TrimSpace(group.Peek())
		if n == "" {
			fault.Set("Enter a tag name.")
			return
		}
		for _, it := range b.items() {
			if it.ID != initial.ID && strings.EqualFold(strings.TrimSpace(it.Name), n) {
				fault.Set("A tag with this name already exists.")
				return
			}
		}
		id := initial.ID
		if mode == create {
			id = m.Create(n, g)
			if id == "" {
				fault.Set("Could not create the tag.")
				return
			}
		} else {
			if _, ok := lookup(b.items(), id); !ok {
				fault.Set(lbl.MissingSelection + ".")
				return
			}
			m.Edit(id, n, g)
		}
		b.selectIDs([]string{id}, false)
	}
	if mode == create || m.Edit != nil {
		onSubmit := input.OnSubmit(func(string) { submit() })
		field := input.New(name, input.Name(lbl.NamePlaceholder), input.Placeholder(lbl.NamePlaceholder), input.Surface(theme.SurfaceFlat), onSubmit)
		b.focusOnOpen(field.Control())
		input.New(group, input.Name(lbl.GroupPlaceholder), input.Placeholder(lbl.GroupPlaceholder), input.Surface(theme.SurfaceFlat), onSubmit)
		ui.Show(func() bool { return fault.Get() != "" }, func() {
			ui.Text(fault).Style(sty.TextColor(func() sty.Color { return b.tokens().Destructive }), sty.FontSize(12))
		})
	} else {
		heading(initial.Name)
	}
	ui.Row().Style(sty.Align(sty.Center), sty.Gap(6), sty.Wrap(true)).Children(func() {
		if mode == edit && m.Delete != nil {
			action(lbl.Delete, func() { b.mode.Set(deleting) }, button.Destructive)
		}
		ui.Spacer()
		action(lbl.Cancel, b.Close, button.Ghost)
		if mode == create || m.Edit != nil {
			action(lbl.Save, submit, button.Primary)
		}
	})
}

func (b *TagBar) missing() {
	heading(b.cfg.labels.MissingSelection)
	action(b.cfg.labels.CloseAction, b.Close)
}

func (b *TagBar) confirmDelete() {
	lbl := b.cfg.labels
	it, ok := b.current()
	if !ok {
		b.missing()
		return
	}
	heading(lbl.Delete + " “" + it.Name + "”?")
	ui.Text(lbl.DeleteHint).Style(sty.FontSize(13))
	ui.Row().Style(sty.Justify(sty.End), sty.Gap(6)).Children(func() {
		action(lbl.Cancel, func() { b.mode.Set(edit) }, button.Ghost)
		action(lbl.DeleteTag, func() {
			if _, ok := lookup(b.items(), it.ID); ok {
				b.cfg.manage.Delete(it.ID)
			}
			b.selectIDs(nil, false)
		}, button.Destructive)
	})
}

func (b *TagBar) confirmMerge() {
	m := b.cfg.manage
	lbl := b.cfg.labels
	heading(lbl.KeepTitle)
	ui.Dynamic(func() {
		items := b.items()
		ids := b.draft.Get()
		if len(validIDs(ids, items)) != len(ids) {
			b.missing()
			return
		}
		ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(116)).ScrollbarAxes(false, true).Children(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(b.m.chipGap), sty.Padding(3, 9, 3, 2)).Children(func() {
				for _, id := range ids {
					it, _ := lookup(items, id)
					selected := func() bool { return b.target.Get() == id }
					choice := action(it.Name, func() { b.target.Set(id) }, button.Name("Keep "+it.Name))
					choice.Selected(selected).Style(sty.MaxWidth(190), sty.Background(func() sty.Color {
						if selected() {
							return b.accentColor(b.tokens()).Alpha(.28)
						}
						return sty.Transparent
					}))
				}
			})
		})
		ui.Text(func() string {
			keep, _ := lookup(items, b.target.Get())
			if len(ids) == 2 {
				return fmt.Sprintf("Keep “%s” and remove the other tag.", keep.Name)
			}
			return fmt.Sprintf("Keep “%s” and remove %d other tags.", keep.Name, len(ids)-1)
		}).Style(sty.FontSize(13), sty.SingleLine(true), sty.Ellipsis("…")).TooltipTruncated()
		if m.UnionCount != nil {
			ui.Text(fmt.Sprintf("%d distinct items after merging", m.UnionCount(slices.Clone(ids)))).Style(sty.FontSize(13), sty.FontWeight(600))
		}
		ui.Row().Style(sty.Gap(6), sty.Justify(sty.End)).Children(func() {
			action(lbl.Back, func() { b.mode.Set(merging) }, button.Ghost)
			action(lbl.ConfirmMerge, func() {
				keep := b.target.Peek()
				if !slices.Contains(ids, keep) || len(validIDs(ids, b.items())) != len(ids) {
					return
				}
				m.Merge(keep, slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == keep }))
				b.selectIDs([]string{keep}, false)
			}, button.Primary)
		})
	})
}

// The morph keeps the panel inert during its first frames.
func (b *TagBar) focusOnOpen(field ui.Element) {
	ui.Watch(func() bool { return b.open.Get() && b.overlay.Progress() >= 1 }, func(ready, _ bool) {
		if ready {
			field.AutoFocus()
		}
	})
}
