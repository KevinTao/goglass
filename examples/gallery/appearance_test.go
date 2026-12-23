package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestAppearanceKeepsSearchFocus(t *testing.T) {
	app := newDemo()
	app.page.Set(pageDataBrowser)
	app.backdrop.Set(backdropGrid)
	app.appearance.Set(appearanceAuto)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetDark(false)
	if err := tt.Click("Search services"); err != nil {
		t.Fatal(err)
	}
	tt.Type("api")
	check := func(dark bool) {
		t.Helper()
		tt.Advance(300 * time.Millisecond)
		if !tt.Focused("Search services") || app.dataBrowser.query.Peek() != "api" {
			t.Fatal("appearance change lost search focus or query")
		}
		if pixel := tt.Image().RGBAAt(8, 8); (pixel.R < 128) != dark {
			t.Fatalf("want dark=%t, backdrop pixel %v", dark, pixel)
		}
	}
	check(false)
	app.skin.Set(skinLens)
	check(false)
	app.skin.Set(skinSolid)
	check(false)
	tt.SetDark(true)
	check(true)
	app.appearance.Set(appearanceLight)
	check(false)
	app.appearance.Set(appearanceDark)
	tt.SetDark(false)
	check(true)
	app.appearance.Set(appearanceAuto)
	check(false)
}

func TestAppearanceKeepsPageScroll(t *testing.T) {
	app := newDemo()
	app.page.Set(pageButtons)
	app.appearance.Set(appearanceLight)
	tt := ui.NewTesterWith(app.view, width, 620, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	position := func() float32 {
		t.Helper()
		r, ok := tt.Find("Pill primary")
		if !ok {
			t.Fatal("missing page button")
		}
		return r.Y
	}
	tt.Advance(time.Second)
	start := position()
	tt.Scroll(ui.Point{X: width * .7, Y: 390}, 0, 220)
	tt.Advance(time.Second)
	scrolled := position()
	if scrolled >= start {
		t.Fatalf("expected scroll, got %v -> %v", start, scrolled)
	}
	for _, mode := range []int{appearanceDark, appearanceLight} {
		if err := tt.Click(appearanceNames[mode]); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if app.appearance.Peek() != mode || position() != scrolled {
			t.Fatalf("%s reset the page scroll", appearanceNames[mode])
		}
	}
}

// Compare a live switch and a fresh mount. Deliberately bypass the gallery
// header so a page cannot hide stale bindings behind a rebuilt parent.
func TestGalleryThemeSwitchMatrix(t *testing.T) {
	if os.Getenv("GOGLASS_RENDER_MATRIX") != "1" {
		t.Skip("set GOGLASS_RENDER_MATRIX=1 for all page and skin combinations")
	}
	custom := theme.Dark()
	custom.ControlRadius, custom.Radius = 2, 3
	custom.ControlBlur, custom.Blur, custom.Hairline = 0, 0, 3
	custom.Progress = sty.RGB(255, 0, 0)
	custom.MutedText = sty.RGB(245, 20, 50)
	custom.Foreground = sty.RGB(70, 250, 60)
	custom.Primary = sty.RGB(200, 0, 255)
	for _, tc := range []struct {
		name     string
		from, to theme.Theme
	}{
		{"LightToDark", theme.Light(), theme.Dark()},
		{"DarkToCustom", theme.Dark(), custom},
	} {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			for i, name := range pageNames {
				t.Run(fmt.Sprintf("%s/%s/%s", tc.name, skinNames[skin], name), func(t *testing.T) {
					render := func(change bool) *image.RGBA {
						app := newDemo()
						app.page.Set(i)
						app.skin.Set(skin)
						app.appearance.Set(appearanceDark)
						dest := tc.to.UI()
						initial := dest
						if change {
							initial = tc.from.UI()
						}
						local := ui.NewSignal(initial)
						mounts := 0
						tt := ui.NewTesterWith(func() {
							ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24), sty.Gap(22)).Children(func() {
								mounts++
								c := ui.Current()
								app.diagnostics.update(c)
								app.pageContent(c)
							})
						}, 900, 780, ui.TesterOptions{ReduceMotion: true})
						defer tt.Close()
						tt.SetScale(1)
						tt.Advance(600 * time.Millisecond)
						local.Set(dest)
						tt.Frame()
						tt.Advance(time.Second)
						if mounts != 1 || len(tt.OwnedWrites()) > 0 {
							t.Fatalf("page mounted %d times, owned writes %v", mounts, tt.OwnedWrites())
						}
						return tt.Image()
					}
					want, got := render(false), render(true)
					if want.Bounds().Empty() || want.Bounds() != got.Bounds() {
						t.Fatalf("unexpected image bounds %v, %v", want.Bounds(), got.Bounds())
					}
					// Allow small differences in rounding and antialiasing.
					n := 0
					bounds := want.Bounds()
					minX, minY := bounds.Max.X, bounds.Max.Y
					maxX, maxY := bounds.Min.X, bounds.Min.Y
					maxDelta := 0
					w := bounds.Dx()
					for j := 0; j < len(want.Pix); j += 4 {
						pixDelta := 0
						for k := 0; k < 3; k++ {
							d := int(want.Pix[j+k]) - int(got.Pix[j+k])
							if d < 0 {
								d = -d
							}
							if d > pixDelta {
								pixDelta = d
							}
						}
						if pixDelta > 12 {
							n++
							if pixDelta > maxDelta {
								maxDelta = pixDelta
							}
							px := (j / 4) % w
							py := (j / 4) / w
							if px < minX {
								minX = px
							}
							if py < minY {
								minY = py
							}
							if px > maxX {
								maxX = px
							}
							if py > maxY {
								maxY = py
							}
						}
					}
					if n != 0 {
						dir := t.TempDir()
						savePNG := func(name string, img *image.RGBA) string {
							p := filepath.Join(dir, name)
							if f, err := os.Create(p); err == nil {
								_ = png.Encode(f, img)
								_ = f.Close()
							}
							return p
						}
						wantPath := savePNG("want.png", want)
						gotPath := savePNG("got.png", got)
						t.Errorf("%d pixels differ from a fresh mount (maxDelta=%d bbox=[%d,%d]-[%d,%d] want=%s got=%s)",
							n, maxDelta, minX, minY, maxX, maxY, wantPath, gotPath)
					}
				})
			}
		}
	}
}

