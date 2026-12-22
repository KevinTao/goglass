package toolbar_test

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/toolbar"
)

func TestToolbarOverflowTracksActionChanges(t *testing.T) {
	actions := []toolbar.Action{
		{ID: "open", Label: "Open"},
		{ID: "move", Label: "Move record", Group: "organize"},
		{ID: "copy", Label: "Copy record", Group: "organize"},
	}
	rows := ui.NewSignalFunc(actions, nil)
	tt := ui.NewTester(func() {
		toolbar.New(rows).Style(sty.Width(sty.Fill))
	}, 130, 100)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); !slices.Equal(got, []string{"Move record", "Copy record"}) {
		t.Fatalf("group should move together: %v", got)
	}
	tt.CloseMenu()
	actions = []toolbar.Action{actions[0], actions[2], {ID: "archive", Label: "Archive record", Group: "organize"}}
	rows.Set(actions)
	tt.Frame()
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); !slices.Equal(got, []string{"Copy record", "Archive record"}) {
		t.Fatalf("overflow retained a stale item after replacement: %v", got)
	}
	tt.CloseMenu()
	actions = nil
	rows.Set(actions)
	tt.Frame()
	if _, ok := tt.Find("More"); ok {
		t.Fatal("cleared toolbar still exposes an overflow trigger")
	}
}
