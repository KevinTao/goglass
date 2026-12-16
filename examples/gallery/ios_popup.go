package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/curve"
	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

func calendarSymbol(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var calendarViews = []struct {
	name string
	icon *ui.SVG
}{
	{"单日", calendarSymbol("M6 10V6Q6 4 8 4H20Q22 4 22 6V10 M6 14V18Q6 20 8 20H20Q22 20 22 18V14 M6 12H22 M2 5h.6 M2 10h.6 M2 15h.6 M2 20h.6")},
	{"多日", calendarSymbol("M6 10V6Q6 4 8 4H10Q12 4 12 6V10 M6 14V18Q6 20 8 20H10Q12 20 12 18V14 M16 10V6Q16 4 18 4H22 M16 14V18Q16 20 18 20H22 M6 12H22 M2 5h.6 M2 10h.6 M2 15h.6 M2 20h.6")},
	{"列表", calendarSymbol("M3 6h1 M3 12h1 M3 18h1 M8 6h13 M8 12h13 M8 18h13")},
}

var calendarCheck = calendarSymbol("M5 12l6 6L20 5")

type calendarPopup struct {
	morph.Transition
	selected, speed, curveIdx int
}

var morphCurveItems = func() []dropdown.Item {
	items := make([]dropdown.Item, 0, len(curve.All)+1)
	for _, k := range curve.All {
		items = append(items, dropdown.Item{Label: k.String()})
	}
	items = append(items, dropdown.Item{Label: "BackOut (2.5)"})
	return items
}()

func (s *calendarPopup) timingCurve() ui.Easing {
	if s.curveIdx <= 0 {
		return nil
	}
	if s.curveIdx < len(curve.All) {
		return curve.All[s.curveIdx].Easing()
	}
	if s.curveIdx == len(curve.All) {
		return curve.BackOut(2.5)
	}
	return nil
}

func (s *calendarPopup) duration() time.Duration {
	if s.Returning {
		return morph.CloseDuration
	}
	return morph.OpenDuration
}

// Keep the recording's inline calendar as a reference. Only its resting
// toolbar and menu are fixed; all intermediate poses use the shared solver.
var calendarToolbar = morph.Endpoint{Bounds: ui.Rect{X: 223, Y: 15, W: 164, H: 44}, Radius: 22}
var calendarMenu = morph.Endpoint{Bounds: ui.Rect{X: 139, Y: 15, W: 251, H: 146}, Radius: 34}

func (app *demo) iosPopupPage(c *ui.Context, t theme.Theme) {
	s := &app.iosPopup
	s.Advance(c.Now(), s.duration()<<s.speed, c.Preferences().ReduceMotion)
	bar := calendarToolbar.Bounds
	skin := morph.Solid
	switch app.skin {
	case skinLiquid:
		skin = morph.Liquid
	case skinLens:
		skin = morph.Lens
	}
	surface := morph.NewSurface(skin, t)
	surface.Material.SoftwareLens = app.softwareLens
	ui.Column(c).Width(402).AlignSelf(ui.Center).Gap(16).Children(func() {
		var panel, trigger ui.Element
		ui.Box(c).Size(402, 202).Background(t.Popover.Alpha(1)).Radius(26).Clip().Children(func() {
			calendarWeek(c, t)
			trigger = ui.ButtonBase(c).Absolute().Left(bar.X).Top(bar.Y).Size(bar.W, bar.H).Radius(calendarToolbar.Radius).
				Role(ui.RolePopUpButton).Label("Calendar view").HasPopup(ui.PopupMenu).
				Expanded(s.Open).Cursor(ui.CursorPointer)
			clicked := trigger.Clicked()
			if clicked {
				s.Play(c.Now(), !s.Open)
			}
			phase, returning := float32(s.Time), s.Returning
			if s.Progress() == 0 && (trigger.Pressed() || clicked) && !c.Preferences().ReduceMotion {
				phase = trigger.AnimateTo("lift", 1, motion.Press) * .0286
				returning = false
			} else {
				trigger.Jump("lift", 0)
			}
			style := morph.DefaultStyle()
			style.Curve = s.timingCurve()
			f := style.Resolve(calendarToolbar, calendarMenu, morph.Down, phase, returning)
			ui.Box(c).Absolute().Left(0).Top(0).Size(402, 202).PassThrough().
				Draw(func(p *ui.Painter, r ui.Rect) {
					from, to := calendarToolbar, calendarMenu
					from.Bounds.X += r.X
					from.Bounds.Y += r.Y
					to.Bounds.X += r.X
					to.Bounds.Y += r.Y
					frame := style.Resolve(from, to, morph.Down, phase, returning)
					frame.Paint(p, t, surface, 13)
				}).Children(func() {
				s.toolbar(c, t, f)
				panel = s.menu(c, t, f, trigger)
			})
		})

		controls := ui.Column(c).Gap(12).FillWidth()
		controls.Children(func() {
			ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
				label, target := "Open menu", !s.Open
				if s.Open {
					label = "Close menu"
				}
				if !s.Running() && s.Time > 0 && s.Time < 1 {
					label, target = "Resume", !s.Returning
				}
				if app.button(c, label, button.Primary, button.SM).Width(108).Clicked() {
					s.Play(c.Now(), target)
				}
				ui.Spacer(c)
				tabs.New(c, &s.speed, tabs.Labels("1×", "0.5×", "0.25×"), append(app.tabOptions(),
					tabs.Name("Playback speed"), tabs.SM, tabs.Equal(true))...).Width(200)
			})
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				label := "Opening"
				if s.Returning {
					label = "Closing"
				}
				ui.Text(c, label).FontSize(12).Width(52).TextColor(t.Foreground)
				opts := append(app.sliderOptions(), slider.SM, slider.Label("Animation time"))
				scrub := slider.New(c, &s.Time, 0, 1, opts...)
				scrub.Grow(1)
				if scrub.Changed() {
					s.Seek(s.Time)
					c.Invalidate()
				}
				ui.Text(c, fmt.Sprintf("%.0f / %d ms", s.Time*float64(s.duration().Milliseconds()), s.duration().Milliseconds())).FontSize(12).Width(90).TextAlign(ui.End).TextColor(t.Foreground)
			})
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Curve").FontSize(12).Width(52).TextColor(t.Foreground)
				opts := append(app.selectOptions(), dropdown.SM, dropdown.Name("Timing curve"), dropdown.MaxHeight(260))
				dropdown.New(c, &s.curveIdx, morphCurveItems, opts...).Grow(1)
			})
		})
		if s.Open && c.Shortcut(0, ui.KeyEscape) {
			trigger.Focus()
			s.Play(c.Now(), false)
		} else if s.Open && !controls.PressedInside() && !trigger.PressedInside() && panel.PressedOutside() {
			s.Play(c.Now(), false)
		}
	})
	if s.Running() {
		c.AnimationFrame()
	}
	app.morphExamples(c, t)
}

