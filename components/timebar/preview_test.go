package timebar_test

import (
	"fmt"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/timebar"
	"github.com/kevintao/goglass/theme"
)

// A translucent tint alone preserves the stripes. Frost should remove their
// contrast inside the preview while leaving the rest of the page untouched.
func TestPreviewFrost(t *testing.T) {
	for _, skin := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		t.Run(skin.String(), func(t *testing.T) {
			blur := ui.NewSignal(26.0)
			mode := ui.NewSignal(theme.SurfaceGlass)
			tt := ui.NewTester(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					ui.Box().Style(sty.Grow(1), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(r, sty.RGB(0, 0, 0), 0)
						for x := float32(0); x < r.W; x += 16 {
							p.Fill(ui.Rect{X: x, W: 8, H: r.H}, sty.RGB(255, 255, 255), 0)
						}
					})
					timebar.New(ui.NewSignal(day2026(1, 1)), rng2026(), timebar.Skin(skin), timebar.PreviewBlur(blur), timebar.Surface(mode),
						timebar.Preview{Style: []sty.Attr{sty.Width(130), sty.Height(34)}, Content: func(ui.Reader[timebar.PreviewValue]) {}})
				})
			}, 300, 160)
			defer tt.Close()
			tt.SetScale(1)
			tt.Advance(300 * time.Millisecond)
			tt.MoveTo(ui.Point{X: 276, Y: 80})
			tt.Advance(400 * time.Millisecond)
			contrast := func(y int) int {
				tt.Frame()
				img := tt.Image()
				return int(img.RGBAAt(196, y).R) - int(img.RGBAAt(204, y).R)
			}
			if c := contrast(80); c < -6 || c > 6 {
				t.Errorf("frost left stripe contrast %d", c)
			}
			if c := contrast(24); c < 240 {
				t.Errorf("blur outside preview: contrast %d", c)
			}
			blur.Set(0)
			if c := contrast(80); c < 45 {
				t.Errorf("zero blur did not reveal stripes: contrast %d", c)
			}
			blur.Set(26)
			mode.Set(theme.SurfaceFlat)
			if c := contrast(80); c < 5 {
				t.Errorf("Flat sampled the backdrop: contrast %d", c)
			}
			mode.Set(theme.SurfaceGlass)
			for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
				tt.SetPreferences(prefs)
				if c := contrast(80); c != 0 {
					t.Errorf("opaque fallback left contrast %d", c)
				}
			}
		})
	}
}

func TestPreviewContentUpdatesInPlace(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	skin := ui.NewSignal(theme.SkinLens)
	gap := ui.NewSignal(12.0)
	show := ui.NewSignal(true)
	builds, seeks := 0, 0
	var content ui.Element
	var current ui.Reader[timebar.PreviewValue]
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, ui.NewScrollState(),
		timebar.Skin(skin), timebar.PreviewGap(gap), timebar.ShowPreview(show),
		timebar.OnSeek(func(time.Time) { seeks++ }),
		timebar.Format(func(day time.Time) string { return day.Format("2006-01-02") }),
		timebar.Preview{Content: func(v ui.Reader[timebar.PreviewValue]) {
			builds++
			current = v
			content = ui.Text(func() string { return "Date " + v.Get().Text })
		}},
	), 420, 600)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	tt.MoveTo(ui.Point{X: bar.X + 20, Y: 300})
	tt.Advance(350 * time.Millisecond)
	if builds != 1 || !tt.HasText("Date 2026-07-02") {
		t.Fatalf("builds=%d, texts=%v", builds, tt.Texts())
	}
	first := content.LayoutBounds()
	gap.Set(24)
	skin.Set(theme.SkinLiquid)
	tt.Advance(100 * time.Millisecond)
	if moved := first.X - content.LayoutBounds().X; moved < 11.95 || moved > 12.05 {
		t.Fatalf("preview moved %g, want 12", moved)
	}
	tt.MoveTo(ui.Point{X: bar.X + 20, Y: 10})
	tt.Advance(400 * time.Millisecond)
	visible := ui.Untrack(current.Get)
	if visible.Index >= 182 || !visible.Day.Equal(rng2026().Start.AddDate(0, 0, visible.Index)) || visible.Text != visible.Day.Format("2006-01-02") {
		t.Fatalf("preview is stale: %+v", visible)
	}
	if builds != 1 || seeks != 0 || day.Peek() != day2026(1, 1) {
		t.Fatalf("hover rebuilt or selected: builds=%d seeks=%d day=%v", builds, seeks, day.Peek())
	}
	show.Set(false)
	tt.Frame()
	if content.Valid() {
		t.Fatal("hidden preview still mounted")
	}
	show.Set(true)
	tt.Frame()
	if builds != 2 || !content.Valid() {
		t.Fatal("preview did not return during hover")
	}
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) > 0 {
		t.Fatalf("reactivity diagnostics: %v %v %v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
	}
}

