package menu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/menu"
)

func TestOpenSelectAndCheckItem(t *testing.T) {
	open := false
	duplicated := 0
	showGrid := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			menu.New(c, "Actions", []menu.Item{
				{Label: "Duplicate", Group: "Edit", Shortcut: "⌘D", OnSelect: func() { duplicated++ }},
				{Label: "Show grid", Checked: &showGrid},
				{Label: "Delete", Divider: true, Destructive: true},
			}, menu.Open(&open))
		})
	}, 360, 260)

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open || !tt.HasText("Duplicate") || !tt.HasText("⌘D") {
		t.Fatalf("menu did not open: open=%v texts=%v", open, tt.Texts())
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if duplicated != 1 || open {
		t.Errorf("after Duplicate: duplicated=%d open=%v; want 1, false", duplicated, open)
	}

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	if err := tt.Click("Show grid"); err != nil {
		t.Fatal(err)
	}
	if !showGrid {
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
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					opts := append([]menu.Option{menu.Open(&open)}, tc.opts...)
					menu.New(c, tc.name, []menu.Item{{Label: "Copy"}}, opts...)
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
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				menu.New(c, "Actions", []menu.Item{{Label: "Copy"}, {Label: "Paste"}}, menu.Open(&open), menu.Pill(pill))
			})
		}, 300, 200)
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil || !tt.HasText("Copy") {
			t.Fatalf("pill=%v: menu did not render cleanly", pill)
		}
	}
}
