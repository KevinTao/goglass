package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/internal/follow"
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
	shape, edge, speed, recipient int
}

// Only use MyGo's drag threshold for click cancellation. The follow
// spring supplies the actual displacement, so the layout offset stays zero.
var pullDragOptions = ui.DraggableOptions{Bounds: &ui.Rect{}, Rigid: true}

var pullPeople = [...]struct {
	name, initials string
	color          ui.Color
}{
	{"Mira Chen", "MC", ui.RGB(255, 197, 168)},
	{"Sam Ortiz", "SO", ui.RGB(173, 201, 255)},
	{"Jules Moreau", "JM", ui.RGB(195, 234, 177)},
	{"Priya Shah", "PS", ui.RGB(242, 191, 224)},
}

func (app *demo) cardPullPage(c *ui.Context, t theme.Theme) {
	s := &app.cardPull
	oldShape, oldEdge := s.shape, s.edge
	width, height := c.Size()
	layout := ui.Row
	if width < 920 {
		layout = ui.Column
		height -= 40
	}
	layout(c).AlignSelf(ui.Center).AlignItems(ui.Center).Gap(12).Children(func() {
		tabs.New(c, &s.shape, tabs.Labels("Long", "Short", "Circle"),
			append(app.tabOptions(), tabs.Name("Button shape"), tabs.SM, tabs.Equal(true))...).Width(180)
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			tabs.New(c, &s.edge, tabs.Labels("Top", "Bottom", "Left", "Right"),
				append(app.tabOptions(), tabs.Name("Button position"), tabs.SM, tabs.Equal(true))...).Width(248)
			tabs.New(c, &s.speed, tabs.Labels("1×", "0.5×", "0.25×"),
				append(app.tabOptions(), tabs.Name("Playback speed"), tabs.SM, tabs.Equal(true))...).Width(156)
		})
	})
	if oldEdge != s.edge || oldShape != s.shape {
		s.Transition = morph.Transition{}
	}
	s.Advance(c.Now(), pullDuration<<s.speed, c.Preferences().ReduceMotion)
	scale := min(1, max(.72, (height-294)/pullSize))
	ui.Box(c).AlignSelf(ui.Center).Size(pullSize*scale, pullSize*scale).Children(func() {
		ui.Box(c).Absolute().Left(0).Top(0).Size(pullSize, pullSize).
			TransformOrigin(0, 0).Scale(scale, scale).Children(func() { app.pullScene(c, t) })
	})
	if s.Running() {
		c.AnimationFrame()
	}
}

// The contour rotates around the stage. Labels, hit targets and the recipient
// list are laid out in screen coordinates so text always stays upright.
func (app *demo) pullScene(c *ui.Context, t theme.Theme) {
	s := &app.cardPull
	ms := s.Progress() * float32(pullDuration.Milliseconds())
	direction := morph.Direction(s.edge)
	pose := s.frame()
	angle := [...]float32{0, 180, -90, 90}[direction]
	surface := morph.NewDropSurface(c, t, app.popupSkin(), app.cardLensFace())

	bar := pose.Bar
	trigger := ui.ButtonBase(c).Key("transfer-trigger").Absolute().Left(bar.X).Top(bar.Y).
		Size(bar.W, bar.H).Radius(pullThickness / 2).Label("Quick transfer").Expanded(s.Open).
		Cursor(ui.CursorPointer)
	trigger.Draggable(nil, pullDragOptions)
	if pose.Joined() {
		follow.Apply(c, trigger, trigger, follow.Options{})
	} else {
		trigger.Shadow(0, 3, 9, -2, t.Lift)
		surface.Control(c, trigger, trigger, pullThickness/2)
	}
	if trigger.FocusVisible() {
		trigger.Border(2, t.FocusLine)
	}
	trigger.Children(func() {
		// Carry the connected outline and arrow through the release spring.
		if pose.Joined() {
			ui.Box(c).Absolute().Left(-bar.X).Top(-bar.Y).Size(pullSize, pullSize).IgnoreInput(true).
				Draw(func(p *ui.Painter, r ui.Rect) { pose.PaintJoined(p, surface, r.X, r.Y) })
		}
		if ms < 238 {
			// The arrow rides the first drop before the contacts emerge.
			center := pullBounds(direction, 18, 13+min(1, ms/160)*pose.Depth()*.52, 18)
			if s.shape == pullShort {
				offset := (max(bar.W, bar.H)/2 - 29) * (1 - pullSmooth(ms, 0, 130))
				if bar.H > bar.W {
					center.Y += offset
				} else {
					center.X += offset
				}
			}
			ui.Icon(c, iconArrowUp).Absolute().Left(center.X-bar.X).Top(center.Y-bar.Y).Size(18, 18).
				Rotate(angle + 180).TextColor(t.Foreground).Opacity(1 - pullSmooth(ms, 165, 238)).IgnoreInput(true)
		}

		label, fade := "Send to", pose.Label
		if s.shape == pullShort {
			label = "Send"
		}
		if s.shape != pullCircle && fade > 0 {
			vertical := bar.H > bar.W
			layout := ui.Row
			if vertical {
				layout = ui.Column
			}
			group := layout(c)
			group.Absolute().Left(0).Top(0).Fill().Padding(0, 17).AlignItems(ui.Center).
				Justify(ui.SpaceBetween).Opacity(fade).IgnoreInput(true)
			if vertical {
				group.Padding(17, 0)
			}
			group.Children(func() {
				if vertical {
					ui.Icon(c, iconUsers).Size(21, 21).TextColor(t.Foreground)
				} else {
					ui.Text(c, label).FontSize(15).FontWeight(500).TextColor(t.Foreground)
				}
				if s.shape == pullShort {
					return
				}
				stack := ui.Box(c).Size(62, 26)
				if vertical {
					stack.Size(26, 62)
				}
				stack.Children(func() {
					for i := range 3 {
						x, y := float32(i)*18, float32(0)
						if vertical {
							x, y = y, x
						}
						ui.Box(c).Absolute().Left(x).Top(y).Children(func() { pullAvatar(c, t, i, 26) })
					}
				})
			})
		}
		if ms >= 285 {
			ui.Icon(c, iconChevron).Absolute().Left(bar.W/2-9).Top(bar.H/2-9).
				Size(18, 18).Rotate(angle - 90).TextColor(t.Foreground).Opacity(pose.Chevron).IgnoreInput(true)
		}
	})
	closePanel := app.pullContacts(c, t, surface, pose)
	if trigger.Clicked() || (s.Open && (closePanel || c.Shortcut(0, ui.KeyEscape))) {
		s.Play(c.Now(), !s.Open)
		if !s.Open {
			trigger.Focus()
		}
	}
}

