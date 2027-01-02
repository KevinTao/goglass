package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/datepicker"
	"github.com/kevintao/goglass/components/filmstrip"
	"github.com/kevintao/goglass/components/gallery"
	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/typography"
)

// Reuse three local bitmaps. The demo crops these to simulate different
// source formats without creating a separate bitmap for each record.
func (app *demo) galleryPhotos(n int) []gallery.Item {
	items := make([]gallery.Item, n)
	for i := range items {
		id := strconv.Itoa(i + 1)
		items[i] = gallery.Item{ID: id, Label: "Landscape " + id, AspectRatio: []float32{1.5, .72, 1, 2.7, .8}[i%5], Image: app.photoCards.items[i%3].bmp}
	}
	return items
}

func galleryPhoto(slot gallery.Slot) {
	image := ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill))
	ui.Effect(func() { slot.Item(); image.Repaint() })
	image.Draw(func(p *ui.Painter, r ui.Rect) { p.Image(ui.Untrack(slot.Item).Image, r, ui.Cover) })
}

func (app *demo) photoGalleryPage(c *ui.Context) {
	section(c, app.note(), "Year review", "Gallery and Filmstrip share one index. Drag, scroll or use the arrow keys.", func() {
		const chapterSize = 2500
		photos := app.galleryPhotos(chapterSize * 4)
		active, chapter := ui.NewSignal(7), ui.NewSignal(0)
		reverse, snap, empty := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
		items := func() []gallery.Item {
			if empty.Get() {
				return nil
			}
			return photos
		}
		visible := ui.NewSignal("")
		var view gallery.Gallery
		saved := 7
		ui.Watch(active.Get, func(i, _ int) { chapter.Set(i / chapterSize) })
		ui.Row().Style(sty.Align(sty.Center), sty.Gap(12), sty.Wrap(true)).Children(func() {
			tabs.New(chapter, tabs.Labels("Spring", "Summer", "Autumn", "Winter"), tabs.SM, tabs.Skin(app.themeSkin), tabs.Name("Seasons"),
				tabs.OnChange(func(i int) {
					empty.Set(false)
					view.ScrollToID(strconv.Itoa(i*chapterSize + 1))
				}))
			ui.Text(func() string { return fmt.Sprintf("%d / 10,000", active.Get()+1) }).Style(typography.Numeric.Style()).Hidden(empty)
		})
		view = gallery.New(active, nil, gallery.Items(items), gallery.ItemHeight(185), gallery.Name("Year review photos"),
			gallery.Direction(func() ui.Direction {
				if reverse.Get() {
					return ui.RightToLeft
				}
				return ui.LeftToRight
			}),
			gallery.Snap(snap), gallery.Content(galleryPhoto),
			gallery.Overlay(func(s gallery.Slot) {
				ui.Text(func() string { return s.Item().ID }).Style(typography.Numeric.Style(), sty.Position(sty.Absolute), sty.Bottom(10), sty.Left(10),
					sty.Padding(3, 8), sty.Radius(12), sty.Background(sty.RGB(12, 20, 30).Alpha(.85)), sty.TextColor(sty.RGB(255, 255, 255))).AccessHidden(true)
			}), gallery.OnVisibleRange(func(first, end int) {
				if first == end {
					visible.Set("No photos")
					return
				}
				visible.Set(fmt.Sprintf("Visible · %d–%d", first+1, end))
			}))
		filmstrip.New(active, func() int { return len(items()) }, func(i int) filmstrip.Item {
			return filmstrip.Item{Image: photos[i].Image, Label: photos[i].Label}
		}, filmstrip.SM, filmstrip.Name("Year index"), filmstrip.Skin(app.themeSkin), filmstrip.ChapterStart(func(i int) bool { return i%chapterSize == 0 }))
		ui.Row().Style(sty.Gap(10), sty.Align(sty.Center), sty.Wrap(true)).Children(func() {
			app.button(c, "Reverse reading", button.SM, button.Outline, button.OnClick(func() { reverse.Set(!reverse.Peek()) }))
			app.button(c, "Toggle snap", button.SM, button.Outline, button.OnClick(func() { snap.Set(!snap.Peek()) }))
			app.button(c, "Empty / restore", button.SM, button.Outline, button.OnClick(func() {
				if empty.Peek() {
					empty.Set(false)
					active.Set(saved)
				} else {
					saved = active.Peek()
					empty.Set(true)
				}
			}))
			ui.Text(visible).Style(typography.Numeric.Style())
		})
		ui.Text(func() string {
			order, mode := "Left to right", "Free scroll"
			if reverse.Get() {
				order = "Right to left"
			}
			if snap.Get() {
				mode = "Snap to center"
			}
			return order + "   ·   " + mode
		}).Style(typography.Caption.Style())
	})
}

func swatchPalette() []picker.Color {
	return []picker.Color{
		{Label: "朱砂", Color: sty.Hex("#E87A72")}, {Label: "琥珀", Color: sty.Hex("#E2B06B")}, {Label: "秋香", Color: sty.Hex("#C5A66C")}, {Label: "赤陶", Color: sty.Hex("#B86049")}, {Label: "胭脂", Color: sty.Hex("#B3445A")},
		{Label: "竹青", Color: sty.Hex("#7EBD9C")}, {Label: "柳青", Color: sty.Hex("#91B69A")}, {Label: "天青", Color: sty.Hex("#83B7C4")}, {Label: "群青", Color: sty.Hex("#7CA6E8")}, {Label: "月白", Color: sty.Hex("#B8C9D8")}, {Label: "松石", Color: sty.Hex("#438788")},
	}
}

