package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/contextmenu"
	"github.com/kevintao/goglass/theme"
)

type calloutsDemo struct {
	// Context menu states
	ctxZoneOpen   bool
	ctxDockOpen   bool
	ctxPosOpen    bool
	ctxPosX       float32
	ctxPosY       float32
	ctxSide       contextmenu.Side
	ctxActiveWin  bool
	ctxKeepInDock bool
	ctxLoginOpen  bool
	ctxLastAction string

	// Bubble dialog states
	bubbleAnchoredOpen bool
	bubbleSideOpen     [4]bool
	bubblePinOpen      bool
	bubblePinX         float32
	bubblePinY         float32
}

func newCalloutsDemo() calloutsDemo {
	return calloutsDemo{
		ctxActiveWin:  true,
		ctxKeepInDock: true,
		ctxSide:       contextmenu.Top,
		ctxLastAction: "None yet",
	}
}

func (app *demo) contextMenuOptions() []contextmenu.Option {
	var opts []contextmenu.Option
	switch app.skin {
	case skinSolid:
		opts = append(opts, contextmenu.Solid(true))
	case skinLiquid:
		opts = append(opts, contextmenu.Liquid(true))
	default:
		opts = append(opts, contextmenu.Lens(true))
	}
	if app.softwareLens {
		opts = append(opts, contextmenu.SoftwareLens(true))
	}
	return opts
}

func (app *demo) bubbleOptions() []bubble.Option {
	var opts []bubble.Option
	switch app.skin {
	case skinSolid:
		opts = append(opts, bubble.Solid(true))
	case skinLiquid:
		opts = append(opts, bubble.Liquid(true))
	default:
		opts = append(opts, bubble.Lens(true))
	}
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
			Checked: &st.ctxActiveWin,
			OnSelect: func() {
				st.ctxLastAction = "Toggled active window"
			},
		},
		{
			Label:   "选项",
			Divider: true,
			Children: []contextmenu.Item{
				{
					Label:   "在程序坞中保留",
					Checked: &st.ctxKeepInDock,
					OnSelect: func() {
						st.ctxLastAction = "Toggled Keep in Dock"
					},
				},
				{
					Label:   "登录时打开",
					Checked: &st.ctxLoginOpen,
					OnSelect: func() {
						st.ctxLastAction = "Toggled Open at Login"
					},
				},
				{
					Label:   "在访达中显示",
					Divider: true,
					OnSelect: func() {
						st.ctxLastAction = "Show in Finder"
					},
				},
			},
		},
		{
			Label:   "显示所有窗口",
			Divider: true,
			OnSelect: func() {
				st.ctxLastAction = "显示所有窗口"
			},
		},
		{
			Label: "隐藏",
			OnSelect: func() {
				st.ctxLastAction = "隐藏"
			},
		},
		{
			Label:       "退出",
			Destructive: true,
			OnSelect: func() {
				st.ctxLastAction = "退出"
			},
		},
	}
}

func (app *demo) contextMenusPage(c *ui.Context, t theme.Theme) {
	st := &app.callouts
	items := app.contextMenuItems()

	section(c, t, app.note(t), "Right-click anywhere on the glass pad", "Right-click inside the pad to emerge a unified glass context menu with a pointer triangle right from the cursor.", func() {
		ui.Column(c).Gap(10).Children(func() {
			pad := app.card(c, card.Content(func() {
				ui.Column(c).FillWidth().Height(140).Justify(ui.Center).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Icon(c, iconMenu).Size(22, 22).TextColor(t.MutedText)
					ui.Text(c, "Right-click anywhere here").FontSize(14).FontWeight(500).TextColor(t.Foreground)
					ui.Text(c, "Last action: "+st.ctxLastAction).FontSize(12).TextColor(t.MutedText)
				})
			}))
			pad.FillWidth()

			opts := append(app.contextMenuOptions(),
				contextmenu.Top,
				contextmenu.AlignStart,
				contextmenu.Width(276),
			)
			contextmenu.New(c, pad.Element, &st.ctxZoneOpen, items, opts...)
		})
	})

	section(c, t, app.note(t), "Emerge from an explicit position", "Open a Dock-style context menu anchored to a specific button or pointer position in any direction.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			dockBtn := app.button(c, "Dock menu (Top)", button.Primary, button.MD, button.Leading(iconMenu))
			if dockBtn.Clicked() {
				st.ctxDockOpen = !st.ctxDockOpen
			}
			db := dockBtn.LayoutBounds()
			dockOpts := append(app.contextMenuOptions(),
				contextmenu.Top,
				contextmenu.AlignStart,
				contextmenu.Width(276),
			)
			contextmenu.NewAt(c, &st.ctxDockOpen, db.X+db.W/2, db.Y, items, dockOpts...)

			sides := []struct {
				label string
				side  contextmenu.Side
			}{
				{"Bottom", contextmenu.Bottom},
				{"Left", contextmenu.Left},
				{"Right", contextmenu.Right},
			}
			for _, sc := range sides {
				sc := sc
				b := app.button(c, "Open "+sc.label, button.Outline, button.MD)
				if b.Clicked() {
					rb := b.LayoutBounds()
					switch sc.side {
					case contextmenu.Bottom:
						st.ctxPosX, st.ctxPosY = rb.X+rb.W/2, rb.Y+rb.H
					case contextmenu.Left:
						st.ctxPosX, st.ctxPosY = rb.X, rb.Y+rb.H/2
					case contextmenu.Right:
						st.ctxPosX, st.ctxPosY = rb.X+rb.W, rb.Y+rb.H/2
					}
					st.ctxSide = sc.side
					st.ctxPosOpen = true
				}
			}
			posOpts := append(app.contextMenuOptions(),
				st.ctxSide,
				contextmenu.AlignCenter,
				contextmenu.Width(220),
			)
			contextmenu.NewAt(c, &st.ctxPosOpen, st.ctxPosX, st.ctxPosY, items, posOpts...)
		})
	})
}

