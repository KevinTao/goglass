package main

import (
	"fmt"
	"time"

	sty "github.com/egoist/mygo/style"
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
	selected, speed, curveIdx *ui.Signal[int]
	track                     *ui.Signal[morph.Transition]
	time                      *ui.Signal[float64]
}

func (s *calendarPopup) init() {
	if s.track != nil {
		return
	}
	s.selected, s.speed, s.curveIdx = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	s.track = ui.NewSignal(s.Transition)
	s.time = ui.NewSignal(s.Time)
}
func (s *calendarPopup) reset() {
	s.Transition = morph.Transition{}
	s.track.Set(s.Transition)
	s.time.Set(0)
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
	i := s.curveIdx.Get()
	if i > 0 && i < len(curve.All) {
		return curve.All[i].Easing()
	}
	if i == len(curve.All) {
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

func (app *demo) iosPopupPage(c *ui.Context) {
	s := &app.iosPopup
	s.init()
	update := func() bool {
		s.Advance(c.Now(), s.duration()<<s.speed.Peek(), c.Preferences().ReduceMotion)
		s.track.Set(s.Transition)
		s.time.Set(s.Time)
		return s.Running()
	}
	loop := ui.OnFrame(func(ui.Frame) bool { return update() })
	play := func(open bool) {
		s.Play(c.Now(), open)
		if update() {
			loop.Start()
		}
	}
	bar := calendarToolbar.Bounds
	skin := app.popupSkin()
	var trigger ui.Element
	closeMenu := func() {
		if s.Open {
			trigger.Focus()
			play(false)
		}
	}
	ui.Column().Style(sty.Width(402), sty.AlignSelf(sty.Center), sty.Gap(16)).OnPressOutside(func() {
		if s.Open {
			play(false)
		}
	}).Children(func() {
		ui.Box().Style(sty.Width(402), sty.Height(202), sty.Background(galleryPopover.Alpha(1)), sty.Radius(26), sty.Overflow(sty.Clip)).Children(func() {
			ui.Box().Style(sty.Width(402), sty.Height(202)).OnPressInside(closeMenu).Children(func() { calendarWeek(c) })
			held := ui.NewSignal(false)
			trigger = ui.ButtonBase().Style(sty.Position(sty.Absolute), sty.Left(bar.X), sty.Top(bar.Y), sty.Width(bar.W), sty.Height(bar.H), sty.Radius(calendarToolbar.Radius), sty.Cursor(sty.CursorPointer)).
				Role(ui.RolePopUpButton).Label("Calendar view").HasPopup(ui.PopupMenu).Expanded(func() bool { return s.track.Get().Open }).
				OnPress(held.Set).OnClick(func() { play(!s.Open) })
			lift := ui.AnimateTo(func() float32 { return motion.Bool(held.Get()) }, motion.Press)
			resolve := func(x, y float32) morph.Frame {
				v := s.track.Get()
				phase, returning := float32(v.Time), v.Returning
				if v.Progress() == 0 && held.Get() && !c.Preferences().ReduceMotion {
					phase, returning = lift.Get()*.0286, false
				}
				style := morph.DefaultStyle()
				style.Curve = s.timingCurve()
				from, to := calendarToolbar, calendarMenu
				from.Bounds.X += x
				from.Bounds.Y += y
				to.Bounds.X += x
				to.Bounds.Y += y
				return style.Resolve(from, to, morph.Down, phase, returning)
			}
			pose := ui.NewMemo(func() morph.Frame { return resolve(0, 0) })
			canvas := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(402), sty.Height(202)).PassThrough(true)
			readSurface := previewTheme(c)
			ui.Effect(func() { pose.Get(); readSurface(); canvas.Repaint() })
			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				v := resolve(r.X, r.Y)
				tokens := ui.Untrack(readSurface)
				surface := morph.NewSurface(skin, tokens)
				surface.Material.SoftwareLens = app.softwareLens
				v.Paint(p, tokens, surface, 13)
			})
			canvas.Children(func() { s.toolbar(pose.Get); s.menu(pose.Get, trigger, closeMenu) })
		})
		ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
			ui.Row().Style(sty.Align(sty.Center), sty.Width(sty.Fill)).Children(func() {
				label := func() string {
					v := s.track.Get()
					if !v.Running() && v.Time > 0 && v.Time < 1 {
						return "Resume"
					}
					if v.Open {
						return "Close menu"
					}
					return "Open menu"
				}
				button.New(label, app.buttonOptions(button.Primary, button.SM)...).Style(sty.Width(108)).OnClick(func() {
					target := !s.Open
					if !s.Running() && s.Time > 0 && s.Time < 1 {
						target = !s.Returning
					}
					play(target)
				})
				ui.Spacer()
				tabs.New(s.speed, tabs.Labels("1×", "0.5×", "0.25×"), append(app.tabOptions(), tabs.Name("Playback speed"), tabs.SM, tabs.Equal(true))...).Style(sty.Width(200))
			})
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				ui.Text(func() string {
					if s.track.Get().Returning {
						return "Closing"
					}
					return "Opening"
				}).Style(sty.FontSize(12), sty.Width(52), sty.TextColor(sty.Palette.Text))
				opts := append(app.sliderOptions(), slider.SM, slider.Label("Animation time"), slider.OnChange(func(v float64) { s.Seek(v); s.track.Set(s.Transition) }))
				slider.New(s.time, 0, 1, opts...).Style(sty.Grow(1))
				ui.Text(func() string {
					v := s.track.Get()
					ms := s.duration().Milliseconds()
					return fmt.Sprintf("%.0f / %d ms", v.Time*float64(ms), ms)
				}).Style(sty.FontSize(12), sty.Width(90), sty.TextAlign(sty.End), sty.TextColor(sty.Palette.Text))
			})
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				ui.Text("Curve").Style(sty.FontSize(12), sty.Width(52), sty.TextColor(sty.Palette.Text))
				opts := append(app.selectOptions(), dropdown.SM, dropdown.Name("Timing curve"), dropdown.MaxHeight(260))
				dropdown.New(s.curveIdx, morphCurveItems, opts...).Style(sty.Grow(1))
			})
		})
		ui.Shortcut(0, ui.KeyEscape, closeMenu)
	})
}
func calendarWeek(c *ui.Context) {
	readTheme := theme.Track(c)
	ui.Row().Style(sty.Position(sty.Absolute), sty.Left(16), sty.Top(15), sty.Width(100), sty.Height(44), sty.Radius(22), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryPopoverEdge), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(4)).Children(func() {
		ui.Icon(iconChevron).Style(sty.Width(20), sty.Height(20), sty.ScaleX(-1), sty.ScaleY(1))
		ui.Text("十二月").Style(sty.FontSize(16), sty.FontWeight(500))
	})
	for i, day := range []string{"日", "一", "二", "三", "四", "五", "六"} {
		ink := sty.Palette.Text
		if i == 0 || i == 6 {
			ink = sty.Palette.TextMuted
		}
		ui.Column().Style(sty.Position(sty.Absolute), sty.Left(float32(i)*402/7), sty.Top(70), sty.Width(402.0/7), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
			ui.Text(day).Style(sty.FontSize(10), sty.FontWeight(600), sty.TextColor(ink))
			date := ui.Column().Style(sty.Width(42), sty.Height(42), sty.Radius(21), sty.Align(sty.Center), sty.Justify(sty.Center))
			if i == 3 {
				date.Style(sty.Background(sty.RGB(255, 56, 60)))
				ink = sty.RGB(255, 255, 255)
			}
			date.Children(func() {
				ui.Text(fmt.Sprint(i+13)).Style(sty.FontSize(18), sty.TextColor(ink))
				ui.Text([]string{"初五", "初六", "初七", "初八", "初九", "初十", "十一"}[i]).Style(sty.FontSize(10), sty.TextColor(ink))
			})
		})
	}
	ui.Box().Style(sty.Position(sty.Absolute), sty.Top(136), sty.Left(0), sty.Right(0), sty.Height(1), sty.Background(sty.Palette.Border))
	ui.Column().Style(sty.Position(sty.Absolute), sty.Top(136), sty.Left(0), sty.Right(0), sty.Padding(8, 0), sty.Align(sty.Center), sty.Gap(4)).Children(func() {
		ui.Text("2026年12月16日 – 周三").Style(sty.FontSize(15), sty.FontWeight(600))
		ui.Text("丙午年冬月初八").Style(sty.FontSize(14), sty.TextColor(sty.Palette.TextMuted))
	})
}