func calendarWeek(c *ui.Context, t theme.Theme) {
	ui.Row(c).Absolute().Left(16).Top(15).Size(100, 44).Radius(22).
		Border(t.Hairline, t.PopoverEdge).AlignItems(ui.Center).Justify(ui.Center).Gap(4).Children(func() {
		ui.Icon(c, iconChevron).Size(20, 20).Scale(-1, 1)
		ui.Text(c, "十二月").FontSize(16).FontWeight(500)
	})
	for i, day := range []string{"日", "一", "二", "三", "四", "五", "六"} {
		ink := t.Foreground
		if i == 0 || i == 6 {
			ink = t.MutedText
		}
		ui.Column(c).Absolute().Left(float32(i) * 402 / 7).Top(70).Width(402.0 / 7).AlignItems(ui.Center).Gap(4).Children(func() {
			ui.Text(c, day).FontSize(10).FontWeight(600).TextColor(ink)
			date := ui.Column(c).Size(42, 42).Radius(21).AlignItems(ui.Center).Justify(ui.Center)
			if i == 3 {
				date.Background(ui.RGB(255, 56, 60))
				ink = ui.RGB(255, 255, 255)
			}
			date.Children(func() {
				ui.Text(c, fmt.Sprint(i+13)).FontSize(18).TextColor(ink)
				ui.Text(c, []string{"初五", "初六", "初七", "初八", "初九", "初十", "十一"}[i]).FontSize(10).TextColor(ink)
			})
		})
	}
	ui.Box(c).Absolute().Top(136).Left(0).Right(0).Height(1).Background(t.Border)
	ui.Column(c).Absolute().Top(136).Left(0).Right(0).
		Padding(8, 0).AlignItems(ui.Center).Gap(4).Children(func() {
		ui.Text(c, "2026年12月16日 – 周三").FontSize(15).FontWeight(600)
		ui.Text(c, "丙午年冬月初八").FontSize(14).TextColor(t.MutedText)
	})
}

