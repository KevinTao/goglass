package timebar_test

import (
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/timebar"
)

// pageColor is the plain ground every test stands a bar on, so that the clear
// rail reads lighter than it and its marks darker.
func pageColor() sty.Color { return sty.Oklch(0.90, 0.006, 265) }

func rng2026() timebar.Range {
	return timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local),
	}
}

func day2026(m time.Month, d int) time.Time {
	return time.Date(2026, m, d, 0, 0, 0, 0, time.Local)
}

// feed is a page of rows long enough to scroll, with a bar docked to an edge of
// it. The day and the container's state are the caller's.
func feed(day *ui.Signal[time.Time], r timebar.Range, dock timebar.Dock, scroll *ui.ScrollState, opts ...timebar.Option) func() {
	all := append([]timebar.Option{dock, timebar.Label("Timeline"), timebar.Scroll(scroll)}, opts...)
	scroller := func() {
		ui.ScrollView().Style(sty.Grow(1), sty.Height(sty.Fill)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(sty.Padding(12), sty.Gap(8)).Children(func() {
				for i := 0; i < 80; i++ {
					ui.Text(fmt.Sprintf("Entry %02d", i)).Style(sty.FontSize(13))
				}
			})
		})
	}
	return func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageColor())).Children(func() {
			switch dock {
			case timebar.Left:
				ui.Row().Style(sty.Grow(1)).Children(func() {
					timebar.New(day, r, all...)
					scroller()
				})
			case timebar.Right:
				ui.Row().Style(sty.Grow(1)).Children(func() {
					scroller()
					timebar.New(day, r, all...)
				})
			case timebar.Top:
				timebar.New(day, r, all...)
				scroller()
			case timebar.Bottom:
				scroller()
				timebar.New(day, r, all...)
			}
		})
	}
}

func barOf(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if !ok {
		t.Fatal("no bar named Timeline")
	}
	return info.Bounds
}

// ink reports a pixel clearly darker than the rail's clear glass.
func ink(c image.Point, img *image.RGBA) bool {
	r, g, b, _ := img.RGBAAt(c.X, c.Y).RGBA()
	lum := 0.2126*float64(r>>8) + 0.7152*float64(g>>8) + 0.0722*float64(b>>8)
	return lum < 200
}

// longestRun is the longest stretch of ink along a row (alongX) or a column
// between from and to, in image pixels.
func longestRun(img *image.RGBA, alongX bool, fixed, from, to int) int {
	best, run := 0, 0
	for i := from; i <= to; i++ {
		c := image.Point{X: fixed, Y: i}
		if alongX {
			c = image.Point{X: i, Y: fixed}
		}
		if ink(c, img) {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 0
		}
	}
	return best
}

// tickLen measures the mark at at DIPs along a bar's long axis: the longest
// stretch of ink across the rail, in image pixels. A vertical bar's marks run
// across its width, a horizontal bar's down its height.
func tickLen(t *testing.T, tt *ui.Tester, bar ui.Rect, vertical bool, at float32) int {
	t.Helper()
	img := tt.Image()
	const scale = 2
	best := 0
	if vertical {
		cy := int((bar.Y + at) * scale)
		x0, x1 := inImage(int(bar.X*scale)-1, 0, img.Bounds().Dx()),
			inImage(int((bar.X+bar.W)*scale)+1, 0, img.Bounds().Dx())
		for y := max(cy-3, 0); y <= cy+3 && y < img.Bounds().Dy(); y++ {
			if run := longestRun(img, true, y, x0, x1); run > best {
				best = run
			}
		}
		return best
	}
	cx := int((bar.X + at) * scale)
	y0, y1 := inImage(int(bar.Y*scale)-1, 0, img.Bounds().Dy()),
		inImage(int((bar.Y+bar.H)*scale)+1, 0, img.Bounds().Dy())
	for x := max(cx-3, 0); x <= cx+3 && x < img.Bounds().Dx(); x++ {
		if run := longestRun(img, false, x, y0, y1); run > best {
			best = run
		}
	}
	return best
}

// inImage keeps a row or column scan inside the frame, where a pixel outside it
// would read as ink.
func inImage(v, lo, hi int) int {
	return min(max(v, lo), hi-1)
}

// tickAt is the DIP a day stands at along a bar's long axis.
func tickAt(bar ui.Rect, vertical bool, days, day int) float32 {
	length := bar.W
	if vertical {
		length = bar.H
	}
	pad := min(float32(16), max(float32(4), length*0.06))
	span := max(length-2*pad, 0)
	if days <= 1 {
		return length / 2
	}
	return pad + float32(day)/float32(days-1)*span
}

// brightCount counts the near-white pixels in a box of the window, for the pill
// of a label: the page behind it is a step darker, and its rows of text darker
// still.
func brightCount(tt *ui.Tester, x, y, w, h int) int {
	img := tt.Image()
	n := 0
	for j := max(y, 0); j < y+h && j < img.Bounds().Dy(); j++ {
		for i := max(x, 0); i < x+w && i < img.Bounds().Dx(); i++ {
			r, g, b, _ := img.RGBAAt(i, j).RGBA()
			if r>>8 > 243 && g>>8 > 243 && b>>8 > 241 {
				n++
			}
		}
	}
	return n
}

// TestLayout checks the four docks: a bar runs its long axis along the edge it
// is docked to, its short axis at the size, and squares the corners on that
// border.
func TestLayout(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	for _, dock := range []timebar.Dock{timebar.Left, timebar.Right, timebar.Top, timebar.Bottom} {
		scroll := ui.NewScrollState()
		tt := ui.NewTester(feed(day, rng2026(), dock, scroll), 420, 600)
		tt.SetScale(1)
		tt.Advance(300 * time.Millisecond)
		bar := barOf(t, tt)
		vertical := dock == timebar.Left || dock == timebar.Right
		if vertical {
			if bar.W != 48 || bar.H != 600 {
				t.Errorf("%v: the bar is %vx%v; want 48x600", dock, bar.W, bar.H)
			}
		} else if bar.H != 48 || bar.W != 420 {
			t.Errorf("%v: the bar is %vx%v; want 420x48", dock, bar.W, bar.H)
		}
	}
}

