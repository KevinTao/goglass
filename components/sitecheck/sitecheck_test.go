package sitecheck_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sitecheck"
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
			tt := ui.NewTester(func(c *ui.Context) {
				sitecheck.New(c, "Example", tc.status, tc.latency, nil).Width(124)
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
	tt := ui.NewTester(func(c *ui.Context) {
		row := ui.Row(c).Width(232).Padding(4, 8).Gap(6).AlignItems(ui.Center)
		sitecheck.ApplySurface(c, row, sitecheck.Slow, nil).Children(func() {
			sitecheck.Dot(c, sitecheck.Slow)
			ui.Text(c, "GitHub")
			ui.Spacer(c)
			sitecheck.Result(c, sitecheck.Slow, latency)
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
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(16).Children(func() {
					sitecheck.New(c, "Example", sitecheck.Normal, 0, tc.opts...).Width(124)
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
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Fill().Children(func() {
				for _, bg := range []ui.Color{ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)} {
					ui.Column(c).Width(156).Padding(16).Background(bg).Children(func() {
						sitecheck.New(c, "Example", sitecheck.Timeout, 0, face).Width(124)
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
	p.Fill(r, ui.RGB(255, 0, 0), 0)
}
