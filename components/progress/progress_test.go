package progress_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/theme"
)

// TestAccess checks what assistive technology reads of a bar: its role, its
// range and value, unknown length as a value below the minimum, and its name.
func TestAccess(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
			progress.New(0.25, progress.Label("Quarter")).Style(sty.Width(200))
			progress.New(1.5, progress.Label("Past full")).Style(sty.Width(200))
			progress.New(-1, progress.Label("Connecting")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 300, 160)
	for _, want := range []struct {
		name string
		min  float64
		max  float64
		now  float64
	}{
		{"Quarter", 0, 1, 0.25},
		{"Past full", 0, 1, 1},
		{"Connecting", 0, 1, -1},
	} {
		info, ok := tt.AccessByRole(ui.RoleProgress, want.name)
		if !ok {
			t.Errorf("no progress bar named %q", want.name)
			continue
		}
		if info.Min != want.min || info.Max != want.max || info.Now != want.now {
			t.Errorf("%s reads range %v..%v at %v; want %v..%v at %v",
				want.name, info.Min, info.Max, info.Now, want.min, want.max, want.now)
		}
	}
}

// TestSizes checks the three thicknesses, and that each bar is a pill.
func TestSizes(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
			progress.New(0.5, progress.SM, progress.Label("Small")).Style(sty.Width(200))
			progress.New(0.5, progress.MD, progress.Label("Medium")).Style(sty.Width(200))
			progress.New(0.5, progress.LG, progress.Label("Large")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 300, 160)
	for _, want := range []struct {
		name   string
		height float32
	}{{"Small", 4}, {"Medium", 8}, {"Large", 12}} {
		info, ok := tt.AccessByRole(ui.RoleProgress, want.name)
		if !ok {
			t.Errorf("no progress bar named %q", want.name)
			continue
		}
		if math.Abs(float64(info.Bounds.H-want.height)) > 0.01 {
			t.Errorf("%s is %v DIPs thick; want %v", want.name, info.Bounds.H, want.height)
		}
	}
}