// TestMonthTicks checks that the first of a month stands longer than the days
// around it.
func TestMonthTicks(t *testing.T) {
	r := timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 3, 31, 0, 0, 0, 0, time.Local),
	}
	day := ui.NewSignal(day2026(1, 10))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, r, timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	month := tickLen(t, tt, bar, true, tickAt(bar, true, 90, 59)) // March 1
	plain := tickLen(t, tt, bar, true, tickAt(bar, true, 90, 73)) // March 15
	if month <= plain {
		t.Errorf("the first of a month is %d px long, a day %d; want the month longer", month, plain)
	}
	if float64(month) < 1.25*float64(plain) {
		t.Errorf("the first of a month is %d px to a day's %d; want at least 1.25 times", month, plain)
	}
}

// TestGradient checks the wave: the chosen day's mark is the longest, and the
// marks either side shade off day by day until they rest.
func TestGradient(t *testing.T) {
	r := timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local),
	}
	day := ui.NewSignal(day2026(1, 16))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, r, timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	// The pointer on the day, so that the swell stands and the marks spread.
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + tickAt(bar, true, 31, 15)})
	tt.Advance(400 * time.Millisecond)
	// The marks move while the rail stretches, so they are read where they
	// stand: the longest is the day under the pointer, and the rest follow it.
	all := markLengths(t, tt, bar)
	best := 0
	for i, l := range all {
		if l > all[best] {
			best = i
		}
	}
	if len(all)-best < 9 {
		t.Fatalf("%d marks after the longest; want nine", len(all)-best)
	}
	lengths := all[best : best+9]

	// A curve, not a ladder: the fall from the day is steepest at first and
	// eases as it goes, then dies out entirely.
	step1, step2, step3 := lengths[0]-lengths[1], lengths[1]-lengths[2], lengths[2]-lengths[3]
	if step1 <= step2 || step2 <= step3 {
		t.Errorf("the marks %v fall in steps %d, %d, %d; want the fall to ease", lengths, step1, step2, step3)
	}
	if lengths[7] != lengths[8] {
		t.Errorf("seven marks out the marks are %d and %d; want the swell to have died", lengths[7], lengths[8])
	}

	// The pointer goes: the swell falls back onto the day the bar is on, and
	// only that mark stays long.
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + tickAt(bar, true, 31, 5)})
	tt.Advance(200 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(500 * time.Millisecond)
	current := tickLen(t, tt, bar, true, tickAt(bar, true, 31, 15))
	if current < 28 || current > 36 {
		t.Errorf("the day the bar is on is %d px long; want about 16 DIPs", current)
	}
	for _, d := range []int{14, 16, 5} {
		if l := tickLen(t, tt, bar, true, tickAt(bar, true, 31, d)); l > 16 {
			t.Errorf("the mark %d days away is %d px long; want a day's own length", d, l)
		}
	}
}

