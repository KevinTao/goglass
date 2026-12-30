package main

import (
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// snapshot is one picture of the gallery: an appearance, the page and the
// input that puts it in the state to show.
type snapshot struct {
	name   string
	dark   bool
	liquid bool
	lens   bool
	prism  bool
	photo  bool
	page   int
	do     func(*ui.Tester)
}

// writeShots draws the gallery in a tester, as fast as a unit test, and writes
// each state as an image: the still ones, the pointer resting on a button and a
// button held down, and the keyboard focus. No window opens.
func writeShots(dir string, base *demo) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	shots := []snapshot{
		{name: "light"},
		{name: "liquid", liquid: true},
		{name: "lens", lens: true},
		{name: "dark", dark: true},
		{name: "prism", dark: true, lens: true, prism: true},
		{name: "components", do: scrollDown},
		{name: "selects", lens: true, page: pageSelects, do: func(tt *ui.Tester) { openRole(tt, "Clearable select") }},
		{name: "selects-dark", dark: true, lens: true, page: pageSelects, do: func(tt *ui.Tester) { openRole(tt, "Clearable select") }},
		{name: "components-liquid", liquid: true, do: scrollDown},
		{name: "components-lens", lens: true, do: scrollDown},
		{name: "hover", lens: true, do: func(tt *ui.Tester) { hover(tt, "Outline") }},
		{name: "pressed", lens: true, do: func(tt *ui.Tester) { press(tt, "Destructive") }},
		{name: "focus", lens: true, do: func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }},
		{name: "tabs", lens: true, do: func(tt *ui.Tester) { scrollToText(tt, "Tab bar") }},
		{name: "tabs-dark", dark: true, lens: true, do: func(tt *ui.Tester) { scrollToText(tt, "Tab bar") }},
		{name: "tabs-docked", lens: true, page: pageTabBars, do: func(tt *ui.Tester) { scrollToText(tt, "Selection on glass") }},
		{name: "tabs-docked-dark", dark: true, lens: true, page: pageTabBars, do: func(tt *ui.Tester) { scrollToText(tt, "Selection on glass") }},
		{name: "rounds", lens: true, page: pageButtons, do: func(tt *ui.Tester) { scrollToText(tt, "Round buttons") }},
		{name: "rounds-pressed", lens: true, page: pageButtons, do: func(tt *ui.Tester) {
			scrollToText(tt, "Round buttons")
			pressRole(tt, "Round glass")
		}},
		{name: "sidebar", page: pageSidebar},
		{name: "sidebar-liquid", page: pageSidebar, liquid: true},
		{name: "sidebar-lens", page: pageSidebar, lens: true},
		{name: "modules", page: pageModules},
		{name: "modules-liquid", page: pageModules, liquid: true},
		{name: "modules-lens", page: pageModules, lens: true},
		{name: "modules-stacked", lens: true, page: pageModules, do: func(tt *ui.Tester) {
			scrollToText(tt, "Navigator, stacked")
		}},
		{name: "progress", lens: true, page: pageProgress, do: centerUnknown},
		{name: "progress-dark", dark: true, lens: true, page: pageProgress, do: centerUnknown},
		{name: "switches", lens: true, page: pageSwitch},
		{name: "switches-dark", dark: true, lens: true, page: pageSwitch},
		{name: "sliders", lens: true, page: pageSlider},
		{name: "sliders-dark", dark: true, lens: true, page: pageSlider},
		{name: "sliders-pressed", lens: true, page: pageSlider, do: func(tt *ui.Tester) {
			pressSlider(tt, "Brightness slider")
		}},
		{name: "gauge", page: pageGauge, do: settleGauge},
		{name: "gauge-liquid", liquid: true, page: pageGauge, do: settleGauge},
		{name: "gauge-lens", dark: true, lens: true, page: pageGauge, do: settleGauge},
		{name: "gauge-dark", dark: true, page: pageGauge, do: settleGauge},
		{name: "timebar", lens: true, page: pageTimeBar, do: func(tt *ui.Tester) { scrollToText(tt, "Four edges") }},
		{name: "timebar-dark", dark: true, lens: true, page: pageTimeBar, do: func(tt *ui.Tester) { scrollToText(tt, "Four edges") }},
		{name: "timebar-drag", lens: true, page: pageTimeBar, do: func(tt *ui.Tester) {
			scrollToText(tt, "Four edges")
			dragTimeBar(tt)
		}},
		{name: "buttons", lens: true, page: pageButtons},
		{name: "cards", lens: true, page: pageCards},
		{name: "capsule", lens: true, page: pageCapsule},
		{name: "capsule-dark", dark: true, lens: true, page: pageCapsule},
		{name: "segmented", lens: true, page: pageSegmented},
		{name: "linechart", lens: true, page: pageLineChart, do: settleChart},
		{name: "barchart", lens: true, page: pageBarChart, do: settleChart},
		{name: "piechart", lens: true, page: pagePieChart, do: settleChart},
		{name: "table", lens: true, page: pageTable},
		{name: "pagination", lens: true, page: pagePagination},
		{name: "photo-gallery", page: pagePhotoGallery, dark: true, lens: true},
		{name: "picker-grid", page: pagePicker, lens: true, do: func(tt *ui.Tester) { scrollToText(tt, "Grouped palette") }},
		{name: "datepicker-meta", page: pageDatePicker, lens: true, do: func(tt *ui.Tester) { _ = tt.Click("Archive date") }},
		{name: "picker", lens: true, page: pagePicker},
		{name: "picker-dark", dark: true, lens: true, page: pagePicker},
		{name: "typography", page: pageTypography, lens: true},
		{name: "transitions", page: pageTransitions, dark: true, lens: true},
		{name: "filmstrip-chapters", page: pageFilmstrip, dark: true, lens: true, do: func(tt *ui.Tester) {
			scrollDown(tt)
			_ = tt.Focus("Lightbox photos")
			for range 8 {
				tt.Key(0, ui.KeyRight)
			}
			tt.Advance(time.Second)
		}},
		{name: "verticaltext", page: pageVerticalText, dark: true, lens: true},
		{name: "empty-illustration", page: pageEmpty},
		{name: "timebar-seasons", page: pageTimeBar, dark: true, do: func(tt *ui.Tester) { scrollToText(tt, "Seasonal timeline") }},
		{name: "photocard-favorites", page: pagePhotoCard, lens: true, do: func(tt *ui.Tester) { scrollToText(tt, "Favorite feedback") }},
		{name: "tagbar", lens: true, page: pageTagBar},
		{name: "tagbar-open", dark: true, lens: true, page: pageTagBar, do: func(tt *ui.Tester) {
			_ = tt.Click("All tags")
			tt.Advance(400 * time.Millisecond)
		}},
	}

	for _, s := range shots {
		app := newDemo()
		app.photo, app.photoDark = base.photo, base.photoDark
		app.appearance.Set(base.appearance.Peek())
		app.skin.Set(base.skin.Peek())
		app.backdrop.Set(backdropMesh)
		app.softwareLens = true
		if s.dark {
			app.appearance.Set(appearanceDark)
		}
		if s.liquid {
			app.skin.Set(skinLiquid)
		}
		if s.lens {
			app.skin.Set(skinLens)
		}
		if s.prism {
			app.backdrop.Set(backdropPrism)
		}
		if s.photo {
			app.backdrop.Set(backdropPhoto)
		}
		app.page.Set(s.page)
		tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{Now: shotEpoch})
		tt.SetScale(2)
		// The colors of a button ease over 150 ms; let them arrive.
		tt.Advance(250*time.Millisecond - testerRefresh)
		if s.do != nil {
			s.do(tt)
			tt.Advance(250*time.Millisecond - testerRefresh)
		}

		path := filepath.Join(dir, s.name+".jpg")
		err := writeJPEG(path, tt)
		tt.Close()
		if err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

