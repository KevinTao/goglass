package main

import (
	"fmt"
	"image"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/toggle"
)

func scrollToSidebarItem(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("missing sidebar item %q", name)
	}
	tt.Scroll(ui.Point{X: 100, Y: height / 2}, 0, row.UnclippedBounds.Center().Y-height/2)
}

func TestNavTimeBar(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	scrollToSidebarItem(t, tt, "Time bar")
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Time bar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	t.Logf("page=%d timebar=%d sidebar=%d iridescent=%d", app.page.Peek(), pageTimeBar, pageSidebar, pageIridescent)
	if _, ok := tt.Find("Four edges"); !ok {
		t.Error("no time bar section on the page")
	}
}

func TestNavigationLabelsWithReduceTransparency(t *testing.T) {
	for _, role := range []ui.AccessRole{ui.RoleTab, ui.RoleRadio, ui.RoleTreeItem} {
		for _, scale := range []float32{1, 2} {
			for _, highContrast := range []bool{false, true} {
				name := fmt.Sprintf("%v/%gx/high-contrast=%t", role, scale, highContrast)
				t.Run(name, func(t *testing.T) {
					a := navigationLabelFrames(t, role, "0000", scale, highContrast)
					b := navigationLabelFrames(t, role, "8888", scale, highContrast)
					for i, stage := range []string{"rest", "held", "outside", "canceled", "released"} {
						if a[i] == b[i] {
							t.Errorf("%s: labels are indistinguishable", stage)
						}
					}
				})
			}
		}
	}
}

func navigationLabelFrames(t *testing.T, role ui.AccessRole, label string, scale float32, highContrast bool) []string {
	t.Helper()
	selected := ui.NewSignal(0)
	prefs := ui.Preferences{ReduceTransparency: true, HighContrast: highContrast}
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(120, 120, 120))).Children(func() {
			switch role {
			case ui.RoleTab:
				tabs.New(selected, tabs.Labels(label, "Next"), tabs.Equal(true), tabs.Lens(true)).Style(sty.Width(240))
			case ui.RoleRadio:
				segmented.New(selected, segmented.Labels(label, "Next"), segmented.Equal(true), segmented.Lens(true), segmented.OnSelect(func(i int) { selected.Set(i) })).Style(sty.Width(240))
			case ui.RoleTreeItem:
				sidebar.New(selected, sidebar.Labels(label, "Next"), sidebar.Lens(true)).Style(sty.Width(240))
			}
		})
	}, 300, 180, ui.TesterOptions{Preferences: prefs, Dark: highContrast})
	tt.SetScale(scale)
	tt.Advance(400 * time.Millisecond)
	el, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q", role, label)
	}
	r := el.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	region := image.Rect(int(r.X*scale), int(r.Y*scale), int((r.X+r.W)*scale), int((r.Y+r.H)*scale))
	var frames []string
	save := func() {
		img := tt.Image()
		var rgb []byte
		area := region.Intersect(img.Bounds())
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				c := img.RGBAAt(x, y)
				rgb = append(rgb, c.R, c.G, c.B)
			}
		}
		frames = append(frames, string(rgb))
	}
	save()
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(300 * time.Millisecond)
	save()
	if role == ui.RoleTreeItem {
		tt.MoveTo(ui.Point{X: r.X - 8, Y: y})
	} else {
		tt.MoveTo(ui.Point{X: x, Y: r.Y - 8})
	}
	tt.Advance(100 * time.Millisecond)
	save()
	tt.CancelPress()
	tt.Advance(time.Second)
	save()
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
	save()
	if selected.Peek() != 0 {
		t.Errorf("selected = %d after cancel and release, want 0", selected.Peek())
	}
	return frames
}

// A stacked tab that starts just outside the scroll viewport must show the
// whole grid icon once scrolled into view, including its lower-right tile.
func TestStackedSelectionAfterScroll(t *testing.T) {
	app := newDemo()
	app.page.Set(pageTabBars)
	app.appearance.Set(appearanceDark)
	app.skin.Set(skinLens)
	app.backdrop.Set(backdropMesh)
	app.softwareLens = true
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{Now: shotEpoch})
	defer tt.Close()
	tt.SetScale(2)
	tt.Advance(250*time.Millisecond - testerRefresh)
	scrollToText(tt, "Selection on glass")
	tt.Advance(250*time.Millisecond - testerRefresh)
	bar, ok := tt.AccessByRole(ui.RoleTabList, "Flat stacked tabs")
	if !ok {
		t.Fatal("missing flat selection example")
	}
	for _, tab := range tt.AccessAll() {
		if tab.Role != ui.RoleTab || tab.Name != "Overview" || !bar.Bounds.Contains(tab.Bounds.Center()) {
			continue
		}
		img := tt.Image()
		x, y := int(tab.Bounds.Center().X*2), int(tab.Bounds.Y*2)
		bright := 0
		for dx := 1; dx < 16; dx++ {
			for dy := 18; dy < 34; dy++ {
				if img.RGBAAt(x+dx, y+dy).R > 190 {
					bright++
				}
			}
		}
		if bright < 20 {
			t.Fatalf("stacked grid icon clipped after scrolling: %d bright pixels", bright)
		}
		return
	}
	t.Fatal("missing selected tab")
}

func TestGalleryHighlightPicker(t *testing.T) {
	app := newDemo()
	app.page.Set(pageTabBars)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	for _, step := range []struct {
		page int
		name string
		want tabs.HighlightMode
	}{
		{pageTabBars, "Glass", tabs.Glass},
		{pageSegmented, "Flat", segmented.Flat},
		{pageSidebar, "Glass", sidebar.Glass},
		{pagePagination, "Flat", pagination.Flat},
		{pageTable, "Glass", table.Glass},
		{pageSlider, "Flat", slider.Flat},
		{pageSwitch, "Glass", toggle.Glass},
		{pageSelects, "Flat", tabs.Flat},
		{pageCommand, "Glass", tabs.Glass},
		{pageListbox, "Flat", tabs.Flat},
		{pageProgress, "Glass", tabs.Glass},
		{pageCapsule, "Flat", tabs.Flat},
	} {
		app.page.Set(step.page)
		tt.Advance(300 * time.Millisecond)
		btn, ok := tt.AccessByRole(ui.RoleButton, step.name)
		if !ok || btn.Offscreen {
			t.Fatal("missing highlight button", step.name)
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		if got := app.highlight.Peek(); got != step.want {
			t.Fatalf("clicked %s, got %q", step.name, got)
		}
	}
}
