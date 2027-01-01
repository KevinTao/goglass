package face_test

import (
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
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
		build func() ui.Element
		click string
		role  ui.AccessRole
		label string
		y     float32
	}{
		{name: "accordion", build: func() ui.Element {
			return accordion.New([]accordion.Item{{Title: "Section"}}).Style(sty.Width(240))
		}},
		{name: "bar chart", build: func() ui.Element { return barchart.New(nil).Element }},
		{name: "command", build: func() ui.Element {
			return command.New(ui.NewSignal(open), []command.Item{{Label: "Run"}}).Element
		}},
		{name: "drawer", build: func() ui.Element {
			return drawer.New(ui.NewSignal(open), drawer.Title("Drawer"), drawer.Content(func() { ui.Box().Style(sty.Height(100)) })).Element
		}},
		{name: "dropdown", click: "Choose", role: ui.RoleList, build: func() ui.Element {
			return dropdown.New(ui.NewSignal(selected), dropdown.Labels("First", "Second"), dropdown.Placeholder("Choose")).Style(sty.Width(180))
		}},
		{name: "empty state", build: func() ui.Element { return empty.New("No results").Element }},
		{name: "gauge", y: 0.15, build: func() ui.Element { return gauge.New(ui.NewSignal(value), 0, 100).Style(sty.Width(220)) }},
		{name: "input", build: func() ui.Element { return input.New(ui.NewSignal(field)).Style(sty.Width(200)) }},
		{name: "line chart", build: func() ui.Element { return linechart.New(nil).Element }},
		{name: "menu", click: "Actions", role: ui.RoleMenu, build: func() ui.Element {
			return menu.New("Actions", []menu.Item{{Label: "Duplicate"}, {Label: "Delete"}}).Element
		}},
		{name: "navigator", label: "Module content", build: func() ui.Element {
			return navigator.New(ui.NewSignal(navigation), []navigator.Item{{Label: "Module", Body: func() {
				ui.Box().Style(sty.Width(140), sty.Height(70)).Label("Module content")
			}}}).Style(sty.Height(180))
		}},
		{name: "pagination", y: 0.12, build: func() ui.Element { return pagination.New(ui.NewSignal(page), 7).Element }},
		{name: "pie chart", build: func() ui.Element { return piechart.New(nil).Element }},
		{name: "popover", build: func() ui.Element {
			anchor := ui.ButtonBase().Style(sty.Width(100), sty.Height(28))
			return popover.New(anchor, ui.NewSignal(open), func() { ui.Box().Style(sty.Height(80)) }, popover.Width(170)).Element
		}},
		{name: "stepper", y: 0.23, build: func() ui.Element { return stepper.New(ui.NewSignal(value), 0, 100).Element }},
		{name: "table", build: func() ui.Element {
			return table.New([]table.Column{{Title: "Name"}}, nil).Element
		}},
		{name: "toast", build: func() ui.Element { return toast.New("Message").Element }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens := theme.Light()
			tokens.Blur, tokens.ControlBlur = 0, 0
			themeUI := tokens.UI()
			black, white := sty.RGB(0, 0, 0), sty.RGB(255, 255, 255)
			backdrop := ui.NewSignal(black)
			var pane ui.Element
			tt := ui.NewTester(func() {

				ui.Themed(themeUI).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(backdrop), sty.Padding(24)).Children(func() {
					pane = tc.build()
				})
			}, 720, 440)
			defer tt.Close()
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
				area := pane.LayoutBounds()
				if tc.role != 0 || tc.label != "" {
					info, ok := tt.AccessByRole(tc.role, tc.label)
					if tc.role == 0 {
						info, ok = tt.AccessNamed(tc.label)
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
			backdrop.Set(white)
			translucentOnWhite := sample()
			if translucentOnBlack == translucentOnWhite {
				t.Fatalf("sample should show the backdrop through the regular surface, got %v", translucentOnBlack)
			}
			for _, prefs := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
				tt.SetPreferences(prefs)
				backdrop.Set(white)
				opaqueOnWhite := sample()
				backdrop.Set(black)
				if opaqueOnBlack := sample(); opaqueOnBlack != opaqueOnWhite {
					t.Errorf("surface should hide the backdrop (high contrast %t), got %v and %v", prefs.HighContrast, opaqueOnBlack, opaqueOnWhite)
				}
			}
			tt.SetPreferences(ui.Preferences{})
			if got := sample(); got != translucentOnBlack {
				t.Errorf("restoring preferences changed surface from %v to %v", translucentOnBlack, got)
			}
		})
	}
}
