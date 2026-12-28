package choicecard_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/choicecard"
)

func TestDynamicClearRepopulateAndUnmount(t *testing.T) {
	sel := ui.NewSignal(0)
	show := ui.NewSignal(true)
	items := ui.NewSignalFunc(sampleItems(), func(a, b []choicecard.Item) bool { return false })

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			ui.Show(show.Get, func() {
				choicecard.New(sel, nil,
					choicecard.Title("Import Mode"),
					choicecard.Items(items),
					choicecard.Lens(true),
				).Style(sty.Width(420))
			})
		})
	}, 480, 360)

	tt.Advance(60 * time.Millisecond)

	// Clear all items -> selected becomes -1 safely.
	items.Set(nil)
	tt.Advance(60 * time.Millisecond)
	if sel.Peek() != -1 {
		t.Fatalf("sel=%d after clearing items; want -1", sel.Peek())
	}

	// Repopulate items and select option 1.
	items.Set(sampleItems())
	sel.Set(1)
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("仅添加引用"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 0 {
		t.Fatalf("sel=%d after repopulate+click; want 0", sel.Peek())
	}

	// Hide and remount without panic or stale state.
	show.Set(false)
	tt.Advance(60 * time.Millisecond)
	show.Set(true)
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("复制入库并删除原文件"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 2 {
		t.Fatalf("sel=%d after remount+click; want 2", sel.Peek())
	}
}
