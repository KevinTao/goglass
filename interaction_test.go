package goglass_test

import (
	"fmt"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/barchart"
	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/tabs"
)

func TestDragCommitsReleaseTarget(t *testing.T) {
	for _, name := range []string{"tabs", "sidebar", "segmented"} {
		t.Run(name, func(t *testing.T) {
			v := ui.NewSignal(0)
			role := ui.RoleTab
			tt := ui.NewTester(func() {
				switch name {
				case "tabs":
					tabs.New(v, []tabs.Item{{Label: "One"}, {Label: "Two"}, {Label: "Three"}})
				case "sidebar":
					role = ui.RoleTreeItem
					sidebar.New(v, []sidebar.Item{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}).Style(sty.Width(165))
				case "segmented":
					role = ui.RoleRadio
					segmented.New(v, segmented.Labels("One", "Two", "Three"), segmented.OnSelect(v.Set))
				}
			}, 450, 220)
			defer tt.Close()
			tt.Advance(time.Second)
			pos := func(label string) ui.Point {
				a, ok := tt.AccessByRole(role, label)
				if !ok {
					t.Fatal(label)
				}
				b := a.Bounds
				return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			}
			x, y, z := pos("One"), pos("Two"), pos("Three")
			tt.Press(x, 0)
			tt.Advance(200 * time.Millisecond)
			tt.MoveTo(y)
			tt.Advance(100 * time.Millisecond)
			tt.Release(z)
			tt.Advance(time.Second)
			if v.Peek() != 2 {
				t.Errorf("released on Three, got index %v", v.Peek())
			}
		})
	}
}

func TestPlotHitTesting(t *testing.T) {
	for _, typ := range []string{"pie", "bar", "line", "missingBar"} {
		t.Run(typ, func(t *testing.T) {
			selected := ui.NewSignal(-1)
			got := ""
			tt := ui.NewTester(func() {
				switch typ {
				case "pie":
					piechart.New([]piechart.Slice{{Label: "A", Value: 10}, {Label: "B", Value: 20}}, piechart.Donut(true), piechart.Name("Plot"), piechart.Selected(selected), piechart.OnSliceClick(func(i int, s piechart.Slice) { got = s.Label }))
				case "bar", "missingBar":
					barchart.New([]barchart.Series{{Name: "Q1", Values: []float64{50}}, {Name: "Q2", Values: []float64{30, 40}}}, barchart.Name("Plot"), barchart.OnBarClick(func(s, i int, v float64) { got = fmt.Sprintf("series=%d category=%d value=%v", s, i, v) }))
				case "line":
					linechart.New([]linechart.Series{{Name: "Q1", Data: []float64{50, 30}}}, linechart.Name("Plot"), linechart.OnPointClick(func(s, i int, v float64) { got = fmt.Sprintf("series=%d point=%d value=%v", s, i, v) }))
				}
			}, 550, 400)
			defer tt.Close()
			tt.Advance(time.Second)
			a, ok := tt.AccessByRole(ui.RoleButton, "Plot")
			if !ok {
				t.Fatal("plot")
			}
			b := a.Bounds
			p := ui.Point{X: b.X + 1, Y: b.Y + 1}
			if typ == "pie" {
				p = ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			}
			if typ == "missingBar" {
				p = ui.Point{X: b.X + b.W*.7, Y: b.Y + b.H*.18}
			}
			tt.ClickAt(p)
			if typ == "missingBar" {
				if got != "series=1 category=1 value=40" {
					t.Errorf("expected Q2 value, got %q", got)
				}
				return
			}
			if got != "" || selected.Peek() != -1 {
				t.Fatalf("point %v in bounds %v, got %s selected=%d", p, b, got, selected.Peek())
			}
			if err := tt.Focus("Plot"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if got == "" {
				t.Error("keyboard activation ignored")
			}
		})
	}
}
