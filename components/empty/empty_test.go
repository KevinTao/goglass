package empty_test

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/empty"
)

func TestEmptyRendersTitleDescriptionAndAction(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			empty.New("No results",
				empty.Description("Try adjusting your search filters."),
				empty.Action(func() {
					btn := ui.ButtonBase().Label("Reset").Children(func() { ui.Text("Reset") })
					btn.OnClick(func() { clicked = true })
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
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			empty.New("Solid Empty", empty.Small(true), empty.Solid(true))
			empty.New("Liquid Empty", empty.Liquid(true))
			empty.New("Lens Empty", empty.Lens(true))
			empty.New("Unframed Empty", empty.Framed(false), empty.Icon(nil))
		})
	}, 600, 600)

	for _, title := range []string{"Solid Empty", "Liquid Empty", "Lens Empty", "Unframed Empty"} {
		if !tt.HasText(title) {
			t.Fatalf("expected %q in %v", title, tt.Texts())
		}
	}
}
