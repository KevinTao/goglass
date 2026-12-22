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

	rowsSig.Set(makeRows(35))
	fixedH.Set(42)
	tt.Frame()

	if tbl.Element != rootBefore {
		t.Fatalf("table root element was rebuilt on Rows/FixedRowHeight update")
	}
	if !tt.HasText("Row 0") {
		t.Fatalf("expected updated rows rendered")
	}
}
