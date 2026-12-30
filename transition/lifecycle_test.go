package transition

import (
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestReverseAndDispose(t *testing.T) {
	open, show := ui.NewSignal(false), ui.NewSignal(true)
	var tr Transition
	var done, interrupted []bool
	var front, back ui.Element
	live, clicks := 0, 0
	tt := ui.NewTester(func() {
		view := func(name string, ref *ui.Element, add int) func() {
			return func() {
				live++
				ui.OnCleanup(func() { live-- })
				*ref = ui.ButtonBase().Label(name).Style(sty.Width(150), sty.Height(50)).OnClick(func() { clicks += add })
			}
		}
		ui.Show(show.Get, func() {
			tr = New(open, view("Album", &front, 1), CrossFade(view("Cover", &back, 10)), Duration(time.Second), Easing(ui.Linear), nil,
				FocusTarget(func(on bool) ui.Element {
					if on {
						return front
					}
					return back
				}),
				OnEscape(func() { open.Set(false) }),
				OnComplete(func(on bool) { done = append(done, on) }),
				OnInterrupt(func(on bool) { interrupted = append(interrupted, on) }))
		})
	}, 300, 200)
	defer tt.Close()
	if live != 1 || !tr.Settled() || tr.Open() || tr.Progress() != 0 || len(done) > 0 || tr.Duration() != time.Second || tr.Easing()(.2) != .2 {
		t.Fatal("initial", live, done)
	}
	tt.Focus("Cover")
	open.Set(true)
	tt.Advance(350 * time.Millisecond)
	before := tr.Progress()
	if before < .25 || before > .45 || tr.Settled() || !tr.Open() || live != 2 || !tt.Focused("Album") {
		t.Fatal("opening", before, live, tt.AccessAll())
	}
	if _, ok := tt.AccessNamed("Cover"); ok {
		t.Fatal("outgoing still accessible")
	}
	tt.ClickAt(ui.Point{X: 24, Y: 20})
	if clicks != 1 {
		t.Fatal(clicks)
	}
	before = tr.Progress()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || tr.Progress() > before+.04 || tr.Progress() < before-.08 || !tt.Focused("Cover") {
		t.Fatal("escape", before, tr.Progress(), tt.AccessAll())
	}
	tt.Advance(100 * time.Millisecond)
	if tr.Progress() >= before {
		t.Fatal(tr.Progress())
	}
	tt.Resize(190, 140)
	open.Set(true)
	tt.Advance(time.Second)
	tt.Frame()
	if !slices.Equal(interrupted, []bool{true, false}) || !slices.Equal(done, []bool{true}) || live != 1 || tr.Progress() != 1 || !tr.Settled() {
		t.Fatal(interrupted, done, live, tr.Progress())
	}
	open.Set(false)
	tt.Advance(120 * time.Millisecond)
	show.Set(false)
	tt.Advance(time.Second)
	if live != 0 || len(done) != 1 {
		t.Fatal("unmounted", live, done)
	}
	show.Set(true)
	tt.Frame()
	if live != 1 || !tr.Settled() || tr.Progress() != 0 {
		t.Fatal(live, tr.Progress())
	}
	clean(t, tt)
}

func TestEffectsAndMotion(t *testing.T) {
	for _, effect := range []Effect{Fade, ScaleFade, Slide, Reveal, Collapse, 255} {
		open := ui.NewSignal(false)
		var tr Transition
		completed := 0
		tt := ui.NewTester(func() {
			tr = New(open, func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Shrink(0), sty.Height(80), sty.Background(sty.RGB(35, 80, 120)))
			}, effect, Duration(400*time.Millisecond), OnComplete(func(bool) { completed++ }))
		}, 300, 200)
		open.Set(true)
		tt.Advance(160 * time.Millisecond)
		if tr.Progress() <= 0 || tr.Progress() >= 1 || tr.Settled() {
			t.Fatal(effect, tr.Progress())
		}
		if h := tr.LayoutBounds().H; effect == Collapse && !(h > 0 && h < 80) {
			t.Fatal(effect, h)
		}
		tt.Resize(240, 150)
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if tr.Progress() != 1 || !tr.Settled() || tr.LayoutBounds().H != 80 || completed != 1 {
			t.Fatal(effect, tr.Progress(), tr.LayoutBounds(), completed)
		}
		open.Set(false)
		tt.Frame()
		if tr.Progress() != 0 || tr.LayoutBounds().H != 0 || completed != 2 {
			t.Fatal(effect, tr.Progress(), tr.LayoutBounds(), completed)
		}
		clean(t, tt)
		tt.Close()
	}
}

