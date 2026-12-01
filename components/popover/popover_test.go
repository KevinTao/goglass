package popover_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popover"
)

func TestOpenAndDismiss(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			btn := button.New(c, "Details", button.Outline)
			if btn.Clicked() {
				open = !open
			}
			popover.New(c, btn.Element, &open, func() {
				ui.Text(c, "Popover body content")
			}, popover.Title("Details"), popover.Width(240))
		})
	}, 400, 260)

	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open || !tt.HasText("Popover body content") {
		t.Fatalf("popover did not open: open=%v texts=%v", open, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if open {
		t.Error("Escape did not dismiss popover")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []popover.Option
	}{
		{"solid", []popover.Option{popover.Lens(true), popover.Solid(true)}},
		{"liquid", []popover.Option{popover.Liquid(true)}},
		{"lens", []popover.Option{popover.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					btn := button.New(c, "Open", button.Outline)
					popover.New(c, btn.Element, &open, func() {
						ui.Text(c, "Hello")
					}, append([]popover.Option{popover.Width(180)}, tc.opts...)...)
				})
			}, 300, 200)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s popover drew nothing", tc.name)
			}
		})
	}
}
