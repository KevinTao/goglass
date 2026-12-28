package picker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/picker"
)

func TestUnmountDuringDrag(t *testing.T) {
	show := ui.NewSignal(true)
	selected := ui.NewSignal(0)
	calls := 0
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			picker.New(selected, []string{"Compact", "Expanded"}, picker.ItemWidth(98), picker.OnChange(func(int) { calls++ }))
		})
	}, 300, 80)
	defer tt.Close()
	for range 3 {
		tt.Advance(time.Second)
		a, b := radio(t, tt, "Compact"), radio(t, tt, "Expanded")
		if b.Bounds.W != 98 {
			t.Fatal("custom slot width was lost")
		}
		tt.Press(a.Bounds.Center(), 0)
		tt.MoveTo(b.Bounds.Center())
		tt.Advance(300 * time.Millisecond)
		show.Set(false)
		tt.Frame()
		tt.Release(b.Bounds.Center())
		tt.Advance(time.Second)
		if _, ok := tt.AccessByRole(ui.RoleRadio, "Expanded"); ok || calls != 0 || selected.Peek() != 0 {
			t.Fatal("removed picker retained gesture")
		}
		show.Set(true)
	}
	tt.Frame()
	tt.ClickAt(radio(t, tt, "Expanded").Bounds.Center())
	if calls != 1 || selected.Peek() != 1 {
		t.Fatal("remounted picker didn't commit once")
	}
	checkReactive(t, tt)
}
