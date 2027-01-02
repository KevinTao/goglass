package main

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sfsymbol"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/components/verticaltext"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

type etchingPreset struct {
	mask          func() *ui.Bitmap
	tint          sty.Color
	name          string
	subtitle      string
	placement     liquid.EtchingPlacement
	mode          liquid.EtchingMode
	opacity       float64
	depth         float64
	refraction    float64
	specular      float64
	roughness     float64
	fade          float64
	scale         float64
	bleed         float64
	followLight   bool
	pointerReveal float64
}

func (p etchingPreset) etching() *liquid.Etching {
	return &liquid.Etching{
		Mask: p.mask(), Color: p.tint, Mode: p.mode, Placement: p.placement,
		Opacity: float32(p.opacity), Depth: float32(p.depth), Roughness: float32(p.roughness),
		Refraction: float32(p.refraction), Specular: float32(p.specular),
		Scale: float32(p.scale), Bleed: float32(p.bleed), Fade: float32(p.fade),
		FollowLight: p.followLight, PointerReveal: float32(p.pointerReveal),
	}
}

var etchingPresets = [...]etchingPreset{
	{
		name:          "远山",
		mask:          landscapeMask(mountainInk),
		subtitle:      "01 · 松壑云海",
		placement:     liquid.EtchingBottom,
		mode:          liquid.EtchingEtched,
		opacity:       0.16,
		depth:         0.55,
		refraction:    1.2,
		specular:      0.5,
		roughness:     0.65,
		fade:          0.34,
		scale:         1,
		bleed:         0,
		followLight:   true,
		pointerReveal: 0.0,
	},
	{
		name:          "简山",
		mask:          landscapeMask(jianshanInk),
		tint:          sty.LightDark(sty.RGB(22, 76, 106), sty.RGB(163, 215, 237)),
		subtitle:      "02 · 烟岚归舟",
		placement:     liquid.EtchingBottom,
		mode:          liquid.EtchingEtched,
		opacity:       0.20,
		depth:         0.45,
		refraction:    0.8,
		specular:      0.45,
		roughness:     0.80,
		fade:          0.12,
		scale:         1.0,
		bleed:         0,
		followLight:   true,
		pointerReveal: 0.0,
	},
	{
		name:          "篆刻",
		mask:          sync.OnceValue(func() *ui.Bitmap { return makeSealMask(240, 240) }),
		subtitle:      "03 · 「圖卷」石印",
		placement:     liquid.EtchingTopRight,
		mode:          liquid.EtchingEmbossed,
		opacity:       0.14,
		depth:         0.60,
		refraction:    1.2,
		specular:      0.60,
		roughness:     0.5,
		fade:          0,
		scale:         0.58,
		bleed:         -10,
		followLight:   true,
		pointerReveal: 0.0,
	},
	{
		name:          "冰裂",
		mask:          sync.OnceValue(func() *ui.Bitmap { return makeIceCrackleMask(480, 340) }),
		subtitle:      "04 · 青瓷开片",
		placement:     liquid.EtchingEdges,
		mode:          liquid.EtchingEtched,
		opacity:       0.1,
		depth:         0.85,
		refraction:    1.6,
		specular:      0.75,
		roughness:     0.2,
		fade:          0.28,
		scale:         1.0,
		bleed:         0,
		followLight:   true,
		pointerReveal: 0.0,
	},
	{
		name:          "水纹",
		mask:          sync.OnceValue(func() *ui.Bitmap { return makeWaterRippleMask(640, 480) }),
		subtitle:      "05 · 雨落平湖",
		placement:     liquid.EtchingFill,
		mode:          liquid.EtchingEtched,
		opacity:       0.13,
		depth:         1.0,
		refraction:    1.8,
		specular:      0.85,
		roughness:     0.15,
		fade:          0,
		scale:         1.0,
		bleed:         0,
		followLight:   true,
		pointerReveal: 0.45,
	},
	{
		name:          "宣纸",
		mask:          sync.OnceValue(func() *ui.Bitmap { return makeXuanFiberMask(640, 480) }),
		subtitle:      "06 · 皮纸纤维",
		placement:     liquid.EtchingFill,
		mode:          liquid.EtchingWatermark,
		opacity:       0.14,
		depth:         0.55,
		refraction:    0.8,
		specular:      0.55,
		roughness:     0.40,
		fade:          0.0,
		scale:         1.0,
		bleed:         0,
		followLight:   false,
		pointerReveal: 0.0,
	},
}

