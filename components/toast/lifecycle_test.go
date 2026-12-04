package toast

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestStackReleasesRemovedItems(t *testing.T) {
	var stack Stack
	keep := stack.Push(Item{Title: "Keep", Duration: -1})
	remove := stack.Push(Item{Title: "Dismiss", Duration: -1, OnAction: func() {}})
	stack.Dismiss(remove)
	checkKeptItem := func() {
		t.Helper()
		if len(stack.items) != 1 || stack.items[0].ID != keep {
			t.Fatalf("expected only the sticky toast, got %d items", len(stack.items))
		}
		for _, item := range stack.items[1:cap(stack.items)] {
			if item.OnAction != nil || item.Title != "" {
				t.Fatalf("removed toast retained in the slice: %q", item.Title)
			}
		}
	}
	checkKeptItem()

	stack.Push(Item{Title: "Expire", Duration: time.Second, OnAction: func() {}})
	tt := ui.NewTester(func(c *ui.Context) { Show(c, &stack) }, 400, 220)
	tt.Advance(2 * time.Second)
	checkKeptItem()

	stack.Clear()
	if stack.items != nil {
		t.Fatal("Clear retained the backing slice")
	}
}
