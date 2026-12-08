package table_test

import (
	"bytes"
	"math"
	"testing"
	"time"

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

func TestTableDragReorder(t *testing.T) {
	cols := []table.Column{{Title: "Name"}, {Title: "Role", Width: 100}}
	rows := []table.Row{
		{ID: "r1", Cells: []string{"Alpha", "Core"}},
		{ID: "r2", Cells: []string{"Beta", "Edge"}},
		{ID: "r3", Cells: []string{"Gamma", "Worker"}},
	}
	reorderedCalls := 0
	lastFrom, lastTo := -1, -1

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows,
				table.Reorderable(true),
				table.OnReorder(func(from, to int) {
					reorderedCalls++
					lastFrom, lastTo = from, to
					table.Reorder(rows, from, to)
				}),
			)
		})
	}, 520, 260)

	handle, ok := tt.AccessByRole(ui.RoleButton, "Reorder Alpha")
	if !ok {
		t.Fatal("missing drag handle for Alpha")
	}
	betaRest, ok := tt.AccessByRole(ui.RoleButton, "Reorder Beta")
	if !ok {
		t.Fatal("missing drag handle for Beta")
	}
	target, ok := tt.AccessByRole(ui.RoleButton, "Reorder Gamma")
	if !ok {
		t.Fatal("missing drag handle for Gamma")
	}

	sx, sy := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	tx, ty := target.Bounds.X+target.Bounds.W/2, target.Bounds.Y+target.Bounds.H/2
	tt.Press(sx, sy)
	tt.Frame()
	tt.Move(tx, (sy+ty)/2)
	tt.Frame()

	// While holding the pointer still mid-drag, the dragged row must stay steady
	// across consecutive frames (no Translate/PointerPosition feedback jitter).
	midH, _ := tt.AccessByRole(ui.RoleButton, "Reorder Alpha")
	steadyY := midH.Bounds.Y
	for i := 0; i < 4; i++ {
		tt.Frame()
		curH, _ := tt.AccessByRole(ui.RoleButton, "Reorder Alpha")
		if math.Abs(float64(curH.Bounds.Y-steadyY)) > 0.5 {
			t.Fatalf("frame %d: dragged handle jumped from %v to %v (feedback jitter)", i, steadyY, curH.Bounds.Y)
		}
	}

	tt.Move(tx, ty)
	tt.Advance(250 * time.Millisecond)
	// Sibling row Beta should have smoothly shifted upward to open the landing gap.
	betaShifted, _ := tt.AccessByRole(ui.RoleButton, "Reorder Beta")
	if betaShifted.Bounds.Y >= betaRest.Bounds.Y-10 {
		t.Errorf("sibling Beta Y = %v; want shifted up from %v to open drop gap", betaShifted.Bounds.Y, betaRest.Bounds.Y)
	}
	if tt.Image() == nil {
		t.Fatal("nil image during drag")
	}
	tt.Release(tx, ty)
	tt.Frame()

	if reorderedCalls != 1 || lastFrom != 0 || lastTo != 2 {
		t.Fatalf("reorder = (%d -> %d) calls=%d; want (0 -> 2) calls=1", lastFrom, lastTo, reorderedCalls)
	}
	if rows[0].ID != "r2" || rows[1].ID != "r3" || rows[2].ID != "r1" {
		t.Fatalf("unexpected row order after drag: %q, %q, %q", rows[0].ID, rows[1].ID, rows[2].ID)
	}
}

func TestTableMultiSelect(t *testing.T) {
	cols := []table.Column{{Title: "Name"}}
	rows := []table.Row{
		{ID: "1", Cells: []string{"Alpha"}},
		{ID: "2", Cells: []string{"Beta"}},
		{ID: "3", Cells: []string{"Locked"}, Disabled: true},
	}
	checked := []bool{false, false, false}
	checkCalls, checkAllCalls := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows,
				table.Checked(&checked),
				table.OnCheck(func(row int, v bool) { checkCalls++ }),
				table.OnCheckAll(func(v bool) { checkAllCalls++ }),
			)
		})
	}, 420, 240)

	if err := tt.Click("Select Alpha"); err != nil {
		t.Fatal(err)
	}
	if !checked[0] || checked[1] || checkCalls != 1 {
		t.Fatalf("after single check: checked=%v calls=%d", checked, checkCalls)
	}

	// Select all checks all enabled rows and skips disabled row.
	if err := tt.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	if !checked[0] || !checked[1] || checked[2] || checkAllCalls != 1 {
		t.Fatalf("after select all: checked=%v calls=%d", checked, checkAllCalls)
	}

	// Clicking select all again clears all enabled rows.
	if err := tt.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	if checked[0] || checked[1] || checked[2] || checkAllCalls != 2 {
		t.Fatalf("after unselect all: checked=%v calls=%d", checked, checkAllCalls)
	}
}

