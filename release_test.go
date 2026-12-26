package goglass_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/theme"
)

// Sample a patch inside the selected control. Its boundary is supposed to
// bounce, but the glass must not flash back over the label once it has faded.
func TestReleaseGlassSettlesOnce(t *testing.T) {
	for _, th := range []theme.Theme{theme.Dark(), theme.Light()} {
		for _, scale := range []float32{1, 2, 3} {
			if (!th.Dark || scale != 1) && os.Getenv("GOGLASS_RENDER_MATRIX") != "1" {
				continue
			}
			mode := "Light"
			if th.Dark {
				mode = "Dark"
			}
			t.Run(fmt.Sprintf("%s/%gx", mode, scale), func(t *testing.T) {
				testGlassRelease(t, th, scale)
			})
		}
	}
}

func testGlassRelease(t *testing.T, th theme.Theme, scale float32) {
	for name, skin := range map[string]theme.Skin{"Frost": theme.SkinDefault, "Solid": theme.SkinSolid, "Liquid": theme.SkinLiquid, "Lens": theme.SkinLens} {
		for _, tc := range []struct {
			widget    string
			highlight theme.HighlightMode
		}{
			{"tabs", ""}, {"segmented", ""}, {"sidebar", ""}, {"pagination", ""},
			{"slider", ""}, {"toggle", ""},
			{"slider", theme.HighlightGlass}, {"toggle", theme.HighlightGlass},
		} {
			widget := tc.widget
			if skin == theme.SkinDefault && widget != "tabs" && widget != "segmented" {
				continue
			}
			testName := widget + "/" + name
			if tc.highlight == theme.HighlightGlass {
				testName += "Glass"
			}
			t.Run(testName, func(t *testing.T) {
				index := 0
				if widget == "pagination" {
					index = 1
				}
				selected := ui.NewSignal(index)
				value := ui.NewSignal(.25)
				on := ui.NewSignal(false)
				role, first, last := ui.RoleTab, "One", "Two"

				tt := ui.NewTester(func() {
					ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(th.Background), sty.Padding(18)).Children(func() {
						switch widget {
						case "tabs":
							tabs.New(selected, []tabs.Item{{Label: first}, {Label: last}}, tabs.Skin(skin))
						case "segmented":
							role = ui.RoleRadio
							segmented.New(selected, segmented.Labels(first, last), segmented.Skin(skin), segmented.OnSelect(func(i int) { selected.Set(i) }))
						case "sidebar":
							role = ui.RoleTreeItem
							sidebar.New(selected, []sidebar.Item{{Label: first}, {Label: last}}, sidebar.Skin(skin)).Style(sty.Width(155))
						case "pagination":
							role, first, last = ui.RoleButton, "Page 1", "Page 3"
							pagination.New(selected, 3, pagination.Skin(skin))
						case "toggle":
							role, first, last = ui.RoleSwitch, "Power", "Power"
							toggle.New(on, toggle.Label(first), toggle.Skin(skin), toggle.Highlight(tc.highlight))
						case "slider":
							role, first, last = ui.RoleSlider, "Volume", "Volume"
							slider.New(value, 0, 1, slider.Label(first), slider.Skin(skin), slider.Highlight(tc.highlight)).Style(sty.Width(164))
						}
					})
				}, 240, 150)
				defer tt.Close()
				tt.SetScale(scale)
				tt.Advance(time.Second)
				point := func(label string) ui.Point {
					item, ok := tt.AccessByRole(role, label)
					if !ok {
						t.Fatal(label)
					}
					r := item.Bounds
					return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				}
				start, end := point(first), point(last)
				switch widget {
				case "slider":
					start.X -= 36
				case "toggle":
					start.X -= 11
					end.X += 11
				}
				tt.Press(start, 0)
				tt.Advance(250 * time.Millisecond)
				tt.MoveTo(end)
				tt.Advance(300 * time.Millisecond)
				tt.Release(end)
				end.X *= scale
				end.Y *= scale
				// Sample the tail of the optical fade while the elastic
				// geometry is still moving. Tester.Frame advances 16 ms.
				const firstFrame = 12
				var prev []byte
				var worst, when int
				for frame := 1; frame <= 40; frame++ {
					tt.Frame()
					if frame < firstFrame-1 {
						continue
					}
					img := tt.Image()
					patch := make([]byte, 0, 12*10*3)
					for y := int(end.Y) - 5; y < int(end.Y)+5; y++ {
						for x := int(end.X) - 6; x < int(end.X)+6; x++ {
							c := img.RGBAAt(x, y)
							patch = append(patch, c.R, c.G, c.B)
						}
					}
					if frame >= firstFrame {
						sum := 0
						for i, c := range patch {
							sum += max(int(c), int(prev[i])) - min(int(c), int(prev[i]))
						}
						if sum > worst {
							worst = sum
							when = frame
						}
					}
					prev = patch
				}
				switch widget {
				case "slider":
					if value.Peek() < .48 || value.Peek() > .52 {
						t.Fatal("slider did not reach midpoint")
					}
				case "toggle":
					if !on.Peek() {
						t.Fatal("toggle did not switch on")
					}
				case "pagination":
					if selected.Peek() != 3 {
						t.Fatal("page 3 not selected")
					}
				default:
					if selected.Peek() != 1 {
						t.Fatal("second item not selected")
					}
				}
				if worst > 4*len(prev) {
					t.Errorf("glass flashed on frame %d after release, mean channel delta %.2f", when, float64(worst)/float64(len(prev)))
				}
			})
		}
	}
}
