package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestTimeBarPage checks the page the time bars live on: a rail on each edge,
// each driving a page of its own.
func TestTimeBarPage(t *testing.T) {
	app := newDemo()
	app.page.Set(pageTimeBar)
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)
	for _, name := range []string{"Timeline left", "Timeline right", "Timeline top", "Timeline bottom", "Timeline auto", "Photo dates"} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
			t.Errorf("no %q rail", name)
		}
	}
	for i := range app.tbScrolls {
		if app.tbScrolls[i].MaxY() <= 0 {
			t.Errorf("page %d does not scroll: %+v", i, app.tbScrolls[i])
		}
	}
	for i, day := range app.tbDays {
		if day.Peek().Day() != 15 || day.Peek().Month() != time.June {
			t.Errorf("rail %d starts on %v; want June 15", i, day.Peek().Format("2006-01-02"))
		}
	}
	tt.Advance(300 * time.Millisecond)
	if tt.Image() == nil {
		t.Error("nothing drawn")
	}
}

// TestNavToTimeBar checks the sidebar reaches the page: its items are flat, in
// the order the page constants are declared, so a page added anywhere but the
// end has to move its constant with it.
func TestNavToTimeBar(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(ui.Point{X: 100, Y: height / 2}, 0, 900)
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Time bar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if app.page.Peek() != pageTimeBar {
		t.Fatalf("clicking Time bar opened page %d (%s); want %d", app.page.Peek(), pageNames[app.page.Peek()], pageTimeBar)
	}
	if _, ok := tt.Find("Four edges"); !ok {
		t.Error("the Time bar page shows no time bar section")
	}
}

// TestTimeBarsAreIndependent checks that each rail keeps the day of its own
// page: scrolling one panel moves its rail alone, and the four do not fight
// over a shared day.
func TestTimeBarsAreIndependent(t *testing.T) {
	app := newDemo()
	app.page.Set(pageTimeBar)
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(400 * time.Millisecond)

	left, ok := tt.AccessByRole(ui.RoleSlider, "Timeline left")
	if !ok {
		t.Fatal("no left rail")
	}
	right, ok := tt.AccessByRole(ui.RoleSlider, "Timeline right")
	if !ok {
		t.Fatal("no right rail")
	}
	t.Logf("left %+v right %+v", left.Bounds, right.Bounds)

	// A wheel over the left panel's page scrolls it, and its rail follows.
	before := app.tbDays[1].Peek()
	tt.Scroll(ui.Point{X: left.Bounds.X + left.Bounds.W + 100, Y: left.Bounds.Y + left.Bounds.H/2}, 0, 300)
	tt.Advance(700 * time.Millisecond)
	if app.tbDays[0].Peek().Month() == time.June && app.tbDays[0].Peek().Day() == 15 {
		t.Errorf("the left page scrolled but its rail stayed on June 15")
	}
	if app.tbDays[1].Peek() != before {
		t.Errorf("the left page's scroll moved the right rail to %v", app.tbDays[1].Peek().Format("2006-01-02"))
	}

	// The pointer on the right rail previews a day; a press takes it, and
	// leaves the other rails alone.
	leftDay := app.tbDays[0].Peek()
	x, y := right.Bounds.X+right.Bounds.W/2, right.Bounds.Y+right.Bounds.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(300 * time.Millisecond)
	if app.tbDays[1].Peek() != before {
		t.Errorf("the pointer alone chose %v on the right rail", app.tbDays[1].Peek().Format("2006-01-02"))
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Advance(400 * time.Millisecond)
	if app.tbDays[1].Peek().Month() == time.June && app.tbDays[1].Peek().Day() == 15 {
		t.Errorf("a press on the right rail did not take its day")
	}
	if app.tbDays[0].Peek() != leftDay {
		t.Errorf("the press on the right rail moved the left one to %v", app.tbDays[0].Peek().Format("2006-01-02"))
	}
}
