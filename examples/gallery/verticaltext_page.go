package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/components/timebar"
	"github.com/kevintao/goglass/components/verticaltext"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func albumLabel(name string) {
	verticaltext.New(name, verticaltext.GlyphGap(3), verticaltext.MaxGlyphs(6)).Style(sty.Width(26))
}

func (app *demo) applyCoverGlass(c *ui.Context, el ui.Element) {
	ui.Effect(func() {
		sk := app.skin.Get()
		if c.Preferences().ReduceTransparency {
			el.Material(nil)
			el.Style(
				sty.Background(sty.RGB(20, 32, 36).Alpha(.92)),
				sty.BorderColor(sty.RGB(255, 255, 255).Alpha(.26)),
				sty.BorderWidth(1),
			)
			return
		}
		switch sk {
		case skinLens:
			el.Material(liquid.Material{
				Style:        liquid.Clear,
				Refraction:   12,
				Bezel:        6,
				Specular:     true,
				AdaptiveRim:  true,
				Tint:         sty.RGB(18, 30, 34).Alpha(.40),
				SoftwareLens: app.softwareLens,
			})
			el.Style(sty.Background(sty.Transparent), sty.BorderWidth(0))
		case skinLiquid:
			el.Material(glass.Glass{
				Style: glass.Clear,
				Tint:  sty.RGB(18, 30, 34).Alpha(.46),
			})
			el.Style(sty.Background(sty.Transparent), sty.BorderWidth(0))
		default:
			el.Material(glass.Blur{Radius: 12})
			el.Style(
				sty.Background(sty.RGB(18, 30, 34).Alpha(.62)),
				sty.BorderColor(sty.RGB(255, 255, 255).Alpha(.22)),
				sty.BorderWidth(1),
			)
		}
	})
}

func (app *demo) verticalTextPage(c *ui.Context) {
	section(c, app.note(), "Album covers", "Each 26 DIP label shares one focus target with its cover.", func() {
		opened := ui.NewSignal("Choose a cover")
		ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Start)).Children(func() {
			for i, name := range []string{"江南纪行", "西湖2026", "山海之间的漫长夏日"} {
				photocard.New(app.photoCards.items[i].bmp, app.photoCardFace(), photocard.Title(name),
					photocard.PhotoHeight(208), photocard.BottomLeft(func() {
						pill := ui.Box().Style(sty.Radius(10), sty.Padding(3, 8), sty.Overflow(sty.Clip)).Children(func() {
							ui.Text([]string{"128 photos", "36 photos", "72 photos"}[i]).Style(sty.FontSize(11), sty.FontWeight(500),
								sty.TextColor(sty.RGB(255, 255, 255)))
						})
						app.applyCoverGlass(c, pill)
					}),
					photocard.OnClick(func() { opened.Set("Opened · " + name) }),
					photocard.Overlay(func() {
						tag := verticaltext.New(name, verticaltext.Decorative(true), verticaltext.GlyphGap(3),
							verticaltext.MaxGlyphs(6), verticaltext.LatinMode(verticaltext.Pairs),
							verticaltext.TextStyle(sty.TextColor(sty.RGB(250, 248, 239)))).
							Style(sty.Position(sty.Absolute), sty.Top(12), sty.Right(12), sty.Width(26),
								sty.Padding(10, 0), sty.Radius(8), sty.Overflow(sty.Clip))
						app.applyCoverGlass(c, tag)
					})).Role(ui.RoleButton).Style(sty.Width([]float32{252, 166, 206}[i]))
			}
		})
		ui.Text(opened).Style(sty.FontSize(13), sty.TextColor(app.note()))
	})
	section(c, app.note(), "Live title", "Compare digit pairs and truncation as the title changes.", func() {
		title := ui.NewSignal("西湖 2026")
		ui.Row().Style(sty.Align(sty.Start), sty.Gap(32)).Children(func() {
			for i, opt := range []verticaltext.Option{verticaltext.LatinMode(verticaltext.Upright), verticaltext.LatinMode(verticaltext.Pairs), verticaltext.Overflow(verticaltext.Truncate)} {
				ui.Column().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
					ui.Text([]string{"Upright", "Pairs", "Truncate"}[i]).Style(sty.TextColor(app.note()), sty.FontSize(12))
					verticaltext.New(title, verticaltext.MaxGlyphs(6), verticaltext.GlyphGap(2), opt)
				})
			}
			app.button(c, "Rename", button.SM, button.OnClick(func() {
				if title.Peek() == "西湖 2026" {
					title.Set("Café👩🏽‍💻行")
				} else {
					title.Set("西湖 2026")
				}
			}))
		})
	})
}

