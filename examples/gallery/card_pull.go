package main

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

const (
	pullSize      = 368
	pullThickness = 44
	pullDuration  = morph.DropDuration
)

const (
	pullLong = iota
	pullShort
	pullCircle
)

type cardPullDemo struct {
	morph.Transition
	shape, edge, speed, recipient *ui.Signal[int]
	track                         *ui.Signal[morph.Transition]
}

// Only use MyGo's drag threshold for click cancellation. The follow
// spring supplies the actual displacement, so the layout offset stays zero.
func (s *cardPullDemo) init() {
	if s.track != nil {
		return
	}
	s.shape, s.edge, s.speed, s.recipient = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	s.track = ui.NewSignal(s.Transition)
}
func (s *cardPullDemo) reset() {
	s.Transition = morph.Transition{}
	s.track.Set(s.Transition)
}
func (s *cardPullDemo) Seek(p float64) {
	s.Transition.Seek(p)
	s.track.Set(s.Transition)
}

var pullDragOptions = ui.DraggableOptions{Bounds: &ui.Rect{}, Rigid: true}

// The large transfer panel and its handle should follow a short drag by
// the same visible distance, even when the scene is scaled down.
var pullFollow = follow.Options{Max: 4}

var pullPeople = [...]struct {
	name, initials string
	color          sty.Color
}{
	{"Mira Chen", "MC", sty.RGB(255, 197, 168)},
	{"Sam Ortiz", "SO", sty.RGB(173, 201, 255)},
	{"Jules Moreau", "JM", sty.RGB(195, 234, 177)},
	{"Priya Shah", "PS", sty.RGB(242, 191, 224)},
}

