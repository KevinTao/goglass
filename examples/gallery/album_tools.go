package main

import (
	"fmt"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/components/verticaltext"
	"github.com/kevintao/goglass/transition"
	"github.com/kevintao/goglass/typography"
)

func (app *demo) typographyPage(c *ui.Context) {
	section(c, app.note(), "Album typography", "System fonts · change the inscription without resizing the controls.", func() {
		size := ui.NewSignal(float32(18))
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(24)).Children(func() {
				verticaltext.New("山海之间", verticaltext.TextStyle(typography.Editorial.Style(sty.FontSize(size)))).Style(sty.Width(36))
				ui.Column().Style(sty.Gap(7), sty.Grow(1), sty.MinWidth(0)).Children(func() {
					ui.Text("FIELD NOTES   /   06").Style(typography.Label.Style(sty.LetterSpacing(1.5)))
					ui.Text("Along the coast").Style(typography.Display.Style())
					ui.Text("六月，日出前的海岸。").Style(typography.Body.Style())
					ui.Text("35 mm    ƒ/5.6    1/640 s    ISO 100").Style(typography.Numeric.Style())
				})
				app.button(c, "Resize title", button.SM, button.OnClick(func() {
					if size.Peek() == 18 {
						size.Set(26)
					} else {
						size.Set(18)
					}
				}))
			})
		}))
	})
	section(c, app.note(), "Empty state", "Title and Caption override the component defaults.", func() {
		empty.New("No edits yet", empty.Skin(app.themeSkin), empty.Framed(true),
			empty.TitleStyle(typography.Title.Style()), empty.Description("Edited photos appear here. 已编辑的照片会显示在这里。"), empty.DescriptionStyle(typography.Caption.Style(sty.TextColor(sty.Palette.Text))))
	})
	section(c, app.note(), "Type scale", "Built-in roles with inherited color and system fallback.", func() {
		for _, sample := range []struct {
			name string
			role typography.Role
			text string
		}{
			{"Display", typography.Display, "Along the coast"}, {"Heading", typography.Heading, "First light"}, {"Title", typography.Title, "June · 六月"},
			{"Body", typography.Body, "A morning walk along the beach."}, {"Caption", typography.Caption, "East shore, 05:42"}, {"Label", typography.Label, "Favorites"},
			{"Numeric", typography.Numeric, "1/125 s    ISO 800"}, {"Monospace", typography.Monospace, "FRAME_0124.RAW"}, {"Editorial", typography.Editorial, "日出之前"},
		} {
			ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				ui.Text(sample.name).Style(typography.Label.Style(), sty.Width(100))
				ui.Text(sample.text).Style(sample.role.Style())
			})
		}
	})
}

func (app *demo) transitionPage(c *ui.Context) {
	section(c, app.note(), "SharedElement", "Open the photo, then press Escape or reverse during the 260 ms transition.", func() {
		open, zoom := ui.NewSignal(false), ui.NewSignal(false)
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(10)).OnShortcut(0, ui.KeyEscape, func() { open.Set(false) }).Children(func() {
				photo := app.photoCards.items[0].bmp
				tr := transition.New(open, nil, transition.Duration(260*time.Millisecond), transition.Easing(ui.EaseInOut),
					transition.CrossFade(func() {
						ui.Column().Style(sty.Height(214), sty.Width(sty.Percent(53)), sty.AlignSelf(sty.End), sty.Gap(8), sty.Justify(sty.Center)).Children(func() {
							ui.Text("01   /   LANDSCAPES").Style(typography.Label.Style())
							ui.Text("山海之间").Style(typography.Editorial.Style())
							ui.Text("35 mm · ƒ/5.6 · ISO 100").Style(typography.Numeric.Style())
						})
					}),
					transition.SharedElement("coast", func(r ui.Rect) (transition.Photo, transition.Photo) {
						return transition.Photo{ID: "coast", Image: photo, Rect: ui.Rect{W: r.W * .41, H: r.H}, Radius: 18},
							transition.Photo{ID: "coast", Image: photo, Rect: r, Radius: 6, Zoomed: zoom.Get()}
					}))
				tr.Style(sty.Height(214)).Role(ui.RoleImage).Label("山海之间")
				ui.Row().Style(sty.Gap(12), sty.Align(sty.Center), sty.Wrap(true)).Children(func() {
					app.button(c, "Toggle photo", button.SM, button.OnClick(func() { open.Set(!open.Peek()) }))
					app.button(c, "Toggle zoom fallback", button.SM, button.Outline, button.OnClick(func() { zoom.Set(!zoom.Peek()) }))
					ui.Text(func() string {
						mode := "Shared"
						if zoom.Get() {
							mode = "Fade"
						}
						return fmt.Sprintf("%s · %.0f%%", mode, 100*tr.Progress())
					}).Style(typography.Numeric.Style())
				})
			})
		}))
	})
	section(c, app.note(), "Effects", "Toggle repeatedly to reverse all six examples together.", func() {
		open := ui.NewSignal(true)
		app.button(c, "Toggle effects", button.SM, button.OnClick(func() { open.Set(!open.Peek()) })).Style(sty.AlignSelf(sty.Start))
		tile := func(j int) func() {
			return func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(82)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Clip(r, 10, func() { p.Image(app.photoCards.items[j].bmp, r, ui.Cover) })
				})
			}
		}
		var fade transition.Transition
		ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
			for i, sample := range []struct {
				name   string
				effect transition.Option
			}{
				{"Fade", transition.Fade}, {"CrossFade", transition.CrossFade(tile(0))},
				{"ScaleFade", transition.ScaleFade}, {"Slide", transition.Slide},
				{"Reveal", transition.Reveal}, {"Collapse", transition.Collapse},
			} {
				ui.Column().Style(sty.Gap(6), sty.Width(140)).Children(func() {
					ui.Text(sample.name).Style(typography.Label.Style())
					tr := transition.New(open, tile(i%3), sample.effect, transition.Duration(240*time.Millisecond))
					if i == 0 {
						fade = tr
					}
				})
			}
		})
		ui.Text("Stagger · three photos on the Fade timeline").Style(typography.Label.Style())
		ui.Show(func() bool { return fade.Open() || !fade.Settled() }, func() {
			ui.Row().Style(sty.Gap(14)).Children(func() {
				for i := range 3 {
					ui.Column().Style(sty.Width(140), sty.Opacity(func() float32 {
						return transition.Stagger(fade.Progress(), i, 3, .45)
					})).Children(tile(i))
				}
			})
		})
	})
}

func (app *demo) albumTools(c *ui.Context) {
	section(c, app.note(), "Album chapters", "Typography, a reversible Reveal and Filmstrip chapter marks.", func() {
		open := ui.NewSignal(true)
		active := ui.NewSignal(0)
		ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			ui.Text("山海之间").Style(typography.Editorial.Style())
			app.button(c, "Toggle chapters", button.SM, button.OnClick(func() { open.Set(!open.Peek()) }))
		})
		transition.New(open, func() {
			filmstrip.New(active, 24, func(i int) filmstrip.Item { return filmstrip.Item{Image: app.filmstrip.frameAt(i).bmp} },
				filmstrip.Name("Album chapters"), filmstrip.Skin(app.themeSkin), filmstrip.ChapterStart(func(i int) bool { return i%3 == 0 }))
		}, transition.Reveal)
	})
}
