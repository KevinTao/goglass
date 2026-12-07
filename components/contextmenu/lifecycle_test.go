package contextmenu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/contextmenu"
)

func TestOpenCloseLifecycle(t *testing.T) {
	open := false
	items := []contextmenu.Item{
		{Label: "Show all windows"},
		{Label: "Hide"},
		{Label: "Quit", Destructive: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			contextmenu.NewAt(c, &open, 200, 300, items, contextmenu.Top)
		})
	}, 500, 400)

	for i := 0; i < 4; i++ {
		open = true
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		if !tt.HasText("Show all windows") {
			t.Fatalf("cycle %d: menu items should be visible when open", i)
		}
		open = false
		tt.Frame()
		tt.Advance(450 * time.Millisecond)
		if tt.HasText("Show all windows") {
			t.Fatalf("cycle %d: menu items should unmount after close animation settles", i)
		}
	}
}
