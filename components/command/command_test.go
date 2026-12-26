package command_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/command"
)

func TestCommandClickAndSelect(t *testing.T) {
	open := ui.NewSignal(true)
	chosen := -1
	called := ""
	items := []command.Item{
		{Group: "Navigation", Label: "Open Settings", Shortcut: "⌘,", OnSelect: func() { called = "settings" }},
		{Group: "Navigation", Label: "Switch Theme", Description: "Toggle light and dark", Shortcut: "⌘T", OnSelect: func() { called = "theme" }},
		{Group: "Actions", Label: "Deploy Release", Disabled: true},
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			command.New(open, items, command.OnSelect(func(i int) { chosen = i }))
		})
	}, 800, 600)
	tt.Advance(250 * time.Millisecond)

	if !tt.HasText("Open Settings") || !tt.HasText("Switch Theme") {
		t.Fatalf("expected command items: %v", tt.Texts())
	}
	if err := tt.Click("Switch Theme"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("expected palette closed after selecting item")
	}
	if chosen != 1 || called != "theme" {
		t.Fatalf("expected chosen=1 called=theme, got %d %q", chosen, called)
	}
}

func TestCommandEscapeAndSkins(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  command.Option
	}{
		{"solid", command.Solid(true)},
		{"liquid", command.Liquid(true)},
		{"lens", command.Lens(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			dismissed := 0
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					command.New(open, []command.Item{{Label: "Ping"}}, tc.opt, command.OnDismiss(func() { dismissed++ }))
				})
			}, 800, 600)
			tt.Advance(250 * time.Millisecond)
			tt.Key(0, ui.KeyEscape)
			tt.Advance(100 * time.Millisecond)
			if open.Peek() || dismissed != 1 {
				t.Fatalf("expected Escape dismiss, open=%v dismissed=%d", open.Peek(), dismissed)
			}
		})
	}
}

func TestCommandCenteredLayout(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			command.New(open, []command.Item{{Label: "Open Settings"}})
		})
	}, 800, 600)
	tt.Advance(500 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleDialog, "Command Palette")
	if !ok {
		t.Fatal("expected Command Palette dialog")
	}
	b := info.Bounds
	wantX := (800 - b.W) / 2
	wantY := (600 - b.H) / 2
	if math.Abs(float64(b.X-wantX)) > 1 || math.Abs(float64(b.Y-wantY)) > 1 {
		t.Fatalf("expected panel centered at (%.1f, %.1f), got bounds=%+v", wantX, wantY, b)
	}
}

func TestCommandClickOutsideNoScrim(t *testing.T) {
	open := ui.NewSignal(true)
	dismissed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(240, 240, 240))).Children(func() {
			command.New(
				open,
				[]command.Item{
					{Group: "Navigation", Label: "Open Settings"},
					{Group: "Navigation", Label: "Switch Theme"},
					{Group: "Actions", Label: "Deploy Release", Disabled: true},
				},
				command.OnDismiss(func() { dismissed++ }),
			)
		})
	}, 800, 600)
	tt.Advance(500 * time.Millisecond)

	info, ok := tt.AccessByRole(ui.RoleDialog, "Command Palette")
	if !ok {
		t.Fatal("expected Command Palette dialog")
	}
	b := info.Bounds
	wantX := (800 - b.W) / 2
	wantY := (600 - b.H) / 2
	if math.Abs(float64(b.X-wantX)) > 1 || math.Abs(float64(b.Y-wantY)) > 1 {
		t.Fatalf("expected centered panel at (%.1f, %.1f), got %+v", wantX, wantY, b)
	}

	// Verify backdrop is transparent (no darkening scrim outside the panel).
	img := tt.Image()
	r, g, bl, _ := img.At(10, 10).RGBA()
	if r>>8 < 230 || g>>8 < 230 || bl>>8 < 230 {
		t.Fatalf("expected un-dimmed background outside panel, got rgb=(%d,%d,%d)", r>>8, g>>8, bl>>8)
	}

	// Click outside the panel on the transparent backdrop to dismiss.
	tt.ClickAt(ui.Point{X: 20, Y: 20})
	tt.Advance(300 * time.Millisecond)
	if open.Peek() || dismissed != 1 {
		t.Fatalf("expected outside click dismiss, open=%v dismissed=%d", open.Peek(), dismissed)
	}
}

func TestCommandKeyboardSlidingSelection(t *testing.T) {
	open := ui.NewSignal(true)
	chosen := -1
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			command.New(
				open,
				[]command.Item{
					{Group: "Navigation", Label: "Open Settings"},
					{Group: "Navigation", Label: "Switch Theme", Description: "Toggle light and dark"},
					{Group: "Actions", Label: "Deploy Release", Disabled: true},
				},
				command.OnSelect(func(i int) { chosen = i }),
			)
		})
	}, 800, 600)
	tt.Advance(250 * time.Millisecond)

	// Move down from item 0 to item 1, advance mid-flight and settle, then submit.
	tt.Key(0, ui.KeyDown)
	tt.Advance(80 * time.Millisecond)
	tt.Advance(250 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	if open.Peek() || chosen != 1 {
		t.Fatalf("expected item 1 activated via keyboard, open=%v chosen=%d", open.Peek(), chosen)
	}
}

func TestArrowNavigationRevealsActiveCommand(t *testing.T) {
	items := make([]command.Item, 20)
	for i := range items {
		items[i].Label = fmt.Sprintf("Action %d", i)
	}
	open := ui.NewSignal(true)
	chosen := -1
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { command.New(open, items, command.MaxHeight(100), command.OnSelect(func(i int) { chosen = i })) })
	}, 700, 500)
	defer tt.Close()
	tt.Advance(time.Second)
	p, found := tt.AccessByRole(ui.RoleDialog, "Command Palette")
	if !found {
		t.Fatal("missing command dialog")
	}
	for range 12 {
		tt.Key(0, ui.KeyDown)
	}
	tt.Advance(time.Second)
	b, ok := tt.AccessByRole(ui.RoleButton, "Action 12")

	tt.Key(0, ui.KeyEnter)
	if chosen != 12 {
		t.Fatal(chosen)
	}
	if !ok || b.Bounds.H <= 0 || b.Bounds.Y >= p.Bounds.Y+p.Bounds.H {
		t.Errorf("dialog %v, row12 %v (%v), activated %d", p.Bounds, b.Bounds, ok, chosen)
	}
}
