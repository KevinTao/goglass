package drawer_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/drawer"
)

func TestOpenAndCloseButton(t *testing.T) {
	open := ui.NewSignal(true)
	dismissed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			drawer.New(open,
				drawer.Title("Inspector"),
				drawer.Description("Layer settings"),
				drawer.Content(func() { ui.Text("Body text") }),
				drawer.OnDismiss(func() { dismissed++ }),
			)
		})
	}, 800, 600)
	tt.Advance(300 * time.Millisecond)

	if _, ok := tt.AccessByRole(ui.RoleDialog, "Inspector"); !ok {
		t.Fatalf("expected drawer dialog: %v", tt.Texts())
	}
	if !tt.HasText("Body text") {
		t.Fatal("expected drawer content when open")
	}

	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || dismissed != 1 {
		t.Fatalf("expected open=false dismissed=1, got %v %d", open.Peek(), dismissed)
	}
	if tt.HasText("Inspector") {
		t.Fatal("expected drawer hidden when closed")
	}
}

func TestLeftSideAndSkins(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []drawer.Option
	}{
		{"left-solid", []drawer.Option{drawer.Left, drawer.Solid(true), drawer.Width(300)}},
		{"right-liquid", []drawer.Option{drawer.Right, drawer.Liquid(true)}},
		{"right-lens", []drawer.Option{drawer.Right, drawer.Lens(true), drawer.Closable(false)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					opts := append([]drawer.Option{drawer.Title(tc.name)}, tc.opts...)
					drawer.New(open, opts...)
				})
			}, 800, 600)
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText(tc.name) {
				t.Fatalf("expected title %q", tc.name)
			}
		})
	}
}

func TestEscapeDismisses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			drawer.New(open, drawer.Title("Escape Drawer"))
		})
	}, 800, 600)
	tt.Advance(250 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if open.Peek() {
		t.Fatal("expected Escape to dismiss drawer")
	}
}
