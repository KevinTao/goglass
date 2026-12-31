package main

import (
	"fmt"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/drawer"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/stepper"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/theme"
)

const (
	popupLiquid = iota
	popupDrop
	popupIOS
)

func (app *demo) popupSkin() morph.Skin {
	switch app.skin.Peek() {
	case skinLiquid:
		return morph.Liquid
	case skinLens:
		return morph.Lens
	default:
		return morph.Solid
	}
}

func (app *demo) popupIntro(c *ui.Context) {

	ui.Column().Style(sty.Gap(4)).Children(func() {
		ui.Row().Style(sty.Align(sty.Center)).Children(func() {
			ui.Text(pageNames[pagePopup]).Style(sty.FontSize(20), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
			tabs.New(app.popupMode, tabs.Labels("Liquid Morph", "Drop Morph", "iOS Morph"), append(app.tabOptions(), tabs.OnChange(func(int) { app.resetPopups() }), tabs.Name("Popup animation"), tabs.SM, tabs.Equal(true))...).Style(sty.Position(sty.Absolute), sty.Top(0), sty.Right(12), sty.Width(310))
		})
		ui.Text(pageNotes[pagePopup]).Style(sty.FontSize(13), sty.TextColor(app.note()), sty.SingleLine(true))
	})
}
func (app *demo) resetPopups() {
	for _, open := range []*ui.Signal[bool]{app.popupShare, app.popupRight, app.popupCircle, app.popupTinted, app.popupGroups} {
		open.Set(false)
	}
	app.popupLast = nil
	app.cardPull.reset()
	app.iosPopup.reset()
	for _, open := range app.morphLab.open {
		open.Set(false)
	}
	app.morphLab.scrub.Set(false)
}

type morphExample struct {
	label, title, direction string
	placement               popup.Placement
	width                   float32
	button                  []button.Option
	choices                 []string
}

var morphExamples = [...]morphExample{
	{"", "Create", "Bottom start", popup.BottomStart, 156, []button.Option{button.IconSM, button.Circle(true), button.Primary, button.Leading(iconPlus)}, []string{"Note", "Folder"}},
	{"Filter", "Filter", "Bottom center", popup.BottomCenter, 200, []button.Option{button.SM, button.Pill(true), button.Glass, button.Leading(iconSelect)}, []string{"All items", "Favorites", "Recent"}},
	{"Sort files by", "Sort files by", "Bottom end", popup.BottomEnd, 236, []button.Option{button.LG, button.Outline, button.Trailing(iconMenu)}, []string{"Date modified", "Name", "Size"}},
	{"Layout", "Layout", "Right", popup.RightStart, 280, []button.Option{button.MD, button.Glass, button.Leading(iconGrid)}, []string{"Grid", "List", "Columns"}},
	{"", "View toolbar", "Left", popup.LeftStart, 244, nil, []string{"Day", "Week", "Month"}},
	{"Theme", "Theme", "Top start", popup.TopStart, 190, []button.Option{button.XS, button.Secondary}, []string{"System", "Light", "Dark"}},
	{"", "Quick settings", "Top center", popup.TopCenter, 216, []button.Option{button.IconLG, button.Glass, button.Circle(true), button.Leading(iconSettings)}, []string{"Personal", "Work"}},
	{"Export", "Export", "Top end", popup.TopEnd, 304, []button.Option{button.LG, button.Primary, button.Pill(true), button.Leading(iconArrowUp)}, []string{"PDF document", "PNG image", "JPEG image", "SVG vector"}},
}

type morphLab struct {
	scrub                                                  *ui.Signal[bool]
	preview                                                *ui.Signal[int]
	position                                               *ui.Signal[float64]
	open                                                   [len(morphExamples)]*ui.Signal[bool]
	selection                                              [len(morphExamples)]*ui.Signal[int]
	rows, contraction, tail, bounce, blur, openMS, closeMS *ui.Signal[float64]
}

func defaultMorphLab() morphLab {
	style := morph.DefaultStyle()
	lab := morphLab{scrub: ui.NewSignal(false), rows: ui.NewSignal(3.), preview: ui.NewSignal(2), position: ui.NewSignal(.115), contraction: ui.NewSignal(float64(style.Contraction)), tail: ui.NewSignal(float64(style.Tail)), bounce: ui.NewSignal(float64(style.Bounce)), blur: ui.NewSignal(13.), openMS: ui.NewSignal(float64(morph.OpenDuration.Milliseconds())), closeMS: ui.NewSignal(float64(morph.CloseDuration.Milliseconds()))}
	for i := range lab.open {
		lab.open[i] = ui.NewSignal(false)
		lab.selection[i] = ui.NewSignal(0)
	}
	return lab
}
func (app *demo) morphExamples(c *ui.Context) {
	lab := &app.morphLab
	section(c, app.note(), "Button morphs", "Labels show direction and menu width in DIP.", func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(12)).Children(func() {
			toggle.New(lab.scrub, append(app.switchOptions(), toggle.SM, toggle.OnChange(func(on bool) {
				if on {
					for _, flag := range lab.open {
						flag.Set(false)
					}
				}
			}), toggle.Label("Scrub opening"))...)
			ui.Text("Scrub opening").Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
			ui.Show(lab.scrub, func() {
				ui.Text(func() string { return morphExamples[lab.preview.Get()].title }).Style(sty.FontSize(12), sty.TextColor(sty.Palette.Text))
				slider.New(lab.position, 0, 1, append(app.sliderOptions(), slider.SM, slider.Step(.001), slider.Label("Morph progress"))...).Style(sty.Grow(1))
				ui.Text(func() string { return fmt.Sprintf("%.1f%%", 100*lab.position.Get()) }).Style(sty.Width(48), sty.FontSize(12))
			}, func() {
				ui.Text("Select a button, then drag through its animation.").Style(sty.FontSize(12), sty.TextColor(app.note()))
			})
		})
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(22)).Children(func() {
				for _, indices := range [][]int{{0, 1, 2}, {3, 4}, {5, 6, 7}} {
					ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.SpaceBetween)).Children(func() {
						for _, i := range indices {
							ex := morphExamples[i]
							ui.Column().Style(sty.Width(132), sty.Align(sty.Center), sty.Gap(6)).Children(func() {
								ui.Box().Style(sty.Height(44), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
									app.morphTrigger(c, i, ex)
								})
								ui.Text(fmt.Sprintf("%s · %.0f", ex.direction, ex.width)).Style(sty.FontSize(11.5), sty.TextColor(sty.Palette.TextMuted))
							})
						}
					})
				}
			})
		}))
	})
	if app.popupMode.Peek() == popupIOS {
		app.morphTuning(c)
	}
	app.sharedPopupMotionDemo(c)
}

