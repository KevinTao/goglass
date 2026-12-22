//go:build ignore

// Run from the repository root with go run ./docs/glass-lab/probe.go <case>.
// Recorder measures CPU scene construction, without rasterizing the scene.
package main

import (
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/listbox"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func main() {
	cases := map[string]func(){"morph": morph, "labels": labels, "preview": preview, "concave": concave, "rows": rows, "uniforms": uniforms}
	if len(os.Args) != 2 || cases[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: go run ./docs/glass-lab/probe.go morph|labels|preview|concave|rows|uniforms")
		os.Exit(2)
	}
	cases[os.Args[1]]()
}

// Compare two runs with different labels at rest, while pressed and after release.
func capture(kind int, label string, k float32, reduceMotion bool) [][]byte {
	selected := ui.NewSignal(0)
	tt := ui.NewTesterWith(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(240, 240, 240))).Children(func() {
			switch kind {
			case 0:
				tabs.New(selected, tabs.Labels(label, "Next"), tabs.Equal(true), tabs.Lens(true)).Style(sty.Width(240))
			case 1:
				segmented.New(selected, segmented.Labels(label, "Next"), segmented.Equal(true), segmented.Lens(true)).Style(sty.Width(240))
			case 2:
				sidebar.New(selected, sidebar.Labels(label, "Next"), sidebar.Lens(true)).Style(sty.Width(240))
			}
		})
	}, 300, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduceMotion, ReduceTransparency: true}})
	tt.SetScale(k)
	tt.Advance(400 * time.Millisecond)
	var r ui.Rect
	for _, role := range []ui.AccessRole{ui.RoleTab, ui.RoleRadio, ui.RoleTreeItem} {
		if el, ok := tt.AccessByRole(role, label); ok {
			r = el.Bounds
			break
		}
	}
	if r.W == 0 {
		panic("item not found")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	var frames [][]byte
	save := func() { frames = append(frames, append([]byte(nil), tt.Image().Pix...)) }
	save()
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(300 * time.Millisecond)
	save()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
	save()
	return frames
}

func labels() {
	for j, kind := range []string{"Tabs", "Segmented", "Sidebar"} {
		for _, k := range []float32{1, 2} {
			for _, m := range []bool{false, true} {
				a, b := capture(j, "0000", k, m), capture(j, "8888", k, m)
				fmt.Printf("%s %.0fx reduceMotion=%t", kind, k, m)
				for i, frame := range a {
					n := 0
					for t := 0; t < len(frame); t += 4 {
						if frame[t] != b[i][t] || frame[t+1] != b[i][t+1] || frame[t+2] != b[i][t+2] {
							n++
						}
					}
					fmt.Print(" ", n)
				}
				fmt.Println()
			}
		}
	}
}

// Write a single 2x PNG to stdout. Redirect to a file.
func preview() {
	selected := ui.NewSignal(0)
	tt := ui.NewTesterWith(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(226, 232, 240))).Children(func() {
			tabs.New(selected, tabs.Labels("Overview", "Activity", "Settings"), tabs.Equal(true), tabs.Lens(true)).Style(sty.Width(320))
		})
	}, 360, 86, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	el, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		panic("missing tab")
	}
	r := el.Bounds
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	if err := png.Encode(os.Stdout, tt.Image()); err != nil {
		panic(err)
	}
}

// Bar 0 is a flat field, bar 1 is remote, bar 2 touches the left edge.
func concave() {
	for _, k := range []int{1, 2} {
		for _, mode := range []liquid.BezelProfile{liquid.BezelConcave, liquid.BezelCircle} {
			for _, bar := range []float32{0, 1, 2} {
				tt := ui.NewTester(func() {

					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(r, sty.RGB(20, 20, 20), 0)
						if bar == 1 {
							p.Fill(ui.Rect{X: 20, Y: 0, W: 16, H: 112}, sty.RGB(250, 20, 20), 0)
						}
						if bar == 2 {
							p.Fill(ui.Rect{X: 39, Y: 0, W: 1, H: 112}, sty.RGB(250, 20, 20), 0)
						}
						liquid.Material{Style: liquid.Clear, SoftwareLens: true, Bezel: 12, Refraction: 16, Dispersion: -1, BezelProfile: mode}.PaintMaterial(p, ui.Rect{X: 40, Y: 16, W: 100, H: 80}, [4]float32{8, 8, 8, 8})
					})
				}, 160, 112)
				tt.SetScale(float32(k))
				img := tt.Image()
				fmt.Printf("%dx %s bar%.0f R=", k, mode, bar)
				for j := 0; j < 6*k; j++ {
					fmt.Printf(" %d", img.RGBAAt(40*k+j, 56*k).R)
				}
				fmt.Println()
			}
		}
	}
}

