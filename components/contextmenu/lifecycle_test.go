package contextmenu_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/contextmenu"
)

func TestOpenCloseLifecycle(t *testing.T) {
	open := ui.NewSignal(false)
	items := []contextmenu.Item{
		{Label: "Show all windows"},
		{Label: "Hide"},
		{Label: "Quit", Destructive: true},
	}

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			contextmenu.NewAt(open, 200, 300, items, contextmenu.Top)
		})
	}, 500, 400)

	for i := 0; i < 4; i++ {
		open.Set(true)
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		if !tt.HasText("Show all windows") {
			t.Fatalf("cycle %d: menu items should be visible when open", i)
		}
		open.Set(false)
		tt.Frame()
		tt.Advance(450 * time.Millisecond)
		if tt.HasText("Show all windows") {
			t.Fatalf("cycle %d: menu items should unmount after close animation settles", i)
		}
	}
}