// Start on Lens so a static custom slider or date picker cannot pass by
// coincidentally matching the Solid default.
func TestGalleryLiveSkinSwitch(t *testing.T) {
	for _, sample := range []string{"Tinted", "Start date"} {
		t.Run(sample, func(t *testing.T) {
			render := func(initial, target int) []byte {
				t.Helper()
				app := newDemo()
				app.skin.Set(initial)
				tt := ui.NewTesterWith(func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(16)).Children(func() {
						c := ui.Current()
						if sample == "Tinted" {
							app.sliders(c)
						} else {
							app.deploymentFilterDialog(c, ui.ButtonBase(), &app.dataBrowser)
						}
					})
				}, 900, 780, ui.TesterOptions{ReduceMotion: true})
				defer tt.Close()
				tt.SetScale(1)
				tt.Frame()
				if sample == "Start date" {
					app.dataBrowser.dates.begin()
				}
				tt.Advance(time.Second)
				app.skin.Set(target)
				tt.Advance(time.Second)
				if _, ok := tt.Find(sample); !ok {
					t.Fatalf("%q not visible", sample)
				}
				return bytes.Clone(tt.Image().Pix)
			}
			want := render(skinSolid, skinSolid)
			if bytes.Equal(want, render(skinLens, skinLens)) {
				t.Fatal("skin has no visible effect")
			}
			if !bytes.Equal(want, render(skinLens, skinSolid)) {
				t.Fatal("live switch differs from fresh Solid mount")
			}
		})
	}
}