func (app *demo) bubblesPage(c *ui.Context, t theme.Theme) {
	st := &app.callouts

	section(c, t, app.note(t), "Speech-bubble dialog with pointer triangle", "Anchored bubbles emerge elastically from their origin with a seamless glass pointer triangle.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			btn := app.button(c, "Open bubble dialog", button.Primary, button.MD, button.Leading(iconPopover))
			if btn.Clicked() {
				st.bubbleAnchoredOpen = !st.bubbleAnchoredOpen
			}
			opts := append(app.bubbleOptions(),
				bubble.Title("Route inspector"),
				bubble.Description("Traffic is encrypted end-to-end."),
				bubble.Top,
				bubble.AlignStart,
				bubble.Closable(true),
				bubble.Width(290),
				bubble.Footer(func() {
					if app.button(c, "Dismiss", button.Ghost, button.SM).Clicked() {
						st.bubbleAnchoredOpen = false
					}
					if app.button(c, "Got it", button.Primary, button.SM).Clicked() {
						st.bubbleAnchoredOpen = false
					}
				}),
			)
			bubble.New(c, btn.Element, &st.bubbleAnchoredOpen, func() {
				ui.Text(c, "The pointer triangle smoothly fuses into the liquid glass contour and grows elastically from the trigger edge.").
					FontSize(13).LineHeight(1.45).TextColor(t.Foreground)
			}, opts...)
		})
	})

	section(c, t, app.note(t), "Four directions", "Top, Bottom, Left and Right pointer orientations with automatic viewport clamping.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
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
				d := d
				b := app.button(c, d.label, button.Outline, button.MD)
				if b.Clicked() {
					st.bubbleSideOpen[idx] = !st.bubbleSideOpen[idx]
				}
				opts := append(app.bubbleOptions(),
					bubble.Title(d.label),
					d.side,
					bubble.AlignCenter,
					bubble.Closable(true),
					bubble.Width(230),
				)
				bubble.New(c, b.Element, &st.bubbleSideOpen[idx], func() {
					ui.Text(c, "Pointer triangle attaches seamlessly to the "+d.side.String()+" orientation.").
						FontSize(12.5).LineHeight(1.4).TextColor(t.Foreground)
				}, opts...)
			}
		})
	})

	section(c, t, app.note(t), "Click anywhere to pop a bubble", "Click any point inside the canvas below to emerge a bubble dialog directly from that coordinate.", func() {
		canvas := app.card(c, card.Content(func() {
			ui.Column(c).FillWidth().Height(132).Justify(ui.Center).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, iconSparkle).Size(20, 20).TextColor(t.MutedText)
				ui.Text(c, "Click anywhere in this area").FontSize(14).FontWeight(500).TextColor(t.Foreground)
				if st.bubblePinX > 0 || st.bubblePinY > 0 {
					ui.Text(c, fmt.Sprintf("Origin: (%.0f, %.0f)", st.bubblePinX, st.bubblePinY)).
						FontSize(12).TextColor(t.MutedText)
				}
			})
		}))
		canvas.FillWidth().Cursor(ui.CursorPointer)
		if canvas.Clicked() {
			px, py, _ := canvas.PointerPosition()
			cb := canvas.LayoutBounds()
			st.bubblePinX = cb.X + px
			st.bubblePinY = cb.Y + py
			st.bubblePinOpen = true
		}
		pinOpts := append(app.bubbleOptions(),
			bubble.Title("Pinned callout"),
			bubble.Top,
			bubble.AlignCenter,
			bubble.Closable(true),
			bubble.Width(240),
		)
		bubble.NewAt(c, &st.bubblePinOpen, st.bubblePinX, st.bubblePinY, func() {
			ui.Text(c, fmt.Sprintf("Emerged right from (%.0f, %.0f).", st.bubblePinX, st.bubblePinY)).
				FontSize(12.5).LineHeight(1.4).TextColor(t.Foreground)
		}, pinOpts...)
	})
}
