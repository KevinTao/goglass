package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/popup"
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
	switch app.skin {
	case skinLiquid:
		return morph.Liquid
	case skinLens:
		return morph.Lens
	default:
		return morph.Solid
	}
}

func (app *demo) popupIntro(c *ui.Context, t theme.Theme) {
	before := app.popupMode
	ui.Column(c).Gap(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, pageNames[pagePopup]).FontSize(20).FontWeight(600).TextColor(t.Foreground)
			tabs.New(c, &app.popupMode, tabs.Labels("Liquid Morph", "Drop Morph", "iOS Morph"), append(app.tabOptions(), tabs.Name("Popup animation"), tabs.SM, tabs.Equal(true))...).Absolute().Top(0).Right(12).Width(310)
		})
		ui.Text(c, pageNotes[pagePopup]).FontSize(13).TextColor(app.note(t)).SingleLine()
	})
	if before != app.popupMode {
		app.popupShare, app.popupRight, app.popupCircle, app.popupTinted, app.popupGroups = false, false, false, false, false
		app.popupLast = popup.Popup{}
		app.cardPull.Transition = morph.Transition{}
		app.iosPopup.Transition = morph.Transition{}
		clear(app.morphLab.open[:])
		app.morphLab.scrub = false
	}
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
	scrub                                                  bool
	preview                                                int
	position                                               float64
	open                                                   [len(morphExamples)]bool
	selection                                              [len(morphExamples)]int
	rows, contraction, tail, bounce, blur, openMS, closeMS float64
}

func defaultMorphLab() morphLab {
	style := morph.DefaultStyle()
	return morphLab{rows: 3, preview: 2, position: .115, contraction: float64(style.Contraction), tail: float64(style.Tail), bounce: float64(style.Bounce),
		blur: 13, openMS: float64(morph.OpenDuration.Milliseconds()), closeMS: float64(morph.CloseDuration.Milliseconds())}
}

func (app *demo) morphExamples(c *ui.Context, t theme.Theme) {
	lab := &app.morphLab
	section(c, t, app.note(t), "Button morphs", "Labels show direction and menu width in DIP.", func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			toggle.New(c, &lab.scrub, append(app.switchOptions(), toggle.SM, toggle.Label("Scrub opening"))...)
			ui.Text(c, "Scrub opening").FontSize(12).FontWeight(500).TextColor(t.Foreground)
			if lab.scrub {
				ui.Text(c, morphExamples[lab.preview].title).FontSize(12).TextColor(t.Foreground)
				slider.New(c, &lab.position, 0, 1, append(app.sliderOptions(), slider.SM, slider.Step(.001), slider.Label("Morph progress"))...).Grow(1)
				ui.Text(c, fmt.Sprintf("%.1f%%", 100*lab.position)).Width(48).FontSize(12)
			} else {
				ui.Text(c, "Select a button, then drag through its animation.").FontSize(12).TextColor(app.note(t))
			}
		})
		app.card(c, card.Content(func() {
			ui.Column(c).FillWidth().Gap(22).Children(func() {
				for _, indices := range [][]int{{0, 1, 2}, {3, 4}, {5, 6, 7}} {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						for _, i := range indices {
							ex := morphExamples[i]
							ui.Column(c).Width(132).AlignItems(ui.Center).Gap(6).Children(func() {
								ui.Box(c).Height(44).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
									app.morphTrigger(c, t, i, ex)
								})
								ui.Text(c, fmt.Sprintf("%s · %.0f", ex.direction, ex.width)).FontSize(11.5).TextColor(t.MutedText)
							})
						}
					})
				}
			})
		}))
	})
	if app.popupMode == popupIOS {
		app.morphTuning(c, t)
	}
}

