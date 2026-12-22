package table_test

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/table"
)

func TestTableLifecycleShrinkReorderAndPreferences(t *testing.T) {
	cols := []table.Column{
		{Title: "Name", Width: 140, Sortable: true},
		{Title: "Region"},
	}
	rows := []table.Row{
		{ID: "a", Cells: []string{"Alpha", "us-west"}, Expand: func() {
			ui.Text("Detail A")
		}},
		{ID: "b", Cells: []string{"Beta", "eu-west"}, Expand: func() {
			ui.Text("Detail B")
		}},
		{ID: "c", Cells: []string{"Gamma", "ap-east"}, Expand: func() {
			ui.Text("Detail C")
		}},
	}
	checked := ui.NewSignalFunc([]bool{false, false, false}, slices.Equal[[]bool])
	sel := ui.NewSignal(0)

	var grid table.Table
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			grid = table.New(cols, rows,
				table.Selected(sel),
				table.Checked(checked),
				table.Reorderable(true),
				table.Resizable(true),
			)
		})
	}, 520, 320)

	// Expand row "b" and reorder it to index 0: its expanded state follows Row.ID.
	if err := tt.Click("Toggle details for Beta"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Detail B") {
		t.Fatal("expected Detail B expanded")
	}
	table.Reorder(rows, 1, 0)
	grid.SetRows(rows)
	tt.Frame()
	if !tt.HasText("Detail B") {
		t.Fatal("expanded state should follow Row.ID after reorder")
	}

	// Empty rows & columns should not panic and should clear transient state.
	rows = nil
	grid.SetRows(rows)
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatalf("expected empty fallback, got %v", tt.Texts())
	}

	// Re-adding rows and toggling ReduceMotion / ReduceTransparency renders cleanly.
	rows = []table.Row{{ID: "x", Cells: []string{"Delta", "us-east"}}}
	checked.Set(nil)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	grid.SetRows(rows)
	tt.Frame()
	if tt.Image() == nil || !tt.HasText("Delta") {
		t.Fatal("expected table rendered cleanly under reduced motion & transparency")
	}
}
