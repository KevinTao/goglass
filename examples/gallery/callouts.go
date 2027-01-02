package main

import (
	"fmt"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/contextmenu"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/icon"
)

type calloutsDemo struct {
	ctxZoneOpen, ctxDockOpen, ctxPosOpen, ctxActiveWin, ctxKeepInDock, ctxLoginOpen *ui.Signal[bool]
	ctxLastAction                                                                   *ui.Signal[string]
	bubbleAnchoredOpen, bubblePinOpen                                               *ui.Signal[bool]
	bubbleSideOpen                                                                  [4]*ui.Signal[bool]
	bubblePin                                                                       *ui.Signal[ui.Point]
}

func newCalloutsDemo() calloutsDemo {
	s := calloutsDemo{
		ctxZoneOpen: ui.NewSignal(false), ctxDockOpen: ui.NewSignal(false), ctxPosOpen: ui.NewSignal(false), ctxActiveWin: ui.NewSignal(true), ctxKeepInDock: ui.NewSignal(true), ctxLoginOpen: ui.NewSignal(false), ctxLastAction: ui.NewSignal("None yet"),
		bubbleAnchoredOpen: ui.NewSignal(false), bubblePinOpen: ui.NewSignal(false), bubblePin: ui.NewSignal(ui.Point{}),
	}
	for i := range s.bubbleSideOpen {
		s.bubbleSideOpen[i] = ui.NewSignal(false)
	}
	return s
}
func (app *demo) contextMenuOptions() []contextmenu.Option {
	opts := []contextmenu.Option{contextmenu.Skin(app.themeSkin)}
	if app.softwareLens {
		opts = append(opts, contextmenu.SoftwareLens(true))
	}
	return opts
}

func (app *demo) bubbleOptions() []bubble.Option {
	opts := []bubble.Option{bubble.Skin(app.themeSkin)}
	if app.softwareLens {
		opts = append(opts, bubble.SoftwareLens(true))
	}
	return opts
}

func (app *demo) contextMenuItems() []contextmenu.Item {
	st := &app.callouts
	return []contextmenu.Item{
		{
			Label:   "哔哩哔哩 (゜-゜)つロ 干杯~-bilibili",
			Checked: st.ctxActiveWin,
			OnSelect: func() {
				st.ctxLastAction.Set("Toggled active window")
			},
		},
		{
			Label:   "选项",
			Divider: true,
			Children: []contextmenu.Item{
				{
					Label:   "在程序坞中保留",
					Checked: st.ctxKeepInDock,
					OnSelect: func() {
						st.ctxLastAction.Set("Toggled Keep in Dock")
					},
				},
				{
					Label:   "登录时打开",
					Checked: st.ctxLoginOpen,
					OnSelect: func() {
						st.ctxLastAction.Set("Toggled Open at Login")
					},
				},
				{
					Label:   "在访达中显示",
					Divider: true,
					OnSelect: func() {
						st.ctxLastAction.Set("Show in Finder")
					},
				},
			},
		},
		{
			Label:   "显示所有窗口",
			Divider: true,
			OnSelect: func() {
				st.ctxLastAction.Set("显示所有窗口")
			},
		},
		{
			Label: "隐藏",
			OnSelect: func() {
				st.ctxLastAction.Set("隐藏")
			},
		},
		{
			Label:       "退出",
			Destructive: true,
			OnSelect: func() {
				st.ctxLastAction.Set("退出")
			},
		},
	}
}

