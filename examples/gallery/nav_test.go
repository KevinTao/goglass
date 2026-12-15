package main

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/tabs"
)

func TestNavTimeBar(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(100, height/2, 0, 900)
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Time bar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	t.Logf("page=%d timebar=%d sidebar=%d iridescent=%d", app.page, pageTimeBar, pageSidebar, pageIridescent)
	if _, ok := tt.Find("Four edges"); !ok {
		t.Error("no time bar section on the page")
	}
}

func TestNavigationLabelsWithReduceTransparency(t *testing.T) {
	for _, role := range []ui.Role{ui.RoleTab, ui.RoleRadio, ui.RoleTreeItem} {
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

func navigationLabelFrames(t *testing.T, role ui.Role, label string, scale float32, highContrast bool) []string {
	t.Helper()
	selected := 0
	prefs := ui.Preferences{ReduceTransparency: true, HighContrast: highContrast}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Background(ui.RGB(120, 120, 120)).Children(func() {
			switch role {
			case ui.RoleTab:
				tabs.New(c, &selected, tabs.Labels(label, "Next"), tabs.Equal(true), tabs.Lens(true)).Width(240)
			case ui.RoleRadio:
				segmented.New(c, selected, segmented.Labels(label, "Next"), segmented.Equal(true), segmented.Lens(true), segmented.OnSelect(func(i int) { selected = i })).Width(240)
			case ui.RoleTreeItem:
				sidebar.New(c, &selected, sidebar.Labels(label, "Next"), sidebar.Lens(true)).Width(240)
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
	tt.Press(x, y)
	tt.Advance(300 * time.Millisecond)
	save()
	if role == ui.RoleTreeItem {
		tt.Move(r.X-8, y)
	} else {
		tt.Move(x, r.Y-8)
	}
	tt.Advance(100 * time.Millisecond)
	save()
	tt.CancelPress()
	tt.Advance(time.Second)
	save()
	tt.Press(x, y)
	tt.Advance(300 * time.Millisecond)
	tt.Release(x, y)
	tt.Advance(time.Second)
	save()
	if selected != 0 {
		t.Errorf("selected = %d after cancel and release, want 0", selected)
	}
	return frames
}
