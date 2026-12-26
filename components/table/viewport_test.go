package table_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/table"
)

func tableSamples(count int) []table.Row {
	rows := make([]table.Row, count)
	for i := range rows {
		label := fmt.Sprintf("Item %04d", i)
		rows[i] = table.Row{ID: label, Cells: []string{label}}
	}
	return rows
}

func TestTableFixedRowHeightBuildsAtMostViewportAndOverscan(t *testing.T) {
	rows := tableSamples(5000)
	calls := 0
	col := table.Column{Title: "Items", Render: func(i int) {
		calls++
		ui.Text(rows[i].Cells[0])
	}}
	rec := ui.NewRecorder(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			table.New([]table.Column{col}, rows, table.MaxHeight(360), table.FixedRowHeight(40), table.Lens(true))
		})
	}, ui.RecorderOptions{Width: 960, Height: 680})
	defer rec.Close()
	for i := range 5 {
		rec.Frame(time.Duration(i)*time.Second/60, nil)
		if calls == 0 || calls > 16 {
			t.Errorf("through frame %d built %d rows, want 1 to 16 with no idle remounts", i, calls)
		}
	}
}

func TestTableFixedRowHeightScrollKeyboardAndFilter(t *testing.T) {
	rows := tableSamples(75)
	rows[9].Disabled = true
	selected, callback := ui.NewSignal(-1), -1
	query := ui.NewSignal("")
	var visibleBuilds []int
	col := table.Column{Title: "Items", Render: func(i int) {
		visibleBuilds = append(visibleBuilds, i)
		ui.Text(rows[i].Cells[0])
	}}
	tt := ui.NewTesterWith(func() {
		visibleBuilds = visibleBuilds[:0]
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			table.New([]table.Column{col}, rows, table.MaxHeight(360), table.FixedRowHeight(40),
				table.Filter(query), table.Selected(selected), table.OnSelect(func(i int) { callback = i }))
		})
	}, 360, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Item 0008"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 10 || callback != 10 || !tt.Focused("Item 0010") {
		t.Fatalf("Down should scroll to and focus row 10, got selected=%d callback=%d focused=%t", selected.Peek(), callback, tt.Focused("Item 0010"))
	}

	visibleBuilds = nil
	tt.Scroll(ui.Point{X: 130, Y: 180}, 0, 420)
	if len(visibleBuilds) == 0 || len(visibleBuilds) > 16 || visibleBuilds[0] == 0 {
		t.Fatalf("half-row offset built the wrong window: %v", visibleBuilds)
	}
	visibleBuilds = nil
	tt.Scroll(ui.Point{X: 130, Y: 180}, 0, 10000)
	if len(visibleBuilds) == 0 || len(visibleBuilds) > 16 || visibleBuilds[len(visibleBuilds)-1] != 74 {
		t.Fatalf("tail built the wrong window: %v", visibleBuilds)
	}
	// TrackScroll reports the new offset after layout. Let the retained rows lay out.
	tt.Frame()
	if err := tt.Click("Item 0074"); err != nil {
		t.Fatal(err)
	}
	if callback != 74 {
		t.Fatalf("end of table reported index %d, want 74", callback)
	}

	visibleBuilds = nil
	query.Set("Item 003")
	tt.Frame()
	if len(visibleBuilds) != 10 || visibleBuilds[0] != 30 {
		t.Fatalf("filter should clamp old scroll to the shortened result: %v", visibleBuilds)
	}
	if err := tt.Click("Item 0034"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 34 || callback != 34 {
		t.Fatalf("filtered click reported selected=%d callback=%d, want original index 34", selected.Peek(), callback)
	}
	visibleBuilds = nil
	query.Set("missing")
	tt.Frame()
	if len(visibleBuilds) != 0 || !tt.HasText("No data") {
		t.Fatal("empty filter showed data rows")
	}
}

func TestTableFixedHeightFallsBackForComplexRows(t *testing.T) {
	for _, mode := range []string{"expand", "reorder"} {
		t.Run(mode, func(t *testing.T) {
			rows := tableSamples(24)
			opts := []table.Option{table.MaxHeight(120), table.FixedRowHeight(40)}
			if mode == "expand" {
				rows[0].Expand = func() {
					ui.Text("Details")
				}
			} else {
				opts = append(opts, table.Reorderable(true))
			}
			calls := 0
			rec := ui.NewRecorder(func() {
				table.New([]table.Column{{Title: "Items", Render: func(_ int) {
					calls++
				}}}, rows, opts...)
			}, ui.RecorderOptions{Width: 460, Height: 240})
			defer rec.Close()
			rec.Frame(0, nil)
			if calls != len(rows) {
				t.Fatalf("%s built %d rows, want full layout of %d", mode, calls, len(rows))
			}
		})
	}
}

func TestReactiveEditsKeepTableCellsMounted(t *testing.T) {
	rows := tableSamples(3)
	selected := ui.NewSignal(0)
	sortCol, ascending := ui.NewSignal(-1), ui.NewSignal(true)
	checked := ui.NewSignalFunc([]bool{false, false, false}, slices.Equal[[]bool])
	calls := 0
	tt := ui.NewTester(func() {
		table.New([]table.Column{{Title: "Items", Sortable: true, Render: func(i int) {
			calls++
			ui.Text(rows[i].Cells[0])
		}}}, rows, table.Selected(selected), table.Checked(checked), table.SortBy(sortCol, ascending))
	}, 480, 220)
	if calls != len(rows) {
		t.Fatalf("mounted %d cells, want %d", calls, len(rows))
	}
	selected.Set(2)
	checked.Set([]bool{false, true, false})
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleCheckBox, "Select Item 0001"); !ok || !a.Checked {
		t.Fatal("external check did not reach the mounted row")
	}
	if err := tt.Click("Sort by Items"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	if sortCol.Peek() != 0 || calls != len(rows) {
		t.Fatalf("sort=%d, mounted %d cells, want sort 0 and %d cells", sortCol.Peek(), calls, len(rows))
	}
}

// Include rasterization in both cases. The selected row stays in the viewport
// while four rows scroll in and out, so both runs paint the same cells.
func BenchmarkWideTableHighlight(b *testing.B) {
	rows := make([]table.Row, 5000)
	for i := range rows {
		rows[i] = table.Row{Cells: []string{"Server", "Ready", "Average", "West", "Running", "15 ms"}}
	}
	cols := make([]table.Column, 6)
	for i := range cols {
		cols[i].Title = "Column"
	}
	for _, mode := range []table.HighlightMode{table.Flat, table.Glass} {
		b.Run(string(mode), func(b *testing.B) {
			selected := ui.NewSignal(6)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					table.New(cols, rows, table.Selected(selected), table.MaxHeight(360),
						table.FixedRowHeight(40), table.Lens(true), table.Highlight(mode))
				})
			}, 1440, 440)
			defer tt.Close()
			tt.SetScale(1)
			tt.Advance(time.Second)
			tt.Image()
			b.ReportAllocs()
			b.ResetTimer()
			for n := range b.N {
				dy := float32(40)
				if n%8 >= 4 {
					dy = -40
				}
				tt.Scroll(ui.Point{X: 250, Y: 280}, 0, dy)
				tt.Frame()
				tt.Image()
			}
		})
	}
}