func (app *demo) colorGridExample(c *ui.Context) {
	section(c, app.note(), "Grouped palette", "Arrow keys move focus. Enter chooses. Click again to clear.", func() {
		cols, selected := ui.NewSignal(5), ui.NewSignal(5)
		palette := swatchPalette()
		warm := ui.NewSignal(false)
		ui.Row().Style(sty.Gap(10), sty.Wrap(true)).Children(func() {
			app.button(c, "Change columns", button.SM, button.OnClick(func() {
				if cols.Peek() == 5 {
					cols.Set(3)
				} else {
					cols.Set(5)
				}
			}))
			app.button(c, "Warm / all", button.SM, button.Outline, button.OnClick(func() {
				if !warm.Peek() && selected.Peek() >= 5 {
					selected.Set(-1)
				}
				warm.Set(!warm.Peek())
			}))
		})
		picker.ColorTag(selected, nil, picker.Columns(cols), picker.Palette(func() []picker.Color {
			if warm.Get() {
				return palette[:5]
			}
			return palette
		}),
			picker.Name("Grouped colors"), picker.Group(func(i int) string {
				if i < 5 {
					return "Warm earth"
				}
				return "Water and foliage"
			}),
			picker.Variant(picker.Glass), picker.Skin(app.themeSkin), picker.Clearable(true), picker.SwatchSize(28), picker.RowGap(8),
			picker.ShowLabel(true), picker.ShowHex(true), picker.SelectedIcon(icon.Pulso(icons.Check())), picker.Feedback(app.feedbackPolicy))
	})
}

func archiveDay(d int) time.Time { return time.Date(2024, 2, d, 0, 0, 0, 0, time.UTC) }

func archiveMeta(s datepicker.DayState) datepicker.DayMeta {
	if !s.InMonth || s.Disabled {
		return datepicker.DayMeta{}
	}
	n := map[int]int{3: 7, 8: 12, 11: 3, 17: 25, 21: 4, 24: 6, 29: 18}[s.Date.Day()]
	if n == 0 {
		return datepicker.DayMeta{}
	}
	return datepicker.DayMeta{Subtitle: strconv.Itoa(n), Indicator: true, Tint: sty.Hex("#257A71"),
		Tooltip: fmt.Sprintf("%d photos", n), Description: "Archive entry"}
}

func (app *demo) datePickerPage(c *ui.Context) {
	day := ui.NewSignal(archiveDay(29))
	show := ui.NewSignal(true)
	section(c, app.note(), "Photo archive", "Choose a day in February 2024. Dots and counts come from DayDecoration.", func() {
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Align(sty.Center), sty.Wrap(true), sty.Gap(16)).Children(func() {
				datepicker.New(day, datepicker.Location(time.UTC), datepicker.Name("Archive date"), datepicker.Skin(app.themeSkin),
					datepicker.Min(archiveDay(2)), datepicker.Max(archiveDay(29)), datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
						if !show.Get() {
							return datepicker.DayMeta{}
						}
						return archiveMeta(s)
					}))
				app.button(c, "Toggle counts", button.SM, button.Outline, button.OnClick(func() { show.Set(!show.Peek()) }))
				ui.Text(func() string {
					if show.Get() {
						return "Counts on"
					}
					return "Counts off"
				}).Style(typography.Label.Style())
			})
		}))
	})
	section(c, app.note(), "Selected day", "The archive and compact picker share a date.", func() {
		ui.Row().Style(sty.Gap(16), sty.Align(sty.Center)).Children(func() {
			datepicker.New(day, datepicker.Location(time.UTC), datepicker.Name("Compact date"), datepicker.Skin(app.themeSkin), datepicker.Min(archiveDay(2)), datepicker.Max(archiveDay(29)))
			ui.Text(func() string {
				title := archiveMeta(datepicker.DayState{Date: day.Get(), InMonth: true}).Tooltip
				if title == "" {
					title = "No photos"
				}
				return title
			}).Style(typography.Title.Style())
		})
		ui.Row().Style(sty.Gap(12)).Children(func() {
			ui.Show(func() bool { return archiveMeta(datepicker.DayState{Date: day.Get(), InMonth: true}).Indicator }, func() {
				for i := range 3 {
					ui.Box().Style(sty.Grow(1), sty.Height(168)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Clip(r, 12, func() { p.Image(app.photoCards.items[i].bmp, r, ui.Cover) })
					})
				}
			})
		})
	})
}

func (app *demo) photoLibraryOverview(c *ui.Context) {
	section(c, app.note(), "Photo library", "Variable-width images, color grid and decorated dates.", func() {
		gallery.New(ui.NewSignal(2), app.galleryPhotos(7), gallery.SM, gallery.Content(galleryPhoto), gallery.Name("Album gallery"))
		ui.Row().Style(sty.Gap(20), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
			picker.ColorTag(ui.NewSignal(0), swatchPalette()[:5], picker.Columns(3), picker.Name("Album palette"), picker.SM)
			datepicker.New(ui.NewSignal(archiveDay(29)), datepicker.Name("Album date"), datepicker.Location(time.UTC), datepicker.DayDecoration(archiveMeta), datepicker.Skin(app.themeSkin))
		})
	})
}