// TestDragScrolls checks that dragging the bar to a place scrolls the page
// there, and that the day arrives with it.
func TestDragScrolls(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	start := bar.Y + tickAt(bar, true, 365, 91)
	end := bar.Y + tickAt(bar, true, 365, 273)
	tt.Press(ui.Point{X: x, Y: start}, 0)
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x, Y: end})
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: end})
	tt.Advance(400 * time.Millisecond)

	if scroll.MaxY() <= 0 {
		t.Fatal("the page did not scroll")
	}
	if got, want := scroll.Y()/scroll.MaxY(), float32(0.75); math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("dragging to three quarters scrolled to %v of the page; want %v", got, want)
	}
	if want := day2026(10, 1); !sameDay(day.Peek(), want) {
		t.Errorf("the bar is on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// TestScrollDrivesBar checks the other way round: scrolling the page moves the
// bar to its day.
func TestScrollDrivesBar(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	if scroll.MaxY() <= 0 {
		t.Fatal("the page did not lay out")
	}
	scroll.ScrollTo(0, scroll.MaxY()/2)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if got, want := day.Peek().Format("2006-01-02"), "2026-07-02"; got != want {
		t.Errorf("half way down the page the bar is on %v; want %v", got, want)
	}

	// A wheel over the page moves it too, and the bar follows.
	tt.Scroll(ui.Point{X: 150, Y: 300}, 0, 300)
	tt.Advance(600 * time.Millisecond)
	if day.Peek().Before(time.Date(2026, 7, 2, 0, 0, 0, 0, time.Local)) {
		t.Errorf("scrolling on down left the bar on %v; want it to follow", day.Peek().Format("2006-01-02"))
	}
}

// TestNoEcho checks that the bar does not answer its own scroll: the day it
// wrote stays written.
func TestNoEcho(t *testing.T) {
	day := ui.NewSignal(day2026(6, 30))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	want := day.Peek()
	for i := 0; i < 12; i++ {
		tt.Frame()
	}
	if day.Peek() != want {
		t.Errorf("twelve still frames moved the bar from %v to %v", want.Format("2006-01-02"), day.Peek().Format("2006-01-02"))
	}
}

// TestKeyAnimates checks that a day chosen far away with the keys glides there
// rather than jumping: the page moves every frame, and never more than a step.
func TestKeyAnimates(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	before := scroll.Y()
	tt.Key(0, ui.KeyEnd)
	seen := map[float32]bool{before: true}
	steps := []float32{}
	last := before
	for i := 0; i < 24; i++ {
		tt.Advance(16 * time.Millisecond)
		seen[scroll.Y()] = true
		steps = append(steps, scroll.Y()-last)
		last = scroll.Y()
	}
	if len(seen) < 5 {
		t.Errorf("End moved the page in %d steps; want it to glide", len(seen))
	}
	total := scroll.Y() - before
	for i, step := range steps {
		if step < -0.01 {
			t.Fatalf("step %d went back up by %v", i, step)
		}
		if total != 0 && step/total > 0.4 {
			t.Errorf("step %d moved %v of a %v way; want smaller steps", i, step, total)
		}
	}
	if got, want := scroll.Y()/scroll.MaxY(), float32(1); math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("End left the page at %v; want the end", got)
	}
}

// TestKeyboard checks the keys: an arrow a day, Shift a week, Page a month,
// Home and End the ends.
func TestKeyboard(t *testing.T) {
	day := ui.NewSignal(day2026(1, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Timeline") {
		t.Fatal("the bar did not take the keyboard focus")
	}
	tt.Key(0, ui.KeyRight)
	if want := day2026(1, 16); !sameDay(day.Peek(), want) {
		t.Errorf("Right left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyRight)
	if want := day2026(1, 22); !sameDay(day.Peek(), want) {
		t.Errorf("Shift-Right left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	tt.Key(0, ui.KeyPageDown)
	if want := day2026(2, 22); !sameDay(day.Peek(), want) {
		t.Errorf("PageDown left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	tt.Key(0, ui.KeyPageUp)
	if want := day2026(1, 22); !sameDay(day.Peek(), want) {
		t.Errorf("PageUp left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	tt.Key(0, ui.KeyEnd)
	if want := day2026(12, 31); !sameDay(day.Peek(), want) {
		t.Errorf("End left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	tt.Key(0, ui.KeyHome)
	if want := day2026(1, 1); !sameDay(day.Peek(), want) {
		t.Errorf("Home left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// TestWheel checks that a notch of the wheel steps the bar a day, and takes the
// page with it.
func TestWheel(t *testing.T) {
	day := ui.NewSignal(day2026(3, 10))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	before := scroll.Y()
	tt.Scroll(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2}, 0, 60)
	tt.Advance(300 * time.Millisecond)
	if want := day2026(3, 11); !sameDay(day.Peek(), want) {
		t.Errorf("a notch of the wheel left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	if scroll.Y() == before {
		t.Error("the bar's day did not take the page with it")
	}
}

// TestHoverLabel checks the label: it comes after the pointer rests, writes the
// day under it, and goes when the pointer leaves.
func TestHoverLabel(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	seen := map[string]bool{}
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.Format(func(d time.Time) string {
		s := d.Format("2006-01-02")
		seen[s] = true
		return s
	})), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	at := tickAt(bar, true, 365, 45)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + at})
	tt.Advance(100 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if want := "2026-02-15"; !seen[want] {
		t.Errorf("the label never wrote %q; it wrote %v", want, seen)
	}
	region := func() int {
		return brightCount(tt, int((bar.X-160)*2), int((bar.Y+at-40)*2), 300, 120)
	}
	if n := region(); n < 400 {
		t.Errorf("the label drew %d light pixels beside the rail; want a pill", n)
	}
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(200 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if n := region(); n > 100 {
		t.Errorf("the label left %d light pixels after the pointer went; want it gone", n)
	}
}

// TestAccess checks what assistive technology reads: the bar is a slider over
// the days of the range, on the day it holds.
func TestAccess(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if !ok {
		t.Fatal("no bar named Timeline")
	}
	if info.Min != 0 || info.Max != 364 || info.Now != 165 {
		t.Errorf("the bar reads %v..%v at %v; want 0..364 at 165", info.Min, info.Max, info.Now)
	}
}

// TestDisabled checks that a disabled bar takes no press.
func TestDisabled(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.Disabled(true)), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	tt.Press(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H*0.8}, 0)
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H*0.8})
	tt.Advance(300 * time.Millisecond)
	if want := day2026(6, 15); !sameDay(day.Peek(), want) {
		t.Errorf("a disabled bar moved to %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// TestDST checks that a range counts the calendar's days, across a
// daylight-saving change and a leap year.
func TestDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone database")
	}
	day := ui.NewSignal(time.Date(2024, 6, 1, 0, 0, 0, 0, ny))
	r := timebar.Range{
		Start: time.Date(2024, 1, 1, 0, 0, 0, 0, ny),
		End:   time.Date(2024, 12, 31, 0, 0, 0, 0, ny),
	}
	var bar timebar.TimeBar
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { bar = timebar.New(day, r) })
	}, 200, 400)
	tt.Advance(200 * time.Millisecond)
	if got, want := bar.Days(), 366; got != want {
		t.Errorf("a leap year is %d days; want %d", got, want)
	}

	day2 := ui.NewSignal(time.Date(2024, 3, 9, 1, 30, 0, 0, ny))
	r2 := timebar.Range{
		Start: time.Date(2024, 3, 9, 0, 0, 0, 0, ny),
		End:   time.Date(2024, 3, 12, 0, 0, 0, 0, ny),
	}
	var bar2 timebar.TimeBar
	tt2 := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { bar2 = timebar.New(day2, r2) })
	}, 200, 400)
	tt2.Advance(200 * time.Millisecond)
	if got, want := bar2.Days(), 4; got != want {
		t.Errorf("March 9 to 12 is %d days; want %d", got, want)
	}
	// The value keeps the range's own midnight, whatever time it came with.
	if day2.Peek().Hour() != 0 || day2.Peek().Day() != 9 {
		t.Errorf("the day was kept as %v; want March 9 at midnight", day2.Peek())
	}
}

// TestResize checks that the bar keeps its day across a resize.
func TestResize(t *testing.T) {
	day := ui.NewSignal(day2026(4, 4))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	want := day.Peek()
	tt.Resize(float32(420), float32(800))
	tt.Advance(300 * time.Millisecond)
	if day.Peek() != want {
		t.Errorf("a resize moved the bar to %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	if bar := barOf(t, tt); bar.H != 800 {
		t.Errorf("after a resize the bar is %v tall; want 800", bar.H)
	}
}

// TestTopBarScrollsVertically checks the common page: a bar across the top that
// scrolls a page running down, with AxisY.
func TestTopBarScrollsVertically(t *testing.T) {
	day := ui.NewSignal(day2026(3, 1))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Top, scroll, timebar.AxisY), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	y := bar.Y + bar.H/2
	from := bar.X + tickAt(bar, false, 365, 90)
	to := bar.X + tickAt(bar, false, 365, 274)
	tt.Press(ui.Point{X: from, Y: y}, 0)
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: to, Y: y})
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: to, Y: y})
	tt.Advance(300 * time.Millisecond)
	if got, want := scroll.Y()/scroll.MaxY(), float32(0.75); math.Abs(float64(got-want)) > 0.02 {
		t.Errorf("a top bar scrolled the page to %v; want %v", got, want)
	}
	if !sameDay(day.Peek(), day2026(10, 2)) {
		t.Errorf("the top bar is on %v; want October 2", day.Peek().Format("2006-01-02"))
	}
}

// TestFloat checks a floating bar: all four corners round, and its length left
// to the caller.
func TestFloat(t *testing.T) {
	day := ui.NewSignal(day2026(2, 2))
	r := timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 3, 31, 0, 0, 0, 0, time.Local),
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageColor()), sty.Padding(20)).Children(func() {
			timebar.New(day, r, timebar.Bottom, timebar.Floating(true)).Style(sty.Width(300))
		})
	}, 420, 300)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	if bar.W != 300 || bar.H != 48 {
		t.Errorf("the floating bar is %vx%v; want 300x48", bar.W, bar.H)
	}

}

