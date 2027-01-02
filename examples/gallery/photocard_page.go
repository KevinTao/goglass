package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/icon"
)

type photoCardSample struct {
	id       string
	section  string
	title    string
	subtitle string
	badge    string
	meta     string
	selected *ui.Signal[bool]
	favorite *ui.Signal[bool]
	bmp      *ui.Bitmap
}

type photoCardDemo struct {
	items    []photoCardSample
	fit      *ui.Signal[ui.Fit]
	lighting *ui.Signal[bool]
}

func newPhotoCardDemo(lightPhoto, darkPhoto *ui.Bitmap) photoCardDemo {
	return photoCardDemo{
		fit:      ui.NewSignal(ui.Cover),
		lighting: ui.NewSignal(true),
		items: []photoCardSample{
			{
				id:       "pc-1",
				title:    "DSC04821.ARW",
				subtitle: "4000 × 6000 · f/1.8 · 1/250s",
				badge:    "RAW",
				meta:     "24 MP",
				selected: ui.NewSignal(true),
				favorite: ui.NewSignal(true),
				bmp:      darkPhoto,
			},
			{
				id:       "pc-2",
				title:    "Mojave_Dunes.HEIC",
				subtitle: "4032 × 3024 · ISO 64",
				badge:    "HEIC",
				meta:     "HDR",
				selected: ui.NewSignal(false),
				favorite: ui.NewSignal(false),
				bmp:      lightPhoto,
			},
			{
				id:       "pc-3",
				title:    "Kyoto_Dusk_09.DNG",
				subtitle: "5472 × 3648 · 35mm",
				badge:    "RAW",
				meta:     "0:18",
				selected: ui.NewSignal(false),
				favorite: ui.NewSignal(true),
				bmp:      makeSamplePhoto(18, 36, 68, 224, 118, 82),
			},
			{
				id:       "pc-4",
				title:    "Nordic_Fjord.JPG",
				subtitle: "6000 × 4000 · f/5.6",
				badge:    "LIVE",
				meta:     "4K",
				selected: ui.NewSignal(true),
				favorite: ui.NewSignal(false),
				bmp:      makeSamplePhoto(16, 52, 62, 130, 198, 186),
			},
		},
	}
}

