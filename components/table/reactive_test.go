package table

import (
	"fmt"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveMaxHeightRowsAndSkinPreserveTableNode(t *testing.T) {
	selected := ui.NewSignal(0)
	maxH := ui.NewSignal(float32(160))
	fixedH := ui.NewSignal(float32(36))
	skinSig := ui.NewSignal(theme.SkinSolid)

	cols := []Column{
		{Title: "Name"},
		{Title: "Status"},
	}
	makeRows := func(n int) []Row {
		out := make([]Row, n)
		for i := range out {
			out[i] = Row{ID: fmt.Sprintf("r-%d", i), Cells: []string{fmt.Sprintf("Row %d", i), "OK"}}
		}
		return out
	}
	rowsSig := ui.NewSignalFunc(makeRows(30), func(a, b []Row) bool { return false })

	var tbl Table
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(8)).Children(func() {
			tbl = New(cols, nil,
				Rows(rowsSig),
				Selected(selected),
				MaxHeight(maxH),
				FixedRowHeight(fixedH),
				Skin(skinSig),
			)
		})
	}, 480, 320)
	defer tt.Close()

	tt.Frame()
	rootBefore := tbl.Element
	if !tt.HasText("Row 0") {
		t.Fatalf("expected initial rows rendered")
	}

	maxH.Set(240)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if tbl.Element != rootBefore {
		t.Fatalf("table root element was rebuilt on MaxHeight/Skin update")
	}

	next := makeRows(35)
	next[1].Cells[0] = "Updated"
	rowsSig.Set(next)
	fixedH.Set(42)
	tt.Frame()

	if tbl.Element != rootBefore {
		t.Fatalf("table root element was rebuilt on Rows/FixedRowHeight update")
	}
	if !tt.HasText("Updated") || tt.HasText("Row 1") {
		t.Fatal("row text did not update")
	}
	next[1].Cells[0] = "Edited"
	rowsSig.Set(next)
	tt.Frame()
	if !tt.HasText("Edited") || tt.HasText("Updated") {
		t.Fatal("in-place edit not rendered")
	}
	tt.Scroll(ui.Point{X: 120, Y: 140}, 0, 420)
	tt.Frame()
	before, ok := tt.Find("Row 12")
	if !ok || tt.HasText("Row 0") {
		t.Fatal("did not reach the expected virtual window")
	}
	rowsSig.Set(append(next, Row{ID: "tail", Cells: []string{"Tail", "OK"}}))
	tt.Frame()
	if after, ok := tt.Find("Row 12"); !ok || after.Y != before.Y {
		t.Fatalf("row moved on append: before=%v after=%v", before, after)
	}
}

func TestViewportRetainsFocusedCellOnResizeAndAppend(t *testing.T) {
	h, maxH := ui.NewSignal(float32(36)), ui.NewSignal(float32(120))
	rows := ui.NewSignalFunc([]Row{{ID: "A", Cells: []string{"A"}}}, func(a, b []Row) bool { return false })
	mounts := 0
	tt := ui.NewTester(func() {
		cols := []Column{{Title: "ID"}, {Title: "Action", Render: func(i int) {
			if i == 0 {
				mounts++
				ui.ButtonBase().Label("Edit").Children(func() { ui.Text("Edit") })
			}
		}}}
		New(cols, nil, Rows(rows), FixedRowHeight(h), MaxHeight(maxH))
	}, 480, 300)
	defer tt.Close()
	if err := tt.Focus("Edit"); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		tt.Frame()
		if mounts != 1 || !tt.Focused("Edit") {
			t.Fatalf("mounts=%d, focused=%t", mounts, tt.Focused("Edit"))
		}
	}
	check()
	maxH.Set(160)
	check()
	h.Set(44)
	check()
	rows.Set(append(rows.Peek(), Row{ID: "B", Cells: []string{"B"}}))
	check()
	if !tt.HasText("B") {
		t.Fatal("appended row missing")
	}
}
