package table_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/theme"
)

func TestTableKeyboardAndAccessibility(t *testing.T) {
	selected, sorted, ascending := ui.NewSignal(-1), ui.NewSignal(-1), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		table.New([]table.Column{{Title: "Name", Sortable: true}}, []table.Row{{Cells: []string{"Alice"}}},
			table.Selected(selected), table.SortBy(sorted, ascending))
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
		if selected.Peek() == 0 && item.Role == ui.RoleRow && item.Selected && item.Focused {
			return
		}
	}
	t.Fatal("the selected row should expose focus and selection")
}

func TestTableSelectAndSort(t *testing.T) {
	cols := []table.Column{
		{Title: "Name", Sortable: true},
		{Title: "Status", Width: 110},
		{Title: "Latency", Width: 90, Align: sty.End, Sortable: true},
	}
	rows := []table.Row{
		{Cells: []string{"api-gateway", "Healthy", "12 ms"}},
		{Cells: []string{"worker-01", "Idle", "4 ms"}},
	}

	sel := ui.NewSignal(-1)
	sortCol := ui.NewSignal(-1)
	sortAsc := ui.NewSignal(true)
	sortCalls := 0
	selectCalls := 0

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
				table.Selected(sel),
				table.SortBy(sortCol, sortAsc),
				table.Striped(true),
				table.OnSelect(func(r int) { selectCalls++ }),
				table.OnSort(func(col int, asc bool) { sortCalls++ }),
			)
		})
	}, 600, 300)

	if err := tt.Click("Sort by Name"); err != nil {
		t.Fatal(err)
	}
	if sortCol.Peek() != 0 || !sortAsc.Peek() || sortCalls != 1 {
		t.Fatalf("expected sortCol=0 asc=true calls=1, got %d %v %d", sortCol.Peek(), sortAsc.Peek(), sortCalls)
	}

	// Clicking again toggles to descending.
	if err := tt.Click("Sort by Name"); err != nil {
		t.Fatal(err)
	}
	if sortCol.Peek() != 0 || sortAsc.Peek() || sortCalls != 2 {
		t.Fatalf("expected sortCol=0 asc=false calls=2, got %d %v %d", sortCol.Peek(), sortAsc.Peek(), sortCalls)
	}

	// Click second row
	if err := tt.Click("worker-01"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 1 || selectCalls != 1 {
		t.Fatalf("expected sel=1 selectCalls=1, got %d %d", sel.Peek(), selectCalls)
	}
}

func TestTableSelectedRowVisibility(t *testing.T) {
	cols := []table.Column{{Title: "Name"}, {Title: "Status", Width: 100}}
	rows := []table.Row{
		{Cells: []string{"api-gateway", "Healthy"}},
		{Cells: []string{"worker-01", "Idle"}},
	}
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows, table.Selected(sel))
		})
	}, 420, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()

	img := tt.Image()
	row0, ok := tt.AccessByRole(ui.RoleCell, "api-gateway")
	if !ok {
		t.Fatal("missing selected row cell")
	}
	row1, ok := tt.AccessByRole(ui.RoleCell, "worker-01")
	if !ok {
		t.Fatal("missing unselected row cell")
	}

	// Sample the row background near the right edge of the Name column (empty area).
	sx := int(row0.Bounds.X + row0.Bounds.W - 8)
	c0 := img.RGBAAt(sx, int(row0.Bounds.Y+row0.Bounds.H/2))
	c1 := img.RGBAAt(sx, int(row1.Bounds.Y+row1.Bounds.H/2))
	diff := absInt(int(c0.R)-int(c1.R)) + absInt(int(c0.G)-int(c1.G)) + absInt(int(c0.B)-int(c1.B))
	if diff < 25 {
		t.Fatalf("selected row fill contrast too low: selected=%v unselected=%v (L1 diff=%d)", c0, c1, diff)
	}
}

func TestTableSelectedRowSlidesSmoothly(t *testing.T) {
	t.Run("selection", func(t *testing.T) { checkTableSlide(t, false) })
	t.Run("append during slide", func(t *testing.T) { checkTableSlide(t, true) })
}

