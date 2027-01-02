package listbox

import (
	"fmt"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGridReflowAnimatesOnInsertDeleteAndColumnChange(t *testing.T) {
	makeItem := func(id, label string) Item {
		return Item{ID: id, Label: label, Section: "Nodes"}
	}
	items := ui.NewSignalFunc([]Item{
		makeItem("a", "Alpha"),
		makeItem("b", "Beta"),
		makeItem("c", "Gamma"),
		makeItem("d", "Delta"),
	}, func(_, _ []Item) bool { return false })
	cols := ui.NewSignal(2)
	selected := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Padding(8)).Children(func() {
			New(selected, nil,
				Items(items),
				Columns(cols),
				RowHeight(36),
			)
		})
	}, 460, 260)
	defer tt.Close()

	tt.Frame()
	gammaStart, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma not found initially")
	}

	// 1. Insert at head: Gamma moves from index 2 (row 1, col 0) to index 3 (row 1, col 1).
	items.Set([]Item{
		makeItem("n0", "Nova"),
		makeItem("a", "Alpha"),
		makeItem("b", "Beta"),
		makeItem("c", "Gamma"),
		makeItem("d", "Delta"),
	})
	tt.Advance(90 * time.Millisecond)
	gammaMid, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing mid-flight on insert")
	}
	tt.Advance(550 * time.Millisecond)
	gammaEnd, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after insert settle")
	}
	if gammaEnd.X <= gammaStart.X+20 {
		t.Fatalf("expected Gamma to move right after head insert: startX=%.1f endX=%.1f", gammaStart.X, gammaEnd.X)
	}
	if gammaMid.X <= gammaStart.X+1 || gammaMid.X >= gammaEnd.X-1 {
		t.Fatalf("expected smooth mid-flight X between start and end: start=%.1f mid=%.1f end=%.1f", gammaStart.X, gammaMid.X, gammaEnd.X)
	}

	// 2. Delete head item ("Nova"): Gamma glides back left, exiting ghost cleans up.
	items.Set([]Item{
		makeItem("a", "Alpha"),
		makeItem("b", "Beta"),
		makeItem("c", "Gamma"),
		makeItem("d", "Delta"),
	})
	tt.Advance(90 * time.Millisecond)
	gammaDelMid, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing mid-flight on delete")
	}
	tt.Advance(550 * time.Millisecond)
	gammaDelEnd, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after delete settle")
	}
	if gammaDelMid.X >= gammaEnd.X-1 || gammaDelMid.X <= gammaDelEnd.X+1 {
		t.Fatalf("expected smooth leftward glide on delete: from=%.1f mid=%.1f to=%.1f", gammaEnd.X, gammaDelMid.X, gammaDelEnd.X)
	}
	if tt.HasText("Nova") {
		t.Fatal("deleted item Nova should be unmounted after exit animation completes")
	}

	// 3. Change columns 2 -> 3 with mid-flight reversal back to 2.
	cols.Set(3)
	tt.Advance(90 * time.Millisecond)
	gammaColMid, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing during column-count reflow")
	}
	if gammaColMid.Y >= gammaDelEnd.Y-1 {
		t.Fatalf("expected Gamma to start moving up into row 0 when switching 2->3 cols: beforeY=%.1f midY=%.1f", gammaDelEnd.Y, gammaColMid.Y)
	}
	// Mid-flight reversal back to 2 columns.
	cols.Set(2)
	tt.Advance(600 * time.Millisecond)
	gammaBack, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after mid-flight column reversal")
	}
	if diff := gammaBack.Y - gammaDelEnd.Y; diff < -1.5 || diff > 1.5 {
		t.Fatalf("expected Gamma to return to original row after reversal: wantY=%.1f gotY=%.1f", gammaDelEnd.Y, gammaBack.Y)
	}

	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}

func TestGridReflowRespectsReduceMotion(t *testing.T) {
	items := ui.NewSignalFunc([]Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}, func(_, _ []Item) bool { return false })
	cols := ui.NewSignal(2)

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Padding(8)).Children(func() {
			New(nil, nil, Items(items), Columns(cols), RowHeight(36))
		})
	}, 460, 220)
	defer tt.Close()

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	before, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma not found")
	}

	// Switch to 3 columns under ReduceMotion: settles immediately in 1 frame.
	cols.Set(3)
	tt.Frame()
	after1, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after column change under ReduceMotion")
	}
	tt.Advance(400 * time.Millisecond)
	after2, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after settle under ReduceMotion")
	}
	if after1.Y >= before.Y-10 {
		t.Fatalf("expected immediate row move under ReduceMotion: beforeY=%.1f after1Y=%.1f", before.Y, after1.Y)
	}
	if after1 != after2 {
		t.Fatalf("expected no residual motion under ReduceMotion: frame1=%+v settled=%+v", after1, after2)
	}

	// Delete under ReduceMotion removes immediately without ghost linger.
	items.Set([]Item{
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	})
	tt.Frame()
	if tt.HasText("Alpha") {
		t.Fatal("Alpha should disappear immediately under ReduceMotion")
	}
	if fmt.Sprint(tt.Untracked()) != "[]" || fmt.Sprint(tt.OwnedWrites()) != "[]" || fmt.Sprint(tt.StaticEffects()) != "[]" {
		t.Errorf("reactivity issues under ReduceMotion: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestWindowResizeAcrossColumnThresholdAnimatesSmoothly(t *testing.T) {
	items := []Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
		{ID: "d", Label: "Delta"},
	}
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Padding(8)).Children(func() {
			New(nil, items, MinColumnWidth(180), RowHeight(36))
		})
	}, 440, 220) // 2 columns initially
	defer tt.Close()

	tt.Frame()
	gammaStart, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma not found initially")
	}

	// Drag window wider across the 2 -> 3 column threshold.
	tt.Resize(640, 220)
	tt.Advance(40 * time.Millisecond)
	// Keep dragging wider within 3 columns: must NOT snap the in-flight spring.
	tt.Resize(680, 220)
	tt.Advance(50 * time.Millisecond)

	gammaMid, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing mid-resize")
	}
	tt.Advance(600 * time.Millisecond)
	gammaEnd, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("Gamma missing after resize settle")
	}

	if gammaEnd.Y >= gammaStart.Y-20 {
		t.Fatalf("expected Gamma to move from row 1 to row 0 after window resize: startY=%.1f endY=%.1f", gammaStart.Y, gammaEnd.Y)
	}
	if gammaMid.Y <= gammaEnd.Y+1 || gammaMid.Y >= gammaStart.Y-1 {
		t.Fatalf("continuous window resize snapped column-change animation instead of gliding: startY=%.1f midY=%.1f endY=%.1f",
			gammaStart.Y, gammaMid.Y, gammaEnd.Y)
	}
}