func (app *demo) contextMenusPage(c *ui.Context) {
	st := &app.callouts
	items := app.contextMenuItems()

	section(c, app.note(), "Right-click anywhere on the glass pad", "Right-click inside the pad to emerge a unified glass context menu with a pointer triangle right from the cursor.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			pad := app.card(c, card.Content(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(140), sty.Justify(sty.Center), sty.Align(sty.Center), sty.Gap(6)).Children(func() {
					ui.Icon(iconMenu).Style(sty.Width(22), sty.Height(22), sty.TextColor(sty.Palette.TextMuted))
					ui.Text("Right-click anywhere here").Style(sty.FontSize(14), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
					ui.Text(func() string { return "Last action: " + st.ctxLastAction.Get() }).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
				})
			}))
			pad.Style(sty.Width(sty.Fill))

			opts := append(app.contextMenuOptions(),
				contextmenu.Top,
				contextmenu.AlignStart,
				contextmenu.Width(276),
			)
			contextmenu.New(pad.Element, st.ctxZoneOpen, items, opts...)
		})
	})

	section(c, app.note(), "Emerge from an explicit position", "Open a Dock-style context menu anchored to a specific button or pointer position in any direction.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			dockBtn := app.button(c, "Dock menu (Top)", button.Primary, button.MD, button.Leading(iconMenu))
			dock := ui.NewSignal(ui.Point{})
			dockBtn.OnClick(func() {
				db := dockBtn.LayoutBounds()
				dock.Set(ui.Point{X: db.X + db.W/2, Y: db.Y})
				st.ctxDockOpen.Set(!st.ctxDockOpen.Peek())
			})
			dockOpts := append(app.contextMenuOptions(),
				contextmenu.Top,
				contextmenu.AlignStart,
				contextmenu.Width(276),
			)
			ui.Dynamic(func() { p := dock.Get(); contextmenu.NewAt(st.ctxDockOpen, p.X, p.Y, items, dockOpts...) })
			type origin struct {
				x, y float32
				side contextmenu.Side
			}
			at := ui.NewSignal(origin{side: contextmenu.Top})
			sides := []struct {
				label string
				side  contextmenu.Side
			}{
				{"Bottom", contextmenu.Bottom},
				{"Left", contextmenu.Left},
				{"Right", contextmenu.Right},
			}
			for _, sc := range sides {

				b := app.button(c, "Open "+sc.label, button.Outline, button.MD)
				b.OnClick(func() {
					p := origin{side: sc.side}
					rb := b.LayoutBounds()
					switch sc.side {
					case contextmenu.Bottom:
						p.x, p.y = rb.X+rb.W/2, rb.Y+rb.H
					case contextmenu.Left:
						p.x, p.y = rb.X, rb.Y+rb.H/2
					case contextmenu.Right:
						p.x, p.y = rb.X+rb.W, rb.Y+rb.H/2
					}
					at.Set(p)
					st.ctxPosOpen.Set(true)
				})
			}
			ui.Dynamic(func() {
				p := at.Get()
				opts := append(app.contextMenuOptions(), p.side, contextmenu.AlignCenter, contextmenu.Width(220))
				contextmenu.NewAt(st.ctxPosOpen, p.x, p.y, items, opts...)
			})
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)",
		"Context menu items accept icon.Pulso, icon.SF, and animated icon.SVG via Item.LeadingIcon.", func() {
			animOpen := ui.NewSignal(false)
			animPos := ui.NewSignal(ui.Point{})
			animItems := []contextmenu.Item{
				{Label: "Notifications (PulsoIcon)", LeadingIcon: icon.Pulso(icons.Bell()), OnSelect: func() { st.ctxLastAction.Set("PulsoIcon Bell") }},
				{Label: "Favorite (PulsoIcon Solid)", LeadingIcon: icon.Pulso(icons.Heart(), pulsoicon.Solid(true)), OnSelect: func() { st.ctxLastAction.Set("PulsoIcon Heart") }},
				{Label: "Sparkle (SF Breathe)", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe)), OnSelect: func() { st.ctxLastAction.Set("SF Sparkles") }},
				{Label: "Settings (SVG Spin)", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), OnSelect: func() { st.ctxLastAction.Set("SVG Spin") }},
			}
			btn := app.button(c, "Open Animated Icon Menu", button.Secondary, button.MD,
				button.LeadingIcon(icon.Pulso(icons.Sparkles())))
			btn.OnClick(func() {
				rb := btn.LayoutBounds()
				animPos.Set(ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H})
				animOpen.Set(true)
			})
			ui.Dynamic(func() {
				p := animPos.Get()
				opts := append(app.contextMenuOptions(), contextmenu.Bottom, contextmenu.AlignCenter, contextmenu.Width(250))
				contextmenu.NewAt(animOpen, p.X, p.Y, animItems, opts...)
			})
		})
}
func (app *demo) bubblesPage(c *ui.Context) {
	st := &app.callouts

	section(c, app.note(), "Speech-bubble dialog with pointer triangle", "Anchored bubbles emerge elastically from their origin with a seamless glass pointer triangle.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			btn := app.button(c, "Open bubble dialog", button.Primary, button.MD, button.Leading(iconPopover))
			btn.OnClick(func() { st.bubbleAnchoredOpen.Set(!st.bubbleAnchoredOpen.Peek()) })
			opts := append(app.bubbleOptions(),
				bubble.Title("Route inspector"),
				bubble.Description("Traffic is encrypted end-to-end."),
				bubble.Top,
				bubble.AlignStart,
				bubble.Closable(true),
				bubble.Width(290),
				bubble.Footer(func() {
					app.button(c, "Dismiss", button.Ghost, button.SM).OnClick(func() { st.bubbleAnchoredOpen.Set(false) })
					app.button(c, "Got it", button.Primary, button.SM).OnClick(func() { st.bubbleAnchoredOpen.Set(false) })
				}),
			)
			bubble.New(btn.Element, st.bubbleAnchoredOpen, func() {
				ui.Text("The pointer triangle smoothly fuses into the liquid glass contour and grows elastically from the trigger edge.").Style(sty.FontSize(13), sty.LineHeight(1.45), sty.TextColor(sty.Palette.Text))
			}, opts...)
		})
	})

	section(c, app.note(), "Four directions", "Top, Bottom, Left and Right pointer orientations with automatic viewport clamping.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			dirs := []struct {
				label string
				side  bubble.Side
			}{
				{"Top bubble", bubble.Top},
				{"Bottom bubble", bubble.Bottom},
				{"Left bubble", bubble.Left},
				{"Right bubble", bubble.Right},
			}
			for i, d := range dirs {
				idx := i

				b := app.button(c, d.label, button.Outline, button.MD)
				b.OnClick(func() { st.bubbleSideOpen[idx].Set(!st.bubbleSideOpen[idx].Peek()) })
				opts := append(app.bubbleOptions(),
					bubble.Title(d.label),
					d.side,
					bubble.AlignCenter,
					bubble.Closable(true),
					bubble.Width(230),
				)
				bubble.New(b.Element, st.bubbleSideOpen[idx], func() {
					ui.Text("Pointer triangle attaches seamlessly to the "+d.side.String()+" orientation.").Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(sty.Palette.Text))
				}, opts...)
			}
		})
	})

	section(c, app.note(), "Click anywhere to pop a bubble", "Click any point inside the canvas below to emerge a bubble dialog directly from that coordinate.", func() {
		canvas := app.card(c, card.Content(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(132), sty.Justify(sty.Center), sty.Align(sty.Center), sty.Gap(6)).Children(func() {
				ui.Icon(iconSparkle).Style(sty.Width(20), sty.Height(20), sty.TextColor(sty.Palette.TextMuted))
				ui.Text("Click anywhere in this area").Style(sty.FontSize(14), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
				ui.Show(func() bool { return st.bubblePin.Get() != (ui.Point{}) }, func() {
					ui.Text(func() string { p := st.bubblePin.Get(); return fmt.Sprintf("Origin: (%.0f, %.0f)", p.X, p.Y) }).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
				})
			})
		}))
		canvas.Style(sty.Width(sty.Fill), sty.Cursor(sty.CursorPointer))
		var point ui.Point
		canvas.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				point = ev.Window
			}
		}).OnClick(func() { st.bubblePin.Set(point); st.bubblePinOpen.Set(true) })
		pinOpts := append(app.bubbleOptions(),
			bubble.Title("Pinned callout"),
			bubble.Top,
			bubble.AlignCenter,
			bubble.Closable(true),
			bubble.Width(240),
		)
		ui.Dynamic(func() {
			p := st.bubblePin.Get()
			bubble.NewAt(st.bubblePinOpen, p.X, p.Y, func() {
				ui.Text(fmt.Sprintf("Emerged right from (%.0f, %.0f).", p.X, p.Y)).Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(sty.Palette.Text))
			}, pinOpts...)
		})
	})
}