func (app *demo) cardPullPage(c *ui.Context) {
	s := &app.cardPull
	s.init()
	win := c.Size().Peek()
	width, height := win.Width, win.Height
	layout := ui.Row
	if width < 920 {
		layout = ui.Column
		// Both the gallery switches and the demo controls wrap to a second
		// row. Keep the bottom trigger inside the scroll viewport.
		height -= 80
	}
	layout().Style(sty.AlignSelf(sty.Center), sty.Align(sty.Center), sty.Gap(12)).Children(func() {
		tabs.New(s.shape, tabs.Labels("Long", "Short", "Circle"),
			append(app.tabOptions(), tabs.OnChange(func(int) { s.reset() }), tabs.Name("Button shape"), tabs.SM, tabs.Equal(true))...).Style(sty.Width(180))
		ui.Row().Style(sty.Align(sty.Center), sty.Gap(12)).Children(func() {
			tabs.New(s.edge, tabs.Labels("Top", "Bottom", "Left", "Right"),
				append(app.tabOptions(), tabs.OnChange(func(int) { s.reset() }), tabs.Name("Button position"), tabs.SM, tabs.Equal(true))...).Style(sty.Width(248))
			tabs.New(s.speed, tabs.Labels("1×", "0.5×", "0.25×"),
				append(app.tabOptions(), tabs.Name("Playback speed"), tabs.SM, tabs.Equal(true))...).Style(sty.Width(156))
		})
	})
	scale := min(1, max(.6, (height-294)/pullSize))
	ui.Box().Style(sty.AlignSelf(sty.Center), sty.Width(pullSize*scale), sty.Height(pullSize*scale)).Children(func() {
		ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(pullSize), sty.Height(pullSize), sty.Origin(0, 0), sty.ScaleX(scale), sty.ScaleY(scale)).Children(func() { app.pullScene(c) })
	})
}
func (app *demo) pullScene(c *ui.Context) {
	s := &app.cardPull
	s.init()
	advance := func() bool {
		s.Advance(c.Now(), pullDuration<<s.speed.Peek(), c.Preferences().ReduceMotion)
		s.track.Set(s.Transition)
		return s.Running()
	}
	loop := ui.OnFrame(func(ui.Frame) bool { return advance() })
	readTheme := previewTheme(c)
	surface := ui.NewMemo(func() morph.DropSurface {
		return morph.NewDropSurface(c, readTheme(), app.popupSkin(), app.cardLensFace())
	})
	trigger := ui.ButtonBase().Style(sty.Position(sty.Absolute), sty.Radius(pullThickness/2), sty.Cursor(sty.CursorPointer)).Label("Quick transfer").Expanded(func() bool { return s.track.Get().Open })
	trigger.Draggable(nil, pullDragOptions)
	pose := ui.NewMemo(s.frame)
	ui.Effect(func() { pose.Get(); surface.Get(); trigger.Repaint() })
	trigger.Style(sty.Dynamic(func() sty.Attr {
		p := pose.Get()
		bar := p.Bar
		shadow := sty.BoxShadow{}
		if !p.Joined() {
			shadow = sty.BoxShadow{Y: 3, Blur: 9, Spread: -2, Color: galleryLift}
		}
		return sty.Of(sty.Left(bar.X), sty.Top(bar.Y), sty.Width(bar.W), sty.Height(bar.H), sty.Shadow(shadow))
	}), sty.When(trigger.FocusVisible, sty.BorderWidth(2), sty.BorderColor(sty.Palette.Focus)))
	follow.Apply(c, trigger, trigger, pullFollow)
	light := glow.Track(trigger)
	trigger.Draw(func(p *ui.Painter, r ui.Rect) {
		v := pose.Get()
		if v.Joined() {
			v.PaintJoined(p, surface.Get(), r.X-v.Bar.X, r.Y-v.Bar.Y)
			return
		}
		surface.Get().Paint(p, r, pullThickness/2)
		gs, x, y := light()
		glow.Draw(p, r, pullThickness/2, r.X+x, r.Y+y, gs, p.Theme().Dark)
	})
	trigger.Children(func() {
		ui.Icon(iconArrowUp).Style(sty.Position(sty.Absolute), sty.Width(18), sty.Height(18), sty.TextColor(sty.Palette.Text), sty.Dynamic(func() sty.Attr {
			frame := pose.Get()
			bar := frame.Bar
			phase := s.track.Get()
			ms := phase.Progress() * float32(pullDuration.Milliseconds())
			direction := morph.Direction(s.edge.Get())
			center := pullBounds(direction, 18, 13+min(1, ms/160)*frame.Depth()*.52, 18)
			if s.shape.Get() == pullShort {
				offset := (max(bar.W, bar.H)/2 - 29) * (1 - pullSmooth(ms, 0, 130))
				if bar.H > bar.W {
					center.Y += offset
				} else {
					center.X += offset
				}
			}
			angle := [...]float32{0, 180, -90, 90}[direction]
			return sty.Of(sty.Left(center.X-bar.X), sty.Top(center.Y-bar.Y), sty.Rotate(angle+180), sty.Opacity(1-pullSmooth(ms, 165, 238)))
		})).IgnoreInput(true)
		ui.Dynamic(func() {
			shape := s.shape.Get()
			if shape == pullCircle {
				return
			}
			vertical := s.edge.Get() >= 2
			layout := ui.Row
			if vertical {
				layout = ui.Column
			}
			label := "Send to"
			if shape == pullShort {
				label = "Send"
			}
			group := layout().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(0, 17), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Opacity(func() float32 { return pose.Get().Label })).IgnoreInput(true)
			if vertical {
				group.Style(sty.Padding(17, 0))
			}
			group.Children(func() {
				if vertical {
					ui.Icon(iconUsers).Style(sty.Width(21), sty.Height(21), sty.TextColor(sty.Palette.Text))
				} else {
					ui.Text(label).Style(sty.FontSize(15), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
				}
				if shape == pullShort {
					return
				}
				stack := ui.Box().Style(sty.Width(62), sty.Height(26))
				if vertical {
					stack.Style(sty.Width(26), sty.Height(62))
				}
				stack.Children(func() {
					for i := range 3 {
						x, y := float32(i)*18, float32(0)
						if vertical {
							x, y = y, x
						}
						ui.Box().Style(sty.Position(sty.Absolute), sty.Left(x), sty.Top(y)).Children(func() { pullAvatar(c, i, 26) })
					}
				})
			})
		})
		ui.Icon(iconChevron).Style(sty.Position(sty.Absolute), sty.Width(18), sty.Height(18), sty.TextColor(sty.Palette.Text), sty.Dynamic(func() sty.Attr {
			v := pose.Get()
			angle := [...]float32{0, 180, -90, 90}[s.edge.Get()]
			return sty.Of(sty.Left(v.Bar.W/2-9), sty.Top(v.Bar.H/2-9), sty.Rotate(angle-90), sty.Opacity(v.Chevron))
		})).IgnoreInput(true)
	})
	toggle := func() {
		s.Play(c.Now(), !s.Open)
		if !s.Open {
			trigger.Focus()
		}
		if advance() {
			loop.Start()
		}
	}
	trigger.OnClick(toggle)
	closePanel := func() {
		if s.Open {
			toggle()
		}
	}
	ui.Shortcut(0, ui.KeyEscape, closePanel)
	ui.Show(func() bool { return pose.Get().Content > 0 }, func() { app.pullContacts(c, surface, pose.Get, closePanel) })
}
func (s *cardPullDemo) frame() morph.DropFrame {
	d := morph.Direction(s.edge.Get())
	span := [...]float32{252, 112, 44}[s.shape.Get()]
	from := morph.Endpoint{Bounds: pullBounds(d, span, 0, pullThickness), Radius: pullThickness / 2}
	to := morph.Endpoint{Bounds: pullBounds(d, 304, 64, 304), Radius: 31}
	v := s.track.Get()
	return morph.ResolveDrop(from, to, d, v.Progress(), true)
}