// sameDay reports whether two times are the same date.
func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// TestDecimation checks that a year's worth of days is not a wall of ink: only
// the days the rail has room for are drawn, with the months kept.
func TestDecimation(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	img := tt.Image()
	x0, x1 := int(bar.X*2), inImage(int((bar.X+bar.W)*2), 0, img.Bounds().Dx())
	y0, y1 := 200, 400 // 100 DIPs of the rail
	clusters, dark := 0, false
	for y := y0; y <= y1; y++ {
		on := false
		for x := x0; x <= x1; x++ {
			if ink(image.Point{X: x, Y: y}, img) {
				on = true
				break
			}
		}
		if on && !dark {
			clusters++
		}
		dark = on
	}
	// 100 DIPs of a year is about 65 days: without decimation that would be 65
	// marks; the rail draws them four days apart, a score or so.
	if clusters < 10 || clusters > 32 {
		t.Errorf("100 DIPs of a year hold %d marks; want the days thinned", clusters)
	}
	// February's first takes the nearest mark of the grid, three days to a mark
	// on a 600 DIP rail: the 30th.
	month := tickLen(t, tt, bar, true, tickAt(bar, true, 365, 30))
	plain := tickLen(t, tt, bar, true, tickAt(bar, true, 365, 45))
	if month <= plain {
		t.Errorf("the first of a month is %d px, a day %d; want the month longer", month, plain)
	}
}

// TestSeek checks that OnSeek reports each day the user chooses, and that a
// programmatic change does not.
func TestSeek(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	var seen []time.Time
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll,
		timebar.OnSeek(func(d time.Time) { seen = append(seen, d) })), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	tt.Press(ui.Point{X: x, Y: bar.Y + tickAt(bar, true, 365, 100)}, 0)
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x, Y: bar.Y + tickAt(bar, true, 365, 120)})
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: bar.Y + tickAt(bar, true, 365, 120)})
	tt.Advance(300 * time.Millisecond)
	if len(seen) == 0 {
		t.Fatal("a drag reported no day")
	}
	if want := day2026(5, 1); !sameDay(seen[len(seen)-1], want) {
		t.Errorf("the last seek was %v; want %v", seen[len(seen)-1].Format("2006-01-02"), want.Format("2006-01-02"))
	}
	before := len(seen)
	day.Set(day2026(8, 8)) // the app moves the bar itself
	tt.Advance(300 * time.Millisecond)
	if len(seen) != before {
		t.Errorf("the app's own change reported %d seeks; want none", len(seen)-before)
	}
	if want := day2026(8, 8); !sameDay(day.Peek(), want) {
		t.Fatalf("external selection %v was overwritten by scroll position %v", want, day.Peek())
	}
	if got, want := scroll.Y()/scroll.MaxY(), float32(219)/364; math.Abs(float64(got-want)) > 0.01 {
		t.Errorf("page after external move is %v of its range, want %v", got, want)
	}
}

