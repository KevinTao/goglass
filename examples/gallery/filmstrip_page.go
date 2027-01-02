package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

type filmstripFrame struct {
	camera string
	exif   string
	badge  string
	bmp    *ui.Bitmap
	tone   sty.Color
}

func makeFilmstripSample(r0, g0, b0, r1, g1, b1 uint8, brightGround bool) (*ui.Bitmap, sty.Color) {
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
			if !brightGround && y > h*62/100 {
				r = uint8(float64(r) * 0.45)
				g = uint8(float64(g) * 0.45)
				b = uint8(float64(b) * 0.50)
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img), filmstrip.AverageColor(img)
}

func jpegTone(data []byte, fallback sty.Color) sty.Color {
	if img, err := jpeg.Decode(bytes.NewReader(data)); err == nil {
		if c := filmstrip.AverageColor(img); c.A > 0 {
			return c
		}
	}
	return fallback
}

type filmstripDemo struct {
	active     *ui.Signal[int]
	size       *ui.Signal[filmstrip.Size]
	curved     *ui.Signal[bool]
	frameless  *ui.Signal[bool]
	clearGlass *ui.Signal[bool]
	autoHide   *ui.Signal[bool]
	scrubLens  *ui.Signal[bool]
	total      int
	palette    []filmstripFrame
}

func newFilmstripDemo(lightPhoto, darkPhoto *ui.Bitmap) filmstripDemo {
	duskBmp, duskTone := makeFilmstripSample(18, 36, 68, 224, 118, 82, false)
	snowBmp, snowTone := makeFilmstripSample(216, 228, 242, 246, 248, 252, true)
	fjordBmp, fjordTone := makeFilmstripSample(16, 52, 62, 130, 198, 186, false)
	duneBmp, duneTone := makeFilmstripSample(238, 212, 174, 248, 232, 206, true)
	saltBmp, saltTone := makeFilmstripSample(196, 214, 228, 238, 240, 236, true)
	astroBmp, astroTone := makeFilmstripSample(10, 18, 42, 62, 92, 148, false)
	return filmstripDemo{
		active:     ui.NewSignal(0),
		size:       ui.NewSignal(filmstrip.MD),
		curved:     ui.NewSignal(true),
		frameless:  ui.NewSignal(true),
		clearGlass: ui.NewSignal(true),
		autoHide:   ui.NewSignal(false),
		scrubLens:  ui.NewSignal(true),
		total:      2400,
		palette: []filmstripFrame{
			{camera: "Sony A7R V", exif: "35mm · f/5.6 · 1/640s · ISO 100", badge: "RAW", bmp: darkPhoto, tone: jpegTone(backdropDarkJPEG, sty.RGB(28, 34, 46))},
			{camera: "Sony A7R V", exif: "24mm · f/8.0 · 1/400s · ISO 100", badge: "RAW", bmp: lightPhoto, tone: jpegTone(backdropLightJPEG, sty.RGB(220, 202, 180))},
			{camera: "Leica Q3", exif: "28mm · f/2.0 · 1/1250s · ISO 100", badge: "DNG", bmp: duskBmp, tone: duskTone},
			{camera: "Hasselblad X2D", exif: "55mm · f/4.0 · 1/500s · ISO 64", badge: "3FR", bmp: snowBmp, tone: snowTone},
			{camera: "Sony A7R V", exif: "70mm · f/2.8 · 1/800s · ISO 200", badge: "RAW", bmp: fjordBmp, tone: fjordTone},
			{camera: "Fujifilm GFX 100 II", exif: "45mm · f/5.6 · 1/320s · ISO 80", badge: "RAF", bmp: duneBmp, tone: duneTone},
			{camera: "Leica SL3", exif: "50mm · f/1.4 · 1/2000s · ISO 100", badge: "DNG", bmp: saltBmp, tone: saltTone},
			{camera: "Sony A7R V", exif: "14mm · f/1.8 · 15s · ISO 1600", badge: "ASTRO", bmp: astroBmp, tone: astroTone},
		},
	}
}

func (d filmstripDemo) frameAt(i int) filmstripFrame {
	if len(d.palette) == 0 {
		return filmstripFrame{}
	}
	return d.palette[i%len(d.palette)]
}

