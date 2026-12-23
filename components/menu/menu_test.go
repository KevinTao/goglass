package menu_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/menu"
)

func TestOpenSelectAndCheckItem(t *testing.T) {
	open := ui.NewSignal(false)
	duplicated := 0
	showGrid := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			menu.New("Actions", []menu.Item{
				{Label: "Duplicate", Group: "Edit", Shortcut: "⌘D", OnSelect: func() { duplicated++ }},
				{Label: "Show grid", Checked: showGrid},
				{Label: "Delete", Divider: true, Destructive: true},
			}, menu.Open(open))
		})
	}, 360, 260)

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open.Peek() || !tt.HasText("Duplicate") || !tt.HasText("⌘D") {
		t.Fatalf("menu did not open: open=%v texts=%v", open.Peek(), tt.Texts())
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if duplicated != 1 || open.Peek() {
		t.Errorf("after Duplicate: duplicated=%d open=%v; want 1, false", duplicated, open.Peek())
	}

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	if err := tt.Click("Show grid"); err != nil {
		t.Fatal(err)
	}
	if !showGrid.Peek() {
		t.Error("check menu item did not toggle showGrid")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []menu.Option
	}{
		{"solid", []menu.Option{menu.Lens(true), menu.Solid(true)}},
		{"liquid", []menu.Option{menu.Liquid(true)}},
		{"lens", []menu.Option{menu.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]menu.Option{menu.Open(open)}, tc.opts...)
					menu.New(tc.name, []menu.Item{{Label: "Copy"}}, opts...)
				})
			}, 300, 200)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s menu drew nothing", tc.name)
			}
		})
	}
}

func TestPill(t *testing.T) {
	for _, pill := range []bool{true, false} {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
				menu.New("Actions", []menu.Item{{Label: "Copy"}, {Label: "Paste"}}, menu.Open(open), menu.Pill(pill))
			})
		}, 300, 200)
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil || !tt.HasText("Copy") {
			t.Fatalf("pill=%v: menu did not render cleanly", pill)
		}
	}
}

func TestTriggerReleasesPointer(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			menu.New("Actions", []menu.Item{{Label: "Copy"}}, menu.Open(open))
		})
	}, 360, 260)
	bounds := func() ui.Rect {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions")
		if !ok {
			t.Fatal("menu trigger missing")
		}
		return trigger.Bounds
	}
	tt.Advance(time.Second)
	before := bounds()
	point := before.Center()
	tt.Press(point, 0)
	tt.Advance(170 * time.Millisecond)
	point.X += 24
	tt.MoveTo(point)
	tt.Advance(180 * time.Millisecond)
	dragged := bounds()
	if dragged.Center().X <= before.Center().X+.1 || dragged.W <= before.W {
		t.Fatalf("menu trigger failed to follow the drag: %v to %v", before, dragged)
	}
	tt.Release(point)
	tt.Advance(time.Second)
	if after := bounds(); after != before {
		t.Fatalf("menu trigger did not return to rest: %v to %v", before, after)
	}
	if !open.Peek() {
		t.Fatal("releasing over the trigger did not open the menu")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not dismiss the menu")
	}
}

func TestDisableOpenMenuBlocksSelection(t *testing.T) {
	off := ui.NewSignal(false)
	open := ui.NewSignal(false)
	called := false
	tt := ui.NewTester(func() {
		menu.New("Actions", []menu.Item{{Label: "Copy", OnSelect: func() { called = true }}}, menu.Disabled(off), menu.Open(open))
	}, 360, 260)
	defer tt.Close()
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Copy") {
		t.Fatal("not open")
	}
	off.Set(true)
	tt.Frame()
	if open.Peek() {
		t.Fatal("open signal still set")
	}
	// Click during the exit transition if the item is still present.
	if tt.HasText("Copy") {
		_ = tt.Click("Copy")
	}
	tt.Advance(time.Second)
	if tt.HasText("Copy") {
		t.Fatal("disabled menu still open")
	}
	if called {
		t.Fatal("disabled menu allowed Copy")
	}
}
