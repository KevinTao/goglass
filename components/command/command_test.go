package command_test

import (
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
