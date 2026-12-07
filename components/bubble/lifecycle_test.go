package bubble_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
)

func TestOpenCloseLifecycle(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			bubble.NewAt(c, &open, 280, 260, func() {
				ui.Text(c, "Bubble lifecycle body")
			}, bubble.Title("Notice"), bubble.Top)
		})
	}, 560, 440)

	for i := 0; i < 4; i++ {
		open = true
		tt.Frame()
		tt.Advance(550 * time.Millisecond)
		if !tt.HasText("Bubble lifecycle body") {
			t.Fatalf("cycle %d: bubble body should be visible when open", i)
		}
		open = false
		tt.Frame()
		tt.Advance(450 * time.Millisecond)
		if tt.HasText("Bubble lifecycle body") {
			t.Fatalf("cycle %d: bubble body should unmount after close animation settles", i)
		}
	}
}
