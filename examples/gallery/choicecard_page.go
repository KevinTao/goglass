package main

import (
	"fmt"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/choicecard"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/icon"
)

type choiceCardDemo struct {
	selected  *ui.Signal[int]
	title     *ui.Signal[string]
	status    *ui.Signal[string]
	online    *ui.Signal[bool]
	pill      *ui.Signal[bool]
	flatRest  *ui.Signal[bool]
	items     *ui.Signal[[]choicecard.Item]
	presetIdx *ui.Signal[int]
}

var choiceCardDefaultItems = []choicecard.Item{
	{
		ID:          "ref",
		Label:       "仅添加引用",
		Description: "原片留在原位，仅建立索引和预览。",
	},
	{
		ID:          "copy-keep",
		Label:       "复制入库并保留原文件",
		Description: "复制并校验原片，保留来源文件。",
	},
	{
		ID:          "copy-del",
		Label:       "复制入库并删除原文件",
		Description: "校验通过后，将来源原片移入回收站。",
	},
}

var choiceCardExtraItems = []choicecard.Item{
	{
		ID:          "sync-cloud",
		Label:       "上传原片并生成本地代理",
		Description: "后台加密同步至云端，本地保留轻量代理文件。",
	},
	{
		ID:          "archive-cold",
		Label:       "冷归档并生成校验清单",
		Description: "写入只读归档卷并保存 SHA-256 清单。",
	},
}

func newChoiceCardDemo() choiceCardDemo {
	cp := make([]choicecard.Item, len(choiceCardDefaultItems))
	copy(cp, choiceCardDefaultItems)
	return choiceCardDemo{
		selected:  ui.NewSignal(0),
		title:     ui.NewSignal("本次导入方式"),
		status:    ui.NewSignal("在线 · 可申请来源回收"),
		online:    ui.NewSignal(true),
		pill:      ui.NewSignal(true),
		flatRest:  ui.NewSignal(false),
		items:     ui.NewSignalFunc(cp, func(a, b []choicecard.Item) bool { return false }),
		presetIdx: ui.NewSignal(0),
	}
}

func (app *demo) choiceCardOptions(opts ...choicecard.Option) []choicecard.Option {
	base := []choicecard.Option{
		choicecard.Feedback(app.feedbackPolicy),
		choicecard.Skin(app.themeSkin),
	}
	return append(base, opts...)
}

