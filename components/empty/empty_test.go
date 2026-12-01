package empty_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/empty"
)

func TestEmptyRendersTitleDescriptionAndAction(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			empty.New(c, "No results",
				empty.Description("Try adjusting your search filters."),
				empty.Action(func() {
					btn := ui.ButtonBase(c).Label("Reset").Children(func() { ui.Text(c, "Reset") })
					if btn.Clicked() {
						clicked = true
					}
				}),
			)
		})
	}, 500, 300)

	if !tt.HasText("No results") || !tt.HasText("Try adjusting your search filters.") {
		t.Fatalf("missing empty state text: %v", tt.Texts())
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("expected action callback")
	}
}

func TestVariantsAndSkins(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			empty.New(c, "Solid Empty", empty.Small(true), empty.Solid(true))
			empty.New(c, "Liquid Empty", empty.Liquid(true))
			empty.New(c, "Lens Empty", empty.Lens(true))
			empty.New(c, "Unframed Empty", empty.Framed(false), empty.Icon(nil))
		})
	}, 600, 600)

	for _, title := range []string{"Solid Empty", "Liquid Empty", "Lens Empty", "Unframed Empty"} {
		if !tt.HasText(title) {
			t.Fatalf("expected %q in %v", title, tt.Texts())
		}
	}
}
