package listbox

import (
	"fmt"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveLayoutAndItemsPreserveScrollAndNodes(t *testing.T) {
	selected := ui.NewSignal(0)
	cols := ui.NewSignal(2)
	rowH := ui.NewSignal(float32(40))
	maxH := ui.NewSignal(float32(180))
	offset := ui.NewSignal(float32(8))
	skinSig := ui.NewSignal(theme.SkinSolid)
	scroll := ui.NewScrollState()

	makeItems := func(n int) []Item {
		out := make([]Item, n)
		for i := range out {
			out[i] = Item{
				ID:      fmt.Sprintf("item-%d", i),
				Section: "Group A",
				Label:   fmt.Sprintf("Node %d", i),
			}
		}
		return out
	}
	itemsSig := ui.NewSignalFunc(makeItems(40), func(a, b []Item) bool { return false })

	var lb Listbox
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(8)).Children(func() {
			lb = New(selected, nil,
				Items(itemsSig),
				Columns(cols),
				RowHeight(rowH),
				MaxHeight(maxH),
				SectionHeaderOffset(offset),
				Scroll(scroll),
				Skin(skinSig),
			)
		})
	}, 480, 320)
	defer tt.Close()

	tt.Frame()
	rootBefore := lb.Element
	if !tt.HasText("Node 0") {
		t.Fatalf("expected initial items rendered")
	}

	// Scroll down and then resize MaxHeight / SectionHeaderOffset in place.
	scroll.ScrollTo(0, 120)
	tt.Frame()
	if scroll.Y() < 100 {
		t.Fatalf("expected scroll position >= 100, got %v", scroll.Y())
	}

	maxH.Set(240)
	offset.Set(16)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if lb.Element != rootBefore {
		t.Fatalf("listbox root element was rebuilt on MaxHeight/Offset/Skin update")
	}
	if scroll.Y() < 100 {
		t.Fatalf("scroll position lost after MaxHeight update: got %v", scroll.Y())
	}

	// Update columns, row height, and reactive items without remounting root.
	cols.Set(3)
	rowH.Set(48)
	itemsSig.Set(makeItems(45))
	tt.Frame()

	if lb.Element != rootBefore {
		t.Fatalf("listbox root element was rebuilt on Columns/RowHeight/Items update")
	}
	if lb.state.cols != 3 {
		t.Fatalf("expected 3 columns, got %d", lb.state.cols)
	}
}

func TestRenderReactiveAvoidsRemountOnSelectionToggle(t *testing.T) {
	selected := ui.NewSignal(0)
	mounts := 0
	items := []Item{
		{
			ID:    "a",
			Label: "Alpha",
			RenderReactive: func(isSel func() bool) {
				mounts++
				ui.Text(func() string {
					if isSel() {
						return "Alpha*"
					}
					return "Alpha"
				})
			},
		},
		{ID: "b", Label: "Beta"},
	}

	tt := ui.NewTester(func() {
		New(selected, items, Highlight(false))
	}, 320, 140)
	defer tt.Close()

	tt.Frame()
	if mounts != 1 || !tt.HasText("Alpha*") {
		t.Fatalf("expected 1 mount and Alpha*, got mounts=%d", mounts)
	}

	selected.Set(1)
	tt.Frame()
	if mounts != 1 || !tt.HasText("Alpha") || tt.HasText("Alpha*") {
		t.Fatalf("RenderReactive remounted on selection change: mounts=%d", mounts)
	}
}