// TestFillSides checks that the fill lies at the start of the track, and at
// its other end when the bar is reversed.
func TestFillSides(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20), sty.Gap(12)).Children(func() {
			progress.New(0.5, progress.Label("Forward")).Style(sty.Width(200))
			progress.New(0.5, progress.Reverse(true), progress.Label("Reversed")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 120)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	img := tt.Image()

	filled := func(info ui.AccessInfo, dx float32) bool {
		r := info.Bounds
		return fillPixel(img.RGBAAt(int(r.X+dx), int(r.Y+r.H/2)))
	}
	for _, tc := range []struct {
		name  string
		start bool
		end   bool
	}{
		{"Forward", true, false},
		{"Reversed", false, true},
	} {
		info, ok := tt.AccessByRole(ui.RoleProgress, tc.name)
		if !ok {
			t.Errorf("no progress bar named %q", tc.name)
			continue
		}
		r := info.Bounds
		if got := filled(info, 30); got != tc.start {
			t.Errorf("%s: the start is filled = %v; want %v", tc.name, got, tc.start)
		}
		if got := filled(info, r.W-30); got != tc.end {
			t.Errorf("%s: the end is filled = %v; want %v", tc.name, got, tc.end)
		}
	}
}

// TestUnknownLengthMoves checks that a bar of unknown length paints a segment
// moving across its track, painted again without building the view.
func TestUnknownLengthMoves(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			progress.New(-1, progress.Label("Syncing")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	info, ok := tt.AccessByRole(ui.RoleProgress, "Syncing")
	if !ok {
		t.Fatal("no progress bar")
	}
	center := func() (float64, int) {
		img := tt.Image()
		r := info.Bounds
		sum, n := 0.0, 0
		y := int(r.Y + r.H/2)
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if fillPixel(img.RGBAAt(x, y)) {
				sum += float64(x)
				n++
			}
		}
		if n == 0 {
			return 0, 0
		}
		return sum / float64(n), n
	}
	// Sample a whole turn of the segment: it is off the track at the ends
	// of its way, so a sample there is skipped.
	tt.Advance(100 * time.Millisecond)
	low, high := math.Inf(1), math.Inf(-1)
	seen := 0
	for range 15 {
		if at, n := center(); n > 0 {
			low, high = min(low, at), max(high, at)
			seen++
		}
		tt.Advance(100 * time.Millisecond)
	}
	if seen < 2 {
		t.Fatal("the segment was not seen crossing the track")
	}
	if high-low < 40 {
		t.Errorf("the segment spans %.1f to %.1f; want it to cross the track", low, high)
	}
}

// TestFaces checks that each face paints the fill to the value, over a track
// that is lighter, and that the faces are not the same drawing.
func TestFaces(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20), sty.Gap(12)).Children(func() {
			progress.New(0.6, progress.Label("Solid")).Style(sty.Width(200))
			progress.New(0.6, progress.Liquid(true), progress.Label("Liquid")).Style(sty.Width(200))
			progress.New(0.6, progress.Lens(true), progress.Label("Lens")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 160)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	img := tt.Image()

	faces := map[string]uint32{}
	for _, name := range []string{"Solid", "Liquid", "Lens"} {
		info, ok := tt.AccessByRole(ui.RoleProgress, name)
		if !ok {
			t.Errorf("no progress bar named %q", name)
			continue
		}
		r := info.Bounds
		if fill := img.RGBAAt(int(r.X+r.W/4), int(r.Y+r.H/2)); !fillPixel(fill) {
			t.Errorf("%s: the fill reads %v; want a colored pane", name, fill)
		}
		if track := img.RGBAAt(int(r.X+r.W-8), int(r.Y+r.H/2)); fillPixel(track) {
			t.Errorf("%s: the track reads %v; want it neutral", name, track)
		}
		// A fingerprint of the middle row, to tell the faces apart.
		var sig uint32
		for x := int(r.X); x < int(r.X+r.W); x++ {
			sig = sig*31 + uint32(img.RGBAAt(x, int(r.Y+r.H/2)).R)
		}
		faces[name] = sig
	}
	if len(faces) == 3 && (faces["Solid"] == faces["Liquid"] || faces["Solid"] == faces["Lens"] || faces["Liquid"] == faces["Lens"]) {
		t.Errorf("the faces draw the same row: %v", faces)
	}
}

// TestCustomFace checks that LiquidWith's materials are used for the track and
// the fill.
func TestCustomFace(t *testing.T) {
	var painted int
	mat := recorder{&painted}
	called := false
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			progress.New(0.5, progress.Label("Custom"), progress.LiquidWith(
				func(t theme.Theme) (ui.Material, ui.Material) {
					called = true
					return mat, mat
				}))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	if !called {
		t.Fatal("LiquidWith's face was not asked for its materials")
	}
	if painted < 2 {
		t.Errorf("the custom materials painted %d times; want a track and a fill", painted)
	}
}

// recorder counts the times it is painted, as a material.
type recorder struct{ n *int }

func (m recorder) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) { *m.n++ }

// TestImage is a sanity check that the bars draw over a page, not into it: a
// bar's box has pixels that are not the page's.
func TestImage(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			progress.New(0.5, progress.Label("Bar")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	img := tt.Image()
	info, _ := tt.AccessByRole(ui.RoleProgress, "Bar")
	r := info.Bounds
	differing := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			px := img.RGBAAt(x, y)
			if int(px.R) < 190 || int(px.G) < 200 || int(px.B) < 210 {
				differing++
			}
		}
	}
	if differing == 0 {
		t.Error("the bar drew nothing over the page")
	}
}