// TestHoverPreviews checks that the pointer alone only previews a day: the
// label and the wave take it, the day and the page stay where they are until a
// press chooses it.
func TestHoverPreviews(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	x := bar.X + bar.W/2
	at := bar.Y + tickAt(bar, true, 365, 200)
	before := scroll.Y()

	tt.MoveTo(ui.Point{X: x, Y: at})
	tt.Advance(300 * time.Millisecond)
	if want := day2026(1, 1); !sameDay(day.Peek(), want) {
		t.Errorf("resting on the rail chose %v; want the day to stay %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	if scroll.Y() != before {
		t.Errorf("resting on the rail scrolled the page to %v; want it still", scroll.Y())
	}
	// The wave, however, is on the day under the pointer.
	if l := tickLen(t, tt, bar, true, tickAt(bar, true, 365, 200)); l < 30 {
		t.Errorf("the day under the pointer is %d px long; want the wave's longest", l)
	}

	tt.Press(ui.Point{X: x, Y: at}, 0)
	tt.Advance(400 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: at})
	tt.Advance(400 * time.Millisecond)
	if want := day2026(7, 20); !sameDay(day.Peek(), want) {
		t.Errorf("a press left the bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
	if scroll.MaxY() <= 0 {
		t.Fatal("the page did not lay out")
	}
	if got, want := scroll.Y()/scroll.MaxY(), float32(200)/364; math.Abs(float64(got-want)) > 0.02 {
		t.Errorf("the page is at %v; want %v", got, want)
	}
}

// TestFlush checks that the marks stand on the border the rail is docked to:
// flush with it on that side, and clear of the page on the other.
func TestFlush(t *testing.T) {
	for _, dock := range []timebar.Dock{timebar.Left, timebar.Right} {
		day := ui.NewSignal(day2026(6, 15))
		scroll := ui.NewScrollState()
		tt := ui.NewTester(feed(day, rng2026(), dock, scroll), 420, 600)
		tt.SetScale(2)
		tt.Advance(400 * time.Millisecond)
		bar := barOf(t, tt)
		img := tt.Image()
		y := int((bar.Y + tickAt(bar, true, 365, 5)) * 2)
		// A DIP inside the border the mark stands on, and 10 DIPs in, past the
		// end of a day's own 6 DIP mark.
		edge, inner := int((bar.X+1)*2), int((bar.X+10)*2)
		if dock == timebar.Right {
			edge, inner = int((bar.X+bar.W-1)*2), int((bar.X+bar.W-10)*2)
		}
		inked := func(x int) bool {
			for row := y - 2; row <= y+2; row++ {
				if ink(image.Point{X: x, Y: row}, img) {
					return true
				}
			}
			return false
		}
		if !inked(edge) {
			t.Errorf("%v: the mark does not reach the border", dock)
		}
		if inked(inner) {
			t.Errorf("%v: a day's mark crosses the rail to the page's side", dock)
		}
	}
}

// TestFaces checks that the marks are drawn in all three faces of the glass.
func TestFaces(t *testing.T) {
	for name, opt := range map[string]timebar.Option{
		"solid":             timebar.Solid(true),
		"liquid":            timebar.Liquid(true),
		"lens":              timebar.Lens(true),
		"empty custom face": timebar.LiquidWith(timebar.Face{}),
	} {
		day := ui.NewSignal(day2026(6, 15))
		scroll := ui.NewScrollState()
		tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, opt), 420, 600)
		tt.SetScale(2)
		tt.Advance(400 * time.Millisecond)
		bar := barOf(t, tt)
		if n := tickLen(t, tt, bar, true, tickAt(bar, true, 365, 5)); n < 10 {
			t.Errorf("%s: a day's mark is %d px long; want it drawn", name, n)
		}
		// The label wears the same face, and must draw without complaint.
		tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2})
		tt.Advance(300 * time.Millisecond)
	}
}

type testMaterial struct{ paints int }

func (m *testMaterial) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.paints++
	p.FillRadii(r, radii, sty.RGB(190, 30, 60))
}

func TestCustomFace(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tick, label := &testMaterial{}, &testMaterial{}
	active := sty.RGB(13, 57, 120)
	colors := make(map[sty.Color]bool)
	custom := timebar.Face{
		Tick: func(ink sty.Color) ui.Material {
			colors[ink] = true
			return tick
		},
		Label: label,
	}
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll,
		timebar.Lens(true), timebar.LiquidWith(custom), timebar.Tint(active), timebar.ShowToday(false)), 420, 600)
	tt.Advance(400 * time.Millisecond)
	if tick.paints == 0 || !colors[active] || len(colors) < 2 {
		t.Fatalf("expected custom tick material with active and inactive inks, got %d paints and inks %v", tick.paints, colors)
	}
	bar := barOf(t, tt)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2})
	tt.Advance(300 * time.Millisecond)
	if label.paints == 0 {
		t.Fatal("expected custom date label material to paint")
	}
	tickPaints, labelPaints := tick.paints, label.paints
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	if tick.paints != tickPaints || label.paints != labelPaints {
		t.Fatal("ReduceTransparency should use the Solid drawing in place of custom materials")
	}
}

func TestInitialLayoutPaintsTicks(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.Advance(100 * time.Millisecond)
	bar := barOf(t, tt)
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / 420
	y := int((bar.Y + tickAt(bar, true, 365, 5)) * scale)
	x0, x1 := int(bar.X*scale), int((bar.X+bar.W)*scale)-1
	for sample := y - 2; sample <= y+2; sample++ {
		if longestRun(img, true, sample, x0, x1) > 0 {
			return
		}
	}
	t.Fatal("expected the mounted rail to paint without an external invalidation")
}

// TestWaveOnDecimated checks that a rail too short for every day still shows
// the ladder: each mark drawn beside the day under the pointer stands 2 DIPs
// shorter than the one before it.
func TestWaveOnDecimated(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 240)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	// The rail is 240 DIPs for a year: seven days to a mark, so the wave can
	// only be read across the marks.
	const step = 7
	wave := 168 // a mark of the rail
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + tickAt(bar, true, 365, wave)})
	tt.Advance(200 * time.Millisecond)

	lengths := make([]int, 4)
	for i := range lengths {
		lengths[i] = tickLen(t, tt, bar, true, tickAt(bar, true, 365, wave+i*step))
	}
	if lengths[0] < 30 {
		t.Fatalf("the mark under the pointer is %d px long; want the wave's longest", lengths[0])
	}
	for i := 1; i < len(lengths); i++ {
		if lengths[i] >= lengths[i-1] {
			t.Fatalf("marks %v: want them shorter away from the day", lengths)
		}
	}
	// The day stands clear of its neighbour, and the swell is still falling by
	// the fourth mark, seven days apart as they are. A month's mark among them
	// stands on a longer base, so the steps after the first are read only for
	// their direction.
	if lengths[0]-lengths[1] < 6 {
		t.Errorf("marks %v: the neighbour is not clearly shorter than the day", lengths)
	}
	if lengths[3] > 32 {
		t.Errorf("marks %v: the swell has not eased by the fourth mark", lengths)
	}
}