func TestItemsRetainReactiveCellOnResizeAndAppend(t *testing.T) {
	for _, cols := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d columns", cols), func(t *testing.T) {
			mounts := 0
			first := Item{ID: "A", Label: "A", Section: "Group", RenderReactive: func(func() bool) {
				mounts++
				ui.Text("Edit")
			}}
			items := ui.NewSignalFunc([]Item{first}, func(a, b []Item) bool { return false })
			h, maxH := ui.NewSignal(float32(36)), ui.NewSignal(float32(120))
			tt := ui.NewTester(func() {
				New(nil, nil, Columns(cols), Items(items), RowHeight(h), MaxHeight(maxH))
			}, 480, 300)
			defer tt.Close()
			tt.Frame()
			maxH.Set(160)
			tt.Frame()
			h.Set(44)
			tt.Frame()
			items.Set([]Item{first, {ID: "B", Label: "B", Section: "Group"}})
			tt.Frame()
			if mounts != 1 || !tt.HasText("Edit") || !tt.HasText("B") {
				t.Fatalf("appending B mounted A %d times, B visible=%t", mounts, tt.HasText("B"))
			}
			items.Set([]Item{first, {ID: "B", Label: "Updated", Section: "Group"}})
			tt.Frame()
			if mounts != 1 || !tt.HasText("Updated") || tt.HasText("B") {
				t.Fatal("editing B should update only B")
			}
			items.Set(nil)
			tt.Frame()
			if tt.HasText("Edit") || tt.HasText("Updated") {
				t.Fatal("old section remained after clearing Items")
			}
		})
	}
}

func TestScrollbarVisibilityAndOffsetsPreserveScrollAndNodes(t *testing.T) {
	items := make([]Item, 30)
	for i := range items {
		items[i] = Item{
			ID:    fmt.Sprintf("row-%d", i),
			Label: fmt.Sprintf("Row %d", i),
		}
	}

	t.Run("reactive Scrollbars and ScrollbarOffset", func(t *testing.T) {
		selected := ui.NewSignal(0)
		showBars := ui.NewSignal(true)
		barOffset := ui.NewSignal(float32(12))
		scroll := ui.NewScrollState()

		var lb Listbox
		tt := ui.NewTester(func() {
			lb = New(selected, items,
				MaxHeight(180),
				Scroll(scroll),
				Scrollbars(showBars),
				ScrollbarOffset(barOffset),
			)
		}, 400, 260)
		defer tt.Close()

		tt.Frame()
		rootBefore := lb.Element

		scroll.ScrollTo(0, 120)
		tt.Frame()
		if scroll.Y() < 100 {
			t.Fatalf("expected scroll position >= 100, got %v", scroll.Y())
		}

		// Hide scrollbar and adjust offset in place without rebuilding.
		showBars.Set(false)
		barOffset.Set(36)
		tt.Frame()

		if lb.Element != rootBefore {
			t.Fatalf("listbox root element was rebuilt on Scrollbars/ScrollbarOffset update")
		}
		if scroll.Y() < 100 {
			t.Fatalf("scroll position lost after Scrollbars/ScrollbarOffset update: got %v", scroll.Y())
		}

		// Scrolling programmatically still works while scrollbars are hidden.
		scroll.ScrollTo(0, 200)
		tt.Frame()
		if scroll.Y() < 180 {
			t.Fatalf("expected scroll position >= 180 while scrollbars hidden, got %v", scroll.Y())
		}

		// Show scrollbar again and clamp negative offset safely.
		showBars.Set(true)
		barOffset.Set(-10)
		tt.Frame()
		if lb.Element != rootBefore || scroll.Y() < 180 {
			t.Fatalf("state lost when restoring scrollbars: sameRoot=%v scrollY=%v", lb.Element == rootBefore, scroll.Y())
		}
	})

	t.Run("static and reactive ScrollbarInsets", func(t *testing.T) {
		insets := ui.NewSignal(sty.Edges{Top: 48, Right: 4, Bottom: 16})
		scroll := ui.NewScrollState()

		var lb Listbox
		tt := ui.NewTester(func() {
			lb = New(nil, items,
				MaxHeight(180),
				Scroll(scroll),
				Scrollbars(false),
				ScrollbarInsets(insets),
			)
		}, 400, 260)
		defer tt.Close()

		tt.Frame()
		rootBefore := lb.Element

		scroll.ScrollTo(0, 90)
		tt.Frame()

		insets.Set(sty.Pad(64, 6, 20, 0))
		tt.Frame()

		if lb.Element != rootBefore {
			t.Fatalf("listbox root element was rebuilt on ScrollbarInsets update")
		}
		if scroll.Y() < 80 {
			t.Fatalf("scroll position lost after ScrollbarInsets update: got %v", scroll.Y())
		}
	})
}
