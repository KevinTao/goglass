package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/components/tagbar"
	"github.com/kevintao/goglass/theme"
)

// Each bit represents a sample in the photo grid. Multiple tags can point
// to the same photo, so a merge must count the union, not add the counts.
type photoTag struct {
	tagbar.Item
	photos uint8
}

type tagSnapshot struct {
	tags      []photoTag
	selection tagbar.Selection
}

type tagDemo struct {
	tags      *ui.Signal[[]photoTag]
	selection *ui.Signal[tagbar.Selection]
	undo      *ui.Signal[*tagSnapshot]
	next      int
}

func tagGroupTint(group string) sty.Color {
	switch group {
	case "Places":
		return sty.RGB(16, 168, 148)
	case "Light":
		return sty.RGB(133, 112, 246)
	case "Projects":
		return sty.RGB(217, 135, 49)
	}
	return sty.Transparent
}

func newTagDemo() *tagDemo {
	var tags []photoTag
	for _, group := range []struct {
		name, labels string
	}{
		{"Places", "Landscape|Dunes|Glacier|Falls|Fjord|Highlands|Canyon|Coast|Snowfield|River|Lake|Mountain|Forest|Valley|Island|Desert|Road|Shore|Volcano|City|Lagoon|Beach"},
		{"Light", "Low light|Mist|Sunset|Backlight|Long exposure|Blue hour|Warm tones|Night|Golden hour|Sunrise|Silhouette|Aurora|Moonlight|Starlight|Monochrome|Cool tones|Reflection|Overcast|Soft light|High contrast|Shadow"},
		{"Projects", "Travel|Picks|Portfolio|Daily|Hiking|Archive|Family|Wildlife|Street|Architecture|Panorama|Print|Editorial|Camping|Aerial|Abstract|Detail|Road trip|Personal|Retouch|Review"},
	} {
		for _, name := range strings.Split(group.labels, "|") {
			mask := uint8((len(tags)*73+23)%255 + 1)
			switch name {
			case "Low light":
				mask = 0b10110111
			case "Mist":
				mask = 0b01011100
			case "Landscape":
				mask = 0xff
			case "Dunes":
				mask = 0b00100011
			}
			tags = append(tags, photoTag{tagbar.Item{ID: name, Name: name, Group: group.name}, mask})
		}
	}
	// Interleave the groups in the unfiltered view.
	slices.SortStableFunc(tags, func(a, b photoTag) int {
		return strings.Compare(a.Name, b.Name)
	})
	return &tagDemo{
		tags:      ui.NewSignalFunc(tags, slices.Equal[[]photoTag]),
		selection: tagbar.NewSelection("Low light"),
		undo:      ui.NewSignal[*tagSnapshot](nil),
	}
}

func (d *tagDemo) save(next []photoTag) {
	d.undo.Set(&tagSnapshot{tags: d.tags.Peek(), selection: d.selection.Peek()})
	d.tags.Set(next)
}

func (d *tagDemo) restore() {
	if old := d.undo.Peek(); old != nil {
		d.tags.Set(old.tags)
		d.selection.Set(old.selection)
		d.undo.Set(nil)
	}
}

func (d *tagDemo) match(sel tagbar.Selection) uint8 {
	var result uint8
	if !sel.Any || len(sel.IDs) == 0 {
		result = 0xff
	}
	for _, tag := range d.tags.Get() {
		if slices.Contains(sel.IDs, tag.ID) {
			if sel.Any {
				result |= tag.photos
			} else {
				result &= tag.photos
			}
		}
	}
	return result
}

func (d *tagDemo) bar(skin func() theme.Skin) *tagbar.TagBar {
	items := ui.NewMemoFunc(func() []tagbar.Item {
		tags := d.tags.Get()
		out := make([]tagbar.Item, len(tags))
		for i, t := range tags {
			out[i] = t.Item
			out[i].Tint = tagGroupTint(t.Group)
			out[i].Count = bits.OnesCount8(t.photos)
		}
		return out
	}, slices.Equal[[]tagbar.Item])
	return tagbar.New(d.selection, items, tagbar.Skin(skin), tagbar.Management{
		Create: func(name, group string) string {
			d.next++
			id := fmt.Sprintf("user-%d", d.next)
			d.save(append(slices.Clone(d.tags.Peek()), photoTag{Item: tagbar.Item{ID: id, Name: name, Group: group}}))
			return id
		},
		Edit: func(id, name, group string) {
			tags := slices.Clone(d.tags.Peek())
			for i, t := range tags {
				if t.ID == id {
					tags[i].Name = name
					tags[i].Group = group
				}
			}
			d.save(tags)
		},
		Delete: func(id string) {
			d.save(slices.DeleteFunc(slices.Clone(d.tags.Peek()), func(t photoTag) bool { return t.ID == id }))
		},
		UnionCount: func(ids []string) int { return bits.OnesCount8(d.match(tagbar.Selection{IDs: ids, Any: true})) },
		Merge: func(keep string, remove []string) {
			photos := d.match(tagbar.Selection{IDs: append([]string{keep}, remove...), Any: true})
			tags := slices.DeleteFunc(slices.Clone(d.tags.Peek()), func(t photoTag) bool { return slices.Contains(remove, t.ID) })
			for i, t := range tags {
				if t.ID == keep {
					tags[i].photos = photos
				}
			}
			d.save(tags)
		},
	})
}