func makeSamplePhoto(r0, g0, b0, r1, g1, b1 uint8) *ui.Bitmap {
	const w, h = 240, 180
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		ty := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			tx := float64(x) / float64(w-1)
			t := 0.65*ty + 0.35*tx
			r := uint8(float64(r0)*(1-t) + float64(r1)*t)
			g := uint8(float64(g0)*(1-t) + float64(g1)*t)
			b := uint8(float64(b0)*(1-t) + float64(b1)*t)
			// Add a subtle darkroom horizon band for visual sharpness inspection.
			if y > h*62/100 {
				r = uint8(float64(r) * 0.45)
				g = uint8(float64(g) * 0.45)
				b = uint8(float64(b) * 0.50)
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

func newListboxPhotoSamples(lightPhoto, darkPhoto *ui.Bitmap) []photoCardSample {
	items := []photoCardSample{
		// Group 1: Tokyo Dusk
		{
			id:       "lb-pc-1",
			section:  "2026-12-18 · Tokyo Dusk",
			title:    "DSC04821.ARW",
			subtitle: "4000 × 6000 · f/1.8 · 1/250s",
			badge:    "RAW",
			meta:     "24 MP",
			favorite: ui.NewSignal(true),
			bmp:      darkPhoto,
		},
		{
			id:       "lb-pc-2",
			section:  "2026-12-18 · Tokyo Dusk",
			title:    "Mojave_Dunes.HEIC",
			subtitle: "4032 × 3024 · ISO 64",
			badge:    "HEIC",
			meta:     "HDR",
			bmp:      lightPhoto,
		},
		{
			id:       "lb-pc-3",
			section:  "2026-12-18 · Tokyo Dusk",
			title:    "Shibuya_Rain_04.DNG",
			subtitle: "5472 × 3648 · 35mm · f/1.4",
			badge:    "RAW",
			meta:     "0:18",
			favorite: ui.NewSignal(true),
			bmp:      makeSamplePhoto(18, 36, 68, 224, 118, 82),
		},
		{
			id:       "lb-pc-4",
			section:  "2026-12-18 · Tokyo Dusk",
			title:    "Ginza_Neon_11.JPG",
			subtitle: "6000 × 4000 · 50mm · ISO 800",
			badge:    "LIVE",
			meta:     "4K",
			bmp:      makeSamplePhoto(32, 22, 64, 214, 96, 152),
		},
		// Group 2: Mojave Expedition
		{
			id:       "lb-pc-5",
			section:  "2026-12-12 · Mojave Expedition",
			title:    "Red_Rock_Ridge.ARW",
			subtitle: "6000 × 4000 · 24mm · f/8",
			badge:    "RAW",
			meta:     "24 MP",
			favorite: ui.NewSignal(true),
			bmp:      makeSamplePhoto(84, 34, 24, 236, 156, 86),
		},
		{
			id:       "lb-pc-6",
			section:  "2026-12-12 · Mojave Expedition",
			title:    "Joshua_Sunset.HEIC",
			subtitle: "4032 × 3024 · ISO 100",
			badge:    "HEIC",
			meta:     "HDR",
			bmp:      makeSamplePhoto(56, 28, 52, 242, 134, 92),
		},
		{
			id:       "lb-pc-7",
			section:  "2026-12-12 · Mojave Expedition",
			title:    "Salt_Flats_07.DNG",
			subtitle: "5472 × 3648 · 85mm · f/2.8",
			badge:    "RAW",
			meta:     "20 MP",
			bmp:      makeSamplePhoto(38, 64, 92, 218, 198, 172),
		},
		{
			id:       "lb-pc-8",
			section:  "2026-12-12 · Mojave Expedition",
			title:    "Desert_Stars.ARW",
			subtitle: "6000 × 4000 · 14mm · 15s",
			badge:    "RAW",
			meta:     "ASTRO",
			favorite: ui.NewSignal(true),
			bmp:      makeSamplePhoto(10, 18, 42, 62, 92, 148),
		},
		// Group 3: Nordic Fjords
		{
			id:       "lb-pc-9",
			section:  "2026-11-28 · Nordic Fjords",
			title:    "Nordic_Fjord.JPG",
			subtitle: "6000 × 4000 · f/5.6",
			badge:    "LIVE",
			meta:     "4K",
			bmp:      makeSamplePhoto(16, 52, 62, 130, 198, 186),
		},
		{
			id:       "lb-pc-10",
			section:  "2026-11-28 · Nordic Fjords",
			title:    "Lofoten_Mist.ARW",
			subtitle: "6000 × 4000 · 70mm · f/4",
			badge:    "RAW",
			meta:     "24 MP",
			favorite: ui.NewSignal(true),
			bmp:      makeSamplePhoto(26, 42, 58, 162, 184, 198),
		},
		{
			id:       "lb-pc-11",
			section:  "2026-11-28 · Nordic Fjords",
			title:    "Aurora_Arc_02.DNG",
			subtitle: "5472 × 3648 · 20mm · 6s",
			badge:    "RAW",
			meta:     "HDR",
			bmp:      makeSamplePhoto(12, 34, 44, 72, 212, 146),
		},
		{
			id:       "lb-pc-12",
			section:  "2026-11-28 · Nordic Fjords",
			title:    "Glacier_Bay.HEIC",
			subtitle: "4032 × 3024 · ISO 50",
			badge:    "HEIC",
			meta:     "12 MP",
			bmp:      makeSamplePhoto(24, 62, 96, 186, 224, 242),
		},
	}
	for i := range items {
		if items[i].selected == nil {
			items[i].selected = ui.NewSignal(false)
		}
		if items[i].favorite == nil {
			items[i].favorite = ui.NewSignal(false)
		}
	}
	return items
}

func (app *demo) photoCardFace() photocard.Option {
	return photocard.Skin(app.themeSkin)
}

func (app *demo) photoCardsPage(c *ui.Context) {
	selectedCount := func() string {
		n := 0
		for _, it := range app.photoCards.items {
			if it.selected.Get() {
				n++
			}
		}
		return fmt.Sprintf("%d selected", n)
	}
	favCount := func() string {
		n := 0
		for _, it := range app.photoCards.items {
			if it.favorite.Get() {
				n++
			}
		}
		return fmt.Sprintf("%d favorites", n)
	}

	section(c, app.note(), "Darkroom Micro-Glass Photo Grid",
		"12px/4px/8px concentric frame with hover pointer glow, zero photo scaling, lit-glass selection and Clear lens corner badges.", func() {
			app.card(c, card.Content(func() {
				ui.Column().Style(sty.Gap(14)).Children(func() {
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
						badge.New(selectedCount, badge.Secondary, badge.SM)
						badge.New(favCount, badge.Outline, badge.SM)
						toggle.New(app.photoCards.lighting, append(app.switchOptions(), toggle.SM, toggle.Label("Lighting"))...)
						ui.Spacer()
						fitLabel := func() string {
							if app.photoCards.fit.Get() == ui.Contain {
								return "Fit: Contain"
							}
							return "Fit: Cover"
						}
						button.New(fitLabel, button.Outline, button.SM).OnClick(func() {
							if app.photoCards.fit.Peek() == ui.Cover {
								app.photoCards.fit.Set(ui.Contain)
							} else {
								app.photoCards.fit.Set(ui.Cover)
							}
						})
						button.New("Clear selection", button.Ghost, button.SM).OnClick(func() {
							for _, item := range app.photoCards.items {
								item.selected.Set(false)
							}
						})
					})

					// Direct translucent grid layout so Liquid Glass Optics refracts the
					// gallery backdrop cleanly through the concentric card frames.
					ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(14)).Children(func() {
						ui.DynamicOn(app.photoCards.fit.Get, func(fit ui.Fit) {
							for i := range app.photoCards.items {
								it := &app.photoCards.items[i]

								photocard.New(it.bmp,
									app.photoCardFace(),
									photocard.MD,
									photocard.Fit(fit),
									photocard.Lighting(app.photoCards.lighting),
									photocard.Title(it.title),
									photocard.Subtitle(it.subtitle),
									photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
										photocard.Pill(it.badge)
									}),
									photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) {
										photocard.Pill(it.meta, photocard.PillNumeric(true))
									}),
									photocard.Selected(it.selected),
									photocard.OnSelect(func(v bool) { it.selected.Set(v) }),
									photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
										photocard.IconButton(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)),
											photocard.IconButtonLabel("Favorite "+it.title),
											photocard.IconButtonActive(it.favorite),
											photocard.IconButtonTint(sty.Oklch(0.68, 0.21, 18)),
											photocard.IconButtonOnClick(func() { it.favorite.Set(!it.favorite.Peek()) }),
										)
									}, photocard.LayerVisibility(photocard.OnHoverOrSelected), photocard.LayerInteractive(true)),
								).Style(sty.Width(210))
							}
						})
					})
				})
			}))
		})

	section(c, app.note(), "Edge Lighting (internal/light)",
		"Composable perimeter lighting effects: adaptive Specular Fresnel rim, Pointer edge reveal, Glow, Sweep, and Iridescent.", func() {
			app.card(c, card.Content(func() {
				ui.Row().Style(sty.Wrap(true), sty.Align(sty.Start), sty.Gap(16)).Children(func() {
					effects := []struct {
						title  string
						sub    string
						effect photocard.LightEffect
						badge  string
					}{
						{"Specular Rim", "Fresnel + AdaptiveRim", photocard.LightSpecular, "SPECULAR"},
						{"Pointer Edge", "Tracks cursor on rim", photocard.LightPointer, "POINTER"},
						{"Luminous Glow", "Selected halo bloom", photocard.LightGlow, "GLOW"},
						{"Sweep Beam", "Animated perimeter light", photocard.LightSweep, "SWEEP"},
						{"Iridescent", "Chromatic Kage rim", photocard.LightIridescent, "IRIDESCENT"},
					}
					for _, ef := range effects {
						photocard.New(app.photo, photocard.DarkImage(app.activePhoto(true)),
							app.photoCardFace(),
							photocard.SM,
							photocard.Title(ef.title),
							photocard.Subtitle(ef.sub),
							photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill(ef.badge) }),
							photocard.Lighting(app.photoCards.lighting),
							photocard.Light(ef.effect),
							photocard.Interactive(true),
						).Style(sty.Width(176))
					}
				})
			}))
		})

	section(c, app.note(), "Sizes, Bare Frame & Placeholder",
		"SM / MD / LG concentric presets, caption-less bare frame, and nil-image placeholder.", func() {
			app.card(c, card.Content(func() {
				ui.Row().Style(sty.Wrap(true), sty.Align(sty.Start), sty.Gap(16)).Children(func() {
					photocard.New(app.photo, photocard.DarkImage(app.activePhoto(true)),
						app.photoCardFace(),
						photocard.SM,
						photocard.Title("Compact (SM)"),
						photocard.Subtitle("10px / 3px / 7px"),
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("JPG") }),
						photocard.Interactive(true),
					).Style(sty.Width(164))

					photocard.New(app.photo, photocard.DarkImage(app.activePhoto(true)),
						app.photoCardFace(),
						photocard.MD,
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("RAW") }),
						photocard.Selected(true),
						photocard.Interactive(true),
					).Style(sty.Width(190))

					photocard.New(app.photo, photocard.DarkImage(app.activePhoto(true)),
						app.photoCardFace(),
						photocard.LG,
						photocard.Title("Spacious (LG)"),
						photocard.Subtitle("14px / 5px / 9px"),
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("PRO") }),
						photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) { photocard.Pill("61 MP", photocard.PillNumeric(true)) }),
						photocard.Interactive(true),
					).Style(sty.Width(230))

					photocard.New(nil,
						app.photoCardFace(),
						photocard.MD,
						photocard.Title("Importing_014.DNG"),
						photocard.Subtitle("Waiting for thumbnail…"),
					).Style(sty.Width(190))

					customOpt := photocard.DefaultOptics()
					customOpt.Bezel = 12
					customOpt.Dispersion = 0.08
					photocard.New(app.photo, photocard.DarkImage(app.activePhoto(true)),
						app.photoCardFace(),
						photocard.Radius(16),
						photocard.FramePadding(6),
						photocard.Optics(customOpt),
						photocard.Selected(true),
						photocard.Lighting(app.photoCards.lighting),
						photocard.Layer(photocard.AnchorTopLeft, func(*photocard.State) {
							badge.New("#01", badge.SM, badge.Primary)
						}),
						photocard.Layer(photocard.AnchorTopRight, func(*photocard.State) {
							badge.New("5★", badge.SM, badge.Warning)
						}),
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
							badge.New("CUSTOM", badge.SM, badge.Outline)
						}),
						photocard.Bottom(func(s *photocard.State) {
							ui.Column().Style(sty.Width(sty.Fill), sty.Padding(7, 6, 5, 6), sty.Gap(4)).Children(func() {
								ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
									ui.Text("Custom Bottom Area").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.SingleLine(true))
									badge.New("f/1.4", badge.SM, badge.Secondary)
								})
								ui.Text("ISO 100 · 50mm · Full custom layout").Style(sty.FontSize(10.5), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
							})
						}),
					).Style(sty.Width(210))
				})
			}))
		})

	section(c, app.note(), "Composable Skeleton & Custom Overlays",
		"Compose Frame, Viewport, Scrim, OverlaySlot, Pill, IconButton, and Info freely—or stack state-linked Layer overlays and custom Media.", func() {
			app.card(c, card.Content(func() {
				actionLog := ui.NewSignal("Hover or click an overlay action")
				ui.Column().Style(sty.Gap(12)).Children(func() {
					ui.Row().Style(sty.Wrap(true), sty.Align(sty.Start), sty.Gap(16)).Children(func() {
						// 1. Free-form Frame + Viewport + Scrim + Info overlaid on photo.
						photocard.Frame(
							app.photoCardFace(),
							photocard.MD,
							photocard.Name("Overlaid Caption Card"),
							photocard.OnClick(func() { actionLog.Set("Opened Kyoto Twilight") }),
						).Style(sty.Width(210)).Children(func() {
							photocard.Viewport(app.photoCards.items[2].bmp).Children(func() {
								photocard.Scrim(photocard.ScrimEdge(photocard.ScrimBottom), photocard.ScrimHeight(0.58))
								photocard.OverlaySlot(photocard.AnchorTopLeft, func(s *photocard.State) {
									photocard.Pill("EDITORIAL")
								})
								photocard.OverlaySlot(photocard.AnchorBottomCenter, func(s *photocard.State) {
									photocard.Info(
										photocard.InfoTitle("Kyoto Twilight"),
										photocard.InfoSubtitle("35mm · f/1.4 · Overlaid"),
										photocard.InfoOnMedia(true),
									)
								}, photocard.LayerInsetXY(6, 4))
							})
						})

						// 2. Repeatable state-linked Layer overlays with hover-revealed controls.
						pinned := ui.NewSignal(false)
						photocard.New(app.photoCards.items[0].bmp,
							app.photoCardFace(),
							photocard.MD,
							photocard.Title("Hover-Linked Layers"),
							photocard.Subtitle("Scrim + quick actions on hover"),
							photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("RAW") }),
							photocard.OnClick(func() { actionLog.Set("Opened Hover-Linked card") }),
							photocard.Layer(photocard.AnchorFill, func(s *photocard.State) {
								photocard.Scrim(photocard.ScrimEdge(photocard.ScrimFull), photocard.ScrimOpacity(0.28), photocard.ScrimVisibility(photocard.OnHover))
							}),
							photocard.Layer(photocard.AnchorCenter, func(s *photocard.State) {
								photocard.IconButton(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)),
									photocard.IconButtonLabel("Pin photo"),
									photocard.IconButtonActive(pinned),
									photocard.IconButtonOnClick(func() {
										next := !pinned.Peek()
										pinned.Set(next)
										if next {
											actionLog.Set("Pinned photo")
										} else {
											actionLog.Set("Unpinned photo")
										}
									}),
								)
								photocard.Pill(func() string {
									if pinned.Get() {
										return "PINNED"
									}
									return "QUICK PIN"
								})
							}, photocard.LayerVisibility(photocard.OnHover), photocard.LayerInteractive(true)),
						).Style(sty.Width(210))

						// 3. Custom Media viewport (2x2 color palette / collage) with numeric Pill.
						photocard.New(nil,
							app.photoCardFace(),
							photocard.MD,
							photocard.Title("Custom Media Collage"),
							photocard.Subtitle("4 clips · Custom Viewport"),
							photocard.Media(func(s *photocard.State) {
								colors := []sty.Color{
									sty.RGB(44, 72, 108),
									sty.RGB(186, 108, 78),
									sty.RGB(42, 98, 92),
									sty.RGB(94, 74, 124),
								}
								ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Gap(2)).Children(func() {
									for row := 0; row < 2; row++ {
										ui.Row().Style(sty.Width(sty.Fill), sty.Grow(1), sty.Gap(2)).Children(func() {
											for col := 0; col < 2; col++ {
												ui.Box().Style(sty.Grow(1), sty.Height(sty.Fill), sty.Background(colors[row*2+col]))
											}
										})
									}
								})
							}),
							photocard.Layer(photocard.AnchorTopLeft, func(s *photocard.State) {
								photocard.Pill("COLLAGE")
							}),
							photocard.Layer(photocard.AnchorBottomRight, func(s *photocard.State) {
								photocard.Pill("02:14", photocard.PillNumeric(true))
							}),
							photocard.Interactive(true),
						).Style(sty.Width(210))
					})
					ui.Text(actionLog).Style(sty.FontSize(12), sty.TextColor(app.note()))
				})
			}))
		})
}
