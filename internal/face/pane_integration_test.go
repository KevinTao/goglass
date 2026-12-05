package face_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
	"github.com/kevintao/goglass/components/barchart"
	"github.com/kevintao/goglass/components/command"
	"github.com/kevintao/goglass/components/drawer"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/navigator"
	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/components/stepper"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/toast"
	"github.com/kevintao/goglass/theme"
)

func TestZeroBlurSurfacesReduceTransparency(t *testing.T) {
	open := true
	selected, page := -1, 1
	navigation := 0
	value := float64(42)
	var field string
	tests := []struct {
		name  string
		build func(*ui.Context) ui.Element
		click string
		role  ui.Role
		label string
		y     float32
	}{
		{name: "accordion", build: func(c *ui.Context) ui.Element {
			return accordion.New(c, []accordion.Item{{Title: "Section"}}).Width(240)
		}},
		{name: "bar chart", build: func(c *ui.Context) ui.Element { return barchart.New(c, nil).Element }},
		{name: "command", build: func(c *ui.Context) ui.Element {
			return command.New(c, &open, []command.Item{{Label: "Run"}}).Element
		}},
		{name: "drawer", build: func(c *ui.Context) ui.Element {
			return drawer.New(c, &open, drawer.Title("Drawer"), drawer.Content(func() { ui.Box(c).Height(100) })).Element
		}},
		{name: "dropdown", click: "Choose", role: ui.RoleListBox, build: func(c *ui.Context) ui.Element {
			return dropdown.New(c, &selected, dropdown.Labels("First", "Second"), dropdown.Placeholder("Choose")).Width(180)
		}},
		{name: "empty state", build: func(c *ui.Context) ui.Element { return empty.New(c, "No results").Element }},
		{name: "gauge", y: 0.15, build: func(c *ui.Context) ui.Element { return gauge.New(c, &value, 0, 100).Width(220) }},
		{name: "input", build: func(c *ui.Context) ui.Element { return input.New(c, &field).Width(200) }},
		{name: "line chart", build: func(c *ui.Context) ui.Element { return linechart.New(c, nil).Element }},
		{name: "menu", click: "Actions", role: ui.RoleMenu, build: func(c *ui.Context) ui.Element {
			return menu.New(c, "Actions", []menu.Item{{Label: "Duplicate"}, {Label: "Delete"}}).Element
		}},
		{name: "navigator", label: "Module content", build: func(c *ui.Context) ui.Element {
			return navigator.New(c, &navigation, []navigator.Item{{Label: "Module", Body: func() {
				ui.Box(c).Size(140, 70).Label("Module content")
			}}}).Height(180)
		}},
		{name: "pagination", y: 0.12, build: func(c *ui.Context) ui.Element { return pagination.New(c, &page, 7).Element }},
		{name: "pie chart", build: func(c *ui.Context) ui.Element { return piechart.New(c, nil).Element }},
		{name: "popover", build: func(c *ui.Context) ui.Element {
			anchor := ui.ButtonBase(c).Size(100, 28)
			return popover.New(c, anchor, &open, func() { ui.Box(c).Height(80) }, popover.Width(170)).Element
		}},
		{name: "stepper", y: 0.23, build: func(c *ui.Context) ui.Element { return stepper.New(c, &value, 0, 100).Element }},
		{name: "table", build: func(c *ui.Context) ui.Element {
			return table.New(c, []table.Column{{Title: "Name"}}, nil).Element
		}},
		{name: "toast", build: func(c *ui.Context) ui.Element { return toast.New(c, "Message").Element }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens := theme.Light()
			tokens.Blur, tokens.ControlBlur = 0, 0
			themeUI := tokens.UI()
			black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
			backdrop := black
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Themed(c, themeUI).Fill().Background(backdrop).Padding(24).Children(func() {
					bounds = tc.build(c).LayoutBounds()
				})
			}, 720, 440)
			tt.SetScale(1)
			if tc.click != "" {
				if err := tt.Click(tc.click); err != nil {
					t.Fatal(err)
				}
			}
			sample := func() color.RGBA {
				t.Helper()
				tt.Advance(500 * time.Millisecond)
				tt.Frame()
				area := bounds
				if tc.role != ui.RoleAuto || tc.label != "" {
					info, ok := tt.AccessByRole(tc.role, tc.label)
					if tc.role == ui.RoleAuto {
						info, ok = tt.Access(tc.label)
					}
					if !ok {
						t.Fatalf("missing surface target %q", tc.label)
					}
					area = info.Bounds
				}
				y := tc.y
				if y == 0 {
					y = 0.54
				}
				xp, yp := int(area.X+0.8*area.W), int(area.Y+y*area.H)
				img := tt.Image()
				if area.W <= 0 || area.H <= 0 || xp < 0 || yp < 0 || xp >= img.Bounds().Dx() || yp >= img.Bounds().Dy() {
					t.Fatalf("cannot sample surface bounds %+v", area)
				}
				return img.RGBAAt(xp, yp)
			}
			translucentOnBlack := sample()
			backdrop = white
			translucentOnWhite := sample()
			if translucentOnBlack == translucentOnWhite {
				t.Fatalf("sample should show the backdrop through the regular surface, got %v", translucentOnBlack)
			}
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			opaqueOnWhite := sample()
			backdrop = black
			if opaqueOnBlack := sample(); opaqueOnBlack != opaqueOnWhite {
				t.Fatalf("surface should hide the backdrop under ReduceTransparency, got %v and %v", opaqueOnBlack, opaqueOnWhite)
			}
		})
	}
}