// markRows is the top row of each mark drawn across a vertical rail.
func markRows(tt *ui.Tester, bar ui.Rect) []int {
	img := tt.Image()
	x0, x1 := int(bar.X*2), inImage(int((bar.X+bar.W)*2), 0, img.Bounds().Dx())
	rows := []int{}
	dark := false
	for y := 0; y < img.Bounds().Dy(); y++ {
		on := false
		for x := x0; x <= x1; x++ {
			if ink(image.Point{X: x, Y: y}, img) {
				on = true
				break
			}
		}
		if on && !dark {
			rows = append(rows, y)
		}
		dark = on
	}
	return rows
}

// TestEvenGaps checks that a thinned rail keeps its marks evenly spaced: a
// month's first takes the mark nearest it rather than opening a gap in the row.
func TestEvenGaps(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.ShowToday(false)), 420, 240)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	rows := markRows(tt, barOf(t, tt))
	if len(rows) < 40 {
		t.Fatalf("%d marks on a year's rail; want about fifty", len(rows))
	}
	minGap, maxGap := 1e9, 0.0
	for i := 1; i < len(rows); i++ {
		gap := float64(rows[i]-rows[i-1]) / 2
		minGap = math.Min(minGap, gap)
		maxGap = math.Max(maxGap, gap)
	}
	if maxGap-minGap > 1.2 {
		t.Errorf("the marks stand %.1f to %.1f DIP apart; want them even", minGap, maxGap)
	}
}

// TestLabelEdge checks that the label goes as far as the rail's end: it may
// stand half its own height from the border, not a fixed distance meant for a
// horizontal rail.
func TestLabelEdge(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + 3})
	tt.Advance(300 * time.Millisecond)

	img := tt.Image()
	x0, x1 := int((bar.X-160)*2), int((bar.X-5)*2)
	minY, maxY := 1<<30, -1
	for y := 0; y < int(bar.H*2); y++ {
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if r>>8 > 243 && g>>8 > 243 && b>>8 > 241 {
				minY = min(minY, y)
				maxY = max(maxY, y)
			}
		}
	}
	if minY == 1<<30 {
		t.Fatal("no label beside the rail")
	}
	if minY > 60 {
		t.Errorf("the label starts at %d px, %.0f DIP down the rail; want it at the top, half a pill in", minY, float64(minY)/2)
	}
	if maxY-minY > 60 {
		t.Errorf("the label is %d px tall; want a pill of one line", maxY-minY)
	}
}

// TestAutoHide checks a rail that keeps out of the way: it shows while its page
// scrolls or the pointer is on it, and goes two seconds after both stop.
func TestAutoHide(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll,
		timebar.AutoHide(true), timebar.ShowToday(false)), 420, 600)
	tt.SetScale(2)
	tt.Advance(400 * time.Millisecond)
	bar := barOf(t, tt)
	marks := func() int {
		img := tt.Image()
		n := 0
		for y := int(bar.Y * 2); y < int((bar.Y+bar.H)*2); y++ {
			for x := int(bar.X * 2); x < int((bar.X+bar.W)*2); x++ {
				if ink(image.Point{X: x, Y: y}, img) {
					n++
				}
			}
		}
		return n
	}
	if n := marks(); n > 4 {
		t.Fatalf("the rail shows %d ink pixels before anything woke it; want it hidden", n)
	}

	// A scroll wakes it.
	tt.Scroll(ui.Point{X: 150, Y: 300}, 0, 300)
	tt.Advance(400 * time.Millisecond)
	if n := marks(); n < 40 {
		t.Errorf("the rail shows %d ink pixels while the page scrolls; want it up", n)
	}
	// Two seconds after the scroll stops, it goes.
	tt.Advance(2600 * time.Millisecond)
	if n := marks(); n > 4 {
		t.Errorf("the rail still shows %d ink pixels after the page stopped; want it gone", n)
	}

	// The pointer wakes it, and leaving lets it go again.
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2})
	tt.Advance(300 * time.Millisecond)
	if n := marks(); n < 40 {
		t.Errorf("the rail shows %d ink pixels under the pointer; want it up", n)
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(2600 * time.Millisecond)
	if n := marks(); n > 4 {
		t.Errorf("the rail still shows %d ink pixels after the pointer went; want it gone", n)
	}
}

// TestTodayColour checks that the day the window is on is drawn in the progress
// color, and its neighbours in the days' own ink.
func TestTodayColour(t *testing.T) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -30)
	r := timebar.Range{Start: start, End: start.AddDate(0, 0, 60)}
	day := ui.NewSignal(start)
	scroll := ui.NewScrollState()
	tt := ui.NewTesterWith(feed(day, r, timebar.Right, scroll), 420, 600, ui.TesterOptions{Now: now})
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	img := tt.Image()

	// The bluest pixel on the mark of the day, and of the day before it.
	blueness := func(at float32) int {
		best := 0
		y := int((bar.Y + at) * 2)
		for dy := -2; dy <= 2; dy++ {
			for x := int((bar.X + bar.W - 7) * 2); x < int((bar.X+bar.W)*2); x++ {
				r8, _, b8, _ := img.RGBAAt(x, y+dy).RGBA()
				best = max(best, int(b8>>8)-int(r8>>8))
			}
		}
		return best
	}
	if got := blueness(tickAt(bar, true, 61, 30)); got < 40 {
		t.Errorf("today's mark is %d blue; want it in the progress color", got)
	}
	if got := blueness(tickAt(bar, true, 61, 29)); got > 20 {
		t.Errorf("yesterday's mark is %d blue; want a day's own ink", got)
	}
}

// markBlueness is how blue the mark at at stands: its blue over its red, in
// eight-bit channels.
func markBlueness(tt *ui.Tester, bar ui.Rect, at float32) int {
	img := tt.Image()
	best := 0
	y := int((bar.Y + at) * 2)
	for dy := -2; dy <= 2; dy++ {
		for x := int((bar.X + bar.W - 7) * 2); x < int((bar.X+bar.W)*2); x++ {
			r, _, b, _ := img.RGBAAt(x, y+dy).RGBA()
			best = max(best, int(b>>8)-int(r>>8))
		}
	}
	return best
}