func (app *demo) choiceCardPage(c *ui.Context) {
	d := app.choiceCard

	hl := func() choicecard.HighlightMode {
		if d.flatRest.Get() {
			return choicecard.Flat
		}
		return choicecard.Glass
	}

	section(c, app.note(), "Full-Row Glass Lens",
		"Rest shows a thin full-row glass lens with subtle rim; press lifts with stronger refraction and shadow; switching slides and stretches elastically while text stays stationary.",
		func() {
		ui.Column().Style(sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.DynamicOn(d.pill.Get, func(pill bool) {
				choicecard.New(d.selected, nil,
					app.choiceCardOptions(
						choicecard.Title(d.title),
						choicecard.Status(d.status),
						choicecard.StatusDot(d.online),
						choicecard.Items(d.items),
						choicecard.Highlight(hl),
						choicecard.Pill(pill),
					)...,
				).Style(sty.Width(440))
			})

			ui.Row().Style(sty.Gap(10), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
				button.New("+ 添加选项", app.buttonOptions(button.Secondary, button.SM, button.OnClick(func() {
					cur := d.items.Peek()
					extra := choiceCardExtraItems[len(cur)%len(choiceCardExtraItems)]
					next := make([]choicecard.Item, len(cur)+1)
					copy(next, cur)
					extra.ID = fmt.Sprintf("extra-%d", len(next))
					next[len(cur)] = extra
					d.items.Set(next)
				}))...)

				button.New("− 减少选项", app.buttonOptions(button.Secondary, button.SM, button.OnClick(func() {
					cur := d.items.Peek()
					if len(cur) <= 1 {
						return
					}
					next := make([]choicecard.Item, len(cur)-1)
					copy(next, cur[:len(cur)-1])
					d.items.Set(next)
				}))...)

				button.New("切换文案", app.buttonOptions(button.Secondary, button.SM, button.OnClick(func() {
					p := (d.presetIdx.Peek() + 1) % 2
					d.presetIdx.Set(p)
					if p == 0 {
						d.title.Set("本次导入方式")
						d.status.Set("在线 · 可申请来源回收")
						cp := make([]choicecard.Item, len(choiceCardDefaultItems))
						copy(cp, choiceCardDefaultItems)
						d.items.Set(cp)
					} else {
						d.title.Set("Export Quality")
						d.status.Set("GPU Accelerated")
						d.items.Set([]choicecard.Item{
							{ID: "lossless", Label: "Lossless RAW", Description: "Keep full 16-bit dynamic range for archival."},
							{ID: "pro", Label: "High Efficiency HEIF", Description: "Balanced size and HDR color fidelity."},
						})
					}
				}))...)

				ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
					toggle.New(d.pill, toggle.SM, toggle.Label("Pill"), toggle.Skin(app.themeSkin))
					ui.Text("Pill").Style(sty.FontSize(12.5))
				})
				ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
					toggle.New(d.flatRest, toggle.SM, toggle.Label("Flat at rest"), toggle.Skin(app.themeSkin))
					ui.Text("Flat at rest").Style(sty.FontSize(12.5))
				})
			})
		})
	})

	section(c, app.note(), "Sizes",
		"SM and LG presets scale padding, typography, indicator diameter, and corner radii proportionally.",
		func() {
		ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Start)).Children(func() {
			smSel := ui.NewSignal(0)
			choicecard.New(smSel, []choicecard.Item{
				{Label: "Compact SM", Description: "Tighter padding for dense panels."},
				{Label: "Second option", Description: "Stationary text under sliding glass."},
			}, app.choiceCardOptions(choicecard.SM, choicecard.Title("Small"))...).Style(sty.Width(320))

			lgSel := ui.NewSignal(1)
			choicecard.New(lgSel, []choicecard.Item{
				{Label: "Spacious LG", Description: "Generous vertical breathing room."},
				{Label: "Selected by default", Description: "Press or drag vertically to lift the lens."},
			}, app.choiceCardOptions(choicecard.LG, choicecard.Title("Large"))...).Style(sty.Width(360))
		})
	})

	section(c, app.note(), "Custom Icons (SVG · SF Symbol · PulsoIcon)",
		"Replace selected and unselected indicators with SVG, SF Symbol, or animated PulsoIcon specs via SelectedIconSpec / UnselectedIconSpec.",
		func() {
			ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Start)).Children(func() {
				iconSel := ui.NewSignal(0)
				choicecard.New(iconSel, []choicecard.Item{
					{Label: "Starred Preset", Description: "Uses card-level SelectedIcon and UnselectedIcon."},
					{Label: "Balanced Preset", Description: "Smoothly cross-fades between custom SVG icons."},
				}, app.choiceCardOptions(
					choicecard.Title("SVG Icon Override"),
					choicecard.SelectedIcon(iconSparkle),
					choicecard.UnselectedIcon(iconStarOutline),
				)...).Style(sty.Width(340))

				animSel := ui.NewSignal(0)
				choicecard.New(animSel, []choicecard.Item{
					{
						Label:              "PulsoIcon Heart",
						Description:        "Animates PulsoIcon when selected.",
						SelectedIconSpec:   icon.Pulso(icons.Heart(), pulsoicon.Solid(true)),
						UnselectedIconSpec: icon.Pulso(icons.Heart()),
					},
					{
						Label:              "SF Symbol Breathe",
						Description:        "Uses SF Symbol breathing animation.",
						SelectedIconSpec:   icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe)),
						UnselectedIconSpec: icon.SVG(iconStarOutline).With(icon.Animate(icon.EffectBounce), icon.OnHover(true)),
					},
				}, app.choiceCardOptions(
					choicecard.Title("Animated Icon Specs"),
				)...).Style(sty.Width(340))
			})
		})
}
