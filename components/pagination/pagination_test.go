package pagination_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pagination"
)

func TestNavigationAndEllipsis(t *testing.T) {
	page := ui.NewSignal(1)
	changes := 0
	var last int

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			pagination.New(page, 12, pagination.OnChange(func(p int) {
				changes++
				last = p
			}))
		})
	}, 600, 120)

	if !tt.HasText("…") {
		t.Fatalf("expected ellipsis for 12 pages: %v", tt.Texts())
	}

	if err := tt.Click("Next page"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 2 || changes != 1 || last != 2 {
		t.Fatalf("expected page=2 changes=1 last=2, got %d %d %d", page.Peek(), changes, last)
	}

	// Jump to last page directly.
	if err := tt.Click("Page 12"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 12 || changes != 2 {
		t.Fatalf("expected page=12 changes=2, got %d %d", page.Peek(), changes)
	}

	// Next at last page should do nothing.
	_ = tt.Click("Next page")
	if page.Peek() != 12 || changes != 2 {
		t.Fatalf("expected clamped at 12, got %d %d", page.Peek(), changes)
	}
}

func TestDragGlassSliderSelectsPage(t *testing.T) {
	page := ui.NewSignal(1)
	changes := 0
	var last int

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(24)).Children(func() {
			pagination.New(page, 5, pagination.OnChange(func(p int) {
				changes++
				last = p
			}))
		})
	}, 600, 140)
	tt.Frame()

	p1, ok := tt.AccessByRole(ui.RoleButton, "Page 1")
	if !ok {
		t.Fatal("missing Page 1")
	}
	p4, ok := tt.AccessByRole(ui.RoleButton, "Page 4")
	if !ok {
		t.Fatal("missing Page 4")
	}

	sx, sy := p1.Bounds.X+p1.Bounds.W/2, p1.Bounds.Y+p1.Bounds.H/2
	ex, ey := p4.Bounds.X+p4.Bounds.W/2, p4.Bounds.Y+p4.Bounds.H/2

	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.Advance(120 * time.Millisecond) // allow glass lens bloom
	tt.MoveTo(ui.Point{X: (sx + ex) / 2, Y: sy})
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(ui.Point{X: ex, Y: ey})
	tt.Advance(80 * time.Millisecond)
	tt.Release(ui.Point{X: ex, Y: ey})
	tt.Advance(250 * time.Millisecond)

	if page.Peek() != 4 || changes != 1 || last != 4 {
		t.Fatalf("after dragging slider from Page 1 to Page 4: page=%d changes=%d last=%d; want 4, 1, 4",
			page.Peek(), changes, last)
	}
}

func TestSizesAndSkins(t *testing.T) {
	page := ui.NewSignal(3)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(16), sty.Gap(8)).Children(func() {
			pagination.New(page, 5, pagination.SM, pagination.Solid(true))
			pagination.New(page, 5, pagination.MD, pagination.Liquid(true))
			pagination.New(page, 5, pagination.LG, pagination.Lens(true))
		})
	}, 600, 220)

	if !tt.HasText("3") || tt.Image() == nil {
		t.Fatal("expected page 3 rendered")
	}
}

func TestPill(t *testing.T) {
	page := ui.NewSignal(2)
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
				pagination.New(page, 5, pagination.Solid(true), pagination.Pill(pill))
				pagination.New(page, 5, pagination.Lens(true), pagination.Pill(pill))
			})
		}, 500, 160)
		if tt.Image() == nil || !tt.HasText("2") {
			t.Fatalf("pill=%v: pagination did not render cleanly", pill)
		}
	}
}

type contrastTray struct{}

func (contrastTray) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	p.FillRadii(box, radii, sty.RGB(25, 25, 25))
}

// The thin lens leaves the page visible above and below the tray. A thick
// lens samples the dark tray all the way out to the raised rim.
func TestRaisedPageKeepsTrayEdgesVisible(t *testing.T) {
	const scale = 3
	for _, size := range []pagination.Size{pagination.SM, pagination.MD, pagination.LG} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(240, 240, 240))).Children(func() {
				pagination.New(ui.NewSignal(3), 5, size, pagination.LiquidWith(contrastTray{}))
			})
		}, 340, 100)
		tt.SetScale(scale)
		tt.Advance(time.Second)
		page, ok := tt.AccessByRole(ui.RoleButton, "Page 3")
		if !ok {
			t.Fatal("missing selected page")
		}
		tt.Press(page.Bounds.Center(), 0)
		tt.Advance(450 * time.Millisecond)
		tray, ok := tt.AccessByRole(ui.RoleNavigation, "Pagination")
		if !ok {
			t.Fatal("missing pagination bar")
		}
		img := tt.Image()
		x := int(page.Bounds.Center().X * scale)
		for _, sign := range []float32{-1, 1} {
			edge := tray.Bounds.Center().Y + sign*tray.Bounds.H/2
			outside := img.RGBAAt(x, int((edge+sign*2)*scale)).R
			inside := img.RGBAAt(x, int((edge-sign*4)*scale)).R
			if int(outside)-int(inside) < 100 {
				t.Errorf("%v: lost tray edge at y=%.1f, outside=%d inside=%d", size, edge, outside, inside)
			}
		}
		tt.Close()
	}
}

// The resting highlight mode must not change the raised lens.
func TestPaginationHighlightSoftwareFallback(t *testing.T) {
	mode := ui.NewSignal("flat")
	page := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(20), sty.Background(sty.RGB(130, 140, 150))).Children(func() {
			pagination.New(page, 3, pagination.Liquid(true), pagination.Highlight(mode))
		})
	}, 260, 100)
	defer tt.Close()
	tt.SetScale(1)
	tt.Advance(time.Second)
	item, ok := tt.AccessByRole(ui.RoleButton, "Page 2")
	if !ok {
		t.Fatal("missing selected page")
	}
	tt.Press(item.Bounds.Center(), 0)
	tt.Advance(time.Second)
	flat := tt.Image()
	mode.Set("glass")
	tt.Frame()
	glass := tt.Image()
	mode.Set("flat")
	tt.Frame()
	// At full bloom the lifted highlight is forced to Lens and cannot switch
	// between Flat and Glass while held.
	if !bytes.Equal(flat.Pix, glass.Pix) || !bytes.Equal(flat.Pix, tt.Image().Pix) {
		t.Fatal("lifted lens should not switch highlight mode while held")
	}
	tt.CancelPress()
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if page.Peek() != 2 || tt.FrameRequested() {
		t.Fatal("cancel did not return to the selected page at rest")
	}
}

func TestDragCommitsReleasePage(t *testing.T) {
	v := ui.NewSignal(1)
	tt := ui.NewTester(func() { pagination.New(v, 4) }, 500, 120)
	defer tt.Close()
	tt.Advance(time.Second)
	pos := func(i int) ui.Point {
		a, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprint("Page ", i))
		if !ok {
			t.Fatal(i)
		}
		b := a.Bounds
		return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	}
	x, y, z := pos(1), pos(2), pos(4)
	tt.Press(x, 0)
	tt.Advance(200 * time.Millisecond)
	tt.MoveTo(y)
	tt.Advance(100 * time.Millisecond)
	tt.Release(z)
	tt.Advance(time.Second)
	if v.Peek() != 4 {
		t.Errorf("released on 4, got %v", v.Peek())
	}
}