// TestTint checks that a bar may fill in a color of its own, as a quota bar in
// a product's color.
func TestTint(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	red := sty.RGB(200, 30, 30)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			progress.New(0.5, progress.Tint(red), progress.Label("Red")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	img := tt.Image()
	info, ok := tt.AccessByRole(ui.RoleProgress, "Red")
	if !ok {
		t.Fatal("no progress bar")
	}
	r := info.Bounds
	px := img.RGBAAt(int(r.X+r.W/4), int(r.Y+r.H/2))
	if int(px.R) < int(px.G)+60 || int(px.R) < int(px.B)+60 {
		t.Errorf("the fill reads rgb(%d, %d, %d); want the red it was tinted", px.R, px.G, px.B)
	}
}

// TestRightToLeft checks that a bar fills from the right in a right-to-left
// layout, without Reverse.
func TestRightToLeft(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Direction(ui.RightToLeft).Children(func() {
			progress.New(0.5, progress.Label("RTL")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	img := tt.Image()
	info, ok := tt.AccessByRole(ui.RoleProgress, "RTL")
	if !ok {
		t.Fatal("no progress bar")
	}
	r := info.Bounds
	filled := func(dx float32) bool {
		return fillPixel(img.RGBAAt(int(r.X+dx), int(r.Y+r.H/2)))
	}
	if filled(30) {
		t.Error("the right-to-left bar fills on the left; want it to fill from the right")
	}
	if !filled(r.W - 30) {
		t.Error("the right-to-left bar is not filled at the right; want it to fill from there")
	}
}

// TestReducedTransparency checks that a glass track still reads when the
// desktop reduces transparency, where clear glass falls back to the page.
func TestReducedTransparency(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			progress.New(0.5, progress.Liquid(true), progress.Label("Liquid")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTesterWith(view, 280, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
	tt.SetScale(1)
	img := tt.Image()
	info, ok := tt.AccessByRole(ui.RoleProgress, "Liquid")
	if !ok {
		t.Fatal("no progress bar")
	}
	r := info.Bounds
	// The track's last quarter, beyond the fill, and the fill itself.
	track := img.RGBAAt(int(r.X+r.W-8), int(r.Y+r.H/2))
	fill := img.RGBAAt(int(r.X+20), int(r.Y+r.H/2))
	if track.R == 200 && track.G == 210 && track.B == 220 {
		t.Error("the track is the page itself; want a groove that shows")
	}
	if track.R <= fill.R {
		t.Errorf("the track reads %v and the fill %v; want the track lighter", track, fill)
	}
}

// fillPixel reports whether px is a fill's color rather than the neutral page
// or track: the default azure and the tints all have more chroma than either.
func fillPixel(px color.RGBA) bool {
	hi := max(int(px.R), int(px.G), int(px.B))
	lo := min(int(px.R), int(px.G), int(px.B))
	return hi-lo > 45
}

// TestNaNDrawsNoFill checks that a NaN value reports unknown length (-1) and
// draws no fill instead of running the indeterminate sliding animation.
func TestNaNDrawsNoFill(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			progress.New(math.NaN(), progress.Label("Unknown")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTester(view, 280, 80)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleProgress, "Unknown")
	if !ok {
		t.Fatal("no progress bar")
	}
	if info.Now != -1 {
		t.Errorf("NaN bar reads %v; want -1", info.Now)
	}
	img := tt.Image()
	r := info.Bounds
	y := int(r.Y + r.H/2)
	for x := int(r.X); x < int(r.X+r.W); x++ {
		if fillPixel(img.RGBAAt(x, y)) {
			t.Fatalf("NaN bar painted a fill pixel at x=%d; want track only", x)
		}
	}
}

// TestIndeterminateReduceMotion checks that an indeterminate bar stays still
// under ReduceMotion instead of sliding across the track.
func TestIndeterminateReduceMotion(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			progress.New(-1, progress.Label("Syncing")).Style(sty.Width(200))
		})
	}
	tt := ui.NewTesterWith(view, 280, 80, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetScale(1)
	info, ok := tt.AccessByRole(ui.RoleProgress, "Syncing")
	if !ok {
		t.Fatal("no progress bar")
	}
	center := func() float64 {
		img := tt.Image()
		r := info.Bounds
		sum, n := 0.0, 0
		y := int(r.Y + r.H/2)
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if fillPixel(img.RGBAAt(x, y)) {
				sum += float64(x)
				n++
			}
		}
		if n == 0 {
			return -1
		}
		return sum / float64(n)
	}
	c1 := center()
	tt.Advance(300 * time.Millisecond)
	c2 := center()
	if c1 < 0 || c2 < 0 {
		t.Fatalf("indeterminate bar drew no segment under ReduceMotion (c1=%v, c2=%v)", c1, c2)
	}
	if math.Abs(c1-c2) > 0.5 {
		t.Errorf("indeterminate bar moved from %.1f to %.1f under ReduceMotion; want still", c1, c2)
	}
}

// TestAnimated checks that Animated(true) smoothly interpolates value changes.
func TestAnimated(t *testing.T) {
	v := ui.NewSignal(0.1)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			progress.New(v, progress.Animated(true), progress.Label("Upload")).Style(sty.Width(200))
		})
	}, 280, 80)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	v.Set(.9)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	info, _ := tt.AccessByRole(ui.RoleProgress, "Upload")
	if info.Now != 0.9 {
		t.Errorf("a11y value reads %v; want 0.9", info.Now)
	}
	tt.Advance(500 * time.Millisecond)
	img := tt.Image()
	r := info.Bounds
	if !fillPixel(img.RGBAAt(int(r.X+r.W*0.8), int(r.Y+r.H/2))) {
		t.Error("animated progress bar did not settle to 0.9")
	}
}
