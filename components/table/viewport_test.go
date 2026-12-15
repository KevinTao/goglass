package table_test

import (
	"fmt"
	"testing"
	"time"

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
	col := table.Column{Title: "Items", Render: func(c *ui.Context, i int) {
		calls++
		ui.Text(c, rows[i].Cells[0])
	}}
	rec := ui.NewRecorder(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			table.New(c, []table.Column{col}, rows, table.MaxHeight(360), table.FixedRowHeight(40), table.Lens(true))
		})
	}, ui.RecorderOptions{Width: 960, Height: 680})
	defer rec.Close()
	for i := range 5 {
		calls = 0
		rec.Frame(time.Duration(i) * time.Second / 60)
		if calls == 0 || calls > 16 {
			t.Errorf("frame %d built %d rows, want 1 to 16", i, calls)
		}
	}
}

func TestTableFixedRowHeightScrollKeyboardAndFilter(t *testing.T) {
	rows := tableSamples(75)
	rows[9].Disabled = true
	selected, callback := -1, -1
	query := ""
	var visibleBuilds []int
	col := table.Column{Title: "Items", Render: func(c *ui.Context, i int) {
		visibleBuilds = append(visibleBuilds, i)
		ui.Text(c, rows[i].Cells[0])
	}}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		visibleBuilds = visibleBuilds[:0]
		ui.Column(c).Fill().Children(func() {
			table.New(c, []table.Column{col}, rows, table.MaxHeight(360), table.FixedRowHeight(40),
				table.Filter(query), table.Selected(&selected), table.OnSelect(func(i int) { callback = i }))
		})
	}, 360, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Item 0008"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if selected != 10 || callback != 10 || !tt.Focused("Item 0010") {
		t.Fatalf("Down should scroll to and focus row 10, got selected=%d callback=%d focused=%t", selected, callback, tt.Focused("Item 0010"))
	}

	tt.Scroll(130, 180, 0, 420)
	if len(visibleBuilds) > 16 || visibleBuilds[0] == 0 {
		t.Fatalf("half-row offset built the wrong window: %v", visibleBuilds)
	}
	tt.Scroll(130, 180, 0, 10000)
	if len(visibleBuilds) > 16 || visibleBuilds[len(visibleBuilds)-1] != 74 {
		t.Fatalf("tail built the wrong window: %v", visibleBuilds)
	}
	if err := tt.Click("Item 0074"); err != nil {
		t.Fatal(err)
	}
	if callback != 74 {
		t.Fatalf("end of table reported index %d, want 74", callback)
	}

	query = "Item 003"
	tt.Frame()
	if len(visibleBuilds) != 10 || visibleBuilds[0] != 30 {
		t.Fatalf("filter should clamp old scroll to the shortened result: %v", visibleBuilds)
	}
	if err := tt.Click("Item 0034"); err != nil {
		t.Fatal(err)
	}
	if selected != 34 || callback != 34 {
		t.Fatalf("filtered click reported selected=%d callback=%d, want original index 34", selected, callback)
	}
	query = "missing"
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
				rows[0].Expand = func(c *ui.Context) { ui.Text(c, "Details") }
			} else {
				opts = append(opts, table.Reorderable(true))
			}
			calls := 0
			rec := ui.NewRecorder(func(c *ui.Context) {
				table.New(c, []table.Column{{Title: "Items", Render: func(c *ui.Context, _ int) {
					calls++
				}}}, rows, opts...)
			}, ui.RecorderOptions{Width: 460, Height: 240})
			defer rec.Close()
			rec.Frame(0)
			if calls != len(rows) {
				t.Fatalf("%s built %d rows, want full layout of %d", mode, calls, len(rows))
			}
		})
	}
}