func checkTableSlide(t *testing.T, appendRow bool) {
	cols := []table.Column{{Title: "Name"}, {Title: "Status", Width: 100}}
	rows := []table.Row{
		{Cells: []string{"row-0", "OK"}},
		{Cells: []string{"row-1", "OK"}},
		{Cells: []string{"row-2", "OK"}},
	}
	sel := ui.NewSignal(0)
	var tbl table.Table
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			tbl = table.New(cols, rows, table.Selected(sel))
		})
	}, 420, 260)
	defer tt.Close()
	// Settle initial highlight on row 0.
	tt.Advance(300 * time.Millisecond)

	cell0, _ := tt.AccessByRole(ui.RoleCell, "row-0")
	cell1, _ := tt.AccessByRole(ui.RoleCell, "row-1")
	cell2, _ := tt.AccessByRole(ui.RoleCell, "row-2")
	sx := int(cell0.Bounds.X + cell0.Bounds.W - 8)

	// Measure baseline unselected color at row 2 before clicking it.
	base := tt.Image().RGBAAt(sx, int(cell2.Bounds.Y+cell2.Bounds.H/2))
	colorDiff := func(y float32) int {
		c := tt.Image().RGBAAt(sx, int(y))
		return absInt(int(c.R)-int(base.R)) + absInt(int(c.G)-int(base.G)) + absInt(int(c.B)-int(base.B))
	}

	// Click row 2 and advance partway through the slide (~60ms): highlight should
	// be gliding across the middle row (row 1) rather than having snapped to row 2.
	if err := tt.Click("row-2"); err != nil {
		t.Fatal(err)
	}
	if appendRow {
		tt.Advance(25 * time.Millisecond)
		tbl.SetRows(append(rows, table.Row{Cells: []string{"row-3", "OK"}}))
		tt.Advance(25 * time.Millisecond)
	} else {
		tt.Advance(60 * time.Millisecond)
	}
	// The extra frame for SetRows can shift the spring by a few pixels.
	// Sample the middle half of the row, away from the separators.
	midDiff := 0
	for i := 1; i <= 3; i++ {
		midDiff = max(midDiff, colorDiff(cell1.Bounds.Y+float32(i)*cell1.Bounds.H/4))
	}
	if midDiff < 20 {
		t.Fatalf("expected sliding highlight to pass through row-1 mid-slide (diff=%d)", midDiff)
	}

	// After settling, row 2 should be highlighted and row 1 back to baseline.
	tt.Advance(450 * time.Millisecond)
	if d := colorDiff(cell2.Bounds.Y + cell2.Bounds.H/2); d < 25 {
		t.Fatalf("expected highlight to settle on row-2 (diff=%d)", d)
	}
	if d := colorDiff(cell1.Bounds.Y + cell1.Bounds.H/2); d > 5 {
		t.Fatalf("expected row-1 to return to baseline after slide settled (diff=%d)", d)
	}
	if appendRow {
		rows[2].Cells[1] = "Updated"
		tbl.SetRows(append(rows, table.Row{Cells: []string{"row-3", "OK"}}))
		tt.Advance(450 * time.Millisecond)
		if d := colorDiff(cell2.Bounds.Y + cell2.Bounds.H/2); d < 25 {
			t.Fatalf("editing a selected row lost its highlight (diff=%d)", d)
		}
	}
}

