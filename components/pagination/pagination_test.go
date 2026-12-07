package pagination_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pagination"
)

func TestNavigationAndEllipsis(t *testing.T) {
	page := 1
	changes := 0
	var last int

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Children(func() {
			pagination.New(c, &page, 12, pagination.OnChange(func(p int) {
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
	if page != 2 || changes != 1 || last != 2 {
		t.Fatalf("expected page=2 changes=1 last=2, got %d %d %d", page, changes, last)
	}

	// Jump to last page directly.
	if err := tt.Click("Page 12"); err != nil {
		t.Fatal(err)
	}
	if page != 12 || changes != 2 {
		t.Fatalf("expected page=12 changes=2, got %d %d", page, changes)
	}

	// Next at last page should do nothing.
	_ = tt.Click("Next page")
	if page != 12 || changes != 2 {
		t.Fatalf("expected clamped at 12, got %d %d", page, changes)
	}
}

func TestDragGlassSliderSelectsPage(t *testing.T) {
	page := 1
	changes := 0
	var last int

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(24).Children(func() {
			pagination.New(c, &page, 5, pagination.OnChange(func(p int) {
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

	tt.Press(sx, sy)
	tt.Advance(120 * time.Millisecond) // allow glass lens bloom
	tt.Move((sx+ex)/2, sy)
	tt.Advance(60 * time.Millisecond)
	tt.Move(ex, ey)
	tt.Advance(80 * time.Millisecond)
	tt.Release(ex, ey)
	tt.Advance(250 * time.Millisecond)

	if page != 4 || changes != 1 || last != 4 {
		t.Fatalf("after dragging slider from Page 1 to Page 4: page=%d changes=%d last=%d; want 4, 1, 4",
			page, changes, last)
	}
}

func TestSizesAndSkins(t *testing.T) {
	page := 3
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(8).Children(func() {
			pagination.New(c, &page, 5, pagination.SM, pagination.Solid(true))
			pagination.New(c, &page, 5, pagination.MD, pagination.Liquid(true))
			pagination.New(c, &page, 5, pagination.LG, pagination.Lens(true))
		})
	}, 600, 220)

	if !tt.HasText("3") || tt.Image() == nil {
		t.Fatal("expected page 3 rendered")
	}
}

func TestPill(t *testing.T) {
	page := 2
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
				pagination.New(c, &page, 5, pagination.Solid(true), pagination.Pill(pill))
				pagination.New(c, &page, 5, pagination.Lens(true), pagination.Pill(pill))
			})
		}, 500, 160)
		if tt.Image() == nil || !tt.HasText("2") {
			t.Fatalf("pill=%v: pagination did not render cleanly", pill)
		}
	}
}