// TestTodayOnThinnedRail checks that a rail too short for every day still
// shows today, on the mark nearest it.
func TestTodayOnThinnedRail(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	start := today.AddDate(0, 0, -29)
	r := timebar.Range{Start: start, End: start.AddDate(0, 0, 60)}
	day := ui.NewSignal(start)
	scroll := ui.NewScrollState()
	tt := ui.NewTesterWith(feed(day, r, timebar.Right, scroll), 420, 240, ui.TesterOptions{Now: now})
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	best := 0
	for _, idx := range []int{28, 29, 30} {
		best = max(best, markBlueness(tt, bar, tickAt(bar, true, 61, idx)))
	}
	if best < 40 {
		t.Errorf("the marks around today are %d blue at most; want today's in the progress color", best)
	}
}

// markLengths is the length of each mark drawn across a vertical rail, in the
// order they stand.
func markLengths(t *testing.T, tt *ui.Tester, bar ui.Rect) []int {
	t.Helper()
	rows := markRows(tt, bar)
	out := make([]int, len(rows))
	for i, y := range rows {
		out[i] = tickLen(t, tt, bar, true, float32(y)/2+1)
	}
	return out
}

// TestHoverSpreads checks the stretch: the marks spread toward the rail's ends
// while the pointer is on it, widening the gaps between them.
func TestHoverSpreads(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	span := func() int {
		rows := markRows(tt, bar)
		return rows[len(rows)-1] - rows[0]
	}
	before := span()
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2})
	tt.Advance(400 * time.Millisecond)
	after := span()
	if after <= before {
		t.Errorf("the marks cover %d px at rest and %d under the pointer; want them spread", before, after)
	}
	if float64(after) < 1.02*float64(before) {
		t.Errorf("the marks grew %d to %d px; want a visible spread", before, after)
	}
}

// TestHoverSpreadStaysInBounds checks that hovering near either end of the rail
// never pushes ticks outside the bar's bounds.
func TestHoverSpreadStaysInBounds(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.ShowToday(false)), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)

	for _, y := range []float32{bar.Y + 2, bar.Y + bar.H - 2} {
		tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: y})
		tt.Advance(400 * time.Millisecond)
		rows := markRows(tt, bar)
		if len(rows) < 20 {
			t.Fatalf("at y=%v got %d marks; want a full rail", y, len(rows))
		}
		lo := int(bar.Y * 2)
		hi := int((bar.Y + bar.H) * 2)
		if rows[0] < lo {
			t.Errorf("at y=%v first mark at %d px is above bar top %d px", y, rows[0], lo)
		}
		if rows[len(rows)-1] >= hi {
			t.Errorf("at y=%v last mark at %d px is past bar bottom %d px", y, rows[len(rows)-1], hi)
		}
	}
}

// TestDecimatedLastTickNoOverlap checks that when (days-1)%step == 1, the last
// tick does not collide with the previous tick.
func TestDecimatedLastTickNoOverlap(t *testing.T) {
	// 2024 is a leap year (366 days, last=365); at 240 DIPs step=7 -> 365%7 == 1.
	r := timebar.Range{
		Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.Local),
	}
	day := ui.NewSignal(time.Date(2024, 6, 15, 0, 0, 0, 0, time.Local))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, r, timebar.Right, scroll, timebar.ShowToday(false)), 420, 240)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	rows := markRows(tt, barOf(t, tt))
	if len(rows) < 40 {
		t.Fatalf("got %d marks; want ~52", len(rows))
	}
	lastGap := float64(rows[len(rows)-1]-rows[len(rows)-2]) / 2
	if lastGap < 3.0 {
		t.Errorf("last two marks are %.1f DIP apart; want no overlap", lastGap)
	}
}

// TestHoverFormatCacheNoThrash checks that hovering a different day from the
// selected day does not call Format on every frame.
func TestHoverFormatCacheNoThrash(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	calls := 0
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.Format(func(d time.Time) string {
		calls++
		return d.Format("2006-01-02")
	})), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + tickAt(bar, true, 365, 200)})
	tt.Advance(250 * time.Millisecond)
	before := calls
	for i := 0; i < 10; i++ {
		tt.Frame()
	}
	if calls != before {
		t.Errorf("Format was called %d extra times over 10 still hover frames; want 0", calls-before)
	}
}

// TestSmallThicknessBounds checks that a narrow Thickness keeps ticks inside
// the bar's width.
func TestSmallThicknessBounds(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.Thickness(10)), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	if bar.W != 10 {
		t.Fatalf("bar width is %v; want 10", bar.W)
	}
	if l := tickLen(t, tt, bar, true, tickAt(bar, true, 365, 165)); l > 20 {
		t.Errorf("selected mark is %d px long on a 10 DIP rail; want <= 20 px", l)
	}
}

// TestScrollInterruptsSeek checks that scrolling the page externally while a
// seek animation is running cancels the animation instead of fighting it.
func TestScrollInterruptsSeek(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Advance(48 * time.Millisecond)
	// User grabs the page and scrolls back near the top.
	scroll.ScrollTo(0, scroll.MaxY()*0.1)
	tt.Advance(300 * time.Millisecond)
	if got := scroll.Y() / scroll.MaxY(); got > 0.25 {
		t.Errorf("after external scroll to 0.1, page ended at %v; want user scroll to win", got)
	}
}

