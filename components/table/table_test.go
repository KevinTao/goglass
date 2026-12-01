package table_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/table"
)

func TestTableSelectAndSort(t *testing.T) {
	cols := []table.Column{
		{Title: "Name", Sortable: true},
		{Title: "Status", Width: 110},
		{Title: "Latency", Width: 90, Align: ui.End, Sortable: true},
	}
	rows := []table.Row{
		{Cells: []string{"api-gateway", "Healthy", "12 ms"}},
		{Cells: []string{"worker-01", "Idle", "4 ms"}},
	}

	sel := -1
	sortCol := -1
	sortAsc := true
	sortCalls := 0
	selectCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows,
				table.Selected(&sel),
				table.SortBy(&sortCol, &sortAsc),
				table.Striped(true),
				table.OnSelect(func(r int) { selectCalls++ }),
				table.OnSort(func(col int, asc bool) { sortCalls++ }),
			)
		})
	}, 600, 300)

	if err := tt.Click("Sort by Name"); err != nil {
		t.Fatal(err)
	}
	if sortCol != 0 || !sortAsc || sortCalls != 1 {
		t.Fatalf("expected sortCol=0 asc=true calls=1, got %d %v %d", sortCol, sortAsc, sortCalls)
	}

	// Clicking again toggles to descending.
	if err := tt.Click("Sort by Name"); err != nil {
		t.Fatal(err)
	}
	if sortCol != 0 || sortAsc || sortCalls != 2 {
		t.Fatalf("expected sortCol=0 asc=false calls=2, got %d %v %d", sortCol, sortAsc, sortCalls)
	}

	// Click second row
	if err := tt.Click("worker-01"); err != nil {
		t.Fatal(err)
	}
	if sel != 1 || selectCalls != 1 {
		t.Fatalf("expected sel=1 selectCalls=1, got %d %d", sel, selectCalls)
	}
}

func TestTableEmptyAndSkins(t *testing.T) {
	cols := []table.Column{{Title: "Item"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
			table.New(c, cols, nil, table.EmptyText("Nothing here"), table.Small(true), table.Solid(true))
			table.New(c, cols, []table.Row{{Cells: []string{"Alpha"}}}, table.Liquid(true))
			table.New(c, cols, []table.Row{{Cells: []string{"Beta"}}}, table.Lens(true))
		})
	}, 500, 360)

	for _, want := range []string{"Nothing here", "Alpha", "Beta"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q in %v", want, tt.Texts())
		}
	}
}
