package main

import (
	"fmt"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/glasspair"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

type glassPairDemo struct {
	gap        *ui.Signal[float64]
	merge      *ui.Signal[float64]
	pill       *ui.Signal[bool]
	groupBlend *ui.Signal[bool]
	bookmarked *ui.Signal[bool]
	notified   *ui.Signal[bool]
	lastAction *ui.Signal[string]

	// Drop Morph dropdown state for the two closely placed pill buttons.
	dropFilterOpen *ui.Signal[bool]
	dropSortOpen   *ui.Signal[bool]
	dropFilterSel  *ui.Signal[int]
	dropSortSel    *ui.Signal[int]
}

var (
	glassPairFilters = []string{"All items", "Favorites", "Recent", "Archived"}
	glassPairSorts   = []string{"Date modified", "Name (A–Z)", "File size"}
)

func newGlassPairDemo() glassPairDemo {
	return glassPairDemo{
		gap:            ui.NewSignal(5.0),
		merge:          ui.NewSignal(16.0),
		pill:           ui.NewSignal(true),
		groupBlend:     ui.NewSignal(true),
		bookmarked:     ui.NewSignal(true),
		notified:       ui.NewSignal(false),
		lastAction:     ui.NewSignal("Click or drag either button"),
		dropFilterOpen: ui.NewSignal(false),
		dropSortOpen:   ui.NewSignal(false),
		dropFilterSel:  ui.NewSignal(0),
		dropSortSel:    ui.NewSignal(0),
	}
}

func (app *demo) glassPairOptions(opts ...glasspair.Option) []glasspair.Option {
	base := []glasspair.Option{
		glasspair.Feedback(app.feedbackPolicy),
		glasspair.Skin(app.themeSkin),
	}
	return append(base, opts...)
}

func (app *demo) glassPairDropOptions(sk int, title string, placement popup.Placement) []popup.Option {
	opts := []popup.Option{
		popup.DropMorph(),
		placement,
		popup.Title(title),
		popup.Width(210),
		popup.Padding(12),
		popup.Radius(22),
	}
	switch sk {
	case skinSolid:
		opts = append(opts, popup.Solid(true))
	case skinLiquid:
		opts = append(opts, popup.Liquid(true))
	default:
		opts = append(opts, popup.Lens(true), popup.SoftwareLens(app.softwareLens))
	}
	return opts
}

func (app *demo) glassPairPage(c *ui.Context) {
	gp := &app.glassPair
	gapVal := func() float32 { return float32(gp.gap.Get()) }
	mergeVal := func() float32 { return float32(gp.merge.Get()) }

	section(c, app.note(), "Drop Morph Dropdown",
		"Two closely placed pill-shape buttons. Click either button to emerge a dropdown window with the Drop Morph liquid animation.",
		func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(16), sty.Wrap(true), sty.Padding(4, 2)).Children(func() {
				pair := glasspair.New(
					glasspair.Item{
						Label: "Filter",
						Icon:  iconSelect,
						OnClick: func() {
							gp.dropSortOpen.Set(false)
							gp.dropFilterOpen.Set(!gp.dropFilterOpen.Peek())
						},
					},
					glasspair.Item{
						Label:   "Sort",
						Icon:    iconMenu,
						Variant: glasspair.Primary,
						OnClick: func() {
							gp.dropFilterOpen.Set(false)
							gp.dropSortOpen.Set(!gp.dropSortOpen.Peek())
						},
					},
					app.glassPairOptions(
						glasspair.MD,
						glasspair.Pill(true),
						glasspair.Gap(4),
						glasspair.Merge(14),
						glasspair.Name("Filter and sort dropdowns"),
					)...,
				)

				ui.Text(func() string {
					return fmt.Sprintf("Filter: %s · Sort: %s",
						glassPairFilters[gp.dropFilterSel.Get()],
						glassPairSorts[gp.dropSortSel.Get()],
					)
				}).Style(sty.FontSize(12.5), sty.TextColor(app.note()))

				// Mount Drop Morph popups anchored directly to each pill button.
				ui.DynamicOn(app.skin.Get, func(sk int) {
					renderMenu := func(choices []string, sel *ui.Signal[int], open *ui.Signal[bool], prefix string) func() {
						return func() {
							for i, label := range choices {
								idx, text := i, label
								row := ui.ButtonBase().
									Style(
										sty.Width(sty.Fill),
										sty.Height(30),
										sty.Padding(0, 10),
										sty.Radius(15),
										sty.Cursor(sty.CursorPointer),
										sty.Align(sty.Center),
										sty.Justify(sty.SpaceBetween),
									).
									Label(text).
									Role(ui.RoleMenuItemRadio).
									Checked(func() bool { return sel.Get() == idx })
								row.Style(sty.Pressed(sty.Background(galleryHover)), sty.Hover(sty.Background(galleryHover)))
								row.Children(func() {
									ui.Text(text).Style(sty.FontSize(13))
									ui.Show(func() bool { return sel.Get() == idx }, func() {
										ui.Icon(calendarCheck).Style(sty.Width(16), sty.Height(16))
									})
								})
								row.OnClick(func() {
									sel.Set(idx)
									gp.lastAction.Set(prefix + ": " + text)
									open.Set(false)
								})
							}
						}
					}

					popup.NewAnchor(
						popup.Anchor{
							Element:        pair.First(),
							CornerRadius:   17,
							ReplaceSurface: pair.ReplaceFirstSurface,
							ContentOpacity: pair.FirstContentOpacity,
						},
						gp.dropFilterOpen,
						renderMenu(glassPairFilters, gp.dropFilterSel, gp.dropFilterOpen, "Filter"),
						app.glassPairDropOptions(sk, "Filter items", popup.BottomCenter)...,
					)
					popup.NewAnchor(
						popup.Anchor{
							Element:        pair.Second(),
							CornerRadius:   17,
							ReplaceSurface: pair.ReplaceSecondSurface,
							ContentOpacity: pair.SecondContentOpacity,
						},
						gp.dropSortOpen,
						renderMenu(glassPairSorts, gp.dropSortSel, gp.dropSortOpen, "Sort"),
						app.glassPairDropOptions(sk, "Sort by", popup.BottomCenter)...,
					)
				})
			})
		},
	)

	section(c, app.note(), "Liquid Fusion Playground",
		"Two closely placed glass buttons rendered in a single liquid.Morph pass. Press and drag either button to feel the meniscus stretch and sympathetic neighbor pull.",
		func() {
			// Controls card for tuning Gap, Merge, Pill and GroupBlend.
			app.card(c, card.Content(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(14)).Children(func() {
						ui.Text("Gap").Style(sty.Width(48), sty.FontSize(12.5), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
						slider.New(gp.gap, 0, 18, append(app.sliderOptions(), slider.SM, slider.Step(0.5), slider.Label("Button gap"))...).Style(sty.Grow(1))
						ui.Text(func() string { return fmt.Sprintf("%.1f DIP", gp.gap.Get()) }).Style(sty.Width(58), sty.FontSize(12), sty.TextColor(app.note()))
					})
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(14)).Children(func() {
						ui.Text("Merge").Style(sty.Width(48), sty.FontSize(12.5), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
						slider.New(gp.merge, 0, 32, append(app.sliderOptions(), slider.SM, slider.Step(1), slider.Label("Liquid merge radius"))...).Style(sty.Grow(1))
						ui.Text(func() string { return fmt.Sprintf("%.0f DIP", gp.merge.Get()) }).Style(sty.Width(58), sty.FontSize(12), sty.TextColor(app.note()))
					})
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(18), sty.Wrap(true)).Children(func() {
						ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
							toggle.New(gp.pill, append(app.switchOptions(), toggle.SM, toggle.Label("Pill shape"))...)
							ui.Text("Pill shape").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.Text))
						})
						ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
							toggle.New(gp.groupBlend, append(app.switchOptions(), toggle.SM, toggle.Label("Group blend"))...)
							ui.Text("Group blend").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.Text))
						})
						badge.New(gp.lastAction, append(app.badgeOptions(), badge.Secondary, badge.SM)...)
					})
				})
			}))

			// Bare showcase directly over the gallery backdrop so Liquid/Lens
			// refraction and the meniscus bridge read clearly.
			ui.DynamicOn(func() [2]bool { return [2]bool{gp.pill.Get(), gp.groupBlend.Get()} }, func(mode [2]bool) {
				pill, group := mode[0], mode[1]
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(20), sty.Wrap(true), sty.Padding(8, 2)).Children(func() {
					glasspair.New(
						glasspair.Item{
							Label:   "Share",
							Icon:    iconArrowUp,
							OnClick: func() { gp.lastAction.Set("Clicked Share") },
						},
						glasspair.Item{
							Label:   "Delete",
							Icon:    iconTrash,
							Variant: glasspair.Destructive,
							OnClick: func() { gp.lastAction.Set("Clicked Delete") },
						},
						app.glassPairOptions(
							glasspair.MD,
							glasspair.Gap(gapVal),
							glasspair.Merge(mergeVal),
							glasspair.Pill(pill),
							glasspair.GroupBlend(group),
							glasspair.Name("Share or delete"),
						)...,
					)
					glasspair.New(
						glasspair.Item{
							Label:   "Save Draft",
							OnClick: func() { gp.lastAction.Set("Clicked Save Draft") },
						},
						glasspair.Item{
							Label:   "Publish",
							Variant: glasspair.Primary,
							OnClick: func() { gp.lastAction.Set("Clicked Publish") },
						},
						app.glassPairOptions(
							glasspair.MD,
							glasspair.Gap(gapVal),
							glasspair.Merge(mergeVal),
							glasspair.Pill(pill),
							glasspair.GroupBlend(group),
							glasspair.Name("Draft or publish"),
						)...,
					)
					glasspair.New(
						glasspair.Item{
							Name:    "Add item",
							Icon:    iconPlus,
							Tooltip: "Add item",
							OnClick: func() { gp.lastAction.Set("Clicked Add") },
						},
						glasspair.Item{
							Name:    "Quick settings",
							Icon:    iconSettings,
							Tooltip: "Quick settings",
							OnClick: func() { gp.lastAction.Set("Clicked Settings") },
						},
						app.glassPairOptions(
							glasspair.LG,
							glasspair.Gap(gapVal),
							glasspair.Merge(mergeVal),
							glasspair.Pill(pill),
							glasspair.GroupBlend(group),
							glasspair.Name("Quick icons"),
						)...,
					)
				})
			})
		},
	)

	section(c, app.note(), "Sizes & Orientations",
		"SM, MD and LG presets, equal-width pairs, and vertical stacked pairs.",
		func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(18), sty.Wrap(true)).Children(func() {
				for _, sz := range glasspair.Sizes {
					s := sz
					ui.Column().Style(sty.Gap(6)).Children(func() {
						ui.Text(s.String()).Style(sty.FontSize(11.5), sty.TextColor(app.note()))
						glasspair.New(
							glasspair.Item{Label: "Back", OnClick: func() { gp.lastAction.Set("Back (" + s.String() + ")") }},
							glasspair.Item{Label: "Next", Variant: glasspair.Primary, OnClick: func() { gp.lastAction.Set("Next (" + s.String() + ")") }},
							app.glassPairOptions(s, glasspair.Gap(5), glasspair.Merge(14))...,
						)
					})
				}
				ui.Column().Style(sty.Gap(6)).Children(func() {
					ui.Text("vertical pill").Style(sty.FontSize(11.5), sty.TextColor(app.note()))
					glasspair.New(
						glasspair.Item{Name: "Zoom in", Icon: iconPlus, OnClick: func() { gp.lastAction.Set("Zoom in") }},
						glasspair.Item{Name: "Settings", Icon: iconSettings, OnClick: func() { gp.lastAction.Set("Vertical settings") }},
						app.glassPairOptions(glasspair.MD, glasspair.Direction(glasspair.Vertical), glasspair.Gap(5), glasspair.Merge(14))...,
					)
				})
				ui.Column().Style(sty.Gap(6)).Children(func() {
					ui.Text("vertical squircle").Style(sty.FontSize(11.5), sty.TextColor(app.note()))
					glasspair.New(
						glasspair.Item{Label: "Up", OnClick: func() { gp.lastAction.Set("Move up") }},
						glasspair.Item{Label: "Down", OnClick: func() { gp.lastAction.Set("Move down") }},
						app.glassPairOptions(glasspair.SM, glasspair.Direction(glasspair.Vertical), glasspair.Pill(false), glasspair.Gap(4), glasspair.Merge(12))...,
					)
				})
			})
		},
	)

	section(c, app.note(), "States & Surface Inheritance",
		"Active toggles, disabled items, and automatic Flat inheritance inside a glass Card versus an explicit SurfaceGlass override.",
		func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(18), sty.Wrap(true)).Children(func() {
				glasspair.New(
					glasspair.Item{
						Label:      "Bookmark",
						ActiveFunc: gp.bookmarked.Get,
						OnClick: func() {
							gp.bookmarked.Set(!gp.bookmarked.Peek())
							gp.lastAction.Set("Toggled Bookmark")
						},
					},
					glasspair.Item{
						Label:      "Notify",
						Icon:       iconToast,
						ActiveFunc: gp.notified.Get,
						OnClick: func() {
							gp.notified.Set(!gp.notified.Peek())
							gp.lastAction.Set("Toggled Notify")
						},
					},
					app.glassPairOptions(glasspair.MD, glasspair.Gap(5), glasspair.Merge(14))...,
				)
				glasspair.New(
					glasspair.Item{Label: "Undo", Disabled: true},
					glasspair.Item{Label: "Redo", OnClick: func() { gp.lastAction.Set("Clicked Redo") }},
					app.glassPairOptions(glasspair.MD, glasspair.Gap(5), glasspair.Merge(14))...,
				)
			})

			app.card(c, card.Content(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(20), sty.Wrap(true)).Children(func() {
					ui.Column().Style(sty.Gap(6)).Children(func() {
						ui.Text("SurfaceAuto (inherits Flat inside Card)").Style(sty.FontSize(12), sty.TextColor(app.note()))
						glasspair.New(
							glasspair.Item{Label: "Cancel", OnClick: func() { gp.lastAction.Set("Card Cancel") }},
							glasspair.Item{Label: "Confirm", Variant: glasspair.Primary, OnClick: func() { gp.lastAction.Set("Card Confirm") }},
							app.glassPairOptions(glasspair.SM, glasspair.Gap(5))...,
						)
					})
					ui.Column().Style(sty.Gap(6)).Children(func() {
						ui.Text("SurfaceGlass (explicit glass override)").Style(sty.FontSize(12), sty.TextColor(app.note()))
						glasspair.New(
							glasspair.Item{Label: "Cancel", OnClick: func() { gp.lastAction.Set("Glass Cancel") }},
							glasspair.Item{Label: "Confirm", Variant: glasspair.Primary, OnClick: func() { gp.lastAction.Set("Glass Confirm") }},
							app.glassPairOptions(glasspair.SM, glasspair.Gap(5), glasspair.Surface(theme.SurfaceGlass))...,
						)
					})
				})
			}))
		},
	)

	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)",
		"Hover either glass button to trigger its PulsoIcon, SF Symbol, or animated SVG icon via Item.IconSpec / TrailingIconSpec.", func() {
			ui.Row().Style(sty.Gap(18), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
				glasspair.New(
					glasspair.Item{Label: "Like", IconSpec: icon.Pulso(icons.Heart(), pulsoicon.Solid(true)), OnClick: func() { gp.lastAction.Set("PulsoIcon Like") }},
					glasspair.Item{Label: "Notify", IconSpec: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true)), OnClick: func() { gp.lastAction.Set("SF Notify") }},
					app.glassPairOptions(glasspair.MD, glasspair.Gap(5), glasspair.Merge(14))...,
				)
				glasspair.New(
					glasspair.Item{Label: "Sync", IconSpec: icon.SVG(iconSparkle).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), OnClick: func() { gp.lastAction.Set("SVG Sync") }},
					glasspair.Item{Label: "Send", TrailingIconSpec: icon.Pulso(icons.Send()), Variant: glasspair.Primary, OnClick: func() { gp.lastAction.Set("PulsoIcon Send") }},
					app.glassPairOptions(glasspair.MD, glasspair.Gap(5), glasspair.Merge(14))...,
				)
			})
		})
}