func (app *demo) sharedPopupMotionDemo(c *ui.Context) {
	section(c, app.note(), "Shared PopupMotion across components",
		"Switch between Liquid, Drop, iOS, or Custom motion for any overlay component.", func() {
			motionIdx := ui.NewSignal(0)
			motionItems := segmented.Labels("Liquid", "Drop", "iOS", "Custom")
			popOpen := ui.NewSignal(false)
			dlgOpen := ui.NewSignal(false)
			drwOpen := ui.NewSignal(false)
			ddSel := ui.NewSignal(0)

			motionFor := func(idx int) popup.Motion {
				switch idx {
				case 1:
					return popup.DropPreset
				case 2:
					return popup.IOSPreset
				case 3:
					return popup.CustomMorphMotion(popup.CustomMotion{
						OpenDuration: 260 * time.Millisecond,
						Apply: func(panel ui.Element, p float32, open bool) {
							panel.Style(sty.Opacity(p), sty.Scale(0.86+0.14*p), sty.Translate(0, (1-p)*14))
						},
					})
				default:
					return popup.LiquidPreset
				}
			}

			app.card(c, card.Content(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Gap(14)).Children(func() {
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
						ui.Text("PopupMotion").Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(app.note()))
						segmented.New(motionIdx, motionItems, segmented.SM, segmented.Name("Shared popup motion preset"),
							segmented.OnSelect(func(i int) { motionIdx.Set(i) }))
					})

					ui.DynamicOn(motionIdx.Get, func(idx int) {
						m := motionFor(idx)
						ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(14), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Padding(4, 0, 8, 0)).Children(func() {
							popBtn := app.button(c, "Popover", button.SM, button.OnClick(func() { popOpen.Set(!popOpen.Peek()) }))
							popover.New(popBtn.Element, popOpen, func() {
								ui.Text("Opened with PopupMotion("+m.Kind.String()+").").Style(sty.FontSize(13))
							}, popover.Title("Shared Popover"), popover.PopupMotion(m), popover.Skin(app.themeSkin))

							menu.New("Menu", []menu.Item{
								{Label: "Inspect Motion"},
								{Label: "Reset View"},
							}, menu.SM, menu.PopupMotion(m), menu.Skin(app.themeSkin))

							dropdown.New(ddSel, []dropdown.Item{
								{Label: "Liquid Preset"},
								{Label: "Drop Preset"},
								{Label: "iOS Preset"},
							}, dropdown.SM, dropdown.PopupMotion(m), dropdown.Skin(app.themeSkin)).Style(sty.Width(160))

							app.button(c, "Dialog", button.SM, button.OnClick(func() { dlgOpen.Set(true) }))
							dialog.New(dlgOpen,
								dialog.Title("PopupMotion Dialog"),
								dialog.Description("Uses "+m.Kind.String()+" opening motion."),
								dialog.PopupMotion(m),
								dialog.Skin(app.themeSkin),
								dialog.Footer(func() {
									app.button(c, "Close", button.Primary, button.SM, button.OnClick(func() { dlgOpen.Set(false) }))
								}),
							)

							app.button(c, "Drawer", button.SM, button.OnClick(func() { drwOpen.Set(true) }))
							drawer.New(drwOpen,
								drawer.Title("PopupMotion Drawer"),
								drawer.PopupMotion(m),
								drawer.Skin(app.themeSkin),
								drawer.Content(func() {
									ui.Text("Opened using "+m.Kind.String()+" motion.").Style(sty.FontSize(13))
								}),
							)
						})
					})
				})
			})).Style(sty.Width(sty.Fill))
		})
}

