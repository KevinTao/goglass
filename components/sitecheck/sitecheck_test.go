package sitecheck_test

import (
	"image/color"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sitecheck"
	"github.com/kevintao/goglass/theme"
)

func TestResults(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  sitecheck.Status
		latency time.Duration
		result  string
	}{
		{"normal", sitecheck.Normal, 846 * time.Millisecond, "846 ms · Normal"},
		{"slow", sitecheck.Slow, 1736 * time.Millisecond, "1736 ms · Slow"},
		{"timeout", sitecheck.Timeout, 3 * time.Second, "Timeout"},
		{"negative latency", sitecheck.Slow, -1, "Slow"},
		{"unknown", sitecheck.Status(255), 0, "Unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				sitecheck.New("Example", tc.status, tc.latency, nil).Style(sty.Width(124))
			}, 200, 80)
			if !tt.HasText(tc.result) {
				t.Fatalf("missing %q in %v", tc.result, tt.Texts())
			}
			if a, ok := tt.AccessByRole(ui.RoleGroup, "Example"); !ok || a.Description != tc.result || a.Focusable {
				t.Errorf("want a read-only result group describing %q, got %+v", tc.result, a)
			}
		})
	}
}

func TestCustomRow(t *testing.T) {
	const latency = 1736 * time.Millisecond
	const wantResult = "1736 ms · Slow"
	tt := ui.NewTester(func() {
		row := ui.Row().Style(sty.Width(232), sty.Padding(4, 8), sty.Gap(6), sty.Align(sty.Center))
		sitecheck.ApplySurface(row, sitecheck.Slow, nil).Children(func() {
			sitecheck.Dot(sitecheck.Slow)
			ui.Text("GitHub")
			ui.Spacer()
			sitecheck.Result(sitecheck.Slow, latency)
		})
	}, 252, 60)
	site, hasSite := tt.Find("GitHub")
	result, hasResult := tt.Find(wantResult)
	if !hasSite || !hasResult || site.X+site.W > result.X || site.Y >= result.Y+result.H || result.Y >= site.Y+site.H {
		t.Fatalf("want site and result on the same row, got %v and %v", site, result)
	}
	if tt.Image() == nil {
		t.Fatal("custom row failed to render")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []sitecheck.Option
	}{
		{"solid", []sitecheck.Option{sitecheck.Lens(true), sitecheck.Solid(true)}},
		{"liquid", []sitecheck.Option{sitecheck.Liquid(true)}},
		{"lens", []sitecheck.Option{sitecheck.Lens(true)}},
		{"custom", []sitecheck.Option{sitecheck.LiquidWith(customFace{})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Padding(16)).Children(func() {
					sitecheck.New("Example", sitecheck.Normal, 0, tc.opts...).Style(sty.Width(124))
				})
			}, 200, 80)
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				if tt.Image() == nil || !tt.HasText("0 ms · Normal") {
					t.Fatalf("dark=%v: tile failed to render", dark)
				}
			}
		})
	}
}

func TestReduceTransparency(t *testing.T) {
	for _, face := range []sitecheck.Option{sitecheck.Solid(true), sitecheck.Liquid(true), sitecheck.Lens(true), sitecheck.LiquidWith(customFace{})} {
		tt := ui.NewTester(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				for _, bg := range []sty.Color{sty.RGB(0, 0, 0), sty.RGB(255, 255, 255)} {
					ui.Column().Style(sty.Width(156), sty.Padding(16), sty.Background(bg)).Children(func() {
						sitecheck.New("Example", sitecheck.Timeout, 0, face).Style(sty.Width(124))
					})
				}
			})
		}, 312, 80)
		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		img := tt.Image()
		left := color.NRGBAModel.Convert(img.At(44, 20)).(color.NRGBA)
		right := color.NRGBAModel.Convert(img.At(200, 20)).(color.NRGBA)
		if left != right || left.A != 255 || left == (color.NRGBA{R: 255, A: 255}) {
			t.Errorf("reduced-transparency tile should be opaque with the default finish, got %v and %v", left, right)
		}
	}
}

type customFace struct{}

func (customFace) PaintMaterial(p *ui.Painter, r ui.Rect, _ [4]float32) {
	p.Fill(r, sty.RGB(255, 0, 0), 0)
}

func TestApplySurfaceFirstFrameThemeSwitch(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  sitecheck.Option
	}{
		{"Solid", sitecheck.Solid(true)},
		{"Liquid", sitecheck.Liquid(true)},
		{"Lens", sitecheck.Lens(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := theme.Light(), theme.Dark()
			a.Control = sty.RGB(255, 0, 0)
			b.Control = sty.RGB(0, 0, 255)
			local := ui.NewSignal(a.UI())
			tt := ui.NewTester(func() {
				ui.Themed(local).Children(func() {
					sitecheck.ApplySurface(ui.Box().Style(sty.Width(100), sty.Height(60)), sitecheck.Normal, tc.opt)
				})
			}, 130, 90)
			defer tt.Close()
			tt.Advance(time.Second)
			before := tt.Image().RGBAAt(25, 25)
			local.Set(b.UI())
			tt.Frame()
			first := tt.Image().RGBAAt(25, 25)
			tt.Frame()
			second := tt.Image().RGBAAt(25, 25)
			if first != second || first == before {
				t.Fatalf("%s ApplySurface painted stale color on first frame: first=%v second=%v", tc.name, first, second)
			}
		})
	}
}

func TestReactiveSkinSwitchesInPlace(t *testing.T) {
	skin := ui.NewSignal(theme.SkinSolid)
	lens := ui.NewSignal(false)
	var builds int
	tt := ui.NewTester(func() {
		builds++
		ui.Row().Style(sty.Gap(8), sty.Padding(12)).Children(func() {
			sitecheck.New("Google", sitecheck.Normal, 846*time.Millisecond, sitecheck.Skin(skin))
			sitecheck.New("GitHub", sitecheck.Slow, 1200*time.Millisecond, sitecheck.Lens(lens))
		})
	}, 320, 100)
	defer tt.Close()

	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("initial render returned nil image")
	}

	skin.Set(theme.SkinLiquid)
	lens.Set(true)
	tt.Frame()
	skin.Set(theme.SkinLens)
	lens.Set(false)
	tt.Frame()
	skin.Set(theme.SkinSolid)
	tt.Frame()

	if builds != 1 {
		t.Fatalf("sitecheck rebuilt %d times on skin change, want 1", builds)
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}
