package main

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/theme"
)

type pickerDemo struct {
	rating, tag, view *ui.Signal[int]
	variant           *ui.Signal[picker.VariantMode]
}

func newPickerDemo() pickerDemo {
	return pickerDemo{rating: ui.NewSignal(4), tag: ui.NewSignal(4), view: ui.NewSignal(1), variant: ui.NewSignal(picker.Glass)}
}

func (app *demo) pickerPage(c *ui.Context) {
	d := app.picker
	section(c, app.note(), "Rating & color tag", "Both columns share values. Click again to clear.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(32), sty.Align(sty.Start)).Children(func() {
			for _, variant := range []picker.VariantMode{picker.Flat, picker.Glass} {
				ui.Column().Style(sty.Align(sty.Start), sty.Gap(12)).Children(func() {
					name := title(string(variant))
					ui.Text(name).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(app.note()))
					opts := []picker.Option{picker.Variant(variant), picker.Skin(app.themeSkin), picker.Clearable(true), picker.Feedback(app.feedbackPolicy)}
					picker.Rating(d.rating, 5, append(opts, picker.Name(name+" rating"))...)
					picker.ColorTag(d.tag, nil, append(opts, picker.Name(name+" color tag"))...)
				})
			}
		})
	})
	section(c, app.note(), "Custom content", "Switch the variant without resetting your choice.", func() {
		ui.Row().Style(sty.Align(sty.Center), sty.Wrap(true), sty.Gap(16)).Children(func() {
			ui.DynamicOn(d.variant.Get, func(mode picker.VariantMode) {
				i := 0
				if mode == picker.Glass {
					i = 1
				}
				app.switcher(c, []string{"Flat", "Glass"}, i, func(i int) { d.variant.Set([]picker.VariantMode{picker.Flat, picker.Glass}[i]) })
			})
			icons := []*ui.SVG{iconGrid, iconTable, iconCard, iconChart}
			picker.New(d.view, []string{"Grid", "Table", "Cards", "Chart"},
				picker.Name("View mode"), picker.Variant(d.variant), picker.Skin(app.themeSkin), picker.Feedback(app.feedbackPolicy),
				picker.Content(func(it picker.Item) {
					ui.Icon(icons[it.Index]).Style(sty.Width(it.Size*.8), sty.Height(it.Size*.8), sty.TextColor(sty.Palette.Text),
						sty.Opacity(func() float32 { return .48 + .52*it.Highlight() }))
				}))
		})
	})
	app.colorGridExample(c)
	section(c, app.note(), "Sizes", "Small, medium and large. The last row is disabled.", func() {
		ui.Column().Style(sty.Align(sty.Start), sty.Gap(12)).Children(func() {
			for _, size := range []picker.Size{picker.SM, picker.MD, picker.LG} {
				ui.Row().Style(sty.Align(sty.Center), sty.Gap(12)).Children(func() {
					ui.Text(size.String()).Style(sty.Width(28), sty.FontSize(12), sty.TextColor(app.note()))
					picker.New(ui.NewSignal(1), []string{"1×", "2×", "3×", "4×"}, size, picker.Name("Zoom "+size.String()), picker.Variant(d.variant), picker.Skin(app.themeSkin), picker.Disabled(size == picker.LG))
				})
			}
		})
	})
}

func (app *demo) pickerOverview(c *ui.Context) {
	section(c, app.note(), "Picker", "Rating and color tag", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18)).Children(func() {
			for _, skin := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
				ui.Column().Style(sty.Align(sty.Start), sty.Gap(8)).Children(func() {
					ui.Text(title(skin.String())).Style(sty.FontSize(12), sty.TextColor(app.note()))
					opts := []picker.Option{picker.SM, picker.Skin(skin), picker.Variant(picker.Glass)}
					picker.Rating(app.picker.rating, 5, opts...)
					picker.ColorTag(app.picker.tag, nil, opts...)
				})
			}
		})
	})
}