func (app *demo) morphTrigger(c *ui.Context, i int, ex morphExample) {
	lab := &app.morphLab
	open := lab.open[i]
	activate := func(trigger ui.Element) {
		trigger.OnClick(func() {
			lab.preview.Set(i)
			if !lab.scrub.Peek() {
				open.Set(!open.Peek())
			}
		})
	}
	options := func() []popup.Option {
		opts := []popup.Option{ex.placement, popup.Title(ex.title), popup.Width(ex.width),
			popup.Padding(12), popup.Radius(23)}
		switch app.popupMode.Peek() {
		case popupLiquid:
			opts = append(opts, popup.LiquidMorph())
		case popupDrop:
			duration := morph.DropDuration << app.cardPull.speed.Get()
			dropPlace := ex.placement
			switch dropPlace {
			case popup.BottomStart, popup.BottomEnd:
				dropPlace = popup.BottomCenter
			case popup.TopStart, popup.TopEnd:
				dropPlace = popup.TopCenter
			case popup.LeftStart:
				dropPlace = popup.LeftCenter
			case popup.RightStart:
				dropPlace = popup.RightCenter
			}
			opts = append(opts, dropPlace, popup.DropMorph(), popup.OpenDuration(duration), popup.CloseDuration(duration))
		case popupIOS:
			opts = append(opts, popup.IOSMorph(), popup.MorphContraction(float32(lab.contraction.Get())),
				popup.MorphTail(float32(lab.tail.Get())), popup.MorphBlur(float32(lab.blur.Get())), popup.MorphCurve(app.iosPopup.timingCurve()),
				popup.Bounce(lab.bounce.Get()),
				popup.OpenDuration(time.Duration(lab.openMS.Get())*time.Millisecond<<app.iosPopup.speed.Get()),
				popup.CloseDuration(time.Duration(lab.closeMS.Get())*time.Millisecond<<app.iosPopup.speed.Get()))
		}
		switch app.skin.Peek() {
		case skinSolid:
			opts = append(opts, popup.Solid(true))
		case skinLiquid:
			opts = append(opts, popup.Liquid(true))
		case skinLens:
			opts = append(opts, popup.Lens(true), popup.SoftwareLens(app.softwareLens))
		}
		if lab.scrub.Get() {
			opts = append(opts, popup.ManualProgress(func() float64 {
				if lab.preview.Get() != i {
					return 0
				}
				return lab.position.Get()
			}))
		}
		return opts
	}
	content := func() {
		choices := ex.choices
		if ex.placement == popup.RightStart {
			ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.SpaceBetween), sty.Align(sty.Center)).Children(func() {
				ui.Text("Visible options").Style(sty.FontSize(13))
				stepper.New(lab.rows, 1, float64(len(choices)), stepper.Label("Visible options"), stepper.SM, app.stepperFace())
			})

		}
		ui.Dynamic(func() {
			n := len(choices)
			if ex.placement == popup.RightStart {
				n = int(lab.rows.Get())
			}
			for j, label := range choices[:n] {
				row := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Height(30), sty.Padding(0, 10), sty.Radius(15), sty.Cursor(sty.CursorPointer), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Label(label).Role(ui.RoleMenuItemRadio).Checked(func() bool { return lab.selection[i].Get() == j })
				row.Style(sty.Pressed(sty.Background(galleryHover)), sty.Hover(sty.Background(galleryHover)))
				row.Children(func() {
					ui.Text(label).Style(sty.FontSize(13))
					ui.Show(func() bool { return lab.selection[i].Get() == j }, func() { ui.Icon(calendarCheck).Style(sty.Width(16), sty.Height(16)) })
				})
				row.OnClick(func() { lab.selection[i].Set(j); open.Set(false) })
			}
		})
	}
	if ex.button == nil {
		// A composite toolbar is a single anchor, with no button.Button.
		readTheme := theme.Track(c)
		tint := func() sty.Color { return readTheme().Popover.Alpha(.84) }
		bar := ui.ButtonBase().Style(sty.Width(124), sty.Height(38), sty.Radius(19), sty.Background(tint), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryEdge)).
			Label(ex.title).Style(sty.Cursor(sty.CursorPointer), sty.Align(sty.Center), sty.Justify(sty.SpaceAround))
		bar.Children(func() {
			for _, icon := range []*ui.SVG{iconCalendar, iconSearch, iconPlus} {
				ui.Icon(icon).Style(sty.Width(18), sty.Height(18))
			}
		})
		activate(bar)
		ui.Dynamic(func() {
			popup.NewAnchor(popup.Anchor{Element: bar, CornerRadius: 19, SurfaceTintFunc: tint}, open, content, options()...)
		})
		return
	}
	btn := app.button(c, ex.label, ex.button...)
	if ex.label == "" {
		btn.Label(ex.title)
	}
	activate(btn.Element)
	ui.Dynamic(func() { popup.New(btn, open, content, options()...) })
}