func (app *demo) tagBarPage(c *ui.Context) {
	d := app.tags
	assigning := ui.NewSignal(false)
	ui.WatchFunc(d.selection.Get, func(tagbar.Selection, tagbar.Selection) { assigning.Set(false) }, func(a, b tagbar.Selection) bool { return a.Any == b.Any && slices.Equal(a.IDs, b.IDs) })
	matched := ui.NewMemo(func() uint8 { return d.match(d.selection.Get()) })
	bar := d.bar(app.themeSkin)
	ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8), sty.Wrap(true)).Children(func() {
		ui.Text(func() string {
			sel := d.selection.Get()
			if len(sel.IDs) == 0 {
				return "All photos"
			}
			if len(sel.IDs) > 1 {
				if sel.Any {
					return fmt.Sprintf("Any of %d tags", len(sel.IDs))
				}
				return fmt.Sprintf("All of %d tags", len(sel.IDs))
			}
			for _, t := range d.tags.Get() {
				if t.ID == sel.IDs[0] {
					return t.Name
				}
			}
			return "All photos"
		}).Style(sty.FontSize(17), sty.FontWeight(600), sty.MaxWidth(200), sty.SingleLine(true), sty.Ellipsis("…")).TooltipTruncated()
		ui.Text(func() string {
			n := bits.OnesCount8(matched.Get())
			unit := "photos"
			if n == 1 {
				unit = "photo"
			}
			return fmt.Sprintf("%d %s · %d tags", n, unit, len(d.tags.Get()))
		}).Style(sty.FontSize(12), sty.TextColor(app.note()))
		ui.Spacer()
		ui.Show(func() bool { return len(d.selection.Get().IDs) == 1 }, func() {
			button.New(func() string {
				if assigning.Get() {
					return "Done"
				}
				return "Assign photos"
			}, button.SM, button.Skin(app.themeSkin), button.OnClick(func() { assigning.Set(!assigning.Peek()) }))
			button.New("Edit tag", button.SM, button.Glass, button.Skin(app.themeSkin), button.OnClick(bar.Edit))
		})
		button.New("Merge tags", button.SM, button.Glass, button.Skin(app.themeSkin), button.Disabled(func() bool { return len(d.tags.Get()) < 2 }), button.OnClick(bar.Merge))
		button.New("Undo", button.SM, button.Ghost, button.Disabled(func() bool { return d.undo.Get() == nil }), button.OnClick(d.restore))
	})
	ui.Dynamic(func() {
		editing := assigning.Get()
		mask := uint8(0xff)
		if !editing {
			mask = matched.Get()
		}
		if mask == 0 {
			ui.Text("No matching photos. Change the filter or assign photos to a single tag.").Style(sty.TextColor(app.note()), sty.FontSize(13))
			return
		}
		ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(12)).Children(func() {
			photos := [...]*ui.Bitmap{app.photoDark, app.prism, app.meshDark, app.filmstrip.frameAt(3).bmp, app.photo, app.mesh, app.filmstrip.frameAt(2).bmp, app.prismDark}
			for i, photo := range photos {
				frame := app.filmstrip.frameAt(i)
				bit := uint8(1 << i)
				if mask&bit == 0 {
					continue
				}
				filename := fmt.Sprintf("DSC_%04d", 1426+i*8)
				opts := []photocard.Option{app.photoCardFace(), photocard.SM, photocard.PhotoHeight(106),
					photocard.Title(filename), photocard.Subtitle(frame.camera), photocard.Badge(frame.badge),
					photocard.Name(filename)}
				if editing {
					opts = append(opts,
						photocard.Selected(func() bool { return assigning.Get() && matched.Get()&bit != 0 }),
						photocard.OnSelect(func(on bool) {
							sel := d.selection.Peek()
							if !assigning.Peek() || len(sel.IDs) != 1 {
								return
							}
							tags := slices.Clone(d.tags.Peek())
							for j, t := range tags {
								if t.ID == sel.IDs[0] {
									if on {
										tags[j].photos |= bit
									} else {
										tags[j].photos &^= bit
									}
								}
							}
							d.save(tags)
						}))
				}
				photocard.New(photo, opts...).Style(sty.Width(206))
			}
		})
	})
}