// writeJPEG writes a frame of the gallery. The photograph's grain makes a PNG
// of these several megabytes, and a JPEG at 92 is a third of that.
func writeJPEG(path string, tt *ui.Tester) error {
	img := tt.Image()
	if img == nil {
		return fmt.Errorf("goglass: the tester drew no frame for %s", path)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 92}); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
}

// scrollDown scrolls the gallery to the card and the field.
func scrollDown(tt *ui.Tester) {
	tt.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 600)
	tt.Frame()
}

// scrollToText scrolls the gallery until the text is in the middle of the
// window, for a snapshot of the section it heads.
func scrollToText(tt *ui.Tester, text string) {
	const top = 150 // below the header, at the top of the page's scroll
	for range 8 {
		r, ok := tt.Find(text)
		if !ok {
			return
		}
		if r.Y < top+2 && r.Y > top-2 {
			return
		}
		tt.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, r.Y-top)
		tt.Frame()
	}
}

// hover moves the pointer to the middle of the element showing text.
func hover(tt *ui.Tester, text string) {
	if r, ok := tt.Find(text); ok {
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
}

// press holds the pointer down on the middle of the element showing text.
func press(tt *ui.Tester, text string) {
	if r, ok := tt.Find(text); ok {
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.Frame()
	}
}

// openRole clicks the popup button with the accessible name, for a select whose
// trigger shows no text to find.
func openRole(tt *ui.Tester, name string) {
	if info, ok := tt.AccessByRole(ui.RolePopUpButton, name); ok {
		r := info.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
	}
}

// pressSlider holds the pointer down on the middle of the slider with the
// accessible name, for a snapshot of its knob under a press.
func pressSlider(tt *ui.Tester, name string) {
	if info, ok := tt.AccessByRole(ui.RoleSlider, name); ok {
		r := info.Bounds
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.Frame()
	}
}

// pressRole holds the pointer down on the middle of the button with the
// accessible name, for an icon button that shows no text to find.
func pressRole(tt *ui.Tester, name string) {
	if info, ok := tt.AccessByRole(ui.RoleButton, name); ok {
		r := info.Bounds
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.Frame()
	}
}

// dragTimeBar holds the right-hand rail part way down the page, for a snapshot
// of a drag: the day's mark grown, its neighbours shading off, and the label.
func dragTimeBar(tt *ui.Tester) {
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline right")
	if !ok {
		return
	}
	r := info.Bounds
	x := r.X + r.W/2
	tt.Press(ui.Point{X: x, Y: r.Y + r.H*0.42}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: r.Y + r.H*0.58})
	tt.Frame()
}

// settleGauge lets the needle arrive and the scale finish its sweep before a
// snapshot shows them.
func settleGauge(tt *ui.Tester) {
	tt.Advance(750*time.Millisecond - testerRefresh)
}

// settleChart lets the chart entrance sweep finish completely before capturing.
func settleChart(tt *ui.Tester) {
	tt.Advance(900*time.Millisecond - testerRefresh)
}

// Advance includes a final 16 ms tester frame. Count it in the snapshot interval.
const testerRefresh = 16 * time.Millisecond

var shotEpoch = time.Unix(1000000, 0)

// centerUnknown advances the tester's clock until the bars of unknown length
// are in the middle of their tracks, for a snapshot that shows the segment.
// The snapshot's own settle of 250 ms comes after do.
func centerUnknown(tt *ui.Tester) {
	const period = 1400 * time.Millisecond // progress's own turn
	target := period/2 - 250*time.Millisecond
	phase := time.Duration(shotEpoch.Add(250*time.Millisecond+testerRefresh).UnixNano()) % period
	tt.Advance((target-phase+period)%period - testerRefresh)
}