func (s *cardPullDemo) frame() morph.DropFrame {
	d := morph.Direction(s.edge)
	span := [...]float32{252, 112, 44}[s.shape]
	from := morph.Endpoint{Bounds: pullBounds(d, span, 0, pullThickness), Radius: pullThickness / 2}
	to := morph.Endpoint{Bounds: pullBounds(d, 304, 64, 304), Radius: 31}
	return morph.ResolveDrop(from, to, d, s.Progress(), true)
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

func pullAvatar(c *ui.Context, t theme.Theme, i int, size float32) {
	person := pullPeople[i]
	ui.Box(c).Size(size, size).Radius(size/2).Background(person.color).Border(1.5, t.Popover).
		AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, person.initials).FontSize(size * .35).FontWeight(700).TextColor(theme.Light().Foreground)
	})
}

func (app *demo) pullContacts(c *ui.Context, t theme.Theme, surface morph.DropSurface, pose morph.DropFrame) bool {

	s := &app.cardPull
	opacity := pose.Content
	if opacity == 0 {
		return false
	}
	panel := pose.Body
	ready := s.Open && opacity == 1
	scale := pose.Scale
	closePanel := false
	pane := ui.Box(c).Key("transfer-panel").Absolute().Left(panel.X).Top(panel.Y).Size(panel.W, panel.H).
		Radius(pose.Radius).Role(ui.RoleGroup).Label("Transfer panel").IgnoreInput(!ready).AccessHidden(!ready)
	pressSource := pane
	pane.Clip().Children(func() {
		ui.Column(c).Absolute().Left((panel.W-304)/2).Top((panel.H-304)/2).
			Size(304, 304).Scale(scale, scale).Opacity(opacity).Padding(18, 20).Children(func() {
			ui.Row(c).FillWidth().Height(36).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, "Send money to").FontSize(22).FontWeight(600).TextColor(t.Foreground)
				closeButton := app.button(c, "", button.Glass, button.IconSM, button.Circle(true),
					button.Name("Close transfer"), button.Content(func() {
						ui.Icon(c, iconPlus).Rotate(45).Size(16, 16)
					}))
				closePanel = closeButton.Clicked()
			})
			ui.Spacer(c)
			for i, person := range pullPeople {
				row := ui.ButtonBase(c).Key(person.initials).FillWidth().Height(43).Radius(13).Padding(0, 6).
					AlignItems(ui.Center).Gap(10).Label(person.name).Cursor(ui.CursorPointer)
				// A drag on the list moves the panel. A click still selects the row.
				row.Draggable(nil, pullDragOptions)
				if button, held := row.PressedButton(); held && button == 0 {
					pressSource = row
				}
				if ready && row.Clicked() {
					s.recipient = i + 1
					c.Invalidate()
				}
				selected := s.recipient == i+1
				row.Role(ui.RoleRadio).Checked(selected)
				if selected || (c.Preferences().Hover() && row.Hovered()) {
					row.Background(t.State)
				}
				row.Children(func() {
					pullAvatar(c, t, i, 32)
					ui.Text(c, person.name).FontSize(14).FontWeight(500).TextColor(t.Foreground)
					ui.Spacer(c)
					if selected {
						ui.Icon(c, calendarCheck).Size(16, 16).TextColor(t.Foreground)
					}
				})
			}
			ui.Spacer(c)
			done := app.button(c, "Done", button.Primary, button.LG, button.Pill(true))
			done.FillWidth()
			closePanel = closePanel || done.Clicked()
		})
	})
	if !pose.Joined() {
		pane.Shadow(0, 6, 18, -4, t.Lift)
		surface.Control(c, pane, pressSource, pose.Radius)
	}
	return ready && closePanel
}

func pullSmooth(ms, a, b float32) float32 {
	x := motion.Clamp01((ms - a) / (b - a))
	return x * x * (3 - 2*x)
}
