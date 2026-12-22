package accordion_test

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
)

func TestItemIDsKeepExpandedState(t *testing.T) {
	var acc accordion.Accordion
	alpha := accordion.Item{Title: "Alpha", Body: func() { ui.Text("Alpha details") }}
	beta := accordion.Item{Title: "Beta", Body: func() { ui.Text("Beta details") }}
	items := []accordion.Item{alpha, beta}
	ids := []string{"a", "b"}
	toggled := -1
	tt := ui.NewTester(func() {
		acc = accordion.New(items, accordion.ItemIDs(ids), accordion.OnToggle(func(i int, _ bool) { toggled = i }))
		acc.Style(sty.Width(250))
	}, 360, 220)
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	items, ids = []accordion.Item{beta, alpha}, []string{"b", "a"}
	acc.SetItems(items, ids)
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
	acc.SetItems(items, ids)
	tt.Frame()
	items, ids = append(items, alpha), append(ids, "a")
	acc.SetItems(items, ids)
	tt.Frame()
	if tt.HasText("Alpha details") {
		t.Fatal("reinserted item should use DefaultOpen")
	}
}
