package table_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/table"
)

func TestTableKeyboardAndAccessibility(t *testing.T) {
	selected, sorted, ascending := -1, -1, true
	tt := ui.NewTester(func(c *ui.Context) {
		table.New(c, []table.Column{{Title: "Name", Sortable: true}}, []table.Row{{Cells: []string{"Alice"}}},
			table.Selected(&selected), table.SortBy(&sorted, &ascending))
	}, 320, 220)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); !ok {
		t.Fatal("missing table in the accessibility tree")
	}
	if _, ok := tt.AccessByRole(ui.RoleCell, "Alice"); !ok {
		t.Fatal("missing data cell in the accessibility tree")
	}
	before := bytes.Clone(tt.Image().Pix)
	tt.Key(0, ui.KeyTab)
	header, ok := tt.AccessByRole(ui.RoleColumnHeader, "Sort by Name")
	if !ok || !header.Focused || bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("keyboard focus should draw a visible ring on the sort header")
	}
	for _, want := range []ui.SortDirection{ui.SortAscending, ui.SortDescending} {
		tt.Key(0, ui.KeyEnter)
		header, ok = tt.AccessByRole(ui.RoleColumnHeader, "Sort by Name")
		if !ok || header.Sort != want {
			t.Fatalf("header sort = %v, want %v", header.Sort, want)
		}
	}
	before = bytes.Clone(tt.Image().Pix)
	tt.Key(0, ui.KeyTab)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("moving focus to the data row should move the visible ring")
	}
	tt.Key(0, ui.KeySpace)
	for _, item := range tt.AccessAll() {
		if selected == 0 && item.Role == ui.RoleRow && item.Selected && item.Focused {
			return
		}
	}
	t.Fatal("the selected row should expose focus and selection")
}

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