func pullBounds(d morph.Direction, width, start, depth float32) ui.Rect {
	if d == morph.Up || d == morph.Left {
		start = pullSize - start - depth
	}
	cross := (pullSize - width) / 2
	if d == morph.Left || d == morph.Right {
		return ui.Rect{X: start, Y: cross, W: depth, H: width}
	}
	return ui.Rect{X: cross, Y: start, W: width, H: depth}
}

func pullAvatar(c *ui.Context, i int, size float32) {
	person := pullPeople[i]
	ui.Box().Style(sty.Width(size), sty.Height(size), sty.Radius(size/2), sty.Background(person.color), sty.BorderWidth(1.5), sty.BorderColor(galleryPopover), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
		ui.Text(person.initials).Style(sty.FontSize(size*.35), sty.FontWeight(700), sty.TextColor(theme.Light().Foreground))
	})
}

func (app *demo) pullContacts(c *ui.Context, surface *ui.Memo[morph.DropSurface], pose func() morph.DropFrame, closePanel func()) {
	s := &app.cardPull
	inert := func() bool { return !s.track.Get().Open || pose().Content < 1 }
	pane := ui.Box().Style(sty.Position(sty.Absolute), sty.Overflow(sty.Clip), sty.Dynamic(func() sty.Attr {
		v := pose()
		p := v.Body
		shadow := sty.BoxShadow{}
		if !v.Joined() {
			shadow = sty.BoxShadow{Y: 6, Blur: 18, Spread: -4, Color: galleryLift}
		}
		return sty.Of(sty.Left(p.X), sty.Top(p.Y), sty.Width(p.W), sty.Height(p.H), sty.Radius(v.Radius), sty.Shadow(shadow))
	})).Role(ui.RoleGroup).Label("Transfer panel").IgnoreInput(inert).AccessHidden(inert)
	pane.Draggable(nil, pullDragOptions)
	follow.Apply(c, pane, pane, pullFollow)
	light := glow.Track(pane)
	ui.Effect(func() { pose(); surface.Get(); pane.Repaint() })
	pane.Draw(func(p *ui.Painter, r ui.Rect) {
		v := pose()
		if v.Joined() {
			return
		}
		surface.Get().Paint(p, r, v.Radius)
		gs, x, y := light()
		glow.Draw(p, r, v.Radius, r.X+x, r.Y+y, gs, p.Theme().Dark)
	})
	pane.Children(func() {
		ui.Column().Style(sty.Position(sty.Absolute), sty.Width(304), sty.Height(304), sty.Padding(18, 20), sty.Dynamic(func() sty.Attr {
			v := pose()
			return sty.Of(sty.Left((v.Body.W-304)/2), sty.Top((v.Body.H-304)/2), sty.Scale(v.Scale), sty.Opacity(v.Content))
		})).Children(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(36), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
				ui.Text("Send money to").Style(sty.FontSize(22), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
				closeButton := app.button(c, "", button.Glass, button.IconSM, button.Circle(true),
					button.Name("Close transfer"), button.Content(func() {
						ui.Icon(iconPlus).Style(sty.Rotate(45), sty.Width(16), sty.Height(16))
					}))
				closeButton.OnClick(closePanel)
			})
			ui.Spacer()
			for i, person := range pullPeople {
				row := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Height(43), sty.Radius(13), sty.Padding(0, 6), sty.Align(sty.Center), sty.Gap(10)).Label(person.name).Style(sty.Cursor(sty.CursorPointer))
				// A drag on the list moves the panel. A click still selects the row.
				row.Draggable(nil, pullDragOptions)
				follow.Apply(c, pane, row, pullFollow)
				row.OnClick(func() { s.recipient.Set(i + 1) })
				selected := func() bool { return s.recipient.Get() == i+1 }
				row.Role(ui.RoleRadio).Checked(selected).Style(sty.When(selected, sty.Background(galleryState)), sty.Hover(sty.Background(galleryState)))
				row.Children(func() {
					pullAvatar(c, i, 32)
					ui.Text(person.name).Style(sty.FontSize(14), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
					ui.Spacer()
					ui.Show(selected, func() {
						ui.Icon(calendarCheck).Style(sty.Width(16), sty.Height(16), sty.TextColor(sty.Palette.Text))
					})
				})
			}
			ui.Spacer()
			done := app.button(c, "Done", button.Primary, button.LG, button.Pill(true))
			done.Style(sty.Width(sty.Fill))
			done.OnClick(closePanel)
		})
	})
}
func pullSmooth(ms, a, b float32) float32 {
	x := motion.Clamp01((ms - a) / (b - a))
	return x * x * (3 - 2*x)
}