var mountains = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 156 64" width="156" height="64">
<circle cx="111" cy="16" r="9" fill="#D39672"/>
<path fill="#99B3BC" d="M2 53L23 37L32 40L66 9L96 39L113 29L154 53Z"/>
<path fill="#587C81" d="M2 53L38 26L66 49L86 33L100 39L130 22L154 53Z"/>
<path fill="#335258" d="M2 53L25 43L43 48L65 35L105 53Z"/>
<path stroke="currentColor" stroke-linecap="round" d="M21 57H126M58 61H104"/>
</svg>`))

func (app *demo) illustratedEmpty() {
	empty.New("No photos in this album", app.emptyFace(), empty.Framed(false), empty.Small(true),
		empty.Illustration(func() { ui.Image(mountains).Style(sty.Width(156), sty.Height(64)) }),
		empty.TitleStyle(sty.FontSize(17), sty.LetterSpacing(.6)),
		empty.Description("Choose photos to begin your collection."),
		empty.DescriptionStyle(sty.FontSize(13), sty.LineHeight(1.5)))
}

func (app *demo) favoriteExamples() {
	ui.Row().Style(sty.Gap(12), sty.Wrap(true)).Children(func() {
		for i, mode := range []photocard.Feedback{photocard.Stamp, photocard.Pop, photocard.Pulse, photocard.None} {
			name := []string{"Stamp", "Pop", "Pulse", "None"}[i]
			favorite := ui.NewSignal(false)
			photocard.New(app.photoCards.items[i].bmp, app.photoCardFace(), photocard.Surface(theme.SurfaceFlat),
				photocard.Title(name), photocard.Interactive(false), photocard.Favorite(favorite),
				photocard.FavoriteLabels("Favorite "+name, "Unfavorite "+name),
				photocard.FavoriteFeedback(mode), photocard.OnFavorite(favorite.Set)).Style(sty.Width(144))
		}
	})
}

func (app *demo) seasonalTimeline() {
	inks := []sty.Color{sty.RGB(145, 182, 154), sty.RGB(131, 183, 196), sty.RGB(197, 166, 108), sty.RGB(184, 201, 216)}
	names := []string{"Spring", "Summer", "Autumn", "Winter"}
	ticks := make([]timebar.Tick, 365)
	seasons := make(map[string]int, len(ticks))
	labels := make(map[string]string, len(ticks))
	for i := range ticks {
		date := time.Date(2026, time.March, i+1, 0, 0, 0, 0, time.UTC)
		id := fmt.Sprint(i)
		season := (int(date.Month()) + 9) % 12 / 3
		seasons[id] = season
		ticks[i] = timebar.Tick{ID: id, Label: names[season] + " · " + date.Format("Jan 2")}
		labels[id] = ticks[i].Label
		if date.Day() == 1 {
			ticks[i].Level = timebar.TickMonth
		}
	}
	active := ui.NewSignal("0")
	preview := ui.NewSignal("")
	ui.Column().Style(sty.Width(sty.Fill), sty.Gap(36)).Children(func() {
		ui.Text(func() string {
			id := active.Get()
			if p := preview.Get(); p != "" {
				id = p
			}
			return labels[id]
		}).Style(sty.FontSize(14))
		timebar.NewDiscrete(ticks, active, timebar.Bottom, timebar.Skin(app.themeSkin),
			timebar.Label("Seasonal timeline"), timebar.TickStyle{Length: 7, MonthLength: 12, ActiveLength: 17, Width: 2},
			timebar.TickAppearance(func(v timebar.TickContext) timebar.TickOverride {
				s := seasons[v.Tick.ID]
				return timebar.TickOverride{Color: inks[s], Marker: v.MonthMark, Description: names[s]}
			}), timebar.Preview{TextStyle: []sty.Attr{sty.FontWeight(600)}},
			timebar.OnSeekID(active.Set), timebar.OnDrag(func(ev timebar.DragEvent) {
				switch ev.Phase {
				case timebar.DragStart, timebar.DragUpdate:
					preview.Set(ev.ID)
				case timebar.DragEnd:
					active.Set(ev.ID)
					preview.Set("")
				case timebar.DragCancel:
					preview.Set("")
				}
			}))
	})
}
