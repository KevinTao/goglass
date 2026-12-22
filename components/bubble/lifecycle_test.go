package bubble_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
)

func TestOpenCloseLifecycle(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			bubble.NewAt(open, 280, 260, func() {
				ui.Text("Bubble lifecycle body")
			}, bubble.Title("Notice"), bubble.Top)
		})
	}, 560, 440)

	for i := 0; i < 4; i++ {
		open.Set(true)
		tt.Frame()
		tt.Advance(550 * time.Millisecond)
		if !tt.HasText("Bubble lifecycle body") {
			t.Fatalf("cycle %d: bubble body should be visible when open", i)
		}
		open.Set(false)
		tt.Frame()
		tt.Advance(450 * time.Millisecond)
		if tt.HasText("Bubble lifecycle body") {
			t.Fatalf("cycle %d: bubble body should unmount after close animation settles", i)
		}
	}
}
