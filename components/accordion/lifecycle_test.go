package accordion_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
)

func TestItemIDsKeepExpandedState(t *testing.T) {
	var c *ui.Context
	alpha := accordion.Item{Title: "Alpha", Body: func() { ui.Text(c, "Alpha details") }}
	beta := accordion.Item{Title: "Beta", Body: func() { ui.Text(c, "Beta details") }}
	items := []accordion.Item{alpha, beta}
	ids := []string{"a", "b"}
	toggled := -1
	tt := ui.NewTester(func(ctx *ui.Context) {
		c = ctx
		accordion.New(c, items, accordion.ItemIDs(ids), accordion.OnToggle(func(i int, _ bool) { toggled = i })).Width(250)
	}, 360, 220)
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	items, ids = []accordion.Item{beta, alpha}, []string{"b", "a"}
	tt.Frame()
	if !tt.HasText("Alpha details") || tt.HasText("Beta details") {
		t.Fatalf("open state should follow Alpha after reordering, got %v", tt.Texts())
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if toggled != 1 {
		t.Fatalf("toggle callback should report the new index, got %d", toggled)
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	items, ids = items[:1], ids[:1]
	tt.Frame()
	items, ids = append(items, alpha), append(ids, "a")
	tt.Frame()
	if tt.HasText("Alpha details") {
		t.Fatal("reinserted item should use DefaultOpen")
	}
}