func (s *calendarPopup) toolbar(c *ui.Context, t theme.Theme, f morph.Frame) {
	bar := calendarToolbar.Bounds
	if f.Source <= 0 {
		return
	}
	ui.Box(c).Absolute().Left(0).Top(0).Size(402, 202).IgnoreInput(true).
		ClipInset(f.Bounds.Y, 402-f.Bounds.X-f.Bounds.W, 202-f.Bounds.Y-f.Bounds.H, f.Bounds.X, f.Radius).Children(func() {
		ui.Row(c).Absolute().Left(bar.X).Top(bar.Y).Size(bar.W, bar.H).Opacity(f.Source).Blur(3*(1-f.Source)).
			Scale(1+.18*(1-f.Source), 1+.3*(1-f.Source)).Translate(0, f.Bounds.Y-bar.Y).
			AlignItems(ui.Center).Justify(ui.SpaceAround).TextColor(t.Foreground).Children(func() {
			for _, icon := range []*ui.SVG{calendarViews[s.selected].icon, iconSearch, iconPlus} {
				ui.Icon(c, icon).Size(24, 24)
			}
		})
	})
}

func (s *calendarPopup) menu(c *ui.Context, t theme.Theme, f morph.Frame, trigger ui.Element) ui.Element {
	inert := !s.Open || f.Content < .95
	panel := ui.Box(c).Key("calendar-menu").Absolute().Left(0).Top(0).Size(402, 202).
		ClipInset(f.Bounds.Y, 402-f.Bounds.X-f.Bounds.W, 202-f.Bounds.Y-f.Bounds.H, f.Bounds.X, f.Radius).
		Role(ui.RoleMenu).Label("Calendar views").FocusGroup(ui.Vertical).
		IgnoreInput(inert).AccessHidden(inert)
	if f.Content <= 0 {
		return panel
	}
	panel.Children(func() {
		// Keep row layout fixed while the mask grows. Text first appears
		// magnified and soft, then slides right as the check emerges.
		menu := calendarMenu.Bounds
		scale := 1 + .5*(1-f.Content)
		ui.Column(c).Absolute().Left(menu.X).Top(menu.Y).Size(menu.W, menu.H).Padding(10, 8).
			Scale(scale, scale).Translate(f.Bounds.X-menu.X+(f.Bounds.W-menu.W)/2, f.Bounds.Y-menu.Y+(f.Bounds.H-menu.H)/2).
			Opacity(f.Content).Blur(5 * (1 - f.Content)).Children(func() {
			for i, v := range calendarViews {
				row := ui.ButtonBase(c).Height(42).FillWidth().Radius(21).Label(v.name).
					Role(ui.RoleMenuItemRadio).Checked(s.selected == i).Cursor(ui.CursorPointer).
					AlignItems(ui.Center).Justify(ui.Start).Padding(0, 12).TextColor(t.Foreground)
				if !inert && trigger.FocusVisible() && i == s.selected {
					row.Focus()
				}
				if row.Pressed() || (c.Preferences().Hover() && row.Hovered()) {
					row.Background(t.Hover)
				}
				row.Children(func() {
					ui.Icon(c, calendarCheck).Size(17, 17).Opacity(motion.Bool(i == s.selected) * motion.Clamp01((f.Content-.88)/.12))
					ui.Icon(c, v.icon).Size(22, 22).Margin(0, 14, 0, 8)
					ui.Text(c, v.name).FontSize(17)
				})
				if !inert && row.Clicked() {
					s.selected = i
					s.Play(c.Now(), false)
					trigger.Focus()
				}
			}
		})
	})
	return panel
}
