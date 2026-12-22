package checkbox

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactivePropsAndSkinInPlace(t *testing.T) {
	checked := ui.NewSignal(false)
	label := ui.NewSignal("Accept terms")
	desc := ui.NewSignal("Required")
	disabled := ui.NewSignal(false)
	invalid := ui.NewSignal(false)
	mixed := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var cb Checkbox
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			cb = New(checked,
				Label(label),
				Description(desc),
				Disabled(disabled),
				Invalid(invalid),
				Indeterminate(mixed),
				Skin(skinSig),
			)
		})
	}, 280, 100)
	defer tt.Close()

	tt.Frame()
	rootBefore := cb.Element
	if !tt.HasText("Accept terms") || !tt.HasText("Required") {
		t.Fatalf("expected initial checkbox label and description")
	}

	label.Set("Agreed")
	desc.Set("Done")
	disabled.Set(true)
	invalid.Set(true)
	mixed.Set(true)
	skinSig.Set(theme.SkinLens)
	tt.Frame()

	if cb.Element != rootBefore {
		t.Fatalf("checkbox root element rebuilt on reactive update")
	}
	if !tt.HasText("Agreed") || !tt.HasText("Done") {
		t.Fatalf("reactive label/description did not update in place")
	}
}