func (app *demo) morphTrigger(c *ui.Context, t theme.Theme, i int, ex morphExample) {
	lab := &app.morphLab
	open := &lab.open[i]
	opts := []popup.Option{ex.placement, popup.Title(ex.title), popup.Width(ex.width),
		popup.Padding(12), popup.Radius(23)}
	switch app.popupMode {
	case popupLiquid:
		opts = append(opts, popup.LiquidMorph())
	case popupDrop:
		duration := morph.DropDuration << app.cardPull.speed
		opts = append(opts, popup.DropMorph(), popup.OpenDuration(duration), popup.CloseDuration(duration))
	case popupIOS:
		opts = append(opts, popup.IOSMorph(), popup.MorphContraction(float32(lab.contraction)),
			popup.MorphTail(float32(lab.tail)), popup.MorphBlur(float32(lab.blur)), popup.MorphCurve(app.iosPopup.timingCurve()),
			popup.Bounce(lab.bounce),
			popup.OpenDuration(time.Duration(lab.openMS)*time.Millisecond<<app.iosPopup.speed),
			popup.CloseDuration(time.Duration(lab.closeMS)*time.Millisecond<<app.iosPopup.speed))
	}
	switch app.skin {
	case skinSolid:
		opts = append(opts, popup.Solid(true))
	case skinLiquid:
		opts = append(opts, popup.Liquid(true))
	case skinLens:
		opts = append(opts, popup.Lens(true), popup.SoftwareLens(app.softwareLens))
	}
	activate := func(trigger ui.Element) {
		if trigger.Clicked() {
			lab.preview = i
			if !lab.scrub {
				*open = !*open
			}
			c.Invalidate()
		}
		if lab.scrub {
			*open = false
			var phase float32
			if lab.preview == i {
				phase = float32(lab.position)
			}
			opts = append(opts, popup.ManualProgress(phase))
		}
	}
	content := func() {
		choices := ex.choices
		if ex.placement == popup.RightStart {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Visible options").FontSize(13)
				stepper.New(c, &lab.rows, 1, float64(len(choices)), stepper.Label("Visible options"), stepper.SM, app.stepperFace())
			})
			choices = choices[:int(lab.rows)]
		}
		for j, label := range choices {
			row := ui.ButtonBase(c).FillWidth().Height(30).Padding(0, 10).Radius(15).Cursor(ui.CursorPointer).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Label(label).Role(ui.RoleMenuItemRadio).Checked(lab.selection[i] == j)
			if row.Pressed() || (c.Preferences().Hover() && row.Hovered()) {
				row.Background(t.Hover)
			}
			row.Children(func() {
				ui.Text(c, label).FontSize(13)
				if lab.selection[i] == j {
					ui.Icon(c, calendarCheck).Size(16, 16)
				}
			})
			if row.Clicked() {
				lab.selection[i] = j
				*open = false
			}
		}
	}
	if ex.button == nil {
		// A composite toolbar is a single anchor, with no button.Button.
		tint := t.Popover.Alpha(.84)
		bar := ui.ButtonBase(c).Size(124, 38).Radius(19).Background(tint).Border(t.Hairline, t.Edge).
			Label(ex.title).Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.SpaceAround)
		bar.Children(func() {
			for _, icon := range []*ui.SVG{iconCalendar, iconSearch, iconPlus} {
				ui.Icon(c, icon).Size(18, 18)
			}
		})
		activate(bar)
		popup.NewAnchor(c, popup.Anchor{Element: bar, CornerRadius: 19, SurfaceTint: tint}, open, content, opts...)
		return
	}
	btn := app.button(c, ex.label, ex.button...)
	if ex.label == "" {
		btn.Label(ex.title)
	}
	activate(btn.Element)
	popup.New(c, btn, open, content, opts...)
}

func (app *demo) morphTuning(c *ui.Context, t theme.Theme) {
	lab := &app.morphLab
	section(c, t, app.note(t), "Motion settings", "Applies to the buttons above. Change height inside Layout.", func() {
		app.card(c, card.Content(func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				row := func(name string, value *float64, lo, hi, step float64, format string) {
					app.popupSliderRow(c, t, name, value, lo, hi, step, func(v float64) string { return fmt.Sprintf(format, v) })
				}
				ui.Row(c).Gap(20).Children(func() {
					row("Open duration", &lab.openMS, 100, 1500, 10, "%.0f ms")
					row("Close duration", &lab.closeMS, 100, 1500, 10, "%.0f ms")
				})
				ui.Row(c).Gap(20).Children(func() {
					row("Contraction", &lab.contraction, 0, .8, .001, "%.3f")
					row("Tail", &lab.tail, 0, 1, .01, "%.2f")
				})
				ui.Row(c).Gap(20).Children(func() {
					row("Bounce", &lab.bounce, 0, .4, .01, "%.2f")
					row("Backdrop blur", &lab.blur, 0, 24, 1, "%.0f DIP")
				})
				if app.button(c, "Reset motion", button.Outline, button.SM).Clicked() {
					defaults := defaultMorphLab()
					defaults.selection, defaults.rows = lab.selection, lab.rows
					*lab = defaults
					app.iosPopup.curveIdx = 0
				}
			})
		}))
	})
}