func (app *demo) morphTuning(c *ui.Context) {
	lab := &app.morphLab
	section(c, app.note(), "Motion settings", "Applies to the buttons above. Change height inside Layout.", func() {
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
				row := func(name string, value *ui.Signal[float64], lo, hi, step float64, format string) {
					app.popupSliderRow(c, name, value, lo, hi, step, func(v float64) string { return fmt.Sprintf(format, v) })
				}
				ui.Row().Style(sty.Gap(20)).Children(func() {
					row("Open duration", lab.openMS, 100, 1500, 10, "%.0f ms")
					row("Close duration", lab.closeMS, 100, 1500, 10, "%.0f ms")
				})
				ui.Row().Style(sty.Gap(20)).Children(func() {
					row("Contraction", lab.contraction, 0, .8, .001, "%.3f")
					row("Tail", lab.tail, 0, 1, .01, "%.2f")
				})
				ui.Row().Style(sty.Gap(20)).Children(func() {
					row("Bounce", lab.bounce, 0, .4, .01, "%.2f")
					row("Backdrop blur", lab.blur, 0, 24, 1, "%.0f DIP")
				})
				app.button(c, "Reset motion", button.Outline, button.SM).OnClick(func() {
					defaults := defaultMorphLab()
					for _, pair := range [][2]*ui.Signal[float64]{{lab.position, defaults.position}, {lab.contraction, defaults.contraction}, {lab.blur, defaults.blur}, {lab.bounce, defaults.bounce}, {lab.tail, defaults.tail}, {lab.openMS, defaults.openMS}, {lab.closeMS, defaults.closeMS}} {
						pair[0].Set(pair[1].Peek())
					}
					lab.scrub.Set(false)
					lab.preview.Set(defaults.preview.Peek())
					for _, open := range lab.open {
						open.Set(false)
					}
					app.iosPopup.curveIdx.Set(0)
				})
			})
		}))
	})
}