var (
	etchingPatternLabels = func() []segmented.Item {
		names := make([]string, len(etchingPresets))
		for i, preset := range etchingPresets {
			names[i] = preset.name
		}
		return segmented.Labels(names...)
	}()
	etchingModeLabels = segmented.Labels("暗纹", "阴刻", "阳刻")
)

type etchingState struct {
	pattern       *ui.Signal[int]
	mode          *ui.Signal[int]
	opacity       *ui.Signal[float64]
	depth         *ui.Signal[float64]
	refraction    *ui.Signal[float64]
	specular      *ui.Signal[float64]
	roughness     *ui.Signal[float64]
	lightAngle    *ui.Signal[float64]
	pointerReveal *ui.Signal[float64]
	followLight   *ui.Signal[bool]
	clearGlass    *ui.Signal[bool]
}

func newEtchingState() etchingState {
	p := etchingPresets[0]
	return etchingState{
		pattern:       ui.NewSignal(0),
		mode:          ui.NewSignal(int(p.mode)),
		opacity:       ui.NewSignal(p.opacity),
		depth:         ui.NewSignal(p.depth),
		refraction:    ui.NewSignal(p.refraction),
		specular:      ui.NewSignal(p.specular),
		roughness:     ui.NewSignal(p.roughness),
		lightAngle:    ui.NewSignal(-135.0),
		pointerReveal: ui.NewSignal(p.pointerReveal),
		followLight:   ui.NewSignal(p.followLight),
		clearGlass:    ui.NewSignal(false),
	}
}

func (s *etchingState) applyPreset(idx int) {
	if idx < 0 || idx >= len(etchingPresets) {
		idx = 0
	}
	p := etchingPresets[idx]
	s.pattern.Set(idx)
	s.mode.Set(int(p.mode))
	s.opacity.Set(p.opacity)
	s.depth.Set(p.depth)
	s.refraction.Set(p.refraction)
	s.specular.Set(p.specular)
	s.roughness.Set(p.roughness)
	s.pointerReveal.Set(p.pointerReveal)
	s.followLight.Set(p.followLight)
}

func (app *demo) etchingLens(style liquid.Style, angle float32) liquid.Material {
	return liquid.Material{
		Style: style, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft,
		Specular: true, LightAngle: angle, SoftwareLens: app.softwareLens,
	}.Enhanced()
}

// Zero requests the material default. The lab's zero tick means off.
func etchingStrength(v float64) float32 {
	if v <= 0 {
		return -1
	}
	return float32(v)
}

func (app *demo) etchingPreview() ui.Material {
	st := &app.etching
	idx := st.pattern.Get()
	preset := etchingPresets[idx]
	style := liquid.Regular
	if st.clearGlass.Get() {
		style = liquid.Clear
	}
	angle := float32(st.lightAngle.Get())
	if angle == 0 {
		angle = 360 // Explicitly east. Zero inherits the default light.
	}
	mat := app.etchingLens(style, angle)
	etch := preset.etching()
	etch.Mode = liquid.EtchingMode(st.mode.Get())
	etch.Opacity = float32(st.opacity.Get())
	etch.FollowLight = st.followLight.Get()
	etch.PointerReveal = float32(st.pointerReveal.Get())
	if etch.Mode != liquid.EtchingWatermark {
		etch.Depth = float32(st.depth.Get())
		etch.Roughness = float32(st.roughness.Get())
		etch.Refraction = etchingStrength(st.refraction.Get())
		etch.Specular = etchingStrength(st.specular.Get())
	}
	mat.Etching = etch
	if app.softwareLens && (etch.FollowLight || etch.PointerReveal > 0) {
		mat = mat.WithPointer(180, 265, .85)
	}
	return mat
}