func (app *demo) filmstripPage(c *ui.Context) {
	fs := app.filmstrip

	section(c, app.note(), "2,400 photos",
		"ChapterStart marks each group of four. ItemOverlay adds a gold dot to picks.", func() {
			app.card(c, card.Content(func() {
				ui.Column().Style(sty.Gap(14)).Children(func() {
					// Control bar
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(16), sty.Wrap(true)).Children(func() {
						switchItem := func(sig *ui.Signal[bool], title, desc string) {
							ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
								toggle.New(sig, append(app.switchOptions(), toggle.SM, toggle.Label(title))...)
								ui.Column().Style(sty.Gap(1)).Children(func() {
									ui.Text(title).Style(sty.FontSize(12.5), sty.FontWeight(500), sty.SingleLine(true))
									ui.Text(desc).Style(sty.FontSize(10.5), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
								})
							})
						}
						switchItem(fs.curved, "Curved Wheel", "底部轮盘弧形贴边")
						switchItem(fs.frameless, "Frameless", "去底框，仅左右箭头玻璃化")
						switchItem(fs.clearGlass, "Clear Glass", "清透折射 / 关闭切磨砂")
						switchItem(fs.scrubLens, "Scrub Lens", "拖拽缩略图抬升透镜")
						switchItem(fs.autoHide, "Auto-recede", "指针移出自动淡化退让")
						ui.Spacer()
						for _, sz := range filmstrip.Sizes {
							sz := sz
							label := "SM"
							if sz == filmstrip.MD {
								label = "MD"
							} else if sz == filmstrip.LG {
								label = "LG"
							}
							variant := button.Outline
							btn := button.New(label, variant, button.SM)
							btn.OnClick(func() { fs.size.Set(sz) })
						}
					})

					// Full-bleed lightbox preview canvas with floating glass filmstrip docked at bottom
					canvas := ui.Box().Style(
						sty.Width(sty.Fill),
						sty.Height(420),
						sty.Radius(16),
						sty.Overflow(sty.Clip),
					)
					ui.Effect(func() {
						fs.active.Get()
						canvas.Repaint()
					})
					canvas.Draw(func(p *ui.Painter, r ui.Rect) {
						fr := fs.frameAt(fs.active.Peek())
						if fr.bmp != nil {
							p.Image(fr.bmp, r, ui.Cover)
						}
					})

					canvas.Children(func() {
						ui.Column().Style(
							sty.Width(sty.Fill),
							sty.Height(sty.Fill),
							sty.Justify(sty.End),
							sty.Align(sty.Center),
							sty.Dynamic(func() sty.Attr {
								if fs.curved.Get() {
									return sty.Padding(0)
								}
								return sty.Padding(16, 24, 14, 24)
							}),
						).Children(func() {
							ui.DynamicOn(fs.size.Get, func(sz filmstrip.Size) {
								filmstrip.New(
									fs.active,
									fs.total,
									func(i int) filmstrip.Item {
										fr := fs.frameAt(i)
										return filmstrip.Item{
											Image: fr.bmp,
											Badge: fr.badge,
											Label: fmt.Sprintf("Photo %d", i+1),
											Tone:  fr.tone,
										}
									},
									filmstrip.Skin(app.themeSkin),
									filmstrip.Name("Lightbox photos"),
									filmstrip.Surface(theme.SurfaceGlass),
									sz,
									filmstrip.Curved(fs.curved),
									filmstrip.Frameless(fs.frameless),
									filmstrip.ClearGlass(fs.clearGlass),
									filmstrip.ScrubLens(fs.scrubLens),
									filmstrip.AutoHide(fs.autoHide),
									filmstrip.ChapterStart(func(i int) bool { return i%4 == 0 }),
									filmstrip.ItemOverlay(func(p *ui.Painter, r ui.Rect, i int) {
										if i%3 == 1 {
											dot := ui.Rect{X: r.X + r.W - 13, Y: r.Y + 5, W: 8, H: 8}
											p.Fill(dot, sty.RGB(255, 207, 88), 4)
											p.Border(dot, sty.RGB(50, 30, 12).Alpha(.65), 1, 4)
										}
									}),
									filmstrip.Header(func() {
										isLight := func() bool {
											c := fs.frameAt(fs.active.Get()).tone
											return (0.299*float32(c.R)+0.587*float32(c.G)+0.114*float32(c.B))/255 > 0.58
										}
										ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
											ui.Text(func() string {
												return fs.frameAt(fs.active.Get()).camera
											}).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(func() sty.Color {
												if isLight() {
													return sty.RGB(18, 22, 28)
												}
												return sty.RGB(248, 250, 255)
											}))
											ui.Text("|").Style(sty.FontSize(11), sty.TextColor(func() sty.Color {
												if isLight() {
													return sty.RGB(0, 0, 0).Alpha(0.28)
												}
												return sty.RGB(255, 255, 255).Alpha(0.32)
											}))
											ui.Text(func() string {
												return fs.frameAt(fs.active.Get()).exif
											}).Style(sty.FontSize(11.5), sty.TextColor(func() sty.Color {
												if isLight() {
													return sty.RGB(24, 30, 38).Alpha(0.82)
												}
												return sty.RGB(240, 244, 252).Alpha(0.82)
											}))
										})
									}),
									filmstrip.Footer(func() {
										isLight := func() bool {
											c := fs.frameAt(fs.active.Get()).tone
											return (0.299*float32(c.R)+0.587*float32(c.G)+0.114*float32(c.B))/255 > 0.58
										}
										badge.New(func() string {
											return fmt.Sprintf("当前范围 %d / %d", fs.active.Get()+1, fs.total)
										}, badge.Outline, badge.SM)
										ui.Text("← → 切换照片   拖拽速览透镜   滚轮横滑").Style(
											sty.FontSize(11),
											sty.TextColor(func() sty.Color {
												if isLight() {
													return sty.RGB(24, 30, 38).Alpha(0.76)
												}
												return sty.RGB(240, 244, 252).Alpha(0.76)
											}),
										)
									}),
								).Style(
									sty.Width(sty.Fill),
									sty.Dynamic(func() sty.Attr {
										if fs.curved.Get() {
											return sty.MaxWidth(10000)
										}
										return sty.MaxWidth(760)
									}),
								)
							})
						})
					})
				})
			}))
		})

	section(c, app.note(), "Animated Arrow Icons (icon.Spec)",
		"Hover the previous/next buttons to trigger SF Symbol bounce animations via ArrowIconSpecs.", func() {
			miniActive := ui.NewSignal(4)
			filmstrip.New(miniActive, 12, func(i int) filmstrip.Item {
				f := fs.frameAt(i)
				return filmstrip.Item{Image: f.bmp, Badge: f.badge, Label: fmt.Sprintf("Photo %d", i+1)}
			},
				filmstrip.SM,
				filmstrip.Skin(app.themeSkin),
				filmstrip.ArrowIconSpecs(
					icon.SF("chevron.left").With(icon.Animate(icon.EffectBounce), icon.OnHover(true)),
					icon.SF("chevron.right").With(icon.Animate(icon.EffectBounce), icon.OnHover(true)),
				),
			).Style(sty.Width(sty.Fill), sty.MaxWidth(560))
		})
}