// Render the same one-column dataset in two different controls. Count cell callbacks.
func rows() {
	for _, count := range []int{100, 1000, 5000} {
		rows := make([]table.Row, count)
		items := make([]listbox.Item, count)
		calls, selected := 0, ui.NewSignal(-1)
		for j := range rows {
			s := fmt.Sprintf("Item %d", j)
			rows[j] = table.Row{ID: s, Cells: []string{s}}
			items[j] = listbox.Item{ID: s, Label: s, Render: func(_ bool) { calls++; ui.Text(s) }}
		}
		cols := []table.Column{{Title: "Items", Render: func(index int) { calls++; ui.Text(rows[index].Cells[0]) }}}
		for _, kind := range []string{"Table", "Table fixed", "Listbox"} {
			rec := ui.NewRecorder(func() {

				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					switch kind {
					case "Table":
						table.New(cols, rows, table.MaxHeight(360), table.Lens(true))
					case "Table fixed":
						table.New(cols, rows, table.MaxHeight(360), table.FixedRowHeight(40), table.Lens(true))
					case "Listbox":
						listbox.New(selected, items, listbox.Columns(1), listbox.MaxHeight(360), listbox.Lens(true))
					}
				})
			}, ui.RecorderOptions{Width: 960, Height: 680})
			for i := 0; i < 5; i++ {
				rec.Frame(time.Duration(i)*time.Second/60, nil)
			}
			calls = 0
			f := rec.Frame(time.Second, nil)
			fmt.Printf("%d %s calls=%d ops=%d ", count, kind, calls, len(f.Ops))
			idx := 60
			result := testing.Benchmark(func(b *testing.B) {
				for range b.N {
					idx++
					rec.Frame(time.Duration(idx)*time.Second/60, nil)
				}
			})
			fmt.Printf("%d ns %d B %d allocs\n", result.NsPerOp(), result.AllocedBytesPerOp(), result.AllocsPerOp())
			rec.Close()
		}
	}
}

// Build N panes with a changing light angle. Hash the first frame before timing.
func uniforms() {
	for _, n := range []int{0, 1, 16, 64} {
		i := 0
		rec := ui.NewRecorder(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				for j := 0; j < n; j++ {
					material := liquid.Material{SoftwareLens: true, Style: liquid.Regular, Specular: true, AdaptiveRim: true, Fresnel: 0.4, LightAngle: float32(i % 180), Tint: sty.RGBA(40, 128, 239, 0.32)}
					material.PaintMaterial(p, ui.Rect{X: float32(j%8)*120 + 5, Y: float32(j/8)*72 + 5, W: 108, H: 60}, [4]float32{12, 12, 12, 12})
				}
			})
		}, ui.RecorderOptions{Width: 1920, Height: 1200, Scale: 2})
		frame := rec.Frame(0, nil)
		if len(frame.Effects) != n {
			panic(len(frame.Effects))
		}
		fmt.Printf("%d panes words=%x ", n, sha256.Sum256([]byte(fmt.Sprint(frame.Words))))
		result := testing.Benchmark(func(b *testing.B) {
			for range b.N {
				i++
				rec.Frame(time.Duration(i)*time.Second/60, nil)
			}
		})
		fmt.Printf("%d ns %d B %d allocs\n", result.NsPerOp(), result.AllocedBytesPerOp(), result.AllocsPerOp())
		rec.Close()
	}
}

// Compare the same geometry on either side of the Morph handoff.
func sampleMorph(dark, spec bool, scale, merge float32) (uint8, uint8) {
	th := theme.Light()
	if dark {
		th = theme.Dark()
	}
	tt := ui.NewTester(func() {

		ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(20, 20, 24), 0)
				liquid.Morph{
					Material: liquid.Material{Style: liquid.Regular, Refraction: 38, Bezel: 18, Specular: spec, SoftwareLens: true},
					From:     ui.Rect{X: 70, Y: 20, W: 80, H: 32}, FromRadii: [4]float32{16, 16, 16, 16},
					To: ui.Rect{X: 30, Y: 62, W: 160, H: 90}, ToRadii: [4]float32{18, 18, 18, 18},
					Merge: merge, ExcludeAnchor: true, Dispersion: 0.18,
				}.Paint(p)
			})
		})
	}, 220, 180)
	tt.SetScale(scale)
	img := tt.Image()
	k := int(scale)
	return img.RGBAAt(110*k, 152*k-1).R, img.RGBAAt(110*k, 107*k).R
}

func morph() {
	for _, dark := range []bool{false, true} {
		for _, spec := range []bool{false, true} {
			for _, k := range []float32{1, 2} {
				a, c := sampleMorph(dark, spec, k, 0.26)
				b, d := sampleMorph(dark, spec, k, 0.24)
				fmt.Printf("dark=%t spec=%t %.0fx rim %d -> %d center %d -> %d\n", dark, spec, k, a, b, c, d)
			}
		}
	}
}