// TestHorizontalWheelDX checks that a horizontal rail responds to horizontal
// wheel/trackpad events (DX).
func TestHorizontalWheelDX(t *testing.T) {
	day := ui.NewSignal(day2026(3, 10))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Top, scroll, timebar.AxisY), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	tt.Scroll(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2}, 60, 0)
	tt.Advance(200 * time.Millisecond)
	if want := day2026(3, 11); !sameDay(day.Peek(), want) {
		t.Errorf("horizontal scroll left bar on %v; want %v", day.Peek().Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// TestKeyboardShowsLabel checks that navigating with the keyboard displays the
// date label pill and fades it out afterwards.
func TestKeyboardShowsLabel(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	at := tickAt(bar, true, 365, 166)
	region := func() int {
		return brightCount(tt, int((bar.X-160)*2), int((bar.Y+at-40)*2), 340, 120)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Advance(150 * time.Millisecond)
	if n := region(); n < 400 {
		t.Errorf("keyboard navigation drew %d light pixels; want label pill visible", n)
	}
	tt.Advance(1000 * time.Millisecond)
	if n := region(); n > 100 {
		t.Errorf("keyboard label left %d light pixels after timeout; want it faded out", n)
	}
}

// TestDynamicRangeReanchors checks that changing the Range updates the bar
// cleanly and clamps the value.
func TestDynamicRangeReanchors(t *testing.T) {
	r := ui.NewSignal(rng2026())
	day := ui.NewSignal(day2026(6, 15))
	var bar timebar.TimeBar
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Dynamic(func() { bar = timebar.New(day, r.Get(), timebar.Right, timebar.Label("Timeline")) })
		})
	}, 200, 400)
	tt.Advance(200 * time.Millisecond)
	if bar.Days() != 365 {
		t.Fatalf("initial days = %d; want 365", bar.Days())
	}
	// Narrow the range to June 2026.
	r.Set(timebar.Range{Start: day2026(6, 1), End: day2026(6, 30)})
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if bar.Days() != 30 {
		t.Fatalf("updated days = %d; want 30", bar.Days())
	}
	info, ok := tt.AccessByRole(ui.RoleSlider, "Timeline")
	if !ok {
		t.Fatal("missing slider")
	}
	if info.Max != 29 || info.Now != 14 {
		t.Errorf("after range change slider is 0..%v at %v; want 0..29 at 14", info.Max, info.Now)
	}
}

// TestLabelFitsLongText checks that the floating pill expands past a narrow
// vertical rail's width to display a full date string without truncation.
func TestLabelFitsLongText(t *testing.T) {
	day := ui.NewSignal(day2026(1, 1))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, rng2026(), timebar.Right, scroll, timebar.Format(func(d time.Time) string {
		return "Wed, Sep 30, 2026"
	})), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	at := tickAt(bar, true, 365, 180)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + at})
	tt.Advance(250 * time.Millisecond)

	img := tt.Image()
	minX, maxX := 1<<30, -1
	y0, y1 := int((bar.Y+at-20)*2), int((bar.Y+at+20)*2)
	for y := y0; y < y1; y++ {
		for x := int((bar.X - 180) * 2); x < int((bar.X+bar.W)*2); x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if r>>8 > 243 && g>>8 > 243 && b>>8 > 241 {
				minX = min(minX, x)
				maxX = max(maxX, x)
			}
		}
	}
	widthDIP := float64(maxX-minX) / 2
	if widthDIP < 95 {
		t.Errorf("label pill width is %.1f DIP; want >= 95 DIP to fit full date text", widthDIP)
	}
}

// TestScrollAnimatesActiveTick checks that when the page scrolls to a new day,
// the old active tick smoothly shrinks while the new active tick smoothly grows.
func TestScrollAnimatesActiveTick(t *testing.T) {
	r := timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 31, 0, 0, 0, 0, time.Local),
	}
	day := ui.NewSignal(day2026(1, 6)) // index 5
	scroll := ui.NewScrollState()
	tt := ui.NewTester(feed(day, r, timebar.Right, scroll, timebar.ShowToday(false)), 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)

	oldAt := tickAt(bar, true, 31, 5)
	newAt := tickAt(bar, true, 31, 20)
	oldBefore := tickLen(t, tt, bar, true, oldAt)
	newBefore := tickLen(t, tt, bar, true, newAt)
	if oldBefore < 28 || newBefore > 16 {
		t.Fatalf("initial lengths old=%d new=%d; want old ~32px, new ~12px", oldBefore, newBefore)
	}

	// Scroll to day index 20 (20/30 of the page).
	scroll.ScrollTo(0, scroll.MaxY()*20/30)
	tt.Frame()
	tt.Advance(32 * time.Millisecond)

	oldMid := tickLen(t, tt, bar, true, oldAt)
	newMid := tickLen(t, tt, bar, true, newAt)
	if oldMid >= oldBefore || oldMid <= 14 {
		t.Errorf("mid-animation old tick is %d px (was %d); want it shrinking smoothly", oldMid, oldBefore)
	}
	if newMid <= newBefore || newMid >= oldBefore {
		t.Errorf("mid-animation new tick is %d px (was %d); want it growing smoothly", newMid, newBefore)
	}

	tt.Advance(300 * time.Millisecond)
	oldAfter := tickLen(t, tt, bar, true, oldAt)
	newAfter := tickLen(t, tt, bar, true, newAt)
	if oldAfter > 16 {
		t.Errorf("settled old tick is %d px; want base ~12px", oldAfter)
	}
	if newAfter < 28 || newAfter > 36 {
		t.Errorf("settled new tick is %d px; want ~16 DIPs (32px)", newAfter)
	}
}

func TestMidnightGapKeepsCivilDate(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	day := func(d int) time.Time { return time.Date(2018, 11, d, 12, 0, 0, 0, loc) }
	v := ui.NewSignal(day(4))
	tt := ui.NewTester(func() { timebar.New(v, timebar.Range{Start: day(1), End: day(8)}, timebar.Top) }, 500, 140)
	defer tt.Close()
	tt.Frame()
	if !sameDay(v.Peek(), day(4)) || v.Peek().Hour() != 1 {
		t.Errorf("first valid time on Nov 4 = %v", v.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !sameDay(v.Peek(), day(5)) || v.Peek().Hour() != 0 {
		t.Errorf("next day = %v", v.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if !sameDay(v.Peek(), day(4)) {
		t.Errorf("return across gap = %v", v.Peek())
	}
}