func TestTableRowTint(t *testing.T) {
	cols := []table.Column{{Title: "Name"}, {Title: "Status", Width: 100}}
	rows := []table.Row{
		{Cells: []string{"plain-row", "OK"}},
		{Cells: []string{"warn-row", "Degraded"}, Tint: sty.RGB(245, 158, 11)},
		{Cells: []string{"err-row", "Down"}, Tint: sty.RGB(239, 68, 68)},
	}
	sel := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows, table.Selected(sel))
		})
	}, 420, 260)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()

	img := tt.Image()
	plainCell, _ := tt.AccessByRole(ui.RoleCell, "plain-row")
	warnCell, _ := tt.AccessByRole(ui.RoleCell, "warn-row")
	errCell, _ := tt.AccessByRole(ui.RoleCell, "err-row")
	sx := int(plainCell.Bounds.X + plainCell.Bounds.W - 8)

	plainPx := img.RGBAAt(sx, int(plainCell.Bounds.Y+plainCell.Bounds.H/2))
	warnPx := img.RGBAAt(sx, int(warnCell.Bounds.Y+warnCell.Bounds.H/2))
	errPx := img.RGBAAt(sx, int(errCell.Bounds.Y+errCell.Bounds.H/2))

	warnDiff := absInt(int(warnPx.R)-int(plainPx.R)) + absInt(int(warnPx.G)-int(plainPx.G)) + absInt(int(warnPx.B)-int(plainPx.B))
	if warnDiff < 15 {
		t.Fatalf("expected tinted unselected row to differ from plain row: plain=%v warn=%v (diff=%d)", plainPx, warnPx, warnDiff)
	}
	if errPx.R <= errPx.B {
		t.Fatalf("expected red-tinted selected row to lean warm/red: got %v", errPx)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestTableEmptyAndSkins(t *testing.T) {
	cols := []table.Column{{Title: "Item"}}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(10)).Children(func() {
			table.New(cols, nil, table.EmptyText("Nothing here"), table.Small(true), table.Solid(true))
			table.New(cols, []table.Row{{Cells: []string{"Alpha"}}}, table.Liquid(true))
			table.New(cols, []table.Row{{Cells: []string{"Beta"}}}, table.Lens(true))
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

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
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
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: tx, Y: (sy + ty) / 2})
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

	tt.MoveTo(ui.Point{X: tx, Y: ty})
	tt.Advance(250 * time.Millisecond)
	// Sibling row Beta should have smoothly shifted upward to open the landing gap.
	betaShifted, _ := tt.AccessByRole(ui.RoleButton, "Reorder Beta")
	if betaShifted.Bounds.Y >= betaRest.Bounds.Y-10 {
		t.Errorf("sibling Beta Y = %v; want shifted up from %v to open drop gap", betaShifted.Bounds.Y, betaRest.Bounds.Y)
	}
	if tt.Image() == nil {
		t.Fatal("nil image during drag")
	}
	tt.Release(ui.Point{X: tx, Y: ty})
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
	checked := ui.NewSignalFunc([]bool{false, false, false}, slices.Equal[[]bool])
	checkCalls, checkAllCalls := 0, 0

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
				table.Checked(checked),
				table.OnCheck(func(row int, v bool) { checkCalls++ }),
				table.OnCheckAll(func(v bool) { checkAllCalls++ }),
			)
		})
	}, 420, 240)

	if err := tt.Click("Select Alpha"); err != nil {
		t.Fatal(err)
	}
	if !checked.Peek()[0] || checked.Peek()[1] || checkCalls != 1 {
		t.Fatalf("after single check: checked=%v calls=%d", checked.Peek(), checkCalls)
	}

	// Select all checks all enabled rows and skips disabled row.
	if err := tt.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	if !checked.Peek()[0] || !checked.Peek()[1] || checked.Peek()[2] || checkAllCalls != 1 {
		t.Fatalf("after select all: checked=%v calls=%d", checked.Peek(), checkAllCalls)
	}

	// Clicking select all again clears all enabled rows.
	if err := tt.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	if checked.Peek()[0] || checked.Peek()[1] || checked.Peek()[2] || checkAllCalls != 2 {
		t.Fatalf("after unselect all: checked=%v calls=%d", checked.Peek(), checkAllCalls)
	}
}

