package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sidebar"
)

func TestReaddedSubmenuUsesItsDefaultOpenState(t *testing.T) {
	selected := 0
	items := []sidebar.Item{
		{Label: "Home"},
		{Label: "Projects", Children: []sidebar.Item{{Label: "Archived"}}},
	}
	tt := ui.NewTester(func(c *ui.Context) { sidebar.New(c, &selected, items) }, 250, 220)
	if tt.HasText("Archived") {
		t.Fatal("the submenu should start closed")
	}

	items = items[:1]
	tt.Frame()
	items = append(items, sidebar.Item{Label: "Projects", DefaultOpen: true, Children: []sidebar.Item{{Label: "New project"}}})
	tt.Frame()
	if !tt.HasText("New project") {
		t.Fatal("the readded submenu inherited stale state")
	}
}
