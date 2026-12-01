package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNavTimeBar(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(100, height/2, 0, 900)
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Time bar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	t.Logf("page=%d timebar=%d sidebar=%d iridescent=%d", app.page, pageTimeBar, pageSidebar, pageIridescent)
	if _, ok := tt.Find("Four edges"); !ok {
		t.Error("no time bar section on the page")
	}
}