func TestTableCustomRenderAndExpand(t *testing.T) {
	cols := []table.Column{
		{Title: "Service"},
		{Title: "Badge", Width: 120, Render: func(row int) {
			ui.Text("CUSTOM-CELL")
		}},
	}
	rows := []table.Row{
		{
			ID:    "svc-1",
			Cells: []string{"api-gateway", "OK"},
			Expand: func() {
				ui.Text("Expanded cluster details")
			},
		},
	}
	expandCalls := 0
	lastOpen := false

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows, table.OnExpand(func(row int, open bool) {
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

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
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
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x + 40, Y: y})
	tt.Frame()
	tt.Release(ui.Point{X: x + 40, Y: y})
	tt.Frame()

	if resizedCol != 0 || resizedW < 170 {
		t.Fatalf("expected col 0 resized to ~180, got col=%d w=%v", resizedCol, resizedW)
	}
}

func TestTableColumnResizeKeepsBodyAligned(t *testing.T) {
	cols := []table.Column{
		{Title: "Service", Width: 140, MinWidth: 80},
		{Title: "Region", Width: 110, MinWidth: 70},
		{Title: "Latency", Width: 90, MinWidth: 60, Align: sty.End},
	}
	rows := []table.Row{
		{Cells: []string{"api-gateway", "us-west-2", "12 ms"}},
	}
	sel := ui.NewSignal(-1)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
				table.Selected(sel),
				table.Resizable(true),
			)
		})
	}, 720, 220)

	assertAligned := func(stage string) (svcCell, regCell, latCell ui.Rect) {
		t.Helper()
		pairs := [][2]string{
			{"Service", "api-gateway"},
			{"Region", "us-west-2"},
			{"Latency", "12 ms"},
		}
		var out [3]ui.Rect
		for i, p := range pairs {
			hdr, ok := tt.AccessByRole(ui.RoleColumnHeader, p[0])
			if !ok {
				t.Fatalf("%s: missing header %q", stage, p[0])
			}
			cell, ok := tt.AccessByRole(ui.RoleCell, p[1])
			if !ok {
				t.Fatalf("%s: missing cell %q", stage, p[1])
			}
			if math.Abs(float64(hdr.Bounds.X-cell.Bounds.X)) > 0.5 || math.Abs(float64(hdr.Bounds.W-cell.Bounds.W)) > 0.5 {
				t.Fatalf("%s: col %q misaligned: header=(x=%.1f w=%.1f) cell=(x=%.1f w=%.1f)",
					stage, p[0], hdr.Bounds.X, hdr.Bounds.W, cell.Bounds.X, cell.Bounds.W)
			}
			out[i] = cell.Bounds
		}
		return out[0], out[1], out[2]
	}

	svc0, reg0, lat0 := assertAligned("initial")

	// Drag Service right edge +50px wider.
	handle, ok := tt.AccessByRole(ui.RoleButton, "Resize Service")
	if !ok {
		t.Fatal("missing resize handle for Service")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x + 50, Y: y})
	tt.Frame()
	tt.Release(ui.Point{X: x + 50, Y: y})
	tt.Frame()

	svc1, reg1, lat1 := assertAligned("after widen")
	if math.Abs(float64(svc1.X-svc0.X)) > 0.5 {
		t.Fatalf("widening col 0 should keep its left edge fixed: before=%.1f after=%.1f", svc0.X, svc1.X)
	}
	if svc1.W <= svc0.W+45 {
		t.Fatalf("expected col 0 cell to widen by ~50px: before=%.1f after=%.1f", svc0.W, svc1.W)
	}
	if reg1.X <= reg0.X+45 || lat1.X <= lat0.X+45 {
		t.Fatalf("expected following cells to shift right by ~50px: reg %.1f->%.1f, lat %.1f->%.1f", reg0.X, reg1.X, lat0.X, lat1.X)
	}

	// Drag Service right edge -30px narrower.
	handle, ok = tt.AccessByRole(ui.RoleButton, "Resize Service")
	if !ok {
		t.Fatal("missing resize handle for Service after widen")
	}
	x, y = handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x - 30, Y: y})
	tt.Frame()
	tt.Release(ui.Point{X: x - 30, Y: y})
	tt.Frame()

	svc2, reg2, lat2 := assertAligned("after narrow")
	if math.Abs(float64(svc2.X-svc0.X)) > 0.5 {
		t.Fatalf("narrowing col 0 should keep its left edge fixed: before=%.1f after=%.1f", svc0.X, svc2.X)
	}
	if svc2.W >= svc1.W-25 {
		t.Fatalf("expected col 0 cell to narrow by ~30px: before=%.1f after=%.1f", svc1.W, svc2.W)
	}
	if reg2.X >= reg1.X-25 || lat2.X >= lat1.X-25 {
		t.Fatalf("expected following cells to shift left by ~30px: reg %.1f->%.1f, lat %.1f->%.1f", reg1.X, reg2.X, lat1.X, lat2.X)
	}
}