func (app *demo) etchingLab(c *ui.Context) {
	readTheme := theme.Track(c)
	st := &app.etching

	section(c, app.note(), "「图卷」玻璃水印",
		"选择纹样和刻法，再将指针移到左侧卡片上观察光影。", func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
				card.New(
					card.LiquidWithFunc(app.etchingPreview),
					card.Feedback(app.feedbackPolicy),
					card.Small(true),
					card.Content(func() {
						ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Justify(sty.SpaceBetween), sty.Gap(10)).Children(func() {
							// Header with vermilion micro-seal 「图卷」.
							ui.Column().Style(sty.Gap(10)).Children(func() {
								ui.Row().Style(sty.Align(sty.Center), sty.Gap(9)).Children(func() {
									ui.Box().Style(sty.Width(24), sty.Height(24), sty.Radius(6),
										sty.Background(sty.RGB(184, 52, 46)),
										sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
										ui.Text("卷").Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.RGB(252, 246, 240)))
									})
									ui.Column().Style(sty.Gap(1)).Children(func() {
										ui.Text("图卷 · 打开你的照片资料库").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
										ui.Text(func() string {
											return fmt.Sprintf("%s · %s", etchingPresets[st.pattern.Get()].subtitle, liquid.EtchingMode(st.mode.Get()))
										}).Style(sty.FontSize(10.5), sty.TextColor(sty.Palette.TextMuted))
									})
								})

								// Library list rows.
								ui.Column().Style(sty.Gap(6), sty.Padding(2, 0, 0, 0)).Children(func() {
									for _, lib := range []struct{ title, meta string }{
										{"旅行与日常", "4,280 张照片 · 冰岛与川西"},
										{"家庭相册", "1,940 张照片 · 2024–2026"},
										{"摄影项目", "620 张照片 · 素墨系列"},
									} {
										ui.Row().Style(sty.Width(sty.Fill), sty.Padding(7, 11), sty.Radius(11),
											sty.Dynamic(func() sty.Attr {
												if readTheme().Dark {
													return sty.Background(sty.RGB(255, 255, 255).Alpha(0.11))
												}
												return sty.Background(sty.RGB(18, 38, 60).Alpha(0.07))
											}),
											sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
											ui.Column().Style(sty.Gap(1)).Children(func() {
												ui.Text(lib.title).Style(sty.FontSize(12.5), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
												ui.Text(lib.meta).Style(sty.FontSize(10), sty.TextColor(sty.Palette.TextMuted))
											})
											ui.Text("›").Style(sty.FontSize(15), sty.TextColor(sty.Palette.TextMuted))
										})
									}
								})
							})

							// Bottom action buttons seated cleanly above the mountain etching band.
							ui.Row().Style(sty.Gap(8), sty.Padding(0, 0, 32, 0)).Children(func() {
								app.button(c, "新建资料库", button.Secondary, button.XS)
								app.button(c, "打开其他", button.Ghost, button.XS)
							})
						})
					}),
				).Style(sty.Width(356), sty.Height(360))

				// Right: Live parameter controls (Lens Card).
				card.New(
					card.LiquidWith(app.etchingLens(liquid.Regular, 0)),
					card.Feedback(app.feedbackPolicy),
					card.Title("水印参数"),
					card.Small(true),
					card.Action(func() {
						app.button(c, "重置预设", button.Secondary, button.XS).OnClick(func() {
							st.applyPreset(st.pattern.Peek())
							st.lightAngle.Set(-135)
							st.clearGlass.Set(false)
						})
					}),
					card.Content(func() {
						ui.Column().Style(sty.Gap(12)).Children(func() {
							segmented.New(st.pattern, etchingPatternLabels, segmented.SM,
								segmented.Name("Oriental etching pattern"),
								segmented.OnSelect(func(idx int) { st.applyPreset(idx) }))
							segmented.New(st.mode, etchingModeLabels, segmented.SM,
								segmented.Name("Etching optical mode"),
								segmented.OnSelect(func(idx int) { st.mode.Set(idx) }))
							ui.Row().Style(sty.Wrap(true), sty.Gap(10)).Children(func() {
								labSlider(c, app.note(), "不透明度", st.opacity, .01, .25, .005, func() string { return fmt.Sprintf("%.1f%%", st.opacity.Get()*100) }).Style(sty.Width(118))
								labSlider(c, app.note(), "指针显现", st.pointerReveal, 0, 1, .05, func() string { return fmt.Sprintf("%.0f%%", st.pointerReveal.Get()*100) }).Style(sty.Width(118))
							})
							ui.DynamicOn(func() bool { return st.mode.Get() != int(liquid.EtchingWatermark) }, func(relief bool) {
								if !relief {
									return
								}
								ui.Row().Style(sty.Wrap(true), sty.Gap(10)).Children(func() {
									labSlider(c, app.note(), "深度", st.depth, .1, 2, .05, func() string { return fmt.Sprintf("%.2f", st.depth.Get()) }).Style(sty.Width(118))
									labSlider(c, app.note(), "折射", st.refraction, 0, 8, .2, func() string { return fmt.Sprintf("%.1f DIP", st.refraction.Get()) }).Style(sty.Width(118))
									labSlider(c, app.note(), "高光", st.specular, 0, 2, .05, func() string { return fmt.Sprintf("%.2f", st.specular.Get()) }).Style(sty.Width(118))
									labSlider(c, app.note(), "粗糙度", st.roughness, 0, 1, .05, func() string { return fmt.Sprintf("%.0f%%", st.roughness.Get()*100) }).Style(sty.Width(118))
									labSlider(c, app.note(), "光照角度", st.lightAngle, -180, 180, 5, func() string { return fmt.Sprintf("%.0f°", st.lightAngle.Get()) }).Style(sty.Width(118))
								})
							})
							ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
								for _, item := range []struct {
									name  string
									value *ui.Signal[bool]
								}{{"跟随指针", st.followLight}, {"清透玻璃", st.clearGlass}} {
									ui.Row().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
										toggle.New(item.value, toggle.Label(item.name), toggle.SM)
										ui.Text(item.name).Style(sty.FontSize(12), sty.TextColor(sty.Palette.Text))
									})
								}
							})
						})
					}),
				).Style(sty.Grow(1), sty.MinWidth(270))
			})
		})

	section(c, app.note(), "三种刻法",
		"观察同一幅山水在暗纹、阴刻和阳刻下的亮边与阴影。", func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
				for _, item := range []struct {
					title, desc string
					mode        liquid.EtchingMode
				}{
					{"Watermark 暗纹", "单次采样 · 无折射扰动", liquid.EtchingWatermark},
					{"Etched 阴刻", "凹陷微法线 · 远侧亮边", liquid.EtchingEtched},
					{"Embossed 阳刻", "凸起浮雕 · 迎光面亮边", liquid.EtchingEmbossed},
				} {
					etch := etchingPresets[0].etching()
					etch.Mode = item.mode
					etch.FollowLight = false
					card.New(
						card.LiquidWith(app.etchingLens(liquid.Regular, -135)),
						card.Etching(etch),
						card.Small(true),
						card.Title(item.title),
						card.Description(item.desc),
					).Style(sty.Width(208), sty.Height(136))
				}
			})
		})

	section(c, app.note(), "竖排文字浮雕",
		"将 VerticalText 竖排字形实时绘制到离屏 Canvas 作为 liquid.Etching 高度图，在玻璃内部形成可随光照变化的阴刻、阳刻与暗纹文字浮雕。", func() {
			phrases := []string{"江南纪行", "山海之间", "清风徐来", "西湖2026"}
			phraseIdx := ui.NewSignal(0)
			vtMode := ui.NewSignal(int(liquid.EtchingEmbossed))
			phraseLabels := segmented.Labels(phrases...)

			// Shared GPU canvas updated lazily whenever the active phrase changes.
			const maskW, maskH = 180, 420
			cv := ui.NewCanvas(maskW, maskH)
			drawnText := ""

			drawVerticalMask := func(p *ui.Painter, text string) {
				if text == drawnText {
					return
				}
				drawnText = text
				runes := []rune(text)
				cv.Draw(p, func(cp *ui.Painter) {
					if len(runes) == 0 {
						return
					}
					fontSize := float32(62)
					if len(runes) >= 6 {
						fontSize = 48
					}
					st := sty.Of(sty.FontSize(fontSize), sty.FontWeight(700))
					gap := float32(10)
					layouts := make([]*ui.TextLayout, len(runes))
					totalH := float32(0)
					for i, ch := range runes {
						l := p.ShapeText(string(ch), st, 0)
						layouts[i] = l
						totalH += l.Height
					}
					totalH += gap * float32(len(runes)-1)
					y := (float32(maskH) - totalH) / 2
					white := sty.RGB(255, 255, 255)
					for _, l := range layouts {
						x := (float32(maskW) - l.Width) / 2
						cp.Text(l, x, y, white)
						y += l.Height + gap
					}
				})
			}

			ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
				// Controls for phrase and relief mode.
				ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					segmented.New(phraseIdx, phraseLabels, segmented.SM,
						segmented.Name("Vertical text phrase"),
						segmented.OnSelect(func(idx int) { phraseIdx.Set(idx) }))
					segmented.New(vtMode, etchingModeLabels, segmented.SM,
						segmented.Name("Vertical text relief mode"),
						segmented.OnSelect(func(idx int) { vtMode.Set(idx) }))
				})

				// Three glass plaques: Embossed, Etched, and Live interactive vertical relief.
				ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
					// Hidden 1x1 painter hook to rasterize the active phrase into cv before cards sample it.
					baker := ui.Box().Style(sty.Width(1), sty.Height(1)).AccessHidden(true)
					ui.Effect(func() {
						_ = phraseIdx.Get()
						baker.Repaint()
					})
					baker.Draw(func(p *ui.Painter, _ ui.Rect) {
						drawVerticalMask(p, phrases[phraseIdx.Peek()])
					})

					for _, spec := range []struct {
						title, desc string
						mode        func() liquid.EtchingMode
						follow      bool
					}{
						{"实时竖排浮雕", "随上方词句与刻法即时重绘", func() liquid.EtchingMode { return liquid.EtchingMode(vtMode.Get()) }, true},
						{"阳刻 · Embossed", "凸起竖排字形 · 迎光面亮边", func() liquid.EtchingMode { return liquid.EtchingEmbossed }, true},
						{"阴刻 · Etched", "凹陷蚀刻字形 · 远侧折射亮边", func() liquid.EtchingMode { return liquid.EtchingEtched }, false},
					} {
						modeFn := spec.mode
						follow := spec.follow
						card.New(
							card.LiquidWithFunc(func() ui.Material {
								_ = phraseIdx.Get()
								m := app.etchingLens(liquid.Regular, -135)
								m.Etching = &liquid.Etching{
									Mask:        cv.Bitmap(),
									Mode:        modeFn(),
									Placement:   liquid.EtchingTopRight,
									Opacity:     0.22,
									Depth:       0.95,
									Refraction:  1.8,
									Specular:    0.85,
									Roughness:   0.35,
									Scale:       0.92,
									Bleed:       -10,
									FollowLight: follow,
								}
								if app.softwareLens && follow {
									m = m.WithPointer(140, 120, .85)
								}
								return m
							}),
							card.Feedback(app.feedbackPolicy),
							card.Small(true),
							card.Title(spec.title),
							card.Description(spec.desc),
							card.Content(func() {
								ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.End), sty.Justify(sty.Start)).Children(func() {
									verticaltext.New(func() string { return phrases[phraseIdx.Get()] },
										verticaltext.GlyphGap(2),
										verticaltext.MaxGlyphs(6),
										verticaltext.LatinMode(verticaltext.Pairs),
										verticaltext.TextStyle(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().MutedText })),
									)
								})
							}),
						).Style(sty.Width(216), sty.Height(210))
					}
				})
			})
		})

	section(c, app.note(), "动态图标蚀刻（PulsoIcon & SF Symbol）",
		"悬停左侧卡片或点击播放按钮，观察 PulsoIcon 微动效在玻璃内部实时折射；右侧切换 SF Symbol 体验呼吸浮雕与 Wi-Fi 逐层信号蚀刻。", func() {
			pulsoItems := []struct {
				name string
				icon *pulsoicon.Icon
			}{
				{"Bell", icons.Bell()},
				{"Heart", icons.Heart()},
				{"Sparkles", icons.Sparkles()},
				{"Send", icons.Send()},
				{"Settings", icons.Settings()},
			}
			sfItems := []struct {
				label    string
				symbol   string
				variable bool
			}{
				{"sparkles", "sparkles", false},
				{"wifi", "wifi", true},
				{"applelogo", "applelogo", false},
				{"mountain", "mountain.2.fill", false},
				{"sun.max", "sun.max.fill", false},
			}

			iconMode := ui.NewSignal(int(liquid.EtchingEtched))
			pulsoIdx := ui.NewSignal(0)
			pulsoSolid := ui.NewSignal(true)
			pulsoStep := ui.NewSignal(0)
			pulsoHovered := ui.NewSignal(false)

			sfIdx := ui.NewSignal(0)
			sfAnimate := ui.NewSignal(true)
			sfHovered := ui.NewSignal(false)
			sfPhase := ui.NewSignal(0.0)

			// PulsoIcon frame-cached playback loop (plays on hover or button trigger).
			var pulsoLoop *ui.FrameLoop
			var pulsoStart time.Time
			var pulsoPlaying bool
			startPulso := func() {
				if c.Preferences().ReduceMotion {
					pulsoStep.Set(0)
					return
				}
				pulsoStart = time.Time{}
				pulsoPlaying = true
				if pulsoLoop != nil {
					pulsoLoop.Start()
				}
			}
			pulsoLoop = ui.OnFrame(func(f ui.Frame) bool {
				if c.Preferences().ReduceMotion || !pulsoPlaying {
					pulsoPlaying = false
					if pulsoStep.Peek() != 0 {
						pulsoStep.Set(0)
					}
					return false
				}
				if pulsoStart.IsZero() {
					pulsoStart = f.Now
				}
				ic := pulsoItems[pulsoIdx.Peek()].icon
				d := ic.Duration()
				if d <= 0 {
					d = 500 * time.Millisecond
				}
				elapsed := f.Now.Sub(pulsoStart)
				if elapsed >= d {
					if pulsoHovered.Peek() {
						// Loop smoothly while the pointer remains on the card.
						pulsoStart = f.Now
						pulsoStep.Set(1)
						return true
					}
					pulsoPlaying = false
					pulsoStep.Set(0)
					return false
				}
				step := min(pulsoEtchSteps, max(1, int(math.Round(float64(elapsed)/float64(d)*float64(pulsoEtchSteps)))))
				if pulsoStep.Peek() != step {
					pulsoStep.Set(step)
				}
				return true
			})

			// SF Symbol breathing / VariableColor loop.
			var sfLoop *ui.FrameLoop
			var sfOrigin time.Time
			sfLoop = ui.OnFrame(func(f ui.Frame) bool {
				active := !c.Preferences().ReduceMotion && (sfAnimate.Peek() || sfHovered.Peek())
				if !active {
					sfOrigin = time.Time{}
					if sfPhase.Peek() != 0 {
						sfPhase.Set(0)
					}
					return false
				}
				if sfOrigin.IsZero() {
					sfOrigin = f.Now
				}
				sfPhase.Set(f.Now.Sub(sfOrigin).Seconds())
				return true
			})
			ui.Watch(func() bool {
				return !c.Preferences().ReduceMotion && (sfAnimate.Get() || sfHovered.Get())
			}, func(on, _ bool) {
				if on && sfLoop != nil {
					sfLoop.Start()
				}
			})
			// Start SF animation immediately on mount when sfAnimate is initially true
			// (ui.Watch only fires on subsequent changes).
			if sfAnimate.Peek() && !ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
				sfLoop.Start()
			}

			pulsoLabels := segmented.Labels("Bell", "Heart", "Sparkles", "Send", "Settings")
			sfLabels := segmented.Labels("sparkles", "wifi", "applelogo", "mountain", "sun.max")

			ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
				// Shared relief mode + quick toggles.
				ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					segmented.New(iconMode, etchingModeLabels, segmented.SM,
						segmented.Name("Dynamic icon etching mode"),
						segmented.OnSelect(func(idx int) { iconMode.Set(idx) }))
					app.button(c, "播放 PulsoIcon", button.SM, button.Primary, button.OnClick(startPulso))
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
						toggle.New(pulsoSolid, toggle.Label("PulsoIcon Solid"), toggle.SM)
						ui.Text("Solid 实心").Style(sty.FontSize(12), sty.TextColor(sty.Palette.Text))
					})
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
						toggle.New(sfAnimate, toggle.Label("SF Symbol 呼吸动画"), toggle.SM)
						ui.Text("SF 动效").Style(sty.FontSize(12), sty.TextColor(sty.Palette.Text))
					})
				})

				// Two side-by-side interactive etching cards.
				ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
					// Card 1: PulsoIcon hover-animated glass etching.
					// Wrap in an outer Box for OnHover so card.New keeps its own
					// OnHover handler for liquid.Etching FollowLight tracking.
					ui.Box().OnHover(func(over bool) {
						pulsoHovered.Set(over)
						if over {
							startPulso()
						}
					}).Children(func() {
						card.New(
							card.LiquidWithFunc(func() ui.Material {
								ic := pulsoItems[pulsoIdx.Get()].icon
								solid := pulsoSolid.Get()
								step := pulsoStep.Get()
								m := app.etchingLens(liquid.Regular, -135)
								m.Etching = &liquid.Etching{
									Mask:        pulsoEtchFrame(ic, solid, step),
									Mode:        liquid.EtchingMode(iconMode.Get()),
									Placement:   liquid.EtchingCenter,
									Opacity:     0.22,
									Depth:       0.90,
									Refraction:  2.0,
									Specular:    0.90,
									Roughness:   0.32,
									Scale:       0.88,
									FollowLight: true,
								}
								if app.softwareLens {
									m = m.WithPointer(165, 130, .85)
								}
								return m
							}),
							card.Feedback(app.feedbackPolicy),
							card.Small(true),
							card.Title("PulsoIcon 动态蚀刻"),
							card.Description("悬停此卡片触发玻璃内微动效与追光"),
							card.Content(func() {
								ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Justify(sty.End), sty.Gap(8)).Children(func() {
									segmented.New(pulsoIdx, pulsoLabels, segmented.SM,
										segmented.Name("PulsoIcon etching icon"),
										segmented.OnSelect(func(idx int) {
											pulsoIdx.Set(idx)
											startPulso()
										}))
								})
							}),
						).Style(sty.Width(332), sty.Height(240))
					})

					// Card 2: SF Symbol breathing / VariableColor glass etching.
					ui.Box().OnHover(sfHovered.Set).Children(func() {
						card.New(
							card.LiquidWithFunc(func() ui.Material {
								item := sfItems[sfIdx.Get()]
								phase := sfPhase.Get()
								var mask *ui.Bitmap
								scale := float32(0.76)
								opacity := float32(0.22)
								if item.variable {
									// Cycle VariableValue across quantized wave layers (0 -> 1).
									v := float32(1)
									if phase > 0 {
										v = float32(math.Mod(phase*0.65, 1.0))
									}
									mask = sfsymbol.Bitmap(item.symbol, 220, sfsymbol.Weight(sfsymbol.WeightSemibold), sfsymbol.VariableValue(v))
								} else {
									mask = sfsymbol.Bitmap(item.symbol, 220, sfsymbol.Weight(sfsymbol.WeightSemibold))
									if phase > 0 {
										wave := float32(0.5 - 0.5*math.Cos(phase*2.4))
										scale = 0.72 + 0.12*wave
										opacity = 0.17 + 0.09*wave
									}
								}
								m := app.etchingLens(liquid.Regular, -135)
								m.Etching = &liquid.Etching{
									Mask:        mask,
									Mode:        liquid.EtchingMode(iconMode.Get()),
									Placement:   liquid.EtchingCenter,
									Opacity:     opacity,
									Depth:       0.90,
									Refraction:  2.0,
									Specular:    0.90,
									Roughness:   0.32,
									Scale:       scale,
									FollowLight: true,
								}
								if app.softwareLens {
									m = m.WithPointer(165, 130, .85)
								}
								return m
							}),
							card.Feedback(app.feedbackPolicy),
							card.Small(true),
							card.Title("SF Symbol 动态蚀刻"),
							card.Description("原生符号呼吸浮雕 · wifi 逐层信号波浪"),
							card.Content(func() {
								ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Justify(sty.End), sty.Gap(8)).Children(func() {
									segmented.New(sfIdx, sfLabels, segmented.SM,
										segmented.Name("SF Symbol etching icon"),
										segmented.OnSelect(func(idx int) { sfIdx.Set(idx) }))
								})
							}),
						).Style(sty.Width(332), sty.Height(240))
					})
				})
			})
		})

	section(c, app.note(), "东方玻璃水印速览",
		"点击卡片，将纹样载入上方的实验台。", func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
				for idx, preset := range etchingPresets {
					etch := preset.etching()
					if app.softwareLens {
						etch.PointerReveal = 0
					}
					card.New(
						card.LiquidWith(app.etchingLens(liquid.Regular, -135)),
						card.Etching(etch),
						card.Feedback(app.feedbackPolicy),
						card.Small(true),
						card.Title(preset.name),
						card.Description(preset.subtitle),
						card.OnClick(func() { st.applyPreset(idx) }),
					).Style(sty.Width(208), sty.Height(132))
				}
			})
		})
}