func TestDiscretePreviewFollowsDrag(t *testing.T) {
	ticks := galleryTicks()
	active := ui.NewSignal(ticks[1].ID)
	tt := discreteTester(ui.NewSignalFunc(ticks, nil), active, 360, timebar.Preview{Content: func(value ui.Reader[timebar.PreviewValue]) {
		ui.Text(func() string {
			v := value.Get()
			return fmt.Sprintf("%d/%s/%t", v.Index, v.Tick.ID, v.Dragging)
		})
	}})
	defer tt.Close()
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	tt.Press(ui.Point{X: x, Y: 30}, 0)
	tt.MoveTo(ui.Point{X: x, Y: 350})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("4/undated/true") || active.Peek() != ticks[1].ID {
		t.Fatalf("unexpected discrete preview %v, active %q", tt.Texts(), active.Peek())
	}
	tt.Release(ui.Point{X: x, Y: 350})
}

func TestTickStyle(t *testing.T) {
	day := ui.NewSignal(day2026(1, 4))
	tt := ui.NewTester(feed(day, timebar.Range{Start: day2026(1, 1), End: day2026(1, 7)}, timebar.Right, ui.NewScrollState(),
		timebar.ShowToday(false), timebar.TickStyle{Length: 9, MonthLength: 13, ActiveLength: 20, Width: 2, ActiveWidth: 3,
			Color: sty.RGB(30, 30, 30), MonthColor: sty.RGB(45, 45, 45)},
	), 340, 420)
	defer tt.Close()
	tt.SetScale(2)
	tt.Advance(350 * time.Millisecond)
	bar := barOf(t, tt)
	for index, length := range map[int]int{0: 13, 1: 9, 3: 20} {
		if n := tickLen(t, tt, bar, true, tickAt(bar, true, 7, index)); n < length*2-2 || n > length*2+2 {
			t.Errorf("tick %d measures %d px, want %d", index, n, length*2)
		}
	}
}

func TestWidePreviewStaysInsideHorizontalRail(t *testing.T) {
	for _, dock := range []timebar.Dock{timebar.Top, timebar.Bottom} {
		t.Run(dock.String(), func(t *testing.T) {
			var text ui.Element
			tt := ui.NewTester(feed(ui.NewSignal(day2026(3, 5)), rng2026(), dock, ui.NewScrollState(),
				timebar.Preview{Content: func(value ui.Reader[timebar.PreviewValue]) {
					ui.Row().Style(sty.Gap(8)).Children(func() {
						ui.Box().Style(sty.Width(16), sty.Height(16))
						text = ui.Text(func() string { return "Selected date · " + value.Get().Text }).Style(sty.SingleLine(true))
					})
				}},
			), 400, 260)
			defer tt.Close()
			tt.Advance(300 * time.Millisecond)
			b := barOf(t, tt)
			for _, x := range []float32{b.X + 2, b.X + b.W - 2} {
				tt.MoveTo(ui.Point{X: x, Y: b.Y + b.H/2})
				tt.Advance(400 * time.Millisecond)
				tt.Frame()
				bounds := text.Bounds()
				if bounds.W < 140 || bounds.X < b.X+8 || bounds.X+bounds.W > b.X+b.W-8 {
					t.Fatalf("text bounds %+v outside rail %+v", bounds, b)
				}
			}
		})
	}
}
