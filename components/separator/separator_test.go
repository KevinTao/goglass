package separator_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/separator"
)

func TestHorizontalLabeledAndVertical(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			separator.New(c)
			separator.New(c, separator.Label("OR"))
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Left")
				separator.New(c, separator.Vertical(true), separator.Length(20))
				ui.Text(c, "Right")
			})
		})
	}, 320, 140)
	if !tt.HasText("OR") || tt.Image() == nil {
		t.Fatalf("separator failed: texts=%v", tt.Texts())
	}
}