func TestImmediate(t *testing.T) {
	open := ui.NewSignal(false)
	completed := 0
	tt := ui.NewTester(func() {
		New(false, nil)
		New(true, func() { ui.Text("Static") }, Collapse)
		New(open, nil, Duration(-1), OnComplete(func(bool) { completed++ }))
	}, 200, 120)
	defer tt.Close()
	for i := range 6 {
		open.Set(i%2 == 0)
		tt.Frame()
	}
	if completed != 6 {
		t.Fatal(completed)
	}
	clean(t, tt)
}

func TestSharedPhoto(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 120, 60))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y := range 60 {
		for x := range 30 {
			img.Set(x, y, color.Black)
		}
	}
	bmp := ui.NewBitmap(img)
	box := ui.Rect{W: 300, H: 180}
	a := Photo{ID: "one", Image: bmp, Rect: ui.Rect{W: 60, H: 60}, Radius: 10}
	b := Photo{ID: "one", Image: bmp, Rect: ui.Rect{X: 100, W: 200, H: 120}, Radius: 4}
	if r, rad := interpolate(a, b, .5); r != (ui.Rect{X: 50, W: 130, H: 90}) || rad != 7 {
		t.Fatal(r, rad)
	}
	if !resolvePair("one", box, a, b).move {
		t.Fatal("matching ID")
	}
	for _, edit := range []func(*Photo){
		func(p *Photo) { p.ID = "two" }, func(p *Photo) { p.Zoomed = true }, func(p *Photo) { p.Offscreen = true },
		func(p *Photo) { p.Rect.X = -200 }, func(p *Photo) { p.Image = nil }, func(p *Photo) { p.Rect.W = 0 },
	} {
		test := a
		edit(&test)
		if resolvePair("one", box, test, b).move || resolvePair("one", box, b, test).move {
			t.Fatal(test)
		}
	}
	open, zoom := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		New(open, nil, Duration(time.Second), Easing(ui.Linear), SharedElement("one", func(r ui.Rect) (Photo, Photo) {
			end := b
			end.Zoomed = zoom.Get()
			end.Rect.W = r.W - 100
			return a, end
		})).Style(sty.Height(180), sty.Background(sty.RGB(0, 0, 0)))
	}, 300, 180)
	defer tt.Close()
	tt.Frame()
	white := func(x, y int) bool { r, _, _, _ := tt.Image().At(x, y).RGBA(); return r > 55000 }
	if white(0, 0) || !white(5, 30) || white(90, 30) {
		t.Fatal("cover crop or clip")
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	if !white(120, 40) || white(25, 30) {
		t.Fatal("interpolated rect")
	}
	zoom.Set(true)
	tt.Frame()
	if white(120, 40) {
		t.Fatal("zoom did not fade")
	}
	tt.Resize(360, 180)
	tt.Advance(time.Second)
	if !white(330, 40) {
		t.Fatal("resize")
	}
	clean(t, tt)
}

func TestStagger(t *testing.T) {
	if Stagger(.4, 1, 1, 4) != .4 || Stagger(.25, 0, 3, .5) != .5 || Stagger(.25, 1, 3, .5) != 0 || Stagger(1, 3, 3, .5) != 1 {
		t.Fatal("stagger")
	}
}

func TestInterruptedPress(t *testing.T) {
	open := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		button := func() {
			ui.ButtonBase().Style(sty.Width(120), sty.Height(48)).OnClick(func() { clicks++ })
		}
		New(open, button, CrossFade(button))
	}, 180, 100)
	defer tt.Close()
	point := ui.Point{X: 20, Y: 20}
	tt.PressButton(point, 0, 1)
	open.Set(true)
	tt.Advance(60 * time.Millisecond)
	tt.ReleaseButton(point, 0)
	if clicks != 0 {
		t.Fatal("carried the outgoing press across layers")
	}
	tt.ClickAt(point)
	if clicks != 1 {
		t.Fatal("incoming layer lost pointer input")
	}
	clean(t, tt)
}
