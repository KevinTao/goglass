package verticaltext

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRemountAndShrink(t *testing.T) {
	visible := ui.NewSignal(true)
	text := ui.NewSignal("江南纪行")
	tt := ui.NewTester(func() {
		ui.Show(visible.Get, func() { New(text) })
	}, 150, 190)
	defer tt.Close()
	for range 3 {
		text.Set("古")
		tt.Frame()
		if tt.HasText("行") || !tt.HasText("古") {
			t.Fatal(tt.Texts())
		}
		visible.Set(false)
		tt.Frame()
		text.Set("江南纪行")
		tt.Frame()
		if tt.HasText("古") || tt.HasText("行") {
			t.Fatal(tt.Texts())
		}
		visible.Set(true)
		tt.Frame()
		if _, ok := tt.AccessNamed(text.Peek()); !ok {
			t.Fatal(tt.AccessAll())
		}
	}
}