func TestTableCustomRenderAndExpand(t *testing.T) {
	cols := []table.Column{
		{Title: "Service"},
		{Title: "Badge", Width: 120, Render: func(c *ui.Context, row int) {
			ui.Text(c, "CUSTOM-CELL")
		}},
	}
	rows := []table.Row{
		{
			ID:    "svc-1",
			Cells: []string{"api-gateway", "OK"},
			Expand: func(c *ui.Context) {
				ui.Text(c, "Expanded cluster details")
			},
		},
	}
	expandCalls := 0
	lastOpen := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows, table.OnExpand(func(row int, open bool) {
				expandCalls++
				lastOpen = open
			}))
		})
	}, 460, 260)

	if !tt.HasText("CUSTOM-CELL") {
		t.Fatalf("expected custom cell renderer output, got %v", tt.Texts())
	}
	if tt.HasText("Expanded cluster details") {
		t.Fatal("row should start collapsed")
	}

	if err := tt.Click("Toggle details for api-gateway"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !lastOpen || expandCalls != 1 || !tt.HasText("Expanded cluster details") {
		t.Fatalf("expected expanded details: open=%v calls=%d texts=%v", lastOpen, expandCalls, tt.Texts())
	}

	if err := tt.Click("Toggle details for api-gateway"); err != nil {
		t.Fatal(err)
	}
	// Mid-animation (80ms) the drawer is still animating shut; after 300ms it is gone.
	tt.Advance(80 * time.Millisecond)
	if !tt.HasText("Expanded cluster details") {
		t.Fatal("expected collapse animation to still be visible at 80ms")
	}
	tt.Advance(300 * time.Millisecond)
	if lastOpen || expandCalls != 2 || tt.HasText("Expanded cluster details") {
		t.Fatalf("expected collapsed details after animation: open=%v calls=%d", lastOpen, expandCalls)
	}
}

func TestTableColumnResize(t *testing.T) {
	cols := []table.Column{
		{Title: "Name", Width: 140, MinWidth: 80},
		{Title: "Region"},
	}
	rows := []table.Row{{Cells: []string{"api-gateway", "us-west-2"}}}
	resizedCol := -1
	resizedW := float32(0)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows,
				table.Resizable(true),
				table.OnResize(func(col int, w float32) {
					resizedCol, resizedW = col, w
				}),
			)
		})
	}, 520, 200)

	handle, ok := tt.AccessByRole(ui.RoleButton, "Resize Name")
	if !ok {
		t.Fatal("missing resize handle")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	tt.Press(x, y)
	tt.Frame()
	tt.Move(x+40, y)
	tt.Frame()
	tt.Release(x+40, y)
	tt.Frame()

	if resizedCol != 0 || resizedW < 170 {
		t.Fatalf("expected col 0 resized to ~180, got col=%d w=%v", resizedCol, resizedW)
	}
}

func TestTableFilterAndScroll(t *testing.T) {
	cols := []table.Column{{Title: "Service"}, {Title: "Region", Width: 120}}
	rows := []table.Row{
		{ID: "1", Cells: []string{"api-gateway", "us-west-2"}},
		{ID: "2", Cells: []string{"auth-service", "eu-central-1"}},
		{ID: "3", Cells: []string{"billing", "us-east-1"}},
	}
	sel := -1
	query := "eu"

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.New(c, cols, rows,
				table.Selected(&sel),
				table.Filter(query),
				table.MaxHeight(100),
			)
		})
	}, 460, 220)

	if !tt.HasText("auth-service") || tt.HasText("api-gateway") {
		t.Fatalf("filter did not match expected row: %v", tt.Texts())
	}
	if err := tt.Click("auth-service"); err != nil {
		t.Fatal(err)
	}
	// Original index of auth-service is 1 even though it is the first visible row.
	if sel != 1 {
		t.Fatalf("selected original index = %d; want 1", sel)
	}
}
