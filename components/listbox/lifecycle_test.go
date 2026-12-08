package listbox

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestListboxLifecyclePrunesStateAndFollowsIDs(t *testing.T) {
	items := make([]Item, 30)
	for i := range items {
		items[i] = Item{
			ID:    fmt.Sprintf("id-%02d", i),
			Label: fmt.Sprintf("Node %02d", i),
			Meta:  fmt.Sprintf("%d ms", 30+i),
		}
	}
	sel := 2
	gotCb := -1
	var st *listboxState

	tt := ui.NewTester(func(c *ui.Context) {
		lb := New(c, &sel, items,
			Columns(3),
			OnSelect(func(i int) { gotCb = i }),
		)
		st = ui.Local(lb.Element, "gg:listbox-state", func() listboxState { return listboxState{} })
	}, 720, 420)

	if len(st.seenIDs) != 30 {
		t.Fatalf("expected 30 tracked IDs, got %d", len(st.seenIDs))
	}

	// Reorder same-length slice and verify selection & callback report new index.
	items[0], items[2] = items[2], items[0]
	tt.Frame()
	if err := tt.Click("Node 02"); err != nil {
		t.Fatal(err)
	}
	if sel != 0 || gotCb != 0 {
		t.Fatalf("expected reordered Node 02 to report index 0, got sel=%d cb=%d", sel, gotCb)
	}

	// Shrink dramatically and verify map prunes stale IDs.
	items = items[:4]
	tt.Frame()
	if len(st.seenIDs) != 4 {
		t.Fatalf("expected seenIDs pruned to 4, got %d", len(st.seenIDs))
	}

	// Delete and re-add an item cleanly.
	removed := items[1]
	items = append(items[:1], items[2:]...)
	tt.Frame()
	if len(st.seenIDs) != 3 {
		t.Fatalf("expected 3 IDs after delete, got %d", len(st.seenIDs))
	}
	items = append(items, removed)
	tt.Frame()
	if len(st.seenIDs) != 4 {
		t.Fatalf("expected 4 IDs after re-add, got %d", len(st.seenIDs))
	}

	// Clearing items releases internal state completely.
	items = nil
	tt.Frame()
	if st.seenIDs != nil {
		t.Fatalf("expected seenIDs to be nil when empty, got len=%d", len(st.seenIDs))
	}
}