func calendarClip(pose func() morph.Frame) sty.Attr {
	return sty.Dynamic(func() sty.Attr {
		f := pose()
		return sty.ClipInset(sty.Inset{Top: f.Bounds.Y, Right: 402 - f.Bounds.X - f.Bounds.W, Bottom: 202 - f.Bounds.Y - f.Bounds.H, Left: f.Bounds.X, Radius: f.Radius})
	})
}
func (s *calendarPopup) toolbar(pose func() morph.Frame) {
	bar := calendarToolbar.Bounds
	ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(402), sty.Height(202), calendarClip(pose)).IgnoreInput(true).Children(func() {
		ui.Row().Style(sty.Position(sty.Absolute), sty.Left(bar.X), sty.Top(bar.Y), sty.Width(bar.W), sty.Height(bar.H), sty.Align(sty.Center), sty.Justify(sty.SpaceAround), sty.TextColor(sty.Palette.Text), sty.Dynamic(func() sty.Attr {
			f := pose()
			return sty.Of(sty.Opacity(f.Source), sty.ScaleX(1+.18*(1-f.Source)), sty.ScaleY(1+.3*(1-f.Source)), sty.Translate(0, f.Bounds.Y-bar.Y))
		})).Blur(func() float64 { return 3 * (1 - float64(pose().Source)) }).Children(func() {
			ui.Dynamic(func() { ui.Icon(calendarViews[s.selected.Get()].icon).Style(sty.Width(24), sty.Height(24)) })
			for _, icon := range []*ui.SVG{iconSearch, iconPlus} {
				ui.Icon(icon).Style(sty.Width(24), sty.Height(24))
			}
		})
	})
}
func (s *calendarPopup) menu(pose func() morph.Frame, trigger ui.Element, closeMenu func()) {
	inert := func() bool { return !s.track.Get().Open || pose().Content < .95 }
	panel := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(402), sty.Height(202), calendarClip(pose)).
		Role(ui.RoleMenu).Label("Calendar views").FocusGroup(ui.Vertical).PassThrough(true).IgnoreInput(inert).AccessHidden(inert)
	panel.Children(func() {
		menu := calendarMenu.Bounds
		ui.Column().Style(sty.Position(sty.Absolute), sty.Left(menu.X), sty.Top(menu.Y), sty.Width(menu.W), sty.Height(menu.H), sty.Padding(10, 8), sty.Dynamic(func() sty.Attr {
			f := pose()
			return sty.Of(sty.Scale(1+.5*(1-f.Content)), sty.Translate(f.Bounds.X-menu.X+(f.Bounds.W-menu.W)/2, f.Bounds.Y-menu.Y+(f.Bounds.H-menu.H)/2), sty.Opacity(f.Content))
		})).Blur(func() float64 { return 5 * (1 - float64(pose().Content)) }).Children(func() {
			for i, v := range calendarViews {
				selected := func() bool { return s.selected.Get() == i }
				row := ui.ButtonBase().Style(sty.Height(42), sty.Width(sty.Fill), sty.Radius(21), sty.Cursor(sty.CursorPointer), sty.Align(sty.Center), sty.Justify(sty.Start), sty.Padding(0, 12), sty.TextColor(sty.Palette.Text), sty.Pressed(sty.Background(galleryHover)), sty.Hover(sty.Background(galleryHover))).Label(v.name).Role(ui.RoleMenuItemRadio).Checked(selected)
				ui.Watch(inert, func(blocked, _ bool) {
					if !blocked && trigger.FocusVisible() && selected() {
						row.Focus()
					}
				})
				row.Children(func() {
					ui.Icon(calendarCheck).Style(sty.Width(17), sty.Height(17), sty.Opacity(func() float32 { return motion.Bool(selected()) * motion.Clamp01((pose().Content-.88)/.12) }))
					ui.Icon(v.icon).Style(sty.Width(22), sty.Height(22), sty.Margin(0, 14, 0, 8))
					ui.Text(v.name).Style(sty.FontSize(17))
				})
				row.OnClick(func() { s.selected.Set(i); closeMenu() })
			}
		})
	})
}