func TestTableFilterAndScroll(t *testing.T) {
	cols := []table.Column{{Title: "Service"}, {Title: "Region", Width: 120}}
	rows := []table.Row{
		{ID: "1", Cells: []string{"api-gateway", "us-west-2"}},
		{ID: "2", Cells: []string{"auth-service", "eu-central-1"}},
		{ID: "3", Cells: []string{"billing", "us-east-1"}},
	}
	sel := ui.NewSignal(-1)
	query := "eu"

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			table.New(cols, rows,
				table.Selected(sel),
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
	if sel.Peek() != 1 {
		t.Fatalf("selected original index = %d; want 1", sel.Peek())
	}
}

func TestSolidSelectionRim(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		for _, scale := range []int{1, 2, 3} {
			skin := ui.NewSignal(theme.SkinSolid)
			selected := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ui.Current().SetTheme(th.UI())
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(th.Background), sty.Padding(8)).Children(func() {
					table.New([]table.Column{{Title: "Name"}}, []table.Row{
						{Cells: []string{"First"}}, {Cells: []string{"Selected"}}, {Cells: []string{"Last"}},
					}, table.Selected(selected), table.Skin(skin.Get))
				})
			}, 240, 200)
			tt.SetScale(float32(scale))
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(500 * time.Millisecond)
			var row ui.Rect
			for _, item := range tt.AccessAll() {
				if item.Role == ui.RoleRow && item.Selected {
					row = item.Bounds
					break
				}
			}
			if row.H <= 0 {
				t.Fatal("missing selected row")
			}
			x := int((row.X + row.W - 24) * float32(scale))
			top := int(row.Y * float32(scale))
			bottom := int((row.Y+row.H)*float32(scale)) - 1
			sample := func() (int, int, int) {
				img := tt.Image()
				at := func(y int) int { return int(img.RGBAAt(x, y).R) }
				return at(top + 1), at((top + bottom) / 2), at(bottom - 1)
			}
			a, fill, b := sample()
			if min(a, b) <= fill+5 || absInt(a-b) > 5 {
				t.Errorf("dark=%v %dx: top=%d fill=%d bottom=%d", th.Dark, scale, a, fill, b)
			}
			skin.Set(theme.SkinLens)
			tt.Advance(500 * time.Millisecond)
			skin.Set(theme.SkinSolid)
			tt.Advance(500 * time.Millisecond)
			if x, y, z := sample(); x != a || y != fill || z != b {
				t.Errorf("dark=%v %dx: selection after switching skins = %d/%d/%d, want %d/%d/%d", th.Dark, scale, x, y, z, a, fill, b)
			}
			tt.Close()
		}
	}
}

func TestKeyboardReorderSkipsDisabledRows(t *testing.T) {
	rows := []table.Row{{Cells: []string{"Alpha"}}, {Cells: []string{"Beta"}, Disabled: true}, {Cells: []string{"Gamma"}}}
	dest := -1
	tt := ui.NewTester(func() {
		table.New([]table.Column{{Title: "Name"}}, rows, table.Selected(ui.NewSignal(0)), table.OnReorder(func(from, to int) { dest = to }))
	}, 500, 270)
	defer tt.Close()
	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt, ui.KeyDown)
	if dest != 2 {
		t.Fatalf("reorder destination = %d, want 2", dest)
	}
}
